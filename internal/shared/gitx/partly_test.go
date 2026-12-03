package gitx

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mukeshmk/devex-manager/internal/shared/testutil"
)

func TestPartlyMerged(t *testing.T) {
	f := testutil.NewRepo(t)
	f.MergeThenCommit(t, "done", "done", 0)
	f.MergeThenCommit(t, "late", "late", 1)
	open := f.AddWorktree(t, "open", "open")
	if _, err := Run(open, "commit", "-q", "--allow-empty", "-m", "wip"); err != nil {
		t.Fatal(err)
	}
	r, err := Open(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	m, err := r.PartlyMerged("main")
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 1 || len(m["late"]) != 1 || !strings.HasSuffix(m["late"][0], " version bump 1") {
		t.Errorf("PartlyMerged = %q, want only late with one 'version bump 1'", m)
	}
}

func TestPartlyMergedErrors(t *testing.T) {
	f := testutil.NewRepo(t)
	r, err := Open(f.Root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.PartlyMerged("nope"); err == nil {
		t.Error("missing base: want error")
	}
	lone := filepath.Join(f.Root, "lone")
	if _, err := Run(filepath.Join(f.Root, "main"), "worktree", "add", "-q", "--orphan", "-b", "lone", lone); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(lone, "commit", "-q", "--allow-empty", "-m", "orphan"); err != nil {
		t.Fatal(err)
	}
	if m, err := r.PartlyMerged("main"); err != nil || len(m) != 0 {
		t.Errorf("orphan: got %v, %v; want empty, nil", m, err)
	}
}
