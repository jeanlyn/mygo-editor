package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRenderScreenshotCropAndAnnotate(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 400, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 400; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 30, G: 40, B: 50, A: 255})
		}
	}

	crop := shotRect{X0: 0.25, Y0: 0.20, X1: 0.75, Y1: 0.80} // 200x180
	box := shotRect{X0: 0.30, Y0: 0.30, X1: 0.60, Y1: 0.60}  // inside crop

	outBytes, bounds, err := renderScreenshotOutput(src, &crop, []shotRect{box})
	if err != nil {
		t.Fatal(err)
	}
	if bounds.Dx() != 200 || bounds.Dy() != 180 {
		t.Fatalf("cropped bounds = %dx%d, want 200x180", bounds.Dx(), bounds.Dy())
	}

	decoded, err := png.Decode(bytes.NewReader(outBytes))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 200 || decoded.Bounds().Dy() != 180 {
		t.Fatalf("decoded png size = %dx%d, want 200x180", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}

	// Verify that red highlight pixels exist along the annotated rectangle border
	// (box starts at 0.30*400=120, 0.30*300=90 -> relative to crop (100,60) that's (20,30)).
	c := color.NRGBAModel.Convert(decoded.At(25, 31)).(color.NRGBA)
	if c.R < 200 || c.G > 100 || c.B > 100 {
		t.Fatalf("expected red annotation border pixel at (25,31), got %+v", c)
	}
}

