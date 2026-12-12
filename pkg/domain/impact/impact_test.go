package impact

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fakeGraph is a project graph given as uses ("from -> to"), declarations
// and calls.
type fakeGraph struct {
	files   map[string]bool // path -> test
	uses    [][2]string     // from uses to
	symbols []Declaration
	calls   []CallEdge
	// asked records the paths of every Users call (the hops walked)
	asked [][]string
}

func (g *fakeGraph) Files(_ context.Context, paths []string) ([]FileNode, error) {
	var out []FileNode
	for _, p := range paths {
		if test, ok := g.files[p]; ok {
			out = append(out, FileNode{Path: p, Test: test})
		}
	}
	return out, nil
}

func (g *fakeGraph) Users(_ context.Context, paths []string) ([]FileUse, error) {
	g.asked = append(g.asked, slices.Clone(paths))
	var out []FileUse
	for _, u := range g.uses {
		if slices.Contains(paths, u[1]) && u[0] != u[1] {
			out = append(out, FileUse{From: FileNode{Path: u[0], Test: g.files[u[0]]}, To: u[1]})
		}
	}
	return out, nil
}

func (g *fakeGraph) Declarations(_ context.Context, paths []string) ([]Declaration, error) {
	var out []Declaration
	for _, s := range g.symbols {
		if slices.Contains(paths, s.File) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (g *fakeGraph) Callers(_ context.Context, paths []string) ([]CallEdge, error) {
	var out []CallEdge
	for _, c := range g.calls {
		if slices.Contains(paths, c.Callee.File) {
			out = append(out, c)
		}
	}
	return out, nil
}

// chain: a <- b <- c <- d, and tests at every depth.
func chain() *fakeGraph {
	return &fakeGraph{
		files: map[string]bool{"a.ts": false, "b.ts": false, "c.ts": false, "d.ts": false,
			"a.test.ts": true, "d.test.ts": true, "helper.test.ts": true},
		uses: [][2]string{
			{"b.ts", "a.ts"}, {"c.ts", "b.ts"}, {"d.ts", "c.ts"},
			{"a.test.ts", "a.ts"}, {"d.test.ts", "d.ts"},
			// a test reaching a.ts only through a test helper
			{"helper.test.ts", "b.ts"},
		},
	}
}

func files(ds []Dependent) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.File)
	}
	return out
}

// Dependents and the tests that reach the change are listed up to the
// depth asked, nearest first, and the walk stops there: in a language that
// loads modules at import time nearly every test reaches a core module
// through some chain, and "run them all" tells nothing.
func TestAnalyzeDependentsAndTests(t *testing.T) {
	g := chain()
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{{File: "a.ts"}}, Depth: 2})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Dependent{{File: "b.ts", Depth: 1, Via: "a.ts"}, {File: "c.ts", Depth: 2, Via: "b.ts"}}; !reflect.DeepEqual(r.Dependents, want) {
		t.Errorf("dependents = %+v, want %+v", r.Dependents, want)
	}
	if r.DependentsTotal != 2 {
		t.Errorf("dependents total = %d", r.DependentsTotal)
	}
	if got, want := files(r.Tests), []string{"a.test.ts", "helper.test.ts"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}
	if len(g.asked) != 2 {
		t.Errorf("hops walked = %v, want 2", g.asked)
	}
	r, err = Analyze(context.Background(), g, Query{Changes: []Change{{File: "a.ts"}}, Depth: 4})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := files(r.Tests), []string{"a.test.ts", "helper.test.ts", "d.test.ts"}; !reflect.DeepEqual(got, want) {
		t.Errorf("depth 4: tests = %v, want %v", got, want)
	}
	if r.Tests[2].Depth != 4 || r.Tests[2].Via != "d.ts" {
		t.Errorf("deepest test = %+v", r.Tests[2])
	}
	if !reflect.DeepEqual(r.Changed, []string{"a.ts"}) || len(r.NotInGraph) != 0 {
		t.Errorf("changed = %v, not in graph = %v", r.Changed, r.NotInGraph)
	}
}

