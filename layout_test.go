package main

import (
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceLayoutAndTreeAlignment(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.go", "a_very_long_filename.go"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("package sample\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	tree, err := NewProjectTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree.BeginLoad(tree.Root)
	children, cut, err := ReadTreeDirectory(dir, 1000)
	tree.ApplyLoad(tree.Root, children, cut, err)
	w := &workspace{}
	one := w.NewTab()
	one.Name = "first-tab"
	two := w.NewTab()
	two.Name = "second-tab"
	e := &editorWindow{model: w, sidebar: true, project: tree}
	tt := ui.NewTester(e.view, 1220, 820)
	tt.Frame()
	first, ok := tt.Find("a.go")
	if !ok {
		t.Fatal("short file not visible")
	}
	longer, ok := tt.Find("a_very_long_filename.go")
	if !ok {
		t.Fatal("long file not visible")
	}
	folder, ok := tt.Find("sub")
	if !ok {
		t.Fatal("folder not visible")
	}
	if first.X != longer.X || first.X != folder.X {
		t.Fatalf("same-level labels misaligned: %.2f %.2f %.2f", first.X, longer.X, folder.X)
	}
	if !tt.HasText("first-tab") || !tt.HasText("second-tab") {
		t.Fatal("tabs not rendered")
	}
	if err := tt.Click("first-tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if w.ActiveID != one.ID {
		t.Fatal("click did not activate first tab")
	}
	if err := tt.Click("second-tab"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if w.ActiveID != two.ID {
		t.Fatal("click did not activate second tab")
	}
	if err := tt.Click("项目"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if e.sidebar {
		t.Fatal("sidebar did not collapse")
	}
	// Toggle theme and font size via UI buttons
	if err := tt.Click("切换主题"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if e.darkMode.Peek() {
		t.Fatal("theme did not switch to light")
	}
	if err := tt.Click("放大字号"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if e.fontSize.Peek() != 15 {
		t.Fatalf("fontSize = %.0f, want 15", e.fontSize.Peek())
	}
	// Verify zero untracked signal reads and zero static effects in MyGo 1.0 UI
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects detected: %v", se)
	}
}

func TestTreeFilterAndHiddenToggle(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"alpha.go", "beta.md", ".env"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("ok\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	tree, err := NewProjectTree(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree.BeginLoad(tree.Root)
	children, cut, err := ReadTreeDirectory(dir, 1000)
	tree.ApplyLoad(tree.Root, children, cut, err)

	rows := tree.VisibleRowsFiltered("", false)
	for _, r := range rows {
		if r.Node.Name == ".env" {
			t.Fatal("hidden file leaked when showHidden=false")
		}
	}
	rows = tree.VisibleRowsFiltered("beta", true)
	if len(rows) != 2 || rows[1].Node.Name != "beta.md" {
		t.Fatalf("unexpected filtered rows: %#v", rows)
	}
}
