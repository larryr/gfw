package examples

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"larryr/gfw/internal/backend"
	"larryr/gfw/internal/backend/linux"
	"larryr/gfw/internal/backend/mikrotik"
	"larryr/gfw/internal/check"
	"larryr/gfw/internal/explain"
	"larryr/gfw/internal/sema"
	"larryr/gfw/internal/syntax"
)

type exampleCase struct {
	path     string
	linux    bool
	mikrotik bool
	explains []explainCase
}

type explainCase struct {
	spec    explain.Spec
	verdict string
}

func TestExamplePolicies(t *testing.T) {
	root := repoRoot(t)
	cases := exampleCases()
	for _, c := range cases {
		c := c
		t.Run(c.path, func(t *testing.T) {
			path := filepath.Join(root, c.path)
			file, diags := syntax.ParseFile(path)
			if diags.HasErrors() {
				t.Fatalf("parse: %v", diags)
			}
			sem := sema.Analyze(file)
			all := append(diags, sem.Diags...)
			all = append(all, check.Run(sem.Policy)...)
			if all.HasErrors() || len(all.Warnings()) > 0 {
				t.Fatalf("check --strict equivalent failed: %v", all)
			}
			if c.linux {
				arts, td := linux.Target{}.Lower(sem.Policy)
				if td.HasErrors() || len(td.Warnings()) > 0 {
					t.Fatalf("linux lower: %v", td)
				}
				nft := artifact(arts, "gfw.nft")
				if len(nft) == 0 {
					t.Fatal("missing gfw.nft")
				}
				runNFTCheck(t, nft)
			}
			if c.mikrotik {
				arts, td := mikrotik.Target{}.Lower(sem.Policy)
				if td.HasErrors() || len(td.Warnings()) > 0 {
					t.Fatalf("mikrotik lower: %v", td)
				}
				rsc := artifact(arts, "gfw.rsc")
				if extra := mikrotik.CheckRSC(string(rsc)); extra.HasErrors() {
					t.Fatal(extra)
				}
			}
			for _, ex := range c.explains {
				pkt, ed := explain.ParseSpec(ex.spec)
				if ed.HasErrors() {
					t.Fatalf("packet: %v", ed)
				}
				tr := explain.Run(sem.Policy, pkt)
				if tr.Verdict != ex.verdict {
					t.Fatalf("explain %+v: got %s want %s steps=%v", ex.spec, tr.Verdict, ex.verdict, tr.Steps)
				}
			}
		})
	}
}

func exampleCases() []exampleCase {
	return []exampleCase{
		{
			path: "examples/01-home-lab/home-router.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "lan", Src: "10.0.10.20", Dst: "203.0.113.1", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "iot", Src: "10.0.20.20", Dst: "10.0.10.20", Proto: "tcp", DPort: 443}, "drop"},
				{explain.Spec{IIF: "guest", Src: "10.0.30.20", Dst: "203.0.113.1", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "guest", Src: "10.0.30.20", Dst: "203.0.113.1", Proto: "tcp", DPort: 22}, "drop"},
				{explain.Spec{IIF: "wan", Src: "203.0.113.9", Dst: "203.0.113.2", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "lan", Src: "2001:db8:10::20", Dst: "2001:db8:1::1", Proto: "tcp", DPort: 443}, "accept"},
			},
		},
		{
			path: "examples/01-home-lab/home-router-chr.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "lan", Src: "10.0.10.20", Dst: "203.0.113.1", Proto: "tcp", DPort: 80}, "accept"},
				{explain.Spec{IIF: "guest", Src: "10.0.30.20", Dst: "10.0.10.20", Proto: "tcp", DPort: 443}, "drop"},
			},
		},
		{
			path: "examples/02-smb-single-branch/office-router.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "corp", Src: "10.10.0.20", Dst: "203.0.113.1", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "dmz", Src: "10.10.10.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 445}, "drop"},
				{explain.Spec{IIF: "guest", Src: "10.10.30.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 443}, "drop"},
				{explain.Spec{IIF: "wan", Src: "203.0.113.9", Dst: "203.0.113.2", Proto: "tcp", DPort: 443}, "accept"},
			},
		},
		{
			path: "examples/03-smb-multi-branch/hq-router.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "transit", Src: "10.20.0.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 445}, "accept"},
				{explain.Spec{IIF: "transit", Src: "10.20.0.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 80}, "drop"},
				{explain.Spec{IIF: "dmz", Src: "10.10.10.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 22}, "drop"},
			},
		},
		{
			path: "examples/03-smb-multi-branch/branch-a-router.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "lan", Src: "10.20.0.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "lan", Src: "10.20.0.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 80}, "drop"},
			},
		},
		{
			path: "examples/03-smb-multi-branch/branch-a-router-chr.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "lan", Src: "10.20.0.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 445}, "accept"},
			},
		},
		{
			path: "examples/03-smb-multi-branch/branch-b-router.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "lan", Src: "10.30.0.20", Dst: "10.10.0.20", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "lan", Src: "10.30.0.20", Dst: "10.20.0.20", Proto: "tcp", DPort: 443}, "drop"},
			},
		},
		{
			path: "examples/04-cloud-hybrid/cloud-edge.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "wan", Src: "203.0.113.9", Dst: "203.0.113.2", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "wan", Src: "203.0.113.9", Dst: "10.50.20.20", Proto: "tcp", DPort: 5432}, "drop"},
				{explain.Spec{IIF: "db", Src: "10.50.20.20", Dst: "203.0.113.1", Proto: "tcp", DPort: 443}, "drop"},
				{explain.Spec{IIF: "app", Src: "10.50.10.20", Dst: "10.50.20.20", Proto: "tcp", DPort: 5432}, "accept"},
			},
		},
		{
			path: "examples/04-cloud-hybrid/onprem-gw.gfw", linux: true, mikrotik: true,
			explains: []explainCase{
				{explain.Spec{IIF: "lan", Src: "10.40.0.20", Dst: "10.50.10.20", Proto: "tcp", DPort: 443}, "accept"},
				{explain.Spec{IIF: "lan", Src: "10.40.0.20", Dst: "10.50.20.20", Proto: "tcp", DPort: 5432}, "drop"},
			},
		},
	}
}

func artifact(arts []backend.Artifact, name string) []byte {
	for _, a := range arts {
		if a.Name == name {
			return a.Content
		}
	}
	return nil
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, ".."))
}

func runNFTCheck(t *testing.T, nft []byte) {
	t.Helper()
	bin, err := exec.LookPath("nft")
	if err != nil {
		t.Skip("nft not installed")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "gfw.nft")
	if err := os.WriteFile(path, nft, 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-c", "-f", path)
	out, err := cmd.CombinedOutput()
	if err != nil && strings.Contains(string(out), "Operation not permitted") {
		cmd = exec.Command("sudo", bin, "-c", "-f", path)
		out, err = cmd.CombinedOutput()
	}
	if err != nil {
		t.Fatalf("nft -c -f failed: %v\n%s\n%s", err, out, nft)
	}
}
