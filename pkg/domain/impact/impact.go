// Package impact answers what a change reaches in the project's graph: the
// declarations the changed lines touch, the functions of other files that
// call them, the files that use the changed files (directly or through
// others) and the tests among those, which are the tests to run.
//
// It is the blast radius of a change, read from the same linked graph the
// rules query, up to a depth: in a language that loads modules at import
// time nearly every test reaches a core module through some chain, and
// "everything" tells nothing. It is an over-approximation by design, and says so: a file
// that uses a changed file may still work as before. What it does not
// guess: a call the graph cannot resolve (through an interface with several
// implementations, a callback) is not listed, and a changed file the graph
// does not have is named as such.
package impact

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Defaults of a Query.
const (
	// DefaultDepth is how many hops of uses are walked.
	DefaultDepth = 2
	// DefaultLimit is how many entries each list of a Report holds.
	DefaultLimit = 50
	// MaxDepth bounds the depth asked.
	MaxDepth = 64
)

// LineRange is a range of lines, 1-based and inclusive.
type LineRange struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// Change is a changed file, repository-relative with slashes, and the lines
// that changed in it (none: the whole file).
type Change struct {
	File  string      `json:"file"`
	Lines []LineRange `json:"lines,omitempty"`
}

// ParseChange reads a change as a person or an agent writes it: "path",
// "path:12" or "path:12-30". A colon not followed by line numbers (from 1)
// is part of the path. The path must be relative to the repository root.
func ParseChange(s string) (Change, error) {
	c := Change{File: s}
	if i := strings.LastIndexByte(s, ':'); i > 0 {
		if r, ok := parseLines(s[i+1:]); ok {
			c = Change{File: s[:i], Lines: []LineRange{r}}
		}
	}
	f := filepath.ToSlash(c.File)
	if f == "" || path.IsAbs(f) || filepath.IsAbs(c.File) {
		return Change{}, fmt.Errorf("%q: a path relative to the repository root is needed", s)
	}
	f = path.Clean(f)
	if f == "." || f == ".." || strings.HasPrefix(f, "../") {
		return Change{}, fmt.Errorf("%q is outside the repository", s)
	}
	c.File = f
	return c, nil
}

func parseLines(s string) (LineRange, bool) {
	from, to, ranged := strings.Cut(s, "-")
	a, err := strconv.Atoi(from)
	if err != nil || a < 1 {
		return LineRange{}, false
	}
	b := a
	if ranged {
		if b, err = strconv.Atoi(to); err != nil || b < 1 {
			return LineRange{}, false
		}
	}
	return LineRange{From: min(a, b), To: max(a, b)}, true
}

// Merge joins the changes of each file, sorted by file: a whole file wins
// over its lines, and the lines of a file are sorted.
func Merge(cs []Change) []Change {
	lines := map[string][]LineRange{}
	whole := map[string]bool{}
	for _, c := range cs {
		if c.Lines == nil {
			whole[c.File] = true
		}
		lines[c.File] = append(lines[c.File], c.Lines...)
	}
	out := make([]Change, 0, len(lines))
	for f, ls := range lines {
		c := Change{File: f}
		if !whole[f] {
			slices.SortFunc(ls, func(a, b LineRange) int { return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To)) })
			c.Lines = slices.Compact(ls)
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Change) int { return strings.Compare(a.File, b.File) })
	return out
}

// Query is what Analyze is asked.
type Query struct {
	Changes []Change
	// Depth: dependents and tests are listed up to this many hops (0:
	// DefaultDepth; at most MaxDepth).
	Depth int
	// Limit: entries per list of the report (0: DefaultLimit).
	Limit int
}

// FileNode is a file of the graph; Test: it is test code.
type FileNode struct {
	Path string
	Test bool
}

// FileUse is a file that uses another: it imports it or names what it
// declares. A Go file uses every file of the packages it imports and of its
// own: types reach it without being named (the result of a call), so the
// package is the unit.
type FileUse struct {
	From FileNode
	To   string
}

