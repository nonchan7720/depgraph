package rules

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/nonchan7720/depgraph/pkg/domain/impact"
	"github.com/nonchan7720/depgraph/pkg/domain/rules"
)

// impactRepo scans files as a project, evaluates the rules (which link the
// graph) and returns the impact graph of the project.
func impactRepo(t *testing.T, files map[string]string) impact.Graph {
	t.Helper()
	fgs := parseRepo(t, writeRepo(t, files))
	ctx, st := connect(t)
	key := fmt.Sprintf("zz_test_%d_impact", time.Now().UnixNano())
	upsertAll(ctx, t, st, key, fgs)
	repo := New(st, key)
	if _, err := repo.Evaluate(ctx, rules.DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	return repo.Impact()
}

func analyze(t *testing.T, g impact.Graph, changes ...impact.Change) *impact.Report {
	t.Helper()
	r, err := impact.Analyze(context.Background(), g, impact.Query{Changes: changes})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func dependents(ds []impact.Dependent) []string {
	out := []string{}
	for _, d := range ds {
		out = append(out, fmt.Sprintf("%d %s <- %s", d.Depth, d.Via, d.File))
	}
	return out
}

func calls(cs []impact.CallEdge) []string {
	out := []string{}
	for _, c := range cs {
		out = append(out, fmt.Sprintf("%s#%s <- %s:%d %s", c.Callee.File, c.Callee.Name, c.Caller.File, c.Caller.Line, c.Caller.Name))
	}
	return out
}

// TypeScript: what a change reaches, from the files a scan stores.
func TestImpactTypeScript(t *testing.T) {
	g := impactRepo(t, map[string]string{
		"package.json": `{"name": "app", "private": true}`,
		"src/a.ts": "export function parse(s: string) {\n  return s.trim();\n}\n\n" +
			"export function other() {\n  return 1;\n}\n",
		"src/b.ts":      "import { parse } from \"./a\";\nexport function run(x: string) {\n  return parse(x);\n}\n",
		"src/c.ts":      "import { run } from \"./b\";\nexport function main() {\n  return run(\"x\");\n}\n",
		"src/a.test.ts": "import { parse } from \"./a\";\nparse(\" x \");\n",
		"src/c.test.ts": "import { main } from \"./c\";\nmain();\n",
	})

	// lines 1-3 are parse: its callers, not other's
	r := analyze(t, g, impact.Change{File: "src/a.ts", Lines: []impact.LineRange{{From: 2, To: 2}}})
	if got, want := calls(r.Callers), []string{"src/a.ts#parse <- src/b.ts:2 run"}; !reflect.DeepEqual(got, want) {
		t.Errorf("callers = %v, want %v", got, want)
	}
	if got, want := dependents(r.Dependents), []string{"1 src/a.ts <- src/b.ts", "2 src/b.ts <- src/c.ts"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dependents = %v, want %v", got, want)
	}
	// c.test.ts reaches it in 3 hops: beyond the default depth
	if got, want := dependents(r.Tests), []string{"1 src/a.ts <- src/a.test.ts"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}

	// other is called by nobody
	r = analyze(t, g, impact.Change{File: "src/a.ts", Lines: []impact.LineRange{{From: 6, To: 6}}})
	if len(r.Callers) != 0 || len(r.Declarations) != 1 || r.Declarations[0].Name != "other" {
		t.Errorf("other: declarations %+v, callers %v", r.Declarations, calls(r.Callers))
	}
}

// Go: a package is one unit (its files use each other), methods are named
// as calls name them, and a test file of the package is a test.
func TestImpactGo(t *testing.T) {
	g := impactRepo(t, map[string]string{
		"go.mod":      "module ex\n\ngo 1.22\n",
		"svc/repo.go": "package svc\n\ntype Repo struct{}\n\nfunc (r *Repo) Find() string { return \"x\" }\n\nfunc New() *Repo { return &Repo{} }\n",
		"svc/util.go": "package svc\n\nfunc trim(s string) string { return s }\n",
		"svc/repo_test.go": "package svc\n\nimport \"testing\"\n\n" +
			"func TestFind(t *testing.T) { _ = New().Find() }\n",
		// a method called through a field's declared type, a function by name
		// a test of the package that names nothing exported of it
		"svc/util_test.go": "package svc\n\nimport \"testing\"\n\nfunc TestTrim(t *testing.T) { _ = trim(\"x\") }\n",
		"web/h_test.go":    "package web\n\nimport \"testing\"\n\nfunc TestGet(t *testing.T) { _ = Get() }\n",
		"web/h.go": "package web\n\nimport \"ex/svc\"\n\ntype H struct{ repo *svc.Repo }\n\n" +
			"func (h *H) Get() string { return h.repo.Find() }\n\n" +
			"func Get() string {\n\th := &H{repo: svc.New()}\n\treturn h.Get()\n}\n",
		"main.go": "package main\n\nimport \"ex/web\"\n\nfunc main() { _ = web.Get() }\n",
	})

	r := analyze(t, g, impact.Change{File: "svc/repo.go", Lines: []impact.LineRange{{From: 5, To: 5}}})
	if got, want := calls(r.Callers), []string{"svc/repo.go#Repo.Find <- web/h.go:7 H.Get"}; !reflect.DeepEqual(got, want) {
		t.Errorf("callers = %v, want %v", got, want)
	}
	// the package is the unit: svc/util.go is compiled (and tested) with repo.go
	if got, want := dependents(r.Dependents), []string{"1 svc/repo.go <- svc/util.go", "1 svc/repo.go <- web/h.go", "2 web/h.go <- main.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dependents = %v, want %v", got, want)
	}
	// the tests of the package, and of the packages that depend on it
	if got, want := dependents(r.Tests), []string{"1 svc/repo.go <- svc/repo_test.go", "1 svc/repo.go <- svc/util_test.go", "2 web/h.go <- web/h_test.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}

	// the whole file: every declaration, a struct apart from its methods
	r = analyze(t, g, impact.Change{File: "svc/repo.go"})
	if got, want := calls(r.Callers), []string{"svc/repo.go#New <- web/h.go:9 Get", "svc/repo.go#Repo.Find <- web/h.go:7 H.Get"}; !reflect.DeepEqual(got, want) {
		t.Errorf("whole file: callers = %v, want %v", got, want)
	}

	r = analyze(t, g, impact.Change{File: "README.md"}, impact.Change{File: "main.go"})
	if !reflect.DeepEqual(r.NotInGraph, []string{"README.md"}) || !reflect.DeepEqual(r.Changed, []string{"main.go"}) {
		t.Errorf("changed %v, not in graph %v", r.Changed, r.NotInGraph)
	}
	if len(r.Dependents) != 0 || len(r.Tests) != 0 {
		t.Errorf("main.go: dependents %v, tests %v", dependents(r.Dependents), dependents(r.Tests))
	}
}

// Python: tests found by their name and directory.
func TestImpactPython(t *testing.T) {
	g := impactRepo(t, map[string]string{
		"pyproject.toml":    "[project]\nname = \"app\"\n",
		"app/__init__.py":   "",
		"app/core.py":       "def total(xs):\n    return sum(xs)\n",
		"app/api.py":        "from app.core import total\n\n\ndef handle(xs):\n    return total(xs)\n",
		"tests/__init__.py": "",
		"tests/test_api.py": "from app.api import handle\n\n\ndef test_handle():\n    assert handle([1]) == 1\n",
	})
	r := analyze(t, g, impact.Change{File: "app/core.py"})
	if got, want := calls(r.Callers), []string{"app/core.py#total <- app/api.py:4 handle"}; !reflect.DeepEqual(got, want) {
		t.Errorf("callers = %v, want %v", got, want)
	}
	if got, want := dependents(r.Tests), []string{"2 app/api.py <- tests/test_api.py"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}
}

// Ruby: the files that load a changed file and the specs that reach it
// (no callers: the call graph has no Ruby).
func TestImpactRuby(t *testing.T) {
	g := impactRepo(t, map[string]string{
		"Gemfile":                "source \"https://rubygems.org\"\n",
		"lib/price.rb":           "class Price\n  def self.total(xs) = xs.sum\nend\n",
		"lib/cart.rb":            "require_relative \"price\"\n\nclass Cart\n  def total = Price.total([1])\nend\n",
		"spec/cart_spec.rb":      "require_relative \"../lib/cart\"\n\nRSpec.describe Cart do\nend\n",
		"lib/unrelated.rb":       "class Unrelated\nend\n",
		"spec/unrelated_spec.rb": "require_relative \"../lib/unrelated\"\n",
	})
	r := analyze(t, g, impact.Change{File: "lib/price.rb"})
	if got, want := dependents(r.Dependents), []string{"1 lib/price.rb <- lib/cart.rb"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dependents = %v, want %v", got, want)
	}
	if got, want := dependents(r.Tests), []string{"2 lib/cart.rb <- spec/cart_spec.rb"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}
}