// A file reached on two ways is listed once, at its nearest depth; the
// changed files themselves are never their own dependents.
func TestAnalyzeVisitsEachFileOnce(t *testing.T) {
	g := &fakeGraph{
		files: map[string]bool{"a.go": false, "b.go": false, "c.go": false},
		uses:  [][2]string{{"b.go", "a.go"}, {"c.go", "a.go"}, {"c.go", "b.go"}, {"a.go", "c.go"}, {"b.go", "c.go"}},
	}
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{{File: "a.go"}, {File: "b.go"}}, Depth: 5})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Dependent{{File: "c.go", Depth: 1, Via: "a.go"}}; !reflect.DeepEqual(r.Dependents, want) {
		t.Errorf("dependents = %+v, want %+v", r.Dependents, want)
	}
	if len(g.asked) != 2 {
		t.Errorf("hops walked = %v, want 2 (the walk stops when nothing new is reached)", g.asked)
	}
}

// Changed files the graph does not have are named, not guessed about.
func TestAnalyzeNotInGraph(t *testing.T) {
	g := chain()
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{{File: "README.md"}, {File: "b.ts"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.NotInGraph, []string{"README.md"}) || !reflect.DeepEqual(r.Changed, []string{"b.ts"}) {
		t.Errorf("changed = %v, not in graph = %v", r.Changed, r.NotInGraph)
	}
	if r.Depth != DefaultDepth {
		t.Errorf("depth = %d, want the default %d", r.Depth, DefaultDepth)
	}
}

func callGraph() *fakeGraph {
	return &fakeGraph{
		files: map[string]bool{"svc/a.go": false, "web/h.go": false, "cli/m.go": false, "src/k.ts": false, "src/u.ts": false},
		symbols: []Declaration{
			{File: "svc/a.go", Name: "Find", Kind: "function", Line: 3, EndLine: 9},
			{File: "svc/a.go", Name: "Repo", Kind: "struct", Line: 11, EndLine: 14},
			{File: "svc/a.go", Name: "Repo.Save", Kind: "method", Line: 16, EndLine: 20},
			{File: "src/k.ts", Name: "Cart", Kind: "class", Line: 1, EndLine: 30},
		},
		calls: []CallEdge{
			{Caller: Function{File: "web/h.go", Name: "Get", Line: 7}, Callee: Function{File: "svc/a.go", Name: "Find"}},
			{Caller: Function{File: "cli/m.go", Name: "main", Line: 2}, Callee: Function{File: "svc/a.go", Name: "Find"}},
			{Caller: Function{File: "web/h.go", Name: "Post", Line: 12}, Callee: Function{File: "svc/a.go", Name: "Repo.Save"}},
			// a caller in the changed file itself is not listed
			{Caller: Function{File: "svc/a.go", Name: "Repo.Save", Line: 16}, Callee: Function{File: "svc/a.go", Name: "Find"}},
			{Caller: Function{File: "src/u.ts", Name: "buy", Line: 4}, Callee: Function{File: "src/k.ts", Name: "Cart.add"}},
		},
	}
}

// With changed lines, only the declarations they touch are changed, and
// only their callers are listed: a Go method is its own declaration, a
// class contains its methods.
func TestAnalyzeCallersOfChangedLines(t *testing.T) {
	g := callGraph()
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{
		{File: "svc/a.go", Lines: []LineRange{{From: 12, To: 12}, {From: 5, To: 6}}}, // Find and the struct, not Save
		{File: "src/k.ts", Lines: []LineRange{{From: 10, To: 10}}},                   // inside the class
	}})
	if err != nil {
		t.Fatal(err)
	}
	var decls []string
	for _, d := range r.Declarations {
		decls = append(decls, d.File+"#"+d.Name)
	}
	if want := []string{"src/k.ts#Cart", "svc/a.go#Find", "svc/a.go#Repo"}; !reflect.DeepEqual(decls, want) {
		t.Errorf("declarations = %v, want %v", decls, want)
	}
	want := []CallEdge{
		{Caller: Function{File: "src/u.ts", Name: "buy", Line: 4}, Callee: Function{File: "src/k.ts", Name: "Cart.add"}},
		{Caller: Function{File: "cli/m.go", Name: "main", Line: 2}, Callee: Function{File: "svc/a.go", Name: "Find"}},
		{Caller: Function{File: "web/h.go", Name: "Get", Line: 7}, Callee: Function{File: "svc/a.go", Name: "Find"}},
	}
	if !reflect.DeepEqual(r.Callers, want) {
		t.Errorf("callers = %+v, want %+v", r.Callers, want)
	}
}

