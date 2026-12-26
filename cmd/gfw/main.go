package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

const (
	exitOK       = 0
	exitUsage    = 1
	exitSyntax   = 2
	exitSemantic = 3
	exitTarget   = 4
	exitApply    = 5
	exitInternal = 6
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) (code int) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Fprintf(os.Stderr, "internal error\n")
			if os.Getenv("GFW_DEBUG") == "1" {
				fmt.Fprintf(os.Stderr, "%v\n%s\n", rec, debug.Stack())
			}
			code = exitInternal
		}
	}()
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage())
		return exitUsage
	}
	cmd := args[0]
	rest := args[1:]
	switch cmd {
	case "-h", "--help", "help":
		if len(rest) > 0 {
			return cmdHelp(rest[0])
		}
		fmt.Fprint(os.Stdout, usage())
		return exitOK
	case "version", "--version":
		return cmdVersion(rest)
	case "check", "validate":
		return cmdCheck(rest)
	case "compile", "ir":
		if cmd == "ir" {
			rest = append([]string{"--emit=ir"}, rest...)
		}
		return cmdCompile(rest)
	case "ast":
		return cmdAST(rest)
	case "explain", "trace":
		return cmdExplain(rest)
	case "learn":
		return cmdLearn(rest)
	case "apply":
		fmt.Fprintln(os.Stderr, "gfw apply is target-side and lands with Branch 3/4")
		return exitApply
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		fmt.Fprint(os.Stderr, usage())
		return exitUsage
	}
}

func usage() string {
	return `gfw — dual-stack router+firewall policy compiler (gfw-v2)

Usage:
  gfw <command> [flags] [args]
  gfw help [command]
  gfw learn [topic] [--json]

Commands:
  check      lex/parse/sema/check a policy
  compile    lower a policy (--emit=ir in this build; backends in Branch 3)
  explain    IR packet trace
  learn      self-learning help
  version    compiler and syntax versions
  ast        dump the parsed AST
  ir         alias for compile --emit=ir

Global flags: --json --strict --color=auto|never|always --syntax-version
`
}

func cmdHelp(cmd string) int {
	fmt.Fprintf(os.Stdout, "help for %s\n\n%s", cmd, usage())
	return exitOK
}
