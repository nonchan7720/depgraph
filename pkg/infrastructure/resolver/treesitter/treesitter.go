// Package treesitter is the default, zero-config resolver. It extracts
// imports and top-level declarations per file using tree-sitter grammars.
// It does not resolve calls/references; the lsp/scip resolvers add those.
//
// Parsing uses gotreesitter (pure Go, no cgo). Only the per-language grammar
// packages are imported, never the aggregate grammars package, so the binary
// carries just the grammars listed in Detect.
package treesitter

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/nonchan7720/depgraph/pkg/internal/rootcache"

	gts "github.com/odvcencio/gotreesitter"
	golang "github.com/odvcencio/gotreesitter/grammars/go"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/ruby"
	"github.com/odvcencio/gotreesitter/grammars/tsx"
	"github.com/odvcencio/gotreesitter/grammars/typescript"

	"github.com/nonchan7720/depgraph/pkg/domain/graph"
	"github.com/nonchan7720/depgraph/pkg/infrastructure/resolver"
	"github.com/nonchan7720/depgraph/pkg/infrastructure/resolver/imports"
	"github.com/nonchan7720/depgraph/pkg/internal/safefile"
)

// Resolver implements resolver.Resolver. Imports are resolved by the
// imports package with each ecosystem's own rules and project configuration.
type Resolver struct {
	imp *imports.Multi
	man rootcache.Cache[*manifests] // entry points declared by manifests (entries.go)
}

// New returns a tree-sitter resolver. Call Close when done.
func New() *Resolver { return &Resolver{imp: imports.New()} }

// Close releases the import resolvers.
func (r *Resolver) Close() { r.imp.Close() }

// IsConfigFile reports whether import resolution depends on rel
// (repo-relative): a change to it must be followed by ConfigChanged.
func (r *Resolver) IsConfigFile(rel string) bool {
	return imports.IsConfigFile(rel) || isEntryManifest(rel)
}

// ConfigChanged drops cached project configuration when rel (repo-relative)
// is a file import resolution depends on (go.mod, tsconfig.json,
// package.json, pyproject.toml, ...). It reports whether rel was one.
func (r *Resolver) ConfigChanged(root, rel string) bool {
	entries := isEntryManifest(rel)
	if entries {
		r.man.Drop(root)
	}
	return r.imp.InvalidateFor(root, filepath.ToSlash(rel)) || entries
}

// Name implements resolver.Resolver.
func (r *Resolver) Name() string { return "treesitter" }

// Supports implements resolver.Resolver.
func (r *Resolver) Supports(rel string) bool {
	_, ok := detectLanguage(rel)
	return ok
}

// Detect maps a file path to a language and its tree-sitter grammar.
func Detect(rel string) (graph.Language, *gts.Language, bool) {
	lang, ok := detectLanguage(rel)
	if !ok {
		return "", nil, false
	}
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".go":
		return lang, golang.Language(), true
	case ".ts", ".mts", ".cts":
		return lang, typescript.Language(), true
	case ".tsx":
		return lang, tsx.Language(), true
	case ".js", ".mjs", ".cjs", ".jsx":
		return lang, javascript.Language(), true
	case ".py":
		return lang, python.Language(), true
	}
	if lang == graph.Ruby && !imports.IsRubyTemplate(rel) {
		return lang, ruby.Language(), true
	}
	return "", nil, false
}

// detectLanguage maps a file path to a language without loading its grammar
// (grammar tables are decoded lazily on first use).
func detectLanguage(rel string) (graph.Language, bool) {
	switch strings.ToLower(filepath.Ext(rel)) {
	case ".go":
		return graph.Go, true
	case ".ts", ".mts", ".cts", ".tsx":
		return graph.TypeScript, true
	case ".js", ".mjs", ".cjs", ".jsx":
		return graph.JavaScript, true
	case ".py":
		return graph.Python, true
	}
	if imports.IsRubyFile(rel) {
		return graph.Ruby, true
	}
	return "", false
}

// parse parses src as a whole file. It stops early, returning ctx.Err(), when
// ctx is cancelled. The caller must Release the returned tree.
func parse(ctx context.Context, lang *gts.Language, src []byte) (*gts.Tree, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := gts.NewParser(lang)
	if ctx.Done() != nil {
		var cancelled uint32
		p.SetCancellationFlag(&cancelled)
		stop := context.AfterFunc(ctx, func() { atomic.StoreUint32(&cancelled, 1) })
		defer stop()
	}
	tree, err := p.Parse(src)
	if err != nil {
		return nil, err
	}
	if tree.ParseStopReason() == gts.ParseStopCancelled {
		tree.Release()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.Canceled
	}
	return tree, nil
}

