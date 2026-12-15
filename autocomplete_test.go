package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCodeAutocompleteGoSnippetsAndIdentifiers(t *testing.T) {
	w := &workspace{}
	tab := w.NewTab()
	tab.Path = "service.go"
	tab.Name = "service.go"
	tab.Code.Buffer.Set("package main\n\nfunc calculateTotal(amount int) int {\n\treturn amount\n}\n\nfunc run() {\n\t\n}\n")
	applyTabLanguage(tab)

	e := &editorWindow{model: w}
	e.initSignals()
	e.configureTabEditor(tab)

	// 1. Buffer identifier completion ("calc" -> "calculateTotal")
	offset := tab.Code.Buffer.Offset(editor.Pos{Line: 7, Col: 1})
	tab.Code.Buffer.Edit(editor.Edit{Start: offset, End: offset, Text: "calc"})
	start, items := e.buildCompletions(tab, editor.CompletionRequest{Offset: offset + 4, Prefix: "calc"})
	if start != offset {
		t.Fatalf("start = %d, want %d", start, offset)
	}
	foundIdent := false
	for _, it := range items {
		if it.Label == "calculateTotal" {
			foundIdent = true
			break
		}
	}
	if !foundIdent {
		t.Fatalf("expected buffer identifier 'calculateTotal' in completions: %#v", items)
	}

	// 2. Go snippet completion ("iferr")
	_, snItems := e.buildCompletions(tab, editor.CompletionRequest{Offset: offset + 4, Prefix: "iferr"})
	foundSnippet := false
	for _, it := range snItems {
		if it.Label == "iferr" && it.Kind == editor.CompletionSnippet && it.Snippet != nil {
			foundSnippet = true
			break
		}
	}
	if !foundSnippet {
		t.Fatalf("expected Go 'iferr' snippet completion: %#v", snItems)
	}
}

func TestCodeAutocompleteUIAndSnippetExpansion(t *testing.T) {
	w := &workspace{}
	tab := w.NewTab()
	tab.Path = "main.go"
	tab.Name = "main.go"
	tab.Code.Buffer.Set("package main\n\nfunc demo() error {\n\t\n}\n")
	applyTabLanguage(tab)
	tab.Code.GoTo(editor.Pos{Line: 3, Col: 1})

	e := &editorWindow{model: w, sidebar: false}
	tt := ui.NewTester(e.view, 1000, 700)
	tt.Frame()

	// Type "iferr" -> completion popup opens -> press Tab to expand Go snippet!
	tt.Type("iferr")
	tt.Frame()
	if !tt.HasText("iferr") {
		t.Fatalf("expected completion popup with iferr, texts: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()

	got := tab.Code.Buffer.String()
	if !strings.Contains(got, "if err != nil") {
		t.Fatalf("expected expanded iferr snippet in buffer, got %q", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
}

func TestMarkdownSlashCommandsAndProseQuiet(t *testing.T) {
	w := &workspace{}
	tab := w.NewTab()
	tab.Path = "notes.md"
	tab.Name = "notes.md"
	tab.Code.Buffer.Set("# Notes\n\n")
	applyTabLanguage(tab)

	e := &editorWindow{model: w}
	e.initSignals()
	e.configureTabEditor(tab)

	// Plain prose typing in Markdown must NOT pop up code completions.
	off := tab.Code.Buffer.Len()
	tab.Code.Buffer.Edit(editor.Edit{Start: off, End: off, Text: "hello"})
	_, items := e.buildCompletions(tab, editor.CompletionRequest{Offset: tab.Code.Buffer.Len(), Prefix: "hello", Explicit: false})
	if len(items) != 0 {
		t.Fatalf("expected quiet prose typing in Markdown, got %#v", items)
	}

	// Typing "/ta" triggers Obsidian-style Markdown slash command "/table".
	tab.Code.Buffer.Set("# Notes\n\n/ta")
	start, slashItems := e.buildCompletions(tab, editor.CompletionRequest{Offset: tab.Code.Buffer.Len(), Prefix: "ta", Explicit: false})
	if start != len("# Notes\n\n") {
		t.Fatalf("slash start = %d, want %d", start, len("# Notes\n\n"))
	}
	if len(slashItems) != 1 || slashItems[0].Label != "/table" {
		t.Fatalf("expected /table slash completion, got %#v", slashItems)
	}
}

func TestSQLAndPythonCompletions(t *testing.T) {
	w := &workspace{}
	sqlTab := w.NewTab()
	sqlTab.Path = "query.sql"
	sqlTab.Name = "query.sql"
	sqlTab.Code.Buffer.Set("sel")
	applyTabLanguage(sqlTab)

	e := &editorWindow{model: w}
	e.initSignals()
	_, items := e.buildCompletions(sqlTab, editor.CompletionRequest{Offset: 3, Prefix: "sel"})
	hasSelect := false
	hasSelSnippet := false
	for _, it := range items {
		if it.Label == "SELECT" {
			hasSelect = true
		}
		if it.Label == "sel" && it.Snippet != nil {
			hasSelSnippet = true
		}
	}
	if !hasSelect || !hasSelSnippet {
		t.Fatalf("expected SQL SELECT keyword and sel snippet, got %#v", items)
	}
}
