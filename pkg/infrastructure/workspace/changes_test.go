package workspace

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nonchan7720/depgraph/pkg/domain/impact"
)

func lines(n int, prefix string) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		b.WriteString(prefix)
		b.WriteString(strings.Repeat("x", i))
		b.WriteString("\n")
	}
	return b.String()
}

// The changed lines of the working tree against a commit: modified lines,
// the place of deleted ones, whole files for new, untracked and deleted
// files; against a branch, from where HEAD forked from it.
func TestChangedLines(t *testing.T) {
	git := gitRunner(t)
	ctx := context.Background()
	root := realpath(t, t.TempDir())
	git(root, "init", "-q", "-b", "main")
	for rel, body := range map[string]string{
		"a.go": lines(10, "a"), "b.go": lines(10, "b"), "c.go": lines(10, "c"), "sub/d.go": lines(3, "d"), "sub/e.go": lines(3, "e"),
		"img.png": "\x89PNG\x00\x01", "keep.go": lines(2, "k"),
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(root, rel), body)
	}
	write(t, filepath.Join(root, ".gitignore"), "*.log\n")
	git(root, "add", ".")
	git(root, "commit", "-qm", "one")

	// a commit on a branch: lines 2-3 of b.go
	git(root, "checkout", "-q", "-b", "feature")
	b := strings.Split(lines(10, "b"), "\n")
	b[1], b[2] = "B2", "B3"
	write(t, filepath.Join(root, "b.go"), strings.Join(b, "\n"))
	git(root, "commit", "-qam", "two")
	// main moves on: not part of the feature's changes
	git(root, "checkout", "-q", "main")
	write(t, filepath.Join(root, "keep.go"), "changed on main\n")
	git(root, "commit", "-qam", "main moves")
	git(root, "checkout", "-q", "feature")

	// the working tree: line 3 of a.go, lines 5-6 of c.go deleted, sub/d.go
	// deleted, a new file, an ignored file, a binary change
	a := strings.Split(lines(10, "a"), "\n")
	a[2] = "A3"
	write(t, filepath.Join(root, "a.go"), strings.Join(a, "\n"))
	c := strings.Split(lines(10, "c"), "\n")
	write(t, filepath.Join(root, "c.go"), strings.Join(append(c[:4:4], c[6:]...), "\n"))
	if err := os.Remove(filepath.Join(root, "sub", "d.go")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "new.go"), "package x\n")
	write(t, filepath.Join(root, "debug.log"), "ignored\n")
	write(t, filepath.Join(root, "img.png"), "\x89PNG\x00\x02")

	got, err := ChangedLines(ctx, root, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []impact.Change{
		{File: "a.go", Lines: []impact.LineRange{{From: 3, To: 3}}},
		{File: "c.go", Lines: []impact.LineRange{{From: 4, To: 4}}},
		{File: "img.png"},
		{File: "new.go"},
		{File: "sub/d.go"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("against HEAD = %+v\nwant %+v", got, want)
	}

	got, err = ChangedLines(ctx, root, "main")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want[:1:1], append([]impact.Change{{File: "b.go", Lines: []impact.LineRange{{From: 2, To: 3}}}}, want[1:]...)...)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("against main = %+v\nwant %+v", got, want)
	}

	// a root below the top of the working tree: its files, relative to it
	got, err = ChangedLines(ctx, filepath.Join(root, "sub"), "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []impact.Change{{File: "d.go"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("below the top = %+v, want %+v", got, want)
	}

	if _, err := ChangedLines(ctx, root, "no-such-branch"); err == nil {
		t.Error("unknown base accepted")
	}
}

// Without a commit every file is new.
func TestChangedLinesWithoutCommits(t *testing.T) {
	git := gitRunner(t)
	root := realpath(t, t.TempDir())
	git(root, "init", "-q")
	write(t, filepath.Join(root, "a.go"), "package a\n")
	got, err := ChangedLines(context.Background(), root, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []impact.Change{{File: "a.go"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseHunks(t *testing.T) {
	diff := "diff --git a/x.go b/x.go\nindex 1..2 100644\n--- a/x.go\n+++ b/x.go\n" +
		"@@ -3 +3 @@ func f() {\n-a\n+b\n@@ -10,0 +11,2 @@\n+c\n+d\n@@ -20,2 +21,0 @@\n-e\n-f\n" +
		"diff --git \"a/q\\tt.go\" \"b/q\\tt.go\"\n--- \"a/q\\tt.go\"\n+++ \"b/q\\tt.go\"\n@@ -1 +1 @@\n-x\n+y\n" +
		"diff --git a/gone.go b/gone.go\ndeleted file mode 100644\n--- a/gone.go\n+++ /dev/null\n@@ -1 +0,0 @@\n-x\n" +
		"diff --git \"a/\\346\\227\\245.go\" \"b/\\346\\227\\245.go\"\n+++ \"b/\\346\\227\\245.go\"\n@@ -2 +2 @@\n-x\n+y\n" +
		"diff --git a/top.go b/top.go\n--- a/top.go\n+++ b/top.go\n@@ -1,2 +0,0 @@\n-x\n-y\n"
	got := parseHunks(diff)
	want := map[string][]impact.LineRange{
		"x.go":    {{From: 3, To: 3}, {From: 11, To: 12}, {From: 21, To: 21}},
		"q\tt.go": {{From: 1, To: 1}},
		"top.go":  {{From: 1, To: 1}},
		"日.go":    {{From: 2, To: 2}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("hunks = %+v, want %+v", got, want)
	}
}
