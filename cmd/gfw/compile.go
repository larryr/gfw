package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/backend/linux"
	"larryr/gfw/internal/backend/mikrotik"
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

func lookupTarget(name string) backend.Target {
	switch name {
	case "linux":
		return linux.Target{}
	case "routeros", "mikrotik":
		return mikrotik.Target{}
	}
	return nil
}

func cmdCompile(args []string) int {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	target := fs.String("target", "", "linux|routeros|mikrotik")
	emit := fs.String("emit", "target", "ir|target")
	outDir := fs.String("out", "", "output directory")
	if err := parseFlags(fs, args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stdout, "gfw compile POLICY --target linux|routeros [--out DIR] [--emit=ir|target]")
			return exitOK
		}
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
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
	if *emit == "ir" || *emit == "ast" {
		return emitIR(g, c, *emit)
	}
	if *target == "" {
		fmt.Fprintln(os.Stderr, "compile requires --target linux|routeros (or --emit=ir)")
		return exitUsage
	}
	tgt := lookupTarget(*target)
	if tgt == nil {
		fmt.Fprintf(os.Stderr, "unknown target %q\n", *target)
		return exitUsage
	}
	arts, diags := tgt.Lower(c.Policy)
	all := append(diag.List{}, c.Diags...)
	all = append(all, diags...)
	if g.Strict {
		all = all.PromoteWarnings()
	}
	if diags.HasErrors() || all.HasErrors() {
		return emitCompile(g, *target, *emit, nil, all, false)
	}
	if *outDir != "" {
		if err := os.MkdirAll(*outDir, 0755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitInternal
		}
		for _, a := range arts {
			mode := os.FileMode(0644)
			if filepath.Ext(a.Name) == ".sh" {
				mode = 0755
			}
			if err := os.WriteFile(filepath.Join(*outDir, a.Name), a.Content, mode); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return exitInternal
			}
		}
		if !g.JSON {
			if len(all.Warnings()) > 0 {
				fmt.Fprint(os.Stderr, diag.FormatText(all.Warnings(), useColor(g)))
			}
			return exitOK
		}
	}
	return emitCompile(g, *target, *emit, arts, all, true)
}

func emitCompile(g globalFlags, target, emit string, arts []backend.Artifact, diags diag.List, ok bool) int {
	code := exitOK
	if !ok {
		code = exitTarget
	} else if g.Strict && len(diags.Warnings()) > 0 {
		code = exitSemantic
		ok = false
	}
	if g.JSON {
		type art struct {
			Name    string `json:"name"`
			SHA256  string `json:"sha256"`
			Bytes   int    `json:"bytes"`
			Content string `json:"content,omitempty"`
		}
		var list []art
		for _, a := range arts {
			sum := sha256.Sum256(a.Content)
			item := art{Name: a.Name, SHA256: hex.EncodeToString(sum[:]), Bytes: len(a.Content)}
			list = append(list, item)
		}
		obj := map[string]any{
			"schema": "gfw.compile.v1", "ok": ok, "syntax": "gfw-v2",
			"target": target, "emit": emit,
			"errors": diag.MarshalList(diags.Errors()), "warnings": diag.MarshalList(diags.Warnings()),
			"artifacts": list,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(obj)
		return code
	}
	if len(diags) > 0 {
		fmt.Fprint(os.Stderr, diag.FormatText(diags, useColor(g)))
	}
	if !ok {
		return code
	}
	if len(arts) == 1 {
		os.Stdout.Write(arts[0].Content)
		return code
	}
	for i, a := range arts {
		if i > 0 {
			fmt.Fprintln(os.Stdout)
		}
		fmt.Fprintf(os.Stdout, "===== %s =====\n", a.Name)
		os.Stdout.Write(a.Content)
		if len(a.Content) > 0 && a.Content[len(a.Content)-1] != '\n' {
			fmt.Fprintln(os.Stdout)
		}
	}
	return code
}

func emitIR(g globalFlags, c compiled, emit string) int {
	if emit == "ast" {
		return dumpAST(g, c)
	}
	if g.JSON {
		b, err := ir.DumpJSON(c.Policy)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitInternal
		}
		os.Stdout.Write(b)
		os.Stdout.Write([]byte("\n"))
		return exitOK
	}
	fmt.Fprint(os.Stdout, ir.DumpText(c.Policy))
	return exitOK
}

func cmdAST(args []string) int {
	fs := flag.NewFlagSet("ast", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	if err := parseFlags(fs, args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stdout, "gfw ast [--json] POLICY")
			return exitOK
		}
		return exitUsage
	}
	path, src, err := readPolicyArg(fs.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	c := compilePolicy(path, src, g.Strict)
	if c.File == nil {
		return emitCheck(g, c)
	}
	return dumpAST(g, c)
}

func dumpAST(g globalFlags, c compiled) int {
	if g.JSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(c.File)
		return exitOK
	}
	fmt.Fprintf(os.Stdout, "file %s\n", c.File.Path)
	if c.File.Ifaces != nil {
		fmt.Fprintf(os.Stdout, "interfaces %d\n", len(c.File.Ifaces.Items))
	}
	if c.File.Firewall != nil {
		fmt.Fprintf(os.Stdout, "firewall items %d rules %d\n", len(c.File.Firewall.Items), len(c.File.FlattenRules()))
	}
	return exitOK
}
