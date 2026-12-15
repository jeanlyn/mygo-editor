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
	if !tt.HasText("拖拽框选截图区域") {
		t.Fatalf("expected onboarding hint before drag, texts: %v", tt.Texts())
	}
	if tt.HasText("完成") {
		t.Fatal("toolbar should not show before dragging a selection")
	}

	// Drag a 400x200 selection directly over the 800x400 desktop canvas.
	tt.Drag(ui.Point{X: 200, Y: 100}, ui.Point{X: 600, Y: 300})
	tt.Frame()

	if !tt.HasText("400 × 200") || !tt.HasText("完成") || !tt.HasText("红框") {
		t.Fatalf("expected pixel badge and floating WeChat-style toolbar after drag, texts: %v", tt.Texts())
	}

	// Switch to red box annotation mode, draw one, then undo.
	if err := tt.Click("红框"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Drag(ui.Point{X: 240, Y: 140}, ui.Point{X: 380, Y: 220})
	tt.Frame()
	if len(sess.Boxes) != 1 {
		t.Fatalf("expected 1 red annotation box, got %d", len(sess.Boxes))
	}
	if err := tt.Click("撤销红框"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(sess.Boxes) != 0 {
		t.Fatalf("expected 0 boxes after undo, got %d", len(sess.Boxes))
	}

	// Confirm insert -> cropped PNG should be 400x200.
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(inserted) == 0 {
		t.Fatal("expected OnInsert callback with cropped PNG bytes")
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
