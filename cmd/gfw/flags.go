package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type globalFlags struct {
	JSON   bool
	Strict bool
	Color  string
	Syntax bool
}

func addGlobal(fs *flag.FlagSet, g *globalFlags) {
	fs.BoolVar(&g.JSON, "json", false, "structured JSON output")
	fs.BoolVar(&g.Strict, "strict", false, "treat warnings as errors")
	fs.StringVar(&g.Color, "color", "auto", "auto|never|always")
	fs.BoolVar(&g.Syntax, "syntax-version", false, "print gfw-v2")
}

func parseFlags(fs *flag.FlagSet, args []string) error {
	fs.SetOutput(io.Discard)
	return fs.Parse(permute(args))
}

// permute moves flags ahead of positional arguments so
// `gfw check policy.gfw --json` works.
func permute(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				// boolean flags known to this CLI
				name := strings.TrimLeft(a, "-")
				switch name {
				case "json", "strict", "syntax-version", "packet-json", "h", "help":
				default:
					i++
					flags = append(flags, args[i])
				}
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func useColor(g globalFlags) bool {
	switch g.Color {
	case "always":
		return true
	case "never":
		return false
	default:
		fi, err := os.Stderr.Stat()
		if err != nil {
			return false
		}
		return fi.Mode()&os.ModeCharDevice != 0
	}
}

func readPolicyArg(args []string) (string, []byte, error) {
	if len(args) == 0 {
		return "", nil, fmt.Errorf("missing POLICY")
	}
	path := args[0]
	if path == "-" {
		b, err := io.ReadAll(os.Stdin)
		return "stdin", b, err
	}
	b, err := os.ReadFile(path)
	return path, b, err
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name || strings.HasPrefix(a, name+"=") {
			return true
		}
	}
	return false
}
