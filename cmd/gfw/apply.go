package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"larryr/gfw/internal/diag"
)

func cmdApply(args []string) int {
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	target := fs.String("target", "", "linux")
	outDir := fs.String("out", "", "directory for artifacts (default: temp)")
	if err := parseFlags(fs, args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stdout, "gfw apply POLICY --target linux [--out DIR]")
			return exitOK
		}
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	if *target == "" {
		*target = "linux"
	}
	if *target != "linux" {
		fmt.Fprintln(os.Stderr, "apply supports --target linux only; RouterOS is /import of gfw.rsc")
		return exitUsage
	}
	if _, err := exec.LookPath("nft"); err != nil {
		fmt.Fprintln(os.Stderr, "nft not found; compile still works with gfw compile --target linux")
		return exitApply
	}
	if _, err := exec.LookPath("ip"); err != nil {
		fmt.Fprintln(os.Stderr, "ip not found")
		return exitApply
	}
	path, src, err := readPolicyArg(fs.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	c := compilePolicy(path, src, g.Strict)
	if code := exitFor(c, g.Strict); code != exitOK {
		return emitCheck(g, c)
	}
	arts, diags := lookupTarget("linux").Lower(c.Policy)
	if diags.HasErrors() {
		fmt.Fprint(os.Stderr, diag.FormatText(diags, useColor(g)))
		return exitTarget
	}
	dir := *outDir
	if dir == "" {
		tmp, err := os.MkdirTemp("", "gfw-apply-")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitInternal
		}
		dir = tmp
	} else if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitInternal
	}
	for _, a := range arts {
		mode := os.FileMode(0644)
		if filepath.Ext(a.Name) == ".sh" {
			mode = 0755
		}
		if err := os.WriteFile(filepath.Join(dir, a.Name), a.Content, mode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitInternal
		}
	}
	nftPath := filepath.Join(dir, "gfw.nft")
	check := exec.Command("nft", "-c", "-f", nftPath)
	if out, err := check.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "nft -c -f failed: %v\n%s", err, out)
		return exitApply
	}
	cmd := exec.Command("sh", filepath.Join(dir, "gfw.apply.sh"))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "apply failed: %v\n", err)
		return exitApply
	}
	return exitOK
}
