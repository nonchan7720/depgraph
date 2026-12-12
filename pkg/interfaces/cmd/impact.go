package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/nonchan7720/depgraph/pkg/domain/impact"
	"github.com/nonchan7720/depgraph/pkg/infrastructure/neo4jprovider"
	rulesrepo "github.com/nonchan7720/depgraph/pkg/infrastructure/repository/rules"
	"github.com/nonchan7720/depgraph/pkg/infrastructure/workspace"
)

func newImpactCommand(o *options) *cobra.Command {
	var (
		base         string
		depth, limit int
		asJSON       bool
	)
	c := &cobra.Command{
		Use:   "impact [file[:line[-line]]...]",
		Short: "What a change reaches: changed declarations, their callers, dependent files and the tests to run",
		Long: `Report the blast radius of a change in the graph of the root's project:
the declarations the changed lines touch, the functions of other files that
call them, the files that depend on the changed files (up to --depth hops)
and the test files that reach them as closely (the tests to run). A Go file
depends on every file of the packages it imports: the package is the unit.

The changes are the arguments (root-relative paths, optionally with a line
or a range: a.go:12, a.go:12-30), else what git shows: the working tree
against HEAD, or with --base the changes since HEAD forked from that
branch (what a pull request shows) plus what is not committed.

The changed files are applied to the graph first, as the gate does, so the
report matches the files on disk. The project must have been scanned (scan or
watch); without a running Neo4j, one is started only with --persist /
store.persist.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if len(args) > 0 && base != "" {
				return errors.New("give either files or --base, not both")
			}
			changes, err := impactChanges(cmd, o.root, args, base)
			if err != nil {
				return err
			}
			if len(changes) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "no changes")
				return err
			}
			// the store's progress on stderr; the rules' findings are not this report
			st, _, release, err := openStore(ctx, o, neo4jprovider.StartIfPersistent, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			defer release(ctx)
			a, err := buildApp(ctx, st, o, nil, io.Discard)
			if err != nil {
				return err
			}
			defer a.resolver.Close()
			if a.project.LastScanAt.IsZero() {
				return fmt.Errorf("project %s is not scanned: run depgraph scan or watch for %s first", a.project.Key, o.root)
			}
			files := make([]string, 0, len(changes))
			for _, ch := range changes {
				files = append(files, ch.File)
			}
			evaluated, err := a.apply(ctx, files)
			if err != nil {
				return err
			}
			if !evaluated { // the linked graph is brought up to date by evaluating
				if err := a.svc.Evaluate(ctx); err != nil {
					return err
				}
			}
			g := rulesrepo.New(st, a.project.Key).WithRoot(o.root).Impact()
			r, err := impact.Analyze(ctx, g, impact.Query{Changes: changes, Depth: depth, Limit: limit})
			if err != nil {
				return err
			}
			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(r)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), r.Text())
			return err
		},
	}
	addNeo4jFlags(c.Flags(), o)
	addPersistFlag(c.Flags(), o)
	c.Flags().StringVar(&base, "base", "", "compare with where HEAD forked from this branch or commit (default: the working tree against HEAD)")
	c.Flags().IntVar(&depth, "depth", impact.DefaultDepth, "list the files and tests that reach the changed files in up to this many hops")
	c.Flags().IntVar(&limit, "limit", impact.DefaultLimit, "entries per list (the totals are always given)")
	c.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	return c
}

// gitChanges are the changes git shows in root against base (see
// workspace.ChangedLines).
func gitChanges(ctx context.Context, root, base string) ([]impact.Change, error) {
	if workspace.Locate(ctx, root).Top == "" {
		return nil, fmt.Errorf("%s is not in a git working tree: name the changed files", root)
	}
	return workspace.ChangedLines(ctx, root, base)
}

// impactChanges are the changes of the arguments (root-relative or
// absolute paths, with optional lines), else of git.
func impactChanges(cmd *cobra.Command, root string, args []string, base string) ([]impact.Change, error) {
	if len(args) == 0 {
		return gitChanges(cmd.Context(), root, base)
	}
	var out []impact.Change
	for _, arg := range args {
		if filepath.IsAbs(arg) {
			rel, err := filepath.Rel(root, arg)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", arg, err)
			}
			arg = rel
		}
		c, err := impact.ParseChange(arg)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return impact.Merge(out), nil
}
