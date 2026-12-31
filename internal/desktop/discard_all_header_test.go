package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/gittest"
	"gitowl/internal/workflow"
)

func TestDiscardAllHeaderButton(t *testing.T) {
	h := newHarness(t, 1280, 800)
	dir := h.Repo()
	gittest.Write(t, filepath.Join(dir, "a.txt"), "a\n")
	gittest.Write(t, filepath.Join(dir, "b.txt"), "b\n")
	h.Commit(dir, "Initial")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "a2\n")
	gittest.Write(t, filepath.Join(dir, "b.txt"), "b2\n")
	gittest.Write(t, filepath.Join(dir, "new.txt"), "new\n")
	h.open(dir)

	h.want("Discard All")
	h.wantTip("Discard All", h.u.t("discardUndo"))
	h.click("Discard All")
	if data, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(data) != "a\n" {
		t.Fatalf("a.txt %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "b.txt")); string(data) != "b\n" {
		t.Fatalf("b.txt %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "new.txt")); string(data) != "new\n" {
		t.Fatal("untracked file changed")
	}
	if !announced(h.tt, "Discarded unstaged changes") {
		t.Fatalf("no toast: %q", h.tt.Announcements())
	}
}

func TestDiscardAllHeaderInertWhileWriting(t *testing.T) {
	g := gittest.New(t)
	dir := g.Repo()
	gittest.Write(t, filepath.Join(dir, "a.txt"), "a\n")
	g.Commit(dir, "Initial")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "a2\n")
	q := &queued{}
	u := New(Options{Workflow: workflow.New(g.Runner), Preferred: []string{"en-US"}, Go: q.Go})
	tt := ui.NewTester(window(u), 1280, 800)
	u.OpenPath(dir)
	q.drain()
	tt.Frame()
	u.discard.busy = true
	tt.Frame()
	if !tt.HasText("Discard All") {
		t.Fatalf("Discard All missing in %q", tt.Texts())
	}
	if err := tt.Click("Discard All"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(data) != "a2\n" {
		t.Fatal("Discard All ran while writing")
	}
}

func TestDiscardAllHeaderLocalized(t *testing.T) {
	h := newHarness(t, 1280, 800)
	h.u.prefs.Language = "zh-Hans"
	dir := h.Repo()
	gittest.Write(t, filepath.Join(dir, "a.txt"), "a\n")
	h.Commit(dir, "Initial")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "a2\n")
	h.open(dir)
	h.want("全部丢弃")
	h.wantTip("全部丢弃", h.u.t("discardUndo"))
	h.click("全部丢弃")
	if data, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(data) != "a\n" {
		t.Fatalf("a.txt %q", data)
	}
}
