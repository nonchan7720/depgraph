package rules

import (
	"context"
	"fmt"

	"github.com/nonchan7720/depgraph/pkg/domain/graph"
	"github.com/nonchan7720/depgraph/pkg/domain/impact"
	"github.com/nonchan7720/depgraph/pkg/domain/rules"
)

// Impact returns the read side of the linked graph that impact.Analyze
// walks. It reads the graph as the last Evaluate linked it: evaluate first.
func (r *Repository) Impact() impact.Graph { return impactGraph{r} }

// impactGraph answers impact.Graph with Cypher over the linked graph:
//
//	(File)-[:USES_FILE]->(File)          a file uses another (unused.go)
//	(Package)-[:CONTAINS]->(File)        the files of a Go package depend on each other
//	(Function)-[:CALLS]->(Function)      the call graph (callgraph.go)
//	(File)-[:DECLARES]->(Symbol)         what a file declares
type impactGraph struct{ r *Repository }

// isTest is the Cypher expression for "file f is test code": the resolver
// made it an entry point as a test file (test directories, specs), or its
// name says so.
const isTest = `(coalesce(f.entry, '') = 'test file' OR f.path =~ $test)`

func (g impactGraph) Files(ctx context.Context, paths []string) ([]impact.FileNode, error) {
	uses, err := g.uses(ctx, `MATCH (f:File {project: $project}) WHERE f.path IN $paths
		RETURN f.path AS path, `+isTest+` AS test, null AS to`, paths)
	if err != nil {
		return nil, fmt.Errorf("files: %w", err)
	}
	out := make([]impact.FileNode, 0, len(uses))
	for _, u := range uses {
		out = append(out, u.From)
	}
	return out, nil
}

func (g impactGraph) Users(ctx context.Context, paths []string) ([]impact.FileUse, error) {
	// a Go package is compiled and tested as one: its files depend on each
	// other (the usage names only what is exported of the own package)
	uses, err := g.uses(ctx, `CALL {
			MATCH (f:File {project: $project})-[:USES_FILE]->(t:File {project: $project})
			WHERE t.path IN $paths AND f <> t
			RETURN f, t
			UNION
			MATCH (p:Package {project: $project})-[:CONTAINS]->(t:File {language: 'go'})
			WHERE t.path IN $paths
			MATCH (p)-[:CONTAINS]->(f:File {language: 'go'}) WHERE f <> t
			RETURN f, t
		}
		RETURN DISTINCT f.path AS path, `+isTest+` AS test, t.path AS to`, paths)
	if err != nil {
		return nil, fmt.Errorf("users: %w", err)
	}
	return uses, nil
}

// uses runs a query of files f (path, test) and what each uses (to).
func (g impactGraph) uses(ctx context.Context, cypher string, paths []string) ([]impact.FileUse, error) {
	rows, err := g.r.query(ctx, cypher, nil, map[string]any{"paths": paths, "test": rules.TestFileRegex})
	if err != nil {
		return nil, err
	}
	out := make([]impact.FileUse, 0, len(rows))
	for _, row := range rows {
		out = append(out, impact.FileUse{From: impact.FileNode{Path: str(row["path"]), Test: row["test"] == true}, To: str(row["to"])})
	}
	return out, nil
}

func (g impactGraph) Declarations(ctx context.Context, paths []string) ([]impact.Declaration, error) {
	rows, err := g.r.query(ctx, `
		MATCH (f:File {project: $project})-[:DECLARES]->(s:Symbol) WHERE f.path IN $paths
		RETURN f.path AS file, f.language AS lang, s.name AS name, s.kind AS kind, s.receiver AS receiver,
		       s.line AS line, s.endLine AS endLine
	`, nil, map[string]any{"paths": paths})
	if err != nil {
		return nil, fmt.Errorf("symbols: %w", err)
	}
	out := make([]impact.Declaration, 0, len(rows))
	for _, row := range rows {
		name := str(row["name"])
		// a Go method is called as T.M (callgraph.go names it so)
		if recv := str(row["receiver"]); recv != "" && str(row["lang"]) == string(graph.Go) {
			name = recv + "." + name
		}
		out = append(out, impact.Declaration{File: str(row["file"]), Name: name, Kind: str(row["kind"]),
			Line: toInt(row["line"]), EndLine: toInt(row["endLine"])})
	}
	return out, nil
}

func (g impactGraph) Callers(ctx context.Context, paths []string) ([]impact.CallEdge, error) {
	rows, err := g.r.query(ctx, `
		MATCH (c:Function {project: $project})-[:CALLS]->(t:Function {project: $project})
		WHERE t.file IN $paths
		RETURN c.file AS file, c.name AS name, c.line AS line, t.file AS toFile, t.name AS toName
	`, nil, map[string]any{"paths": paths})
	if err != nil {
		return nil, fmt.Errorf("callers: %w", err)
	}
	out := make([]impact.CallEdge, 0, len(rows))
	for _, row := range rows {
		out = append(out, impact.CallEdge{
			Caller: impact.Function{File: str(row["file"]), Name: str(row["name"]), Line: toInt(row["line"])},
			Callee: impact.Function{File: str(row["toFile"]), Name: str(row["toName"])},
		})
	}
	return out, nil
}
