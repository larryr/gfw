package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"

	"larryr/gfw/internal/learn"
)

const version = "0.2.0-dev"

func cmdLearn(args []string) int {
	fs := flag.NewFlagSet("learn", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	if err := parseFlags(fs, args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(os.Stdout, "gfw learn [topic] [--json]")
			return exitOK
		}
		return exitUsage
	}
	topic := ""
	if fs.NArg() > 0 {
		topic = fs.Arg(0)
	}
	if g.JSON {
		obj, err := learn.JSON(topic)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitUsage
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(obj)
		return exitOK
	}
	text, err := learn.Text(topic)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitUsage
	}
	fmt.Fprint(os.Stdout, text)
	return exitOK
}

func cmdVersion(args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	var g globalFlags
	addGlobal(fs, &g)
	_ = parseFlags(fs, args)
	if g.JSON {
		obj := map[string]any{
			"schema":  "gfw.version.v1",
			"version": version,
			"syntax":  "gfw-v2",
			"targets": []string{"linux", "routeros"},
			"go":      runtime.Version(),
		}
		_ = json.NewEncoder(os.Stdout).Encode(obj)
		return exitOK
	}
	fmt.Printf("gfw %s syntax=gfw-v2 targets=linux,routeros go=%s\n", version, runtime.Version())
	return exitOK
}
