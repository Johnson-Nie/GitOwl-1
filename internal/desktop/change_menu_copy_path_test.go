package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gitowl/internal/gittest"
)

func TestChangeMenuCopyPath(t *testing.T) {
	h := newHarness(t, 1280, 800)
	dir := h.Repo()
	if err := os.MkdirAll(filepath.Join(dir, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "src", "f.txt")
	gittest.Write(t, p, "one\n")
	h.Commit(dir, "Initial")
	gittest.Write(t, p, "two\n")
	h.open(dir)

	if err := h.tt.RightClick("f.txt"); err != nil {
		t.Fatal(err)
	}
	menu := h.tt.Menu()
	if !slices.Contains(menu, "Copy Relative Path") || !slices.Contains(menu, "Copy File Name") {
		t.Fatalf("missing copy actions in %q", menu)
	}
	if err := h.tt.ChooseMenuItem("Copy Relative Path"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	h.tt.Frame()
	if got := h.tt.Clipboard(); got != "src/f.txt" {
		t.Fatalf("relative path clipboard %q", got)
	}

	if err := h.tt.RightClick("f.txt"); err != nil {
		t.Fatal(err)
	}
	if err := h.tt.ChooseMenuItem("Copy File Name"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	h.tt.Frame()
	if got := h.tt.Clipboard(); got != "f.txt" {
		t.Fatalf("file name clipboard %q", got)
	}
}

func TestChangeMenuCopyPathLocalized(t *testing.T) {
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
	if !slices.Contains(menu, "复制相对路径") || !slices.Contains(menu, "复制文件名") {
		t.Fatalf("missing copy actions in %q", menu)
	}
	if err := h.tt.ChooseMenuItem("复制相对路径"); err != nil {
		t.Fatalf("%v (%q)", err, h.tt.Menu())
	}
	h.tt.Frame()
	if got := h.tt.Clipboard(); got != "a.txt" {
		t.Fatalf("relative path clipboard %q", got)
	}
}
