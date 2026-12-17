package treesitter

import (
	"slices"
	"strings"

	gts "github.com/odvcencio/gotreesitter"

	"github.com/nonchan7720/depgraph/pkg/domain/graph"
)

// goFuncSignature sets s's Signature and OwnType from a Go function_declaration.
func (x *extractor) goFuncSignature(n *gts.Node, s *graph.Symbol) {
	typeParams := map[string]bool{}
	if tp := x.field(n, "type_parameters"); tp != nil {
		x.forEachDescendant(tp, "type_parameter_declaration", func(d *gts.Node) {
			for i := 0; i < d.NamedChildCount(); i++ {
				if c := d.NamedChild(i); x.typ(c) == "identifier" {
					typeParams[x.text(c)] = true
				}
			}
		})
	}
	var types []*gts.Node
	params := x.goParamTypes(x.field(n, "parameters"), &types)
	var results []string
	if r := x.field(n, "result"); r != nil {
		if x.typ(r) == "parameter_list" {
			results = x.goParamTypes(r, &types)
		} else {
			results = []string{x.typeText(r)}
			types = append(types, r)
		}
	}
	s.Signature = "(" + strings.Join(params, ",") + ")(" + strings.Join(results, ",") + ")"
	for _, t := range types {
		if x.namesOwnType(t, typeParams) {
			s.OwnType = true
			return
		}
	}
}

// goParamTypes lists the type of each parameter of a parameter_list (one per name: `a, b int` is
// int twice) and adds the type nodes to types.
func (x *extractor) goParamTypes(list *gts.Node, types *[]*gts.Node) []string {
	if list == nil {
		return nil
	}
	var out []string
	for i := 0; i < list.NamedChildCount(); i++ {
		p := list.NamedChild(i)
		t := x.field(p, "type")
		if t == nil {
			continue
		}
		text := x.typeText(t)
		switch x.typ(p) {
		case "variadic_parameter_declaration":
			text = "..." + text
		case "parameter_declaration":
		default:
			continue
		}
		*types = append(*types, t)
		names := 0
		for j := 0; j < p.NamedChildCount(); j++ {
			if x.typ(p.NamedChild(j)) == "identifier" {
				names++
			}
		}
		for range max(names, 1) {
			out = append(out, text)
		}
	}
	return out
}

// namesOwnType reports whether a type mentions an unqualified type name that is neither
// predeclared (goPredeclared) nor a type parameter: a type of the package itself.
func (x *extractor) namesOwnType(t *gts.Node, typeParams map[string]bool) bool {
	switch x.typ(t) {
	case "qualified_type":
		return false // another package's type
	case "type_identifier":
		name := x.text(t)
		return !goPredeclared[name] && !typeParams[name]
	}
	for i := 0; i < t.NamedChildCount(); i++ {
		if x.namesOwnType(t.NamedChild(i), typeParams) {
			return true
		}
	}
	return false
}

// goStructSignature sets s's Signature from a Go struct_type: its field names, sorted (an
// embedded field by its type's name).
func (x *extractor) goStructSignature(t *gts.Node, s *graph.Symbol) {
	var fields []string
	x.forEachDescendant(t, "field_declaration", func(f *gts.Node) {
		named := false
		for i := 0; i < f.NamedChildCount(); i++ {
			if c := f.NamedChild(i); x.typ(c) == "field_identifier" {
				fields = append(fields, x.text(c))
				named = true
			}
		}
		if !named {
			if typ := x.field(f, "type"); typ != nil {
				name := strings.TrimLeft(x.text(typ), "*")
				name, _, _ = strings.Cut(name, "[")
				fields = append(fields, name[strings.LastIndex(name, ".")+1:])
			}
		}
	})
	slices.Sort(fields)
	s.Signature = strings.Join(fields, ",")
}

// typeText is a type's source text with its white space collapsed.
func (x *extractor) typeText(t *gts.Node) string {
	return strings.Join(strings.Fields(x.text(t)), " ")
}
