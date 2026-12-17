// Package graph defines the language-neutral graph model that every resolver
// produces and the store persists.
//
//	(Package)-[:CONTAINS]->(File)-[:DECLARES]->(Symbol)
//	(File)-[:IMPORTS]->(Package)
//	(Package)-[:IMPORTS]->(Package)      derived from file-level imports
//	(Symbol)-[:CALLS|REFERENCES]->(Symbol)  filled in by LSP / SCIP resolvers
package graph

import (
	"path"
	"path/filepath"
	"sort"
)

// Language is a lower-case language identifier.
type Language string

const (
	Go         Language = "go"
	TypeScript Language = "typescript"
	JavaScript Language = "javascript"
	Python     Language = "python"
	Ruby       Language = "ruby"
)

// Symbol is a top-level declaration inside a file.
// Kind is language-neutral: function, method, class, struct, interface, type, enum, variable.
type Symbol struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Exported bool   `json:"exported"`
	Line     int    `json:"line"`    // 1-based start line
	EndLine  int    `json:"endLine"` // 1-based end line
	// NameLine/Col locate the name identifier, for LSP position queries.
	// NameLine is 1-based (like Line); Col is a 0-based UTF-16 code unit
	// offset within that line (the unit LSP uses). Zero means unknown.
	NameLine int `json:"nameLine,omitempty"`
	Col      int `json:"col,omitempty"`
	// The shape of a function / method / class's code, for duplicate-code:
	// Tokens counts its syntax tokens, CloneHash identifies the token
	// sequence with identifiers and literals masked (a renamed copy has the
	// same hash) and Fingerprints are winnowed k-gram hashes (shared by a copy
	// that was changed a little). Empty for other kinds. Not part of the JSON
	// of `parse` (it is stored in the graph).
	Tokens       int     `json:"-"`
	CloneHash    string  `json:"-"`
	Fingerprints []int64 `json:"-"`
	// Receiver is the type a Go method is declared on ("Repo" of
	// `func (r *Repo) Find()`).
	Receiver string `json:"receiver,omitempty"`
	// Methods are the methods a class or interface declares (a Go
	// interface's, a TypeScript / Python class's; Go struct methods are the
	// method symbols with it as Receiver): constructors, accessors, static
	// and dunder methods left out.
	Methods []string `json:"methods,omitempty"`
	// Embeds: a Go interface that embeds others: Methods is not its whole
	// method set.
	Embeds bool `json:"embeds,omitempty"`
	// Signature is a Go function's or struct's shape, for duplicate-symbol:
	// a function's parameter and result types without their names
	// ("(string)(bool,bool)"), a struct's field names, sorted
	// ("a,b,now"). Empty for other kinds and languages.
	Signature string `json:"-"`
	// OwnType: a Go function whose signature names a type its own package
	// declares (a constructor, a functional option): it is that type's API,
	// which another package names the same for its own type.
	OwnType bool `json:"-"`
	// Abstract: a class that is an abstraction (a TypeScript abstract class,
	// a Python Protocol / ABC or a class with an @abstractmethod).
	Abstract bool `json:"abstract,omitempty"`
	// Data: a class declared as a record (a Python dataclass / attrs class /
	// pydantic model / Enum / NamedTuple): data, whatever helpers it has.
	Data bool `json:"data,omitempty"`
	// Implements are the types of the repository a class says it
	// implements or extends (TypeScript implements / extends, Python bases),
	// as TypeRef.String.
	Implements []string `json:"implements,omitempty"`
}

// Import is one import statement in a file.
// Target is the resolved package key inside the repo, or "ext:<spec>" when
// the import points outside the repository.
type Import struct {
	Spec     string `json:"spec"`
	Target   string `json:"target"` // package key, "ext:<name>", or "" when Unresolved
	External bool   `json:"external"`
	// Unresolved: the import should point into the repository (a relative
	// path, an alias, a module of the project) but nothing is there. It has
	// no Target and adds no dependency edge (the project's own compiler /
	// type checker reports it; depgraph does not).
	Unresolved bool   `json:"unresolved,omitempty"`
	Reason     string `json:"reason,omitempty"` // why it is Unresolved
	// Class says what an External package is, decided from the project's
	// own files and the resolution only: ClassThirdParty (a module the
	// project requires, a package installed in node_modules or declared in
	// package.json), ClassStandard (the Go standard library, a Node
	// built-in), or "" when that is not known (always for Python and Ruby).
	// Only third-party packages match a wildcard external layer pattern.
	Class string `json:"class,omitempty"`
	// Basis says why ("required by go.mod", "installed in node_modules").
	Basis string `json:"basis,omitempty"`
}

// Classes of external packages (Import.Class).
const (
	ClassThirdParty = "third-party"
	ClassStandard   = "standard"
)

// Reference is a resolved edge between two symbols (filled by LSP/SCIP).
type Reference struct {
	Kind     string `json:"kind"` // CALLS | REFERENCES | IMPLEMENTS | EXTENDS
	FromFile string `json:"fromFile"`
	FromName string `json:"fromName"`
	ToFile   string `json:"toFile"`
	ToName   string `json:"toName"`
}

// FileGraph is everything a resolver knows about a single file.
type FileGraph struct {
	Path     string      `json:"path"`    // repo-relative, slash-separated
	Package  string      `json:"package"` // package key (directory relative to repo root, "." for root)
	Language Language    `json:"language"`
	Lines    int         `json:"lines"`
	Symbols  []Symbol    `json:"symbols"`
	Imports  []Import    `json:"imports"`
	Refs     []Reference `json:"refs,omitempty"`
	// Usage feeds the unused-code rules (nil: not extracted).
	Usage *Usage `json:"usage,omitempty"`
	// TypeUses are the types of the repository the file's members name
	// (members.go).
	TypeUses []TypeUse `json:"typeUses,omitempty"`
	// Constructs are the types of the repository the file instantiates.
	Constructs []Construct `json:"constructs,omitempty"`
}

// StalePaths returns the stored file paths that were not seen by the latest
// full scan (deleted while depgraph was not running, newly ignored, or left
// over from another --root), sorted.
func StalePaths(existing []string, seen map[string]struct{}) []string {
	var out []string
	for _, p := range existing {
		if _, ok := seen[p]; !ok {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// PackageKey is the package a repo-relative file belongs to: its directory
// relative to the repository root ("." for the root).
func PackageKey(rel string) string {
	d := path.Dir(filepath.ToSlash(rel))
	if d == "" {
		return "."
	}
	return d
}