// ResolveFile implements resolver.Resolver.
func (r *Resolver) ResolveFile(ctx context.Context, root, rel string) (*graph.FileGraph, error) {
	if imports.IsRubyTemplate(rel) {
		return r.resolveRubyTemplate(ctx, root, rel)
	}
	lang, tsLang, ok := Detect(rel)
	if !ok {
		return nil, resolver.ErrUnsupported
	}
	src, err := safefile.ReadSource(root, rel)
	if err != nil {
		return nil, err
	}
	if lang == graph.Ruby {
		// a file created after the constant index was built
		r.imp.Rb.Note(root, rel)
	}

	tree, err := parse(ctx, tsLang, src)
	if err != nil {
		return nil, err
	}
	defer tree.Release()

	fg := &graph.FileGraph{
		Path:     filepath.ToSlash(rel),
		Package:  graph.PackageKey(rel),
		Language: lang,
		Lines:    bytes.Count(src, []byte("\n")) + 1,
	}

	x := &extractor{lang: tsLang, src: src, fg: fg}
	rootNode := tree.RootNode()
	for i := 0; i < rootNode.NamedChildCount(); i++ {
		n := rootNode.NamedChild(i)
		switch lang {
		case graph.Go:
			x.goDecl(n)
		case graph.TypeScript, graph.JavaScript:
			x.tsDecl(n, false)
		case graph.Python:
			x.pyDecl(n)
		}
	}
	if lang == graph.Ruby {
		x.rbDecls(rootNode, nil, false)
	}

	u := x.collectUsage(lang, rootNode)
	reqs := u.requests()
	r.finishUsage(ctx, root, fg, u, reqs, r.resolveImports(ctx, root, fg, reqs))
	return fg, nil
}

// ---- helpers -------------------------------------------------------------

// extractor collects symbols and imports of one parsed file. gotreesitter
// nodes need the grammar to report their type and fields, so it is kept here
// together with the source.
type extractor struct {
	lang *gts.Language
	src  []byte
	fg   *graph.FileGraph
}

func (x *extractor) typ(n *gts.Node) string { return n.Type(x.lang) }

func (x *extractor) field(n *gts.Node, name string) *gts.Node {
	return n.ChildByFieldName(name, x.lang)
}

func (x *extractor) text(n *gts.Node) string { return n.Text(x.src) }

func (x *extractor) fieldText(n *gts.Node, field string) string {
	c := x.field(n, field)
	if c == nil {
		return ""
	}
	return x.text(c)
}

// addSym adds the symbol n declares and returns it (nil without a name).
func (x *extractor) addSym(n *gts.Node, kind, name string, exported bool) *graph.Symbol {
	if name == "" {
		return nil
	}
	sym := graph.Symbol{
		Name:     name,
		Kind:     kind,
		Exported: exported,
		Line:     int(n.StartPoint().Row) + 1,
		EndLine:  int(n.EndPoint().Row) + 1,
	}
	if id := x.field(n, "name"); id != nil {
		p := id.StartPoint()
		sym.NameLine = int(p.Row) + 1
		sym.Col = utf16Col(x.src, int(id.StartByte()), int(p.Column))
	}
	if hasShape[kind] {
		sym.Tokens, sym.CloneHash, sym.Fingerprints = x.shape(n)
	}
	x.fg.Symbols = append(x.fg.Symbols, sym)
	return &x.fg.Symbols[len(x.fg.Symbols)-1]
}

