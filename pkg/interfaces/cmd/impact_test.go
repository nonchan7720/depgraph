package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nonchan7720/depgraph/pkg/domain/impact"
	graphrepo "github.com/nonchan7720/depgraph/pkg/infrastructure/repository/graph"
	projectrepo "github.com/nonchan7720/depgraph/pkg/infrastructure/repository/project"
)

// impact reads the changes from git (or the arguments), applies them to the
// graph and reports what they reach.
func TestImpactEndToEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	st, err := graphrepo.New(ctx, env("NEO4J_URI", "bolt://localhost:7687"), env("NEO4J_USER", "neo4j"),
		env("NEO4J_PASSWORD", "depgraph123"), env("NEO4J_DATABASE", "neo4j"))
	if err != nil {
		t.Skipf("neo4j not available: %v", err)
	}
	t.Cleanup(func() { _ = st.Close(context.Background()) })
	if os.Getenv("NEO4J_URI") == "" {
		t.Skip("NEO4J_URI not set: the commands would look for a container store")
	}

	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.22\n",
		"main.go":     "package main\n\nimport \"example.com/m/a\"\n\nfunc main() { a.A() }\n",
		"a/a.go":      "package a\n\nimport \"example.com/m/b\"\n\n// A calls B.\nfunc A() { b.B() }\n",
		"b/b.go":      "package b\n\n// B does little.\nfunc B() {}\n\n// C does nothing.\nfunc C() {}\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { B() }\n",
	})
	testGit(t, root, "init", "-q", "-b", "main")
	testGit(t, root, "add", ".")
	testGit(t, root, "commit", "-qm", "one")
	key := fmt.Sprintf("zz_test_%d_impact", time.Now().UnixNano())
	t.Cleanup(func() { _ = projectrepo.New(st).Delete(context.Background(), key) })

	run := func(args ...string) (string, string, error) {
		var out, errOut bytes.Buffer
		c := newRootCommand(&options{})
		c.SetOut(&out)
		c.SetErr(&errOut)
		c.SetArgs(append(args, "--root", root, "--project", key))
		err := c.ExecuteContext(ctx)
		return out.String(), errOut.String(), err
	}
	if _, e, err := run("impact", "b/b.go"); err == nil || !strings.Contains(err.Error(), "not scanned") {
		t.Fatalf("impact before a scan: err=%v\n%s", err, e)
	}
	if _, e, err := run("scan", "--claude-md", ""); err != nil {
		t.Fatalf("scan: %v\n%s", err, e)
	}
	if out, e, err := run("impact"); err != nil || out != "no changes\n" {
		t.Fatalf("clean tree: out=%q err=%v\n%s", out, err, e)
	}

	// B's body changes; B's lines are in the graph before the change is
	// applied, and the impact command applies it itself
	writeTree(t, root, map[string]string{"b/b.go": "package b\n\n// B does little.\nfunc B() {\n\tprintln()\n}\n\n// C does nothing.\nfunc C() {}\n"})
	out, e, err := run("impact")
	if err != nil {
		t.Fatalf("impact: %v\n%s", err, e)
	}
	for _, want := range []string{
		"changed: 1 file\n",
		"b/b.go:4 function B",
		"b/b.go#B <- a/a.go:6 A",
		"1  a/a.go  (via b/b.go)",
		"2  main.go  (via a/a.go)",
		"1  b/b_test.go",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("impact lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "function C") {
		t.Errorf("C did not change:\n%s", out)
	}

	// files as arguments, JSON, depth 1
	out, e, err = run("impact", "b/b.go:9", "--json", "--depth", "1")
	if err != nil {
		t.Fatalf("impact --json: %v\n%s", err, e)
	}
	var r impact.Report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if len(r.Declarations) != 1 || r.Declarations[0].Name != "C" || len(r.Callers) != 0 {
		t.Errorf("C: %+v", r)
	}
	if got := []string{}; !reflect.DeepEqual(append(got, depFiles(r.Dependents)...), []string{"a/a.go"}) {
		t.Errorf("depth 1 dependents = %v", depFiles(r.Dependents))
	}

	// against a branch: what the commits since it changed
	testGit(t, root, "checkout", "-q", "-b", "feature")
	testGit(t, root, "commit", "-qam", "two")
	if out, e, err := run("impact", "--base", "main"); err != nil || !strings.Contains(out, "b/b.go#B <- a/a.go:6 A") {
		t.Fatalf("--base main: out=%q err=%v\n%s", out, err, e)
	}
	if _, _, err := run("impact", "a/a.go", "--base", "main"); err == nil {
		t.Error("files and --base together accepted")
	}
}

func depFiles(ds []impact.Dependent) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.File)
	}
	return out
}