// Declaration is a top-level declaration of a file, named the way calls name it ("T.M" for
// a Go method of T).
type Declaration struct {
	File    string `json:"file"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Line    int    `json:"line"`
	EndLine int    `json:"endLine"`
}

// Function is a function or method of the call graph.
type Function struct {
	File string `json:"file"`
	Name string `json:"name"`
	Line int    `json:"line,omitempty"`
}

// CallEdge is one function calling another.
type CallEdge struct {
	Caller Function `json:"caller"`
	Callee Function `json:"callee"`
}

// Graph is the read side of the linked graph Analyze walks, as the last
// evaluation of the rules left it.
type Graph interface {
	// Files returns those of paths the graph has.
	Files(ctx context.Context, paths []string) ([]FileNode, error)
	// Users returns the files that use one of paths, other than itself.
	Users(ctx context.Context, paths []string) ([]FileUse, error)
	// Declarations returns the declarations of the files of paths.
	Declarations(ctx context.Context, paths []string) ([]Declaration, error)
	// Callers returns the calls into the functions the files of paths
	// declare (from production code: the call graph leaves tests out).
	Callers(ctx context.Context, paths []string) ([]CallEdge, error)
}

// Dependent is a file that depends on a changed file, Depth hops away; Via
// is the file it uses on the way (a changed file at depth 1).
type Dependent struct {
	File  string `json:"file"`
	Depth int    `json:"depth"`
	Via   string `json:"via"`
}

// Report is what a change reaches. Each list holds at most the limit of the
// request; its total says how many there are.
type Report struct {
	// Changed are the changed files the graph has; NotInGraph the others
	// (not a supported language, excluded, deleted or not scanned yet).
	Changed    []string `json:"changed"`
	NotInGraph []string `json:"notInGraph"`
	// Declarations are the declarations the changed lines touch.
	Declarations      []Declaration `json:"declarations"`
	DeclarationsTotal int           `json:"declarationsTotal"`
	// Callers are the calls from other files into the changed declarations.
	Callers      []CallEdge `json:"callers"`
	CallersTotal int        `json:"callersTotal"`
	// Dependents are the files (not tests) that use a changed file, or a
	// file that does, up to Depth hops, nearest first.
	Dependents      []Dependent `json:"dependents"`
	DependentsTotal int         `json:"dependentsTotal"`
	// Tests are the test files that reach a changed file, up to Depth hops.
	Tests      []Dependent `json:"tests"`
	TestsTotal int         `json:"testsTotal"`
	Depth      int         `json:"depth"`
}

// Truncated reports whether a list was cut at the limit.
func (r *Report) Truncated() bool {
	return len(r.Declarations) < r.DeclarationsTotal || len(r.Callers) < r.CallersTotal ||
		len(r.Dependents) < r.DependentsTotal || len(r.Tests) < r.TestsTotal
}

// Analyze answers what the changes of req reach in g.
func Analyze(ctx context.Context, g Graph, req Query) (*Report, error) {
	depth := min(max(cmp.Or(req.Depth, DefaultDepth), 1), MaxDepth)
	limit := req.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	changes := Merge(req.Changes)
	paths := make([]string, 0, len(changes))
	for _, c := range changes {
		paths = append(paths, c.File)
	}
	known, err := g.Files(ctx, paths)
	if err != nil {
		return nil, fmt.Errorf("impact: %w", err)
	}
	have := map[string]bool{}
	for _, f := range known {
		have[f.Path] = true
	}
	r := &Report{Changed: []string{}, NotInGraph: []string{}, Depth: depth}
	var changed []Change
	for _, c := range changes {
		if have[c.File] {
			r.Changed = append(r.Changed, c.File)
			changed = append(changed, c)
		} else {
			r.NotInGraph = append(r.NotInGraph, c.File)
		}
	}
	decls, err := declarations(ctx, g, changed)
	if err != nil {
		return nil, err
	}
	callers, err := callersOf(ctx, g, r.Changed, decls)
	if err != nil {
		return nil, err
	}
	deps, tests, err := walk(ctx, g, r.Changed, depth)
	if err != nil {
		return nil, err
	}
	r.Declarations, r.DeclarationsTotal = head(decls, limit)
	r.Callers, r.CallersTotal = head(callers, limit)
	r.Dependents, r.DependentsTotal = head(deps, limit)
	r.Tests, r.TestsTotal = head(tests, limit)
	return r, nil
}

// head is the first n of xs (never nil) and how many xs there are.
func head[T any](xs []T, n int) ([]T, int) {
	out := make([]T, 0, min(len(xs), n))
	return append(out, xs[:min(len(xs), n)]...), len(xs)
}

// declarations are the declarations of the changed files the changed lines
// touch (every one of a whole file), sorted by file and line.
func declarations(ctx context.Context, g Graph, changed []Change) ([]Declaration, error) {
	if len(changed) == 0 {
		return nil, nil
	}
	byFile := map[string]Change{}
	paths := make([]string, 0, len(changed))
	for _, c := range changed {
		byFile[c.File] = c
		paths = append(paths, c.File)
	}
	syms, err := g.Declarations(ctx, paths)
	if err != nil {
		return nil, fmt.Errorf("impact: %w", err)
	}
	var out []Declaration
	for _, s := range syms {
		c := byFile[s.File]
		end := max(s.EndLine, s.Line)
		if c.Lines == nil || slices.ContainsFunc(c.Lines, func(r LineRange) bool { return r.From <= end && s.Line <= r.To }) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Declaration) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), strings.Compare(a.Name, b.Name))
	})
	return out, nil
}

// callersOf are the calls from files other than the changed ones into the
// changed declarations: the function itself, and for a class the methods
// it contains ("Cart.add"). A Go method is a declaration of its own, so a
// changed struct does not stand for its methods.
func callersOf(ctx context.Context, g Graph, changed []string, decls []Declaration) ([]CallEdge, error) {
	if len(decls) == 0 {
		return nil, nil
	}
	calls, err := g.Callers(ctx, changed)
	if err != nil {
		return nil, fmt.Errorf("impact: %w", err)
	}
	type key struct{ file, name string }
	exact, classes := map[key]bool{}, map[key]bool{}
	for _, d := range decls {
		exact[key{d.File, d.Name}] = true
		if d.Kind == "class" {
			classes[key{d.File, d.Name}] = true
		}
	}
	touched := func(f Function) bool {
		if exact[key{f.File, f.Name}] {
			return true
		}
		cls, _, ok := strings.Cut(f.Name, ".")
		return ok && classes[key{f.File, cls}]
	}
	var out []CallEdge
	for _, c := range calls {
		if !slices.Contains(changed, c.Caller.File) && touched(c.Callee) {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b CallEdge) int {
		return cmp.Or(strings.Compare(a.Callee.File, b.Callee.File), strings.Compare(a.Callee.Name, b.Callee.Name),
			strings.Compare(a.Caller.File, b.Caller.File), cmp.Compare(a.Caller.Line, b.Caller.Line), strings.Compare(a.Caller.Name, b.Caller.Name))
	})
	return slices.Compact(out), nil
}

// walk follows the uses back from the changed files, one hop at a time up
// to depth, and reaches each file once, at its nearest depth. It returns the
// files that are not tests and the tests.
func walk(ctx context.Context, g Graph, changed []string, depth int) (deps, tests []Dependent, err error) {
	seen := map[string]bool{}
	for _, p := range changed {
		seen[p] = true
	}
	frontier := slices.Clone(changed)
	for hop := 1; len(frontier) > 0 && hop <= depth; hop++ {
		uses, err := g.Users(ctx, frontier)
		if err != nil {
			return nil, nil, fmt.Errorf("impact: %w", err)
		}
		// the same graph gives the same report: the smallest way in
		slices.SortFunc(uses, func(a, b FileUse) int {
			return cmp.Or(strings.Compare(a.From.Path, b.From.Path), strings.Compare(a.To, b.To))
		})
		var next []string
		for _, u := range uses {
			if seen[u.From.Path] {
				continue
			}
			seen[u.From.Path] = true
			next = append(next, u.From.Path)
			d := Dependent{File: u.From.Path, Depth: hop, Via: u.To}
			if u.From.Test {
				tests = append(tests, d)
			} else {
				deps = append(deps, d)
			}
		}
		frontier = next
	}
	return deps, tests, nil
}

// Text is the report as the terminal and the agent read it.
func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "changed: %d file%s", len(r.Changed), plural(len(r.Changed)))
	if len(r.NotInGraph) > 0 {
		fmt.Fprintf(&b, " (not in the graph: %s)", strings.Join(r.NotInGraph, ", "))
	}
	b.WriteString("\n")
	if len(r.Changed) == 0 {
		return b.String()
	}
	more := func(shown, total int) {
		if shown < total {
			fmt.Fprintf(&b, "  … %d more\n", total-shown)
		}
	}
	fmt.Fprintf(&b, "\nchanged declarations (%d):\n", r.DeclarationsTotal)
	for _, d := range r.Declarations {
		fmt.Fprintf(&b, "  %s:%d %s %s\n", d.File, d.Line, d.Kind, d.Name)
	}
	more(len(r.Declarations), r.DeclarationsTotal)
	fmt.Fprintf(&b, "\ncallers of the changed declarations (%d):\n", r.CallersTotal)
	for _, c := range r.Callers {
		fmt.Fprintf(&b, "  %s#%s <- %s:%d %s\n", c.Callee.File, c.Callee.Name, c.Caller.File, c.Caller.Line, c.Caller.Name)
	}
	more(len(r.Callers), r.CallersTotal)
	fmt.Fprintf(&b, "\nfiles that depend on the changed files, up to %d hop%s (%d):\n", r.Depth, plural(r.Depth), r.DependentsTotal)
	for _, d := range r.Dependents {
		fmt.Fprintf(&b, "  %d  %s  (via %s)\n", d.Depth, d.File, d.Via)
	}
	more(len(r.Dependents), r.DependentsTotal)
	fmt.Fprintf(&b, "\ntests that reach the changed files, up to %d hop%s (%d):\n", r.Depth, plural(r.Depth), r.TestsTotal)
	for _, d := range r.Tests {
		fmt.Fprintf(&b, "  %d  %s\n", d.Depth, d.File)
	}
	more(len(r.Tests), r.TestsTotal)
	return b.String()
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
