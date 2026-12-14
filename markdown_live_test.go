package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestObsidianLivePreviewAndImageClickToReveal(t *testing.T) {
	dir := t.TempDir()
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(assetsDir, "diagram.png")
	if err := os.WriteFile(imgPath, makeSamplePNG(t, 320, 200), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := inlineImgCache.preloadSync(imgPath)
	if err != nil {
		t.Fatal(err)
	}

	doc := strings.Join([]string{
		"# 项目周报",
		"",
		"- [ ] 完成导出功能",
		"![架构图](assets/diagram.png)",
		"",
		"| 模块 | 状态 |",
		"| --- | --- |",
		"| 编辑器 | 已完成 |",
		"",
		"最后一行光标停留处",
	}, "\n")

	w := &workspace{}
	tab := w.NewTab()
	tab.Path = filepath.Join(dir, "report.md")
	tab.Name = "report.md"
	tab.Code.Buffer.Set(doc)
	// Place caret on the last line so heading, checkbox, image, and table are all in Live Preview.
	tab.Code.GoTo(editor.Pos{Line: 9})

	e := &editorWindow{model: w, sidebar: false}
	tt := ui.NewTester(e.view, 1100, 820)
	tt.Frame()

	// Table block should render as native table.
	if !tt.HasText("模块") || !tt.HasText("已完成") {
		t.Fatalf("expected rendered Markdown table block, texts: %v", tt.Texts())
	}
	// Image footer metadata must be hidden until clicked.
	if tt.HasText("320×200") {
		t.Fatalf("image metadata should be hidden by default, texts: %v", tt.Texts())
	}
	// Clicking the task checkbox toggles "- [ ] " -> "- [x] " directly in the buffer.
	if err := tt.Click("未完成任务"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !strings.Contains(tab.Code.Buffer.String(), "- [x] 完成导出功能") {
		t.Fatalf("task checkbox click did not toggle markdown buffer: %q", tab.Code.Buffer.String())
	}

	// Clicking the inline image reveals its info & quick actions bar.
	if err := tt.Click("内联图片: 架构图"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("320×200") || !tt.HasText("放大") || !tt.HasText("裁剪") {
		t.Fatalf("expected click-revealed image toolbar, texts: %v", tt.Texts())
	}

	// Clicking "编辑源码" moves the caret onto line 3 and dismisses the floating bar.
	if err := tt.Click("编辑源码"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tab.Code.CursorPos().Line != 3 {
		t.Fatalf("expected caret on image source line 3, got %d", tab.Code.CursorPos().Line)
	}
	if tt.HasText("320×200") {
		t.Fatal("expected image toolbar to hide after entering source edit")
	}

	// Toggle Obsidian Live Preview off -> Source mode.
	if err := tt.Click("实时预览"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if e.livePreview.Peek() {
		t.Fatal("expected livePreview to toggle off")
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects detected: %v", se)
	}
}

func TestObsidianFormattingHelpers(t *testing.T) {
	w := &workspace{}
	tab := w.NewTab()
	tab.Code.Buffer.Set("hello world")
	e := &editorWindow{model: w}
	e.initSignals()

	tab.Code.Select(0, 5)
	e.wrapMarkdownSelection("**", "bold")
	if got := tab.Code.Buffer.String(); got != "**hello** world" {
		t.Fatalf("wrap bold got %q", got)
	}
	e.wrapMarkdownSelection("**", "bold")
	if got := tab.Code.Buffer.String(); got != "hello world" {
		t.Fatalf("unwrap bold got %q", got)
	}

	tab.Code.GoTo(editor.Pos{Line: 0})
	e.toggleMarkdownTaskLine()
	if got := tab.Code.Buffer.String(); got != "- [ ] hello world" {
		t.Fatalf("toggle task 1 got %q", got)
	}
	e.toggleMarkdownTaskLine()
	if got := tab.Code.Buffer.String(); got != "- [x] hello world" {
		t.Fatalf("toggle task 2 got %q", got)
	}
	e.toggleMarkdownTaskLine()
	if got := tab.Code.Buffer.String(); got != "hello world" {
		t.Fatalf("toggle task 3 got %q", got)
	}
}
