package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"larryr/gfw/internal/explain"
)

func cmdExplain(args []string) int {
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	packet := fs.String("packet", "", "packet spec key=value ...")
	packetJSON := fs.Bool("packet-json", false, "read packet JSON from stdin")
	family := fs.String("family", "", "inet|inet6")
	iif := fs.String("iif", "", "input interface")
	oif := fs.String("oif", "", "output interface")
	src := fs.String("src", "", "source address")
	dst := fs.String("dst", "", "dest address")
	sport := fs.Int("sport", 0, "source port")
	dport := fs.Int("dport", 0, "dest port")
	proto := fs.String("proto", "", "tcp|udp|icmp|icmpv6")
	ctstate := fs.String("ctstate", "new", "new|established|related")
	if err := parseFlags(fs, args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stdout, "gfw explain POLICY --src ADDR --dst ADDR --proto tcp --dport N")
			return exitOK
		}
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	path, srcb, err := readPolicyArg(fs.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	c := compilePolicy(path, srcb, g.Strict)
	if code := exitFor(c, g.Strict); code != exitOK {
		return emitCheck(g, c)
	}
	spec := explain.Spec{
		Family: *family, IIF: *iif, OIF: *oif, Src: *src, Dst: *dst,
		SPort: *sport, DPort: *dport, Proto: *proto, CTState: *ctstate,
	}
	if *packet != "" {
		spec = explain.ParseTextSpec(*packet)
	}
	if *packetJSON {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitUsage
		}
		if err := json.Unmarshal(b, &spec); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitUsage
		}
	}
	pkt, diags := explain.ParseSpec(spec)
	if diags.HasErrors() {
		c.Diags = diags
		c.Stage = exitSemantic
		return emitCheck(g, c)
	}
	tr := explain.Run(c.Policy, pkt)
	if g.JSON {
		obj := map[string]any{
			"schema":        "gfw.explain.v1",
			"verdict":       tr.Verdict,
			"matched_deny":  tr.MatchedDeny,
			"matched_allow": tr.MatchedAllow,
			"dnat":          tr.DNAT,
			"snat":          tr.SNAT,
			"route":         tr.Route,
			"path":          tr.Path,
			"steps":         tr.Steps,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(obj)
		return exitOK
	}
	fmt.Fprint(os.Stdout, explain.FormatText(tr))
	return exitOK
}
