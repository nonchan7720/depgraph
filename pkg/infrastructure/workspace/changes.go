package workspace

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/nonchan7720/depgraph/pkg/domain/impact"
)

// ChangedLines returns what the working tree of root changed against base,
// relative to root: the new-side lines of each change of a tracked file (a
// deletion marks the line before it), and whole files for new, untracked,
// deleted and binary files. Ignored files are not listed. With base "", the
// change is against HEAD (what is not committed); otherwise against the
// commit where HEAD forked from base (what a pull request would show, plus
// what is not committed). Without commits, every file is new.
func ChangedLines(ctx context.Context, root, base string) ([]impact.Change, error) {
	from := "HEAD"
	if base != "" {
		b, err := gitLong(ctx, root, "merge-base", base, "HEAD")
		if err != nil {
			return nil, fmt.Errorf("base %s: %w", base, err)
		}
		from = strings.TrimSpace(string(b))
	} else if Head(ctx, root) == "" {
		b, err := gitLong(ctx, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
		if err != nil {
			return nil, err
		}
		return wholeFiles(paths(b, func(e string) string { return e })), nil
	}
	// --relative: paths relative to root, and only the files under it
	diff := []string{"diff", "--relative", "--no-renames", "--no-ext-diff", "--no-textconv", "--no-color"}
	b, err := gitLong(ctx, root, append(diff, "--name-only", "-z", from, "--")...)
	if err != nil {
		return nil, err
	}
	names := paths(b, func(e string) string { return e })
	b, err = gitLong(ctx, root, append(diff, "-U0", from, "--")...)
	if err != nil {
		return nil, err
	}
	hunks := parseHunks(string(b))
	b, err = gitLong(ctx, root, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	out := wholeFiles(paths(b, func(e string) string { return e }))
	for _, n := range names {
		out = append(out, impact.Change{File: n, Lines: hunks[n]}) // no hunks: deleted, binary
	}
	return impact.Merge(out), nil
}

func wholeFiles(files []string) []impact.Change {
	out := make([]impact.Change, 0, len(files))
	for _, f := range files {
		out = append(out, impact.Change{File: f})
	}
	return out
}

// parseHunks reads the new-side line ranges of a `git diff -U0` by file
// (the path after "+++ b/"; a deleted file has none).
func parseHunks(diff string) map[string][]impact.LineRange {
	out := map[string][]impact.LineRange{}
	file := ""
	for line := range strings.SplitSeq(diff, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			file = ""
		case strings.HasPrefix(line, "+++ "):
			file = ""
			name := strings.TrimPrefix(line, "+++ ")
			if strings.HasPrefix(name, `"`) { // a quoted path: C escapes
				if u, err := strconv.Unquote(name); err == nil {
					name = u
				}
			}
			if p, ok := strings.CutPrefix(name, "b/"); ok {
				file = p
			}
		case file != "" && strings.HasPrefix(line, "@@ "):
			if r, ok := newSide(line); ok {
				out[file] = append(out[file], r)
			}
		}
	}
	return out
}

// newSide reads "@@ -a[,b] +c[,d] @@": lines c to c+d-1, or line c (the
// line before a deletion; 1 at the top of the file) when d is 0.
func newSide(hunk string) (impact.LineRange, bool) {
	f := strings.Fields(hunk)
	if len(f) < 3 || !strings.HasPrefix(f[2], "+") {
		return impact.LineRange{}, false
	}
	start, count, ok := strings.Cut(f[2][1:], ",")
	c, err := strconv.Atoi(start)
	if err != nil {
		return impact.LineRange{}, false
	}
	d := 1
	if ok {
		if d, err = strconv.Atoi(count); err != nil {
			return impact.LineRange{}, false
		}
	}
	if d == 0 {
		return impact.LineRange{From: max(c, 1), To: max(c, 1)}, true
	}
	return impact.LineRange{From: c, To: c + d - 1}, true
}
