package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
)

func cmdCompile(args []string) int {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	target := fs.String("target", "", "linux|routeros")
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
	tgt := backend.Lookup(*target)
	if tgt == nil {
		fmt.Fprintf(os.Stderr, "unknown target %q\n", *target)
		return exitUsage
	}
	arts, diags := tgt.Lower(c.Policy)
	_ = arts
	_ = outDir
	if g.JSON {
		obj := map[string]any{
			"schema": "gfw.compile.v1", "ok": false, "syntax": "gfw-v2",
			"target": *target, "emit": *emit,
			"errors": diag.MarshalList(diags), "warnings": []any{},
			"artifacts": []any{},
		}
		_ = json.NewEncoder(os.Stdout).Encode(obj)
		return exitTarget
	}
	fmt.Fprint(os.Stderr, diag.FormatText(diags, useColor(g)))
	return exitTarget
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
