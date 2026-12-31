package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"gitowl/internal/gittest"
	"gitowl/internal/workflow"
)

func TestChangeMenuStageUnstage(t *testing.T) {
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
	if !slices.Contains(menu, "Stage file") || slices.Contains(menu, "Unstage file") {
		t.Fatalf("unstaged menu %q", menu)
	}
	if err := h.tt.ChooseMenuItem("Stage file"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	if got := h.Git(dir, "diff", "--cached", "--name-only"); got != "a.txt\n" {
		t.Fatalf("Stage file did not stage a.txt: %q", got)
	}

	if err := h.tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	menu = h.tt.Menu()
	if !slices.Contains(menu, "Unstage file") || slices.Contains(menu, "Stage file") {
		t.Fatalf("staged menu %q", menu)
	}
	if err := h.tt.ChooseMenuItem("Unstage file"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	if got := h.Git(dir, "diff", "--cached", "--name-only"); got != "" {
		t.Fatalf("Unstage file left staged changes: %q", got)
	}
}

func TestChangeMenuStageUnstageBusy(t *testing.T) {
	g := gittest.New(t)
	dir := g.Repo()
	gittest.Write(t, filepath.Join(dir, "a.txt"), "one\n")
	g.Commit(dir, "Initial")
	gittest.Write(t, filepath.Join(dir, "a.txt"), "two\n")
	q := &queued{}
	u := New(Options{Workflow: workflow.New(g.Runner), Preferred: []string{"en-US"}, Go: q.Go})
	tt := ui.NewTester(window(u), 1280, 800)
	u.OpenPath(dir)
	q.drain()
	u.discard.busy = true
	tt.Frame()
	q.drain()
	if err := tt.RightClick("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Stage file"); err == nil {
		t.Fatal("Stage file was enabled while writing")
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(data) != "two\n" {
		t.Fatal("file changed while writing")
	}
}
