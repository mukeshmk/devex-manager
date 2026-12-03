package wtapp

import (
	"strings"
	"testing"

	"github.com/mukeshmk/devex-manager/internal/gitwt/worktree"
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

// Review fix: "(still on origin)" only when the leftovers really are on the remote.
func TestModalPartlyMergedRemoteClaim(t *testing.T) {
	for name, s := range map[string]wt.Safety{
		"upstream gone": {Unpushed: 1, UpstreamGone: true, HasUpstream: true},
		"unpushed":      {Unpushed: 1, HasUpstream: true},
	} {
		m := model{w: 100, h: 30, confirm: &confirm{folder: "x", path: "/r/x", safety: s,
			leftover: []string{"abc1234 version bump"}, remote: "origin"}}
		m.cfg.BaseBranch = "main"
		if v := m.modal(); !strings.Contains(v, "1 commit(s) not in main") || strings.Contains(v, "still on origin") {
			t.Errorf("%s:\n%s", name, v)
		}
	}
}
