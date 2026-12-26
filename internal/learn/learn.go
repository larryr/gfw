// Package learn serves embedded self-learning topics.
package learn

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"larryr/gfw/internal/diag"
)

//go:embed content/*
var content embed.FS

// Topics in catalog order.
var Topics = []struct {
	Name, Summary string
}{
	{"grammar", "EBNF and token notes for gfw v2"},
	{"idioms", "masquerade, DNAT, lockout, dual-stack, deny-priority"},
	{"examples", "complete policies that gfw check accepts"},
	{"targets", "Linux and RouterOS artifact names"},
	{"linux", "nftables + iproute2 artifacts, apply, nft -f"},
	{"routeros", "RouterOS v7 .rsc layout, gfw: tags, import"},
	{"diagnostics", "stable diagnostic code catalog"},
	{"schema", "JSON schema ids and fields"},
	{"migrate", "2020 fixture migration table"},
	{"exit-codes", "stable CLI exit codes"},
}

// ListText lists topics.
func ListText() string {
	var b strings.Builder
	b.WriteString("gfw learn topics (syntax gfw-v2):\n")
	for _, t := range Topics {
		fmt.Fprintf(&b, "  %-12s %s\n", t.Name, t.Summary)
	}
	return b.String()
}

// ListJSON returns the topic catalog.
func ListJSON() any {
	type item struct {
		Name    string `json:"name"`
		Summary string `json:"summary"`
	}
	var items []item
	for _, t := range Topics {
		items = append(items, item{t.Name, t.Summary})
	}
	return map[string]any{
		"schema": "gfw.learn.v1",
		"topic":  "",
		"syntax": "gfw-v2",
		"body":   map[string]any{"topics": items},
	}
}

func known(topic string) bool {
	for _, t := range Topics {
		if t.Name == topic {
			return true
		}
	}
	return false
}

// Text returns human-readable topic content.
func Text(topic string) (string, error) {
	if topic == "" {
		return ListText(), nil
	}
	if !known(topic) {
		return "", fmt.Errorf("unknown topic %q", topic)
	}
	if topic == "diagnostics" {
		var b strings.Builder
		b.WriteString("Diagnostic codes:\n")
		for _, c := range diag.Catalog() {
			fmt.Fprintf(&b, "  %-16s %s\n", c.Code, c.Meaning)
		}
		return b.String(), nil
	}
	b, err := content.ReadFile("content/" + topic + ".txt")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// JSON returns structured topic content.
func JSON(topic string) (any, error) {
	if topic == "" {
		return ListJSON(), nil
	}
	text, err := Text(topic)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"text": text}
	switch topic {
	case "grammar":
		body["ebnf"] = text
	case "diagnostics":
		var codes []map[string]string
		for _, c := range diag.Catalog() {
			codes = append(codes, map[string]string{"code": c.Code, "meaning": c.Meaning})
		}
		body["codes"] = codes
	case "examples":
		body["policies"] = ExampleNames()
	case "schema":
		body["ids"] = []string{"gfw.diag.v1", "gfw.check.v1", "gfw.compile.v1", "gfw.explain.v1", "gfw.learn.v1", "gfw.version.v1"}
	}
	return map[string]any{
		"schema": "gfw.learn.v1",
		"topic":  topic,
		"syntax": "gfw-v2",
		"body":   body,
	}, nil
}

// ExampleNames lists embedded example policies.
func ExampleNames() []string {
	ents, err := content.ReadDir("content")
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".gfw") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// Example returns an embedded example policy.
func Example(name string) (string, error) {
	b, err := content.ReadFile("content/" + name)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// MustJSON is used by tests.
func MustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
