package main

import (
	"os"
	"path/filepath"

	"larryr/gfw/internal/check"
	"larryr/gfw/internal/diag"
	"larryr/gfw/internal/ir"
	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

type compiled struct {
	File   *syntax.File
	Policy *ir.Policy
	Diags  diag.List
	Stage  int // 2 syntax, 3 semantic
}

func compilePolicy(path string, src []byte, strict bool) compiled {
	var file *syntax.File
	var diags diag.List
	if path == "stdin" || path == "" {
		file, diags = syntax.ParseSource("stdin", string(src), ".")
	} else if src != nil && path != "" {
		// Prefer file loader so @include resolves next to the policy.
		if _, err := os.Stat(path); err == nil {
			file, diags = syntax.ParseFile(path)
		} else {
			file, diags = syntax.ParseSource(path, string(src), filepath.Dir(path))
		}
	} else {
		file, diags = syntax.ParseFile(path)
	}
	out := compiled{File: file, Diags: diags, Stage: exitSyntax}
	if diags.HasErrors() {
		return out
	}
	sem := sema.Analyze(file)
	out.Policy = sem.Policy
	out.Diags = append(out.Diags, sem.Diags...)
	out.Stage = exitSemantic
	if sem.Diags.HasErrors() {
		return out
	}
	chk := check.Run(sem.Policy)
	out.Diags = append(out.Diags, chk...)
	if strict {
		out.Diags = out.Diags.PromoteWarnings()
	}
	return out
}

func exitFor(c compiled, strict bool) int {
	if c.Diags.HasErrors() {
		if c.Stage == exitSyntax && syntaxOnly(c.Diags) {
			return exitSyntax
		}
		// syntax errors mixed: if any E-LEX or E-SYN, exit 2
		for _, d := range c.Diags.Errors() {
			if len(d.Code) >= 5 && (d.Code[:5] == "E-LEX" || d.Code[:5] == "E-SYN") {
				return exitSyntax
			}
		}
		return exitSemantic
	}
	return exitOK
}

func syntaxOnly(list diag.List) bool {
	for _, d := range list.Errors() {
		if len(d.Code) < 5 || (d.Code[:5] != "E-LEX" && d.Code[:5] != "E-SYN") {
			return false
		}
	}
	return true
}
