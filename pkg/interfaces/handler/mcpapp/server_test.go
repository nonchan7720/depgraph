package mcpapp

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nonchan7720/depgraph/pkg/domain/impact"
	"github.com/nonchan7720/depgraph/pkg/domain/rules"
	"github.com/nonchan7720/depgraph/pkg/domain/view"
	"github.com/nonchan7720/depgraph/pkg/interfaces/handler/ui"
)

type fakeSource struct {
	opts      ui.ViewOptions
	refreshes int
	findings  []rules.Finding
	pkgErr    error
	// change_impact: the query asked and the base git was asked for
	query    impact.Query
	base     string
	changes  []impact.Change
	analysed int // refreshes when Impact was called
}

func (f *fakeSource) Graph(_ context.Context, o ui.ViewOptions) (*ui.GraphResponse, error) {
	f.opts = o
	return &ui.GraphResponse{
		Root:     "/repo",
		Stats:    view.Stats{Packages: 3, Files: 7, Symbols: 42},
		View:     ui.View{Depth: 2, Nodes: []ui.ViewNode{{ID: "pkg/a", Key: "pkg/a"}}},
		Findings: f.findings,
	}, nil
}

func (f *fakeSource) Package(_ context.Context, key string) (*view.PackageDetail, error) {
	if f.pkgErr != nil {
		return nil, f.pkgErr
	}
	return &view.PackageDetail{Key: key, Imports: []string{"pkg/b"}}, nil
}

func (f *fakeSource) Refresh(context.Context) error { f.refreshes++; return nil }

func (f *fakeSource) Impact(_ context.Context, q impact.Query) (*impact.Report, error) {
	f.query, f.analysed = q, f.refreshes
	r := &impact.Report{Changed: []string{}, NotInGraph: []string{}, Depth: 2}
	for _, c := range q.Changes {
		r.Changed = append(r.Changed, c.File)
	}
	r.Callers = []impact.CallEdge{{Caller: impact.Function{File: "web/h.go", Name: "Get", Line: 7}, Callee: impact.Function{File: "svc/a.go", Name: "Find"}}}
	r.CallersTotal = 1
	return r, nil
}

func (f *fakeSource) Changes(_ context.Context, base string) ([]impact.Change, error) {
	f.base = base
	return f.changes, nil
}

var builtApp = fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>depgraph</title><script>/*inline*/</script>")}}

// connect starts the server over in-memory transports and returns a client session.
func connect(t *testing.T, src Source, web fstest.MapFS) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	srv := newServer(src, "test", web)
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func tools(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*mcp.Tool{}
	for _, tl := range res.Tools {
		out[tl.Name] = tl
	}
	return out
}

// toolUI returns the tool's _meta.ui as plain JSON values.
func toolUI(t *testing.T, tl *mcp.Tool) map[string]any {
	t.Helper()
	b, err := json.Marshal(tl.Meta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	u, _ := m["ui"].(map[string]any)
	return u
}

func TestShowToolLinksTheUIResource(t *testing.T) {
	ts := tools(t, connect(t, &fakeSource{}, builtApp))
	show, ok := ts[ShowTool]
	if !ok {
		t.Fatalf("tools = %v, want %s", ts, ShowTool)
	}
	m := toolUI(t, show)
	if m["resourceUri"] != ResourceURI {
		t.Fatalf("_meta.ui = %v, want resourceUri %s", m, ResourceURI)
	}
	// the model and the view both call it (the view's refresh button re-runs the rules)
	if got := m["visibility"]; !reflect.DeepEqual(got, []any{"model", "app"}) {
		t.Fatalf("visibility = %v", got)
	}
	// legacy hosts read the flat key
	if show.Meta["ui/resourceUri"] != ResourceURI {
		t.Fatalf("_meta = %v, want ui/resourceUri", show.Meta)
	}
}

func TestDataToolsAreAppOnly(t *testing.T) {
	ts := tools(t, connect(t, &fakeSource{}, builtApp))
	for _, name := range []string{GraphTool, PackageTool} {
		tl, ok := ts[name]
		if !ok {
			t.Fatalf("missing tool %s", name)
		}
		if got := toolUI(t, tl)["visibility"]; !reflect.DeepEqual(got, []any{"app"}) {
			t.Fatalf("%s visibility = %v, want [app]", name, got)
		}
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Fatalf("%s should be annotated read-only", name)
		}
	}
}

