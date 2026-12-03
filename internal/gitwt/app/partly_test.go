package wtapp

import (
	"strings"
	"testing"

	"github.com/mukeshmk/devex-manager/internal/shared/gitx"
)

func TestPartlyMergedRowAndDetail(t *testing.T) {
	f, m := start(t)
	f.MergeThenCommit(t, "late", "late", 7)
	v := resize(press(m, "r", "/", "late", "enter"), 160, 40).View() // the list panel truncates the label at 100 cols
	hasAll(t, v, "merged +7", "yes, but 7 commit(s) not in main", "version bump 7", "version bump 3", "…and 2 more")
	if strings.Contains(v, "version bump 2") {
		t.Errorf("detail should cap at 5 commits:\n%s", v)
	}
}

func TestDeleteModalPartlyMerged(t *testing.T) {
	f, m := start(t)
	late := f.MergeThenCommit(t, "late", "late", 1)
	if _, err := gitx.Run(late, "push", "-q", "-u", "origin", "late"); err != nil {
		t.Fatal(err)
	}
	v := press(m, "r", "/", "late", "enter", "d").View()
	hasAll(t, v, "1 commit(s) not in main (still on origin)", "y confirm")
}