// utf16Col converts a tree-sitter byte column into an LSP column (UTF-16 code
// units). startByte is the byte offset of the node, byteCol its byte column.
func utf16Col(src []byte, startByte, byteCol int) int {
	lineStart := startByte - byteCol
	if lineStart < 0 || startByte > len(src) {
		return byteCol
	}
	n := 0
	for _, r := range string(src[lineStart:startByte]) {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func (x *extractor) forEachDescendant(n *gts.Node, typ string, fn func(*gts.Node)) {
	var walk func(*gts.Node)
	walk = func(c *gts.Node) {
		if x.typ(c) == typ {
			fn(c)
			return
		}
		for i := 0; i < c.NamedChildCount(); i++ {
			walk(c.NamedChild(i))
		}
	}
	walk(n)
}

func unquote(s string) string { return strings.Trim(s, "`\"'") }

func goExported(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

// ---- Go ------------------------------------------------------------------

func (x *extractor) goDecl(n *gts.Node) {
	switch x.typ(n) {
	case "import_declaration":
		x.forEachDescendant(n, "import_spec", func(spec *gts.Node) {
			if p := x.fieldText(spec, "path"); p != "" {
				x.fg.Imports = append(x.fg.Imports, graph.Import{Spec: unquote(p)})
			}
		})
	case "function_declaration":
		name := x.fieldText(n, "name")
		if s := x.addSym(n, "function", name, goExported(name)); s != nil {
			x.goFuncSignature(n, s)
		}
	case "method_declaration":
		name := x.fieldText(n, "name")
		if s := x.addSym(n, "method", name, goExported(name)); s != nil {
			s.Receiver = x.goReceiver(n)
		}
	case "type_declaration":
		// type_spec (`type A B`) and type_alias (`type A = B`), in source order
		for i := 0; i < n.NamedChildCount(); i++ {
			ts := n.NamedChild(i)
			switch x.typ(ts) {
			case "type_spec":
				kind := "type"
				var methods []string
				var structType *gts.Node
				embeds := false
				if t := x.field(ts, "type"); t != nil {
					switch x.typ(t) {
					case "struct_type":
						kind = "struct"
						structType = t
					case "interface_type":
						kind = "interface"
						methods, embeds = x.goInterfaceMethods(t)
					}
				}
				name := x.fieldText(ts, "name")
				if s := x.addSym(ts, kind, name, goExported(name)); s != nil {
					s.Methods, s.Embeds = methods, embeds
					if structType != nil {
						x.goStructSignature(structType, s)
					}
				}
			case "type_alias":
				name := x.fieldText(ts, "name")
				x.addSym(ts, "type", name, goExported(name))
			}
		}
	}
}

// ---- TypeScript / JavaScript ---------------------------------------------

func (x *extractor) tsDecl(n *gts.Node, exported bool) {
	switch x.typ(n) {
	case "import_statement":
		if s := x.fieldText(n, "source"); s != "" {
			x.fg.Imports = append(x.fg.Imports, graph.Import{Spec: unquote(s)})
		}
	case "export_statement":
		// `export function f(){}` / `export class C{}` / `export const x = ...`
		if d := x.field(n, "declaration"); d != nil {
			x.tsDecl(d, true)
		}
		// `export { a } from './b'` / `export * from './b'`
		if s := x.fieldText(n, "source"); s != "" {
			x.fg.Imports = append(x.fg.Imports, graph.Import{Spec: unquote(s)})
		}
	case "function_declaration", "generator_function_declaration":
		x.addSym(n, "function", x.fieldText(n, "name"), exported)
	case "class_declaration", "abstract_class_declaration":
		if s := x.addSym(n, "class", x.fieldText(n, "name"), exported); s != nil {
			x.tsClassShape(n, s)
		}
	case "interface_declaration":
		if s := x.addSym(n, "interface", x.fieldText(n, "name"), exported); s != nil {
			s.Methods = x.tsInterfaceMethods(n)
		}
	case "type_alias_declaration":
		x.addSym(n, "type", x.fieldText(n, "name"), exported)
	case "enum_declaration":
		x.addSym(n, "enum", x.fieldText(n, "name"), exported)
	case "lexical_declaration", "variable_declaration":
		for i := 0; i < n.NamedChildCount(); i++ {
			d := n.NamedChild(i)
			if x.typ(d) != "variable_declarator" {
				continue
			}
			kind := "variable"
			if v := x.field(d, "value"); v != nil {
				switch x.typ(v) {
				case "arrow_function", "function", "function_expression", "generator_function":
					kind = "function"
				}
			}
			x.addDeclarator(d, kind, exported)
		}
	}
}

// ---- Python --------------------------------------------------------------

func pyExported(name string) bool { return name != "" && !strings.HasPrefix(name, "_") }

func (x *extractor) pyDecl(n *gts.Node) {
	switch x.typ(n) {
	case "import_statement":
		for i := 0; i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			switch x.typ(c) {
			case "dotted_name":
				x.fg.Imports = append(x.fg.Imports, graph.Import{Spec: x.text(c)})
			case "aliased_import":
				if nm := x.fieldText(c, "name"); nm != "" {
					x.fg.Imports = append(x.fg.Imports, graph.Import{Spec: nm})
				}
			}
		}
	case "import_from_statement":
		if m := x.fieldText(n, "module_name"); m != "" {
			x.fg.Imports = append(x.fg.Imports, graph.Import{Spec: m})
		}
	case "function_definition":
		name := x.fieldText(n, "name")
		x.addSym(n, "function", name, pyExported(name))
	case "class_definition":
		name := x.fieldText(n, "name")
		if s := x.addSym(n, "class", name, pyExported(name)); s != nil {
			x.pyClassShape(n, s)
		}
	case "decorated_definition":
		if d := x.field(n, "definition"); d != nil {
			before := len(x.fg.Symbols)
			x.pyDecl(d)
			if x.typ(d) == "class_definition" && len(x.fg.Symbols) > before {
				x.pyMarkData(n, &x.fg.Symbols[len(x.fg.Symbols)-1])
			}
		}
	}
}

// ---- import resolution ---------------------------------------------------

// resolveImports resolves fg's imports together with extra (one batch) and
// returns the results of extra.
func (r *Resolver) resolveImports(ctx context.Context, root string, fg *graph.FileGraph, extra []imports.Request) []imports.Result {
	if len(fg.Imports) == 0 && len(extra) == 0 {
		return nil
	}
	reqs := make([]imports.Request, len(fg.Imports), len(fg.Imports)+len(extra))
	for i, im := range fg.Imports {
		reqs[i] = imports.Request{FromFile: fg.Path, Spec: im.Spec}
	}
	all := r.imp.ResolveBatch(ctx, root, append(reqs, extra...))
	for i, res := range all[:len(fg.Imports)] {
		im := &fg.Imports[i]
		switch res.Kind {
		case imports.InRepo:
			im.Target = res.Target
		case imports.External:
			im.Target, im.External = res.Target, true
			im.Class, im.Basis = res.Class, res.Basis
		default:
			im.Unresolved, im.Reason = true, res.Reason
		}
	}
	return all[len(fg.Imports):]
}