func TestResourceServesTheBuiltApp(t *testing.T) {
	cs := connect(t, &fakeSource{}, builtApp)
	ctx := context.Background()
	list, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Resources) != 1 || list.Resources[0].URI != ResourceURI || list.Resources[0].MIMEType != MIMEType {
		t.Fatalf("resources = %+v", list.Resources)
	}
	res, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: ResourceURI})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Contents) != 1 {
		t.Fatalf("contents = %+v", res.Contents)
	}
	c := res.Contents[0]
	if c.MIMEType != MIMEType || !strings.Contains(c.Text, "<title>depgraph</title>") {
		t.Fatalf("content = %s %q", c.MIMEType, c.Text)
	}
}

func TestResourceNotBuilt(t *testing.T) {
	cs := connect(t, &fakeSource{}, fstest.MapFS{".gitkeep": {}})
	_, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: ResourceURI})
	if err == nil || !strings.Contains(err.Error(), "mise run build") {
		t.Fatalf("err = %v, want the build guidance", err)
	}
}

func TestShowRefreshesAndSummarises(t *testing.T) {
	src := &fakeSource{findings: []rules.Finding{
		{Rule: "import-cycle", Severity: "error", Message: "cycle a -> b -> a"},
		{Rule: "unused-export", Severity: "warn", Message: "pkg/a.Foo is never used"},
		{Rule: "unused-export", Severity: "warn", Message: "pkg/a.Bar is never used"},
	}}
	cs := connect(t, src, builtApp)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: ShowTool})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("isError: %+v", res.Content)
	}
	if src.refreshes != 1 {
		t.Fatalf("refreshes = %d, want 1 (the rules are re-run on every show)", src.refreshes)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	for _, want := range []string{"/repo", "3 packages", "7 files", "3 findings", "import-cycle: 1", "unused-export: 2", "cycle a -> b -> a"} {
		if !strings.Contains(text, want) {
			t.Fatalf("summary %q lacks %q", text, want)
		}
	}
}

func TestGraphToolPassesViewOptions(t *testing.T) {
	src := &fakeSource{}
	cs := connect(t, src, builtApp)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: GraphTool, Arguments: map[string]any{
		"depth": 3, "expand": []string{"pkg/a", "pkg/b"}, "ext": true, "q": "repo", "focus": "/pkg/",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("isError: %+v", res.Content)
	}
	want := ui.ViewOptions{Depth: 3, Expanded: []string{"pkg/a", "pkg/b"}, External: true, Query: "repo", Focus: "pkg"}
	if !reflect.DeepEqual(src.opts, want) {
		t.Fatalf("options = %+v, want %+v", src.opts, want)
	}
	// the view reads structuredContent: the same JSON as GET /api/graph
	b, _ := json.Marshal(res.StructuredContent)
	var got ui.GraphResponse
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Root != "/repo" || got.Stats.Packages != 3 || len(got.View.Nodes) != 1 {
		t.Fatalf("structuredContent = %s", b)
	}
}

func TestPackageTool(t *testing.T) {
	cs := connect(t, &fakeSource{}, builtApp)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: PackageTool, Arguments: map[string]any{"key": "pkg/a"}})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(b), `"key":"pkg/a"`) || !strings.Contains(string(b), `"pkg/b"`) {
		t.Fatalf("structuredContent = %s", b)
	}
}

func TestPackageToolErrors(t *testing.T) {
	cs := connect(t, &fakeSource{pkgErr: errors.New("boom")}, builtApp)
	for name, args := range map[string]map[string]any{"no key": {}, "source error": {"key": "pkg/a"}} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: PackageTool, Arguments: args})
		if err == nil && !res.IsError {
			t.Fatalf("%s: want an error result", name)
		}
	}
}

func TestEmbeddedAppHasPlaceholder(t *testing.T) {
	if _, err := embeddedApp().Open(".gitkeep"); err != nil {
		t.Fatalf("dist/.gitkeep missing from embed: %v", err)
	}
}

// The query tools are for the model, and read only.
func TestQueryToolsAreForTheModel(t *testing.T) {
	ts := tools(t, connect(t, &fakeSource{}, builtApp))
	for _, name := range []string{ImpactTool, FindingsTool} {
		tl, ok := ts[name]
		if !ok {
			t.Fatalf("missing tool %s", name)
		}
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("%s should be annotated read-only", name)
		}
		if u := toolUI(t, tl); u != nil {
			t.Errorf("%s has _meta.ui %v: it opens no view", name, u)
		}
	}
}