func TestScreenshotStudioCropAndInsertFlow(t *testing.T) {
	dir := t.TempDir()
	w := &workspace{}
	tab := w.NewTab()
	tab.Path = filepath.Join(dir, "notes.md")
	tab.Name = "notes.md"

	e := &editorWindow{model: w, sidebar: false}
	tt := ui.NewTester(e.view, 1100, 760)
	tt.Frame()

	pngBytes := makeSamplePNG(t, 400, 300)
	sess, err := newScreenshotSession(pngBytes, CaptureFullScreen)
	if err != nil {
		t.Fatal(err)
	}
	e.openScreenshotStudio(sess)
	tt.Frame()

	if !tt.HasText("截图工作台") || !tt.HasText("输出: 400 × 300 px") {
		t.Fatalf("screenshot studio not rendered: %v", tt.Texts())
	}

	// Drag a crop rectangle inside the canvas.
	canvasRect, ok := tt.Find("截图画布")
	if !ok {
		t.Fatal("canvas not found")
	}
	from := ui.Point{X: canvasRect.X + canvasRect.W*0.30, Y: canvasRect.Y + canvasRect.H*0.25}
	to := ui.Point{X: canvasRect.X + canvasRect.W*0.70, Y: canvasRect.Y + canvasRect.H*0.75}
	tt.Drag(from, to)
	tt.Frame()

	if sess.Crop == nil || !sess.Crop.valid() {
		t.Fatal("expected valid crop after dragging on canvas")
	}
	if !tt.HasText("裁剪输出:") {
		t.Fatalf("expected cropped size label, texts: %v", tt.Texts())
	}

	// Switch to red highlight box mode, draw one, then undo it.
	if err := tt.Click("红框标注"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Drag(from, to)
	tt.Frame()
	if len(sess.Boxes) != 1 {
		t.Fatalf("expected 1 annotation box, got %d", len(sess.Boxes))
	}
	if err := tt.Click("撤销标注"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(sess.Boxes) != 0 {
		t.Fatalf("expected 0 annotation boxes after undo, got %d", len(sess.Boxes))
	}

	// Insert cropped screenshot into document.
	if err := tt.Click("插入到文档"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if e.shotStudioOpen.Peek() {
		t.Fatal("studio should close after inserting")
	}
	bufText := tab.Code.Buffer.String()
	if !strings.Contains(bufText, "![截图](assets/screenshot-") {
		t.Fatalf("expected inserted screenshot markdown link, got %q", bufText)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects detected: %v", se)
	}
}

func TestFullScreenSnipOverlayWeChatFlow(t *testing.T) {
	pngBytes := makeSamplePNG(t, 800, 400)
	sess, err := newScreenshotSession(pngBytes, CaptureRegion)
	if err != nil {
		t.Fatal(err)
	}
	var inserted []byte
	canceled := false
	tt := ui.NewTester(func() {
		snipOverlayView(sess, snipOverlayCallbacks{
			OnInsert: func(b []byte) { inserted = b },
			OnCancel: func() { canceled = true },
		})
	}, 800, 400)
	tt.Frame()

	// Hint pill shows before selection; floating toolbar is hidden.
	if !tt.HasText("拖拽框选区域") {
		t.Fatalf("expected onboarding hint before drag, texts: %v", tt.Texts())
	}
	if tt.HasText("完成") {
		t.Fatal("toolbar should not show before dragging a selection")
	}
	if shouldHideWindowForCapture(CaptureRegion) {
		t.Fatal("CaptureRegion must NOT hide SnapNote by default")
	}
	if !shouldHideWindowForCapture(CaptureRegionHide) {
		t.Fatal("CaptureRegionHide must hide SnapNote")
	}

	// Drag a 400x200 selection directly over the 800x400 desktop canvas.
	tt.Drag(ui.Point{X: 200, Y: 100}, ui.Point{X: 600, Y: 300})
	tt.Frame()

	if !tt.HasText("400 × 200") || !tt.HasText("完成") || !tt.HasText("红框") || !tt.HasText("线条") || !tt.HasText("画笔") || !tt.HasText("文字") {
		t.Fatalf("expected pixel badge and full annotation toolbar after drag, texts: %v", tt.Texts())
	}

	// After selecting a region, active tool MUST default to Red Box: dragging immediately adds an annRect!
	tt.Drag(ui.Point{X: 230, Y: 120}, ui.Point{X: 350, Y: 200})
	tt.Frame()
	if len(sess.Annotations) != 1 || sess.Annotations[0].Kind != annRect {
		t.Fatalf("expected default tool after crop to be Red Box (annRect), got %#v", sess.Annotations)
	}

	// Line tool
	if err := tt.Click("线条"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Drag(ui.Point{X: 240, Y: 210}, ui.Point{X: 460, Y: 260})
	tt.Frame()
	if len(sess.Annotations) != 2 || sess.Annotations[1].Kind != annLine {
		t.Fatalf("expected annLine annotation, got %#v", sess.Annotations)
	}

	// Arrow tool
	if err := tt.Click("箭头"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Drag(ui.Point{X: 380, Y: 130}, ui.Point{X: 520, Y: 190})
	tt.Frame()
	if len(sess.Annotations) != 3 || sess.Annotations[2].Kind != annArrow {
		t.Fatalf("expected annArrow annotation, got %#v", sess.Annotations)
	}

	// Freehand pen tool
	if err := tt.Click("画笔"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Drag(ui.Point{X: 260, Y: 150}, ui.Point{X: 310, Y: 230})
	tt.Frame()
	if len(sess.Annotations) != 4 || sess.Annotations[3].Kind != annFreehand || len(sess.Annotations[3].Points) < 2 {
		t.Fatalf("expected annFreehand annotation, got %#v", sess.Annotations)
	}

	// Text annotation tool (Chinese text!)
	if err := tt.Click("文字"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: 280, Y: 160})
	tt.Frame()
	tt.Type("重点标记")
	tt.Frame()
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(sess.Annotations) != 5 || sess.Annotations[4].Kind != annText || sess.Annotations[4].Text != "重点标记" {
		t.Fatalf("expected committed Chinese text annotation, got %#v", sess.Annotations)
	}

	// Undo removes the last annotation cleanly.
	if err := tt.Click("撤销标注"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(sess.Annotations) != 4 {
		t.Fatalf("expected 4 annotations after undo, got %d", len(sess.Annotations))
	}

	// Switch back to Red Box and verify double-clicking inside selection saves immediately!
	if err := tt.Click("红框"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickCount(ui.Point{X: 400, Y: 200}, 1)
	tt.ClickCount(ui.Point{X: 400, Y: 200}, 2)
	tt.Frame()
	if len(inserted) == 0 {
		t.Fatal("expected double-click inside selection to trigger OnInsert immediately")
	}
	decoded, err := png.Decode(bytes.NewReader(inserted))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 400 || decoded.Bounds().Dy() != 200 {
		t.Fatalf("cropped PNG size = %dx%d, want 400x200", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}

	// Right-click once clears selection; right-click again cancels overlay.
	tt.RightClickAt(ui.Point{X: 50, Y: 50})
	tt.Frame()
	if canceled || sess.Crop != nil {
		t.Fatalf("first right-click should clear selection without canceling (canceled=%v crop=%v)", canceled, sess.Crop)
	}
	tt.RightClickAt(ui.Point{X: 50, Y: 50})
	tt.Frame()
	if !canceled {
		t.Fatal("second right-click should cancel overlay")
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects detected: %v", se)
	}
}

func TestRenderAllAnnotationTypesToPNG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 500, 320))
	for y := 0; y < 320; y++ {
		for x := 0; x < 500; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 25, G: 30, B: 40, A: 255})
		}
	}
	anns := []shotAnnotation{
		{Kind: annRect, Rect: shotRect{X0: 0.1, Y0: 0.1, X1: 0.4, Y1: 0.4}, Color: shotPalette[0].Color},
		{Kind: annLine, Rect: shotRect{X0: 0.1, Y0: 0.6, X1: 0.8, Y1: 0.6}, Color: shotPalette[1].Color},
		{Kind: annArrow, Rect: shotRect{X0: 0.5, Y0: 0.2, X1: 0.85, Y1: 0.45}, Color: shotPalette[2].Color},
		{Kind: annFreehand, Points: []shotPoint{{0.15, 0.75}, {0.3, 0.85}, {0.45, 0.72}}, Color: shotPalette[3].Color},
		{Kind: annText, Rect: shotRect{X0: 0.5, Y0: 0.7}, Text: "中文标注 OK", Color: shotPalette[0].Color},
	}
	outBytes, bounds, err := renderScreenshotWithAnnotations(src, nil, anns)
	if err != nil {
		t.Fatal(err)
	}
	if bounds.Dx() != 500 || bounds.Dy() != 320 {
		t.Fatalf("unexpected bounds %v", bounds)
	}
	decoded, err := png.Decode(bytes.NewReader(outBytes))
	if err != nil {
		t.Fatal(err)
	}
	// Verify yellow horizontal line pixel at (250, 192) -> y=0.6*320=192
	c := color.NRGBAModel.Convert(decoded.At(250, 192)).(color.NRGBA)
	if c.R < 200 || c.G < 120 {
		t.Fatalf("expected yellow line pixel at (250,192), got %+v", c)
	}
}