// A whole changed file changes every declaration in it.
func TestAnalyzeCallersOfWholeFile(t *testing.T) {
	g := callGraph()
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{{File: "svc/a.go"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.CallersTotal != 3 {
		t.Errorf("callers = %+v", r.Callers)
	}
}

// Every list is cut at the limit; the totals say how many there are.
func TestAnalyzeLimit(t *testing.T) {
	g := callGraph()
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{{File: "svc/a.go"}}, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Callers) != 1 || r.CallersTotal != 3 || len(r.Declarations) != 1 || r.DeclarationsTotal != 3 {
		t.Errorf("report = %+v", r)
	}
	if !r.Truncated() {
		t.Error("not marked truncated")
	}
	// a limit or a depth that is no number of entries / hops: the defaults
	r, err = Analyze(context.Background(), g, Query{Changes: []Change{{File: "svc/a.go"}}, Limit: -1, Depth: -1})
	if err != nil || len(r.Callers) != 3 || r.Depth != 1 {
		t.Errorf("limit -1, depth -1: %+v %v", r, err)
	}
}

func TestParseChange(t *testing.T) {
	for in, want := range map[string]Change{
		"a.go":            {File: "a.go"},
		"./src/x.ts:12":   {File: "src/x.ts", Lines: []LineRange{{12, 12}}},
		"src/x.ts:12-30":  {File: "src/x.ts", Lines: []LineRange{{12, 30}}},
		"dir/a:b.py":      {File: "dir/a:b.py"}, // a colon that is no line
		"src/x.ts:30-12":  {File: "src/x.ts", Lines: []LineRange{{12, 30}}},
		"src/x.ts:0":      {File: "src/x.ts:0"}, // lines start at 1
		"web/app.tsx:7-7": {File: "web/app.tsx", Lines: []LineRange{{7, 7}}},
	} {
		got, err := ParseChange(in)
		if err != nil {
			t.Errorf("%q: %v", in, err)
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q = %+v, want %+v", in, got, want)
		}
	}
	for _, in := range []string{"", "../outside.go", "/abs/a.go"} {
		if _, err := ParseChange(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// Changes of one file are merged; a whole file wins over its lines.
func TestMerge(t *testing.T) {
	got := Merge([]Change{
		{File: "b.go", Lines: []LineRange{{5, 6}}},
		{File: "a.go", Lines: []LineRange{{1, 2}}},
		{File: "b.go", Lines: []LineRange{{1, 1}}},
		{File: "a.go"},
	})
	want := []Change{{File: "a.go"}, {File: "b.go", Lines: []LineRange{{1, 1}, {5, 6}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("merge = %+v, want %+v", got, want)
	}
}

func TestReportText(t *testing.T) {
	g := chain()
	g.symbols = []Declaration{{File: "a.ts", Name: "parse", Kind: "function", Line: 1, EndLine: 3}}
	g.calls = []CallEdge{{Caller: Function{File: "b.ts", Name: "run", Line: 9}, Callee: Function{File: "a.ts", Name: "parse"}}}
	r, err := Analyze(context.Background(), g, Query{Changes: []Change{{File: "a.ts"}, {File: "notes.md"}}, Depth: 1})
	if err != nil {
		t.Fatal(err)
	}
	text := r.Text()
	for _, want := range []string{
		"changed: 1 file (not in the graph: notes.md)",
		"callers of the changed declarations (1):",
		"  a.ts#parse <- b.ts:9 run",
		"files that depend on the changed files, up to 1 hop (1):",
		"  1  b.ts  (via a.ts)",
		"tests that reach the changed files, up to 1 hop (1):",
		"  a.test.ts",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
}