func callText(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, *mcp.CallToolResult) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		return res.Content[0].(*mcp.TextContent).Text, res
	}
	return res.Content[0].(*mcp.TextContent).Text, res
}

// change_impact re-runs the rules (which links the graph) and analyses the
// files given, with their lines, or else what git shows against the base.
func TestImpactTool(t *testing.T) {
	src := &fakeSource{changes: []impact.Change{{File: "svc/a.go", Lines: []impact.LineRange{{From: 3, To: 4}}}}}
	cs := connect(t, src, builtApp)

	text, res := callText(t, cs, ImpactTool, map[string]any{"files": []string{"svc/a.go:3-4", "web/h.go"}, "depth": 3, "limit": 10})
	if res.IsError {
		t.Fatalf("isError: %s", text)
	}
	want := impact.Query{Changes: []impact.Change{{File: "svc/a.go", Lines: []impact.LineRange{{From: 3, To: 4}}}, {File: "web/h.go"}}, Depth: 3, Limit: 10}
	if !reflect.DeepEqual(src.query, want) {
		t.Errorf("query = %+v, want %+v", src.query, want)
	}
	if src.analysed != 1 {
		t.Errorf("analysed after %d refreshes, want 1 (the linked graph is brought up to date first)", src.analysed)
	}
	if !strings.Contains(text, "svc/a.go#Find <- web/h.go:7 Get") {
		t.Errorf("text = %q", text)
	}
	b, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(b), `"callersTotal":1`) {
		t.Errorf("structured = %s", b)
	}

	// no files: git's changes against the base
	if text, res := callText(t, cs, ImpactTool, map[string]any{"base": "main"}); res.IsError || src.base != "main" ||
		!reflect.DeepEqual(src.query.Changes, src.changes) {
		t.Errorf("from git: base %q, query %+v, text %q", src.base, src.query, text)
	}
	// nothing changed
	src.changes = nil
	if text, _ := callText(t, cs, ImpactTool, nil); text != "no changes" {
		t.Errorf("no changes: %q", text)
	}
	if text, res := callText(t, cs, ImpactTool, map[string]any{"files": []string{"../x.go"}}); !res.IsError || !strings.Contains(text, "outside") {
		t.Errorf("a path outside: %q", text)
	}
}

// list_findings filters the current findings by rule and by text.
func TestFindingsTool(t *testing.T) {
	src := &fakeSource{findings: []rules.Finding{
		{Rule: "import-cycle", Severity: "error", Message: "cycle a -> b -> a"},
		{Rule: "unused-export", Severity: "warn", Message: "pkg/a/x.go:3 Foo is never used"},
		{Rule: "unused-export", Severity: "warn", Message: "pkg/b/y.go:9 Bar is never used"},
		{Rule: "duplicate-code", Severity: "warn", Message: "identical logic in 2 places: pkg/a/x.go:10-20 f, pkg/c/z.go:1-11 g"},
	}}
	cs := connect(t, src, builtApp)
	for _, c := range []struct {
		args map[string]any
		want []string
	}{
		{nil, []string{"cycle a -> b -> a", "Foo", "Bar", "identical logic"}},
		{map[string]any{"rules": []string{"unused-export"}}, []string{"Foo", "Bar"}},
		{map[string]any{"path": "pkg/a/"}, []string{"Foo", "identical logic"}},
		{map[string]any{"rules": []string{"unused-export", "duplicate-code"}, "path": "pkg/a/", "limit": 1}, []string{"Foo", "1 more"}},
	} {
		text, res := callText(t, cs, FindingsTool, c.args)
		if res.IsError {
			t.Fatalf("%v: %s", c.args, text)
		}
		lines := strings.Count(text, "\n- ")
		for _, w := range c.want {
			if !strings.Contains(text, w) {
				t.Errorf("%v: text lacks %q:\n%s", c.args, w, text)
			}
		}
		if n := len(c.want); !strings.Contains(text, "more") && lines != n {
			t.Errorf("%v: %d findings listed, want %d:\n%s", c.args, lines, n, text)
		}
	}
	if src.refreshes != 4 {
		t.Errorf("refreshes = %d, want one per call", src.refreshes)
	}
}
