package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"larryr/gfw/internal/diag"
)

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	if err := parseFlags(fs, args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stdout, "gfw check [--json] [--strict] POLICY")
			return exitOK
		}
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	if g.Syntax {
		fmt.Println("gfw-v2")
		return exitOK
	}
	path, src, err := readPolicyArg(fs.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	c := compilePolicy(path, src, g.Strict)
	return emitCheck(g, c)
}

func emitCheck(g globalFlags, c compiled) int {
	code := exitFor(c, g.Strict)
	ok := code == exitOK
	if g.JSON {
		obj := map[string]any{
			"schema":   "gfw.check.v1",
			"ok":       ok,
			"syntax":   "gfw-v2",
			"errors":   diag.MarshalList(c.Diags.Errors()),
			"warnings": diag.MarshalList(c.Diags.Warnings()),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(obj)
		return code
	}
	if len(c.Diags) > 0 {
		fmt.Fprint(os.Stderr, diag.FormatText(c.Diags, useColor(g)))
	}
	if ok {
		fmt.Fprintln(os.Stdout, "ok")
	}
	return code
}
