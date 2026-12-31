package desktop

import (
	"path/filepath"
	"slices"
	"testing"

	"gitowl/internal/gittest"
)

func TestChangeMenuViewDiff(t *testing.T) {
	h := newHarness(t, 1280, 800)
	dir := h.Repo()
	gittest.Write(t, filepath.Join(dir, "a.txt"), "one\n")
	h.Commit(dir, "Initial")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "two\n")
	h.open(dir)

	if err := h.tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	menu := h.tt.Menu()
	if !slices.Contains(menu, "View Diff") {
		t.Fatalf("missing View Diff in %q", menu)
	}
	if err := h.tt.ChooseMenuItem("View Diff"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	if !h.u.lay.detail || h.u.wt.selected == nil || h.u.wt.selected.path != "a.txt" {
		t.Fatalf("View Diff did not select a.txt: detail=%v selected=%+v", h.u.lay.detail, h.u.wt.selected)
	}
}

func TestChangeMenuViewDiffLocalized(t *testing.T) {
	h := newHarness(t, 1280, 800)
	h.u.prefs.Language = "zh-Hans"
	dir := h.Repo()
	gittest.Write(t, filepath.Join(dir, "a.txt"), "one\n")
	h.Commit(dir, "Initial")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "two\n")
	h.open(dir)
	if err := h.tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	menu := h.tt.Menu()
	if !slices.Contains(menu, "查看差异") {
		t.Fatalf("missing 查看差异 in %q", menu)
	}
	if err := h.tt.ChooseMenuItem("查看差异"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	if h.u.wt.selected == nil || h.u.wt.selected.path != "a.txt" {
		t.Fatalf("查看差异 did not select a.txt: %+v", h.u.wt.selected)
	}
}
