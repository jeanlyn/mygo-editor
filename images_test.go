package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func makeSamplePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8((x * 3) % 255), G: uint8((y * 5) % 255), B: 180, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractImageRefs(t *testing.T) {
	src := strings.Join([]string{
		"# Notes",
		"![arch](assets/arch.png)",
		"![with space](<assets/my shot.png> \"title\")",
		"<img src=\"shots/demo.jpg\" width=\"200\" />",
		"```md",
		"![ignored](inside/code.png)",
		"```",
		"![remote](https://example.com/a.png)",
	}, "\n")
	buf := editor.NewBuffer(src)
	refs := extractImageRefs(buf)
	if len(refs) != 4 {
		t.Fatalf("got %d refs, want 4: %#v", len(refs), refs)
	}
	if refs[0].Line != 1 || refs[0].Alt != "arch" || refs[0].RawSrc != "assets/arch.png" {
		t.Fatalf("unexpected ref[0]: %#v", refs[0])
	}
	if refs[1].Line != 2 || refs[1].RawSrc != "assets/my shot.png" {
		t.Fatalf("unexpected ref[1]: %#v", refs[1])
	}
	if refs[2].Line != 3 || refs[2].RawSrc != "shots/demo.jpg" {
		t.Fatalf("unexpected ref[2]: %#v", refs[2])
	}
	if !isRemoteImageURL(refs[3].RawSrc) {
		t.Fatalf("expected remote URL for ref[3]: %#v", refs[3])
	}
}

func TestFormatAndResolveImageLink(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "doc.md")
	imgDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(imgDir, "demo shot.png")
	if err := os.WriteFile(imgPath, makeSamplePNG(t, 40, 30), 0o644); err != nil {
		t.Fatal(err)
	}

	link := formatImageLink("示例图", imgPath, docPath, "")
	if link != "![示例图](<assets/demo shot.png>)" {
		t.Fatalf("unexpected formatted link: %q", link)
	}
	resolved, ok := resolveImagePath("assets/demo shot.png", docPath, "")
	if !ok {
		t.Fatal("failed to resolve relative image path")
	}
	wantCanon, _ := canonicalPath(imgPath)
	if resolved != wantCanon {
		t.Fatalf("resolved %q != want %q", resolved, wantCanon)
	}
}

func TestSaveImageAssetAndOpenImageTab(t *testing.T) {
	dir := t.TempDir()
	assetDir := filepath.Join(dir, "assets")
	pngData := makeSamplePNG(t, 120, 80)
	saved, err := saveImageAsset(assetDir, "img", pngData, ".png")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := readImageFile(saved)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Width != 120 || loaded.Height != 80 || loaded.Format != "PNG" {
		t.Fatalf("unexpected loaded image metadata: %dx%d %s", loaded.Width, loaded.Height, loaded.Format)
	}

	w := &workspace{}
	noteTab := w.NewTab()
	noteTab.Path = filepath.Join(dir, "README.md")
	noteTab.Name = "README.md"
	imgTab := w.ApplyOpenImage(loaded)
	if imgTab.Kind != tabKindImage || w.Active() != imgTab {
		t.Fatal("image tab not active")
	}

	e := &editorWindow{model: w, sidebar: false}
	tt := ui.NewTester(e.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("PNG") || !tt.HasText("120 × 80") {
		t.Fatalf("image tab metadata missing from view: %v", tt.Texts())
	}

	// Click "插入到文档" from the image viewer tab -> switches back to README.md and inserts inline block!
	if err := tt.Click("插入到文档"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if w.Active() != noteTab {
		t.Fatal("expected switch back to text tab after inserting image")
	}
	if !strings.Contains(noteTab.Code.Buffer.String(), "assets/") {
		t.Fatalf("expected relative assets link in buffer, got %q", noteTab.Code.Buffer.String())
	}
	// By default, image info bar (120×80) stays hidden for an uncluttered canvas.
	if tt.HasText("120×80") {
		t.Fatalf("image info footer should be hidden until clicked, texts: %v", tt.Texts())
	}
	// Clicking the inline image reveals its dimensions and quick action bar.
	imgLabel := "内联图片: " + strings.TrimSuffix(filepath.Base(saved), filepath.Ext(saved))
	if err := tt.Click(imgLabel); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("120×80") || !tt.HasText("编辑源码") {
		t.Fatalf("expected revealed image info bar after click, texts: %v", tt.Texts())
	}

	// Toggle inline image preview off & back on.
	if err := tt.Click("内联图片"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if e.inlineImages.Peek() {
		t.Fatal("inline images did not toggle off")
	}
	if err := tt.Click("内联图片"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !e.inlineImages.Peek() {
		t.Fatal("inline images did not toggle back on")
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("static effects detected: %v", se)
	}
}

func TestClickImageDeleteAndBackspaceUndo(t *testing.T) {
	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(assets, "pic.png")
	if err := os.WriteFile(imgPath, makeSamplePNG(t, 200, 120), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := inlineImgCache.preloadSync(imgPath)
	if err != nil {
		t.Fatal(err)
	}

	w := &workspace{}
	tab := w.NewTab()
	tab.Path = filepath.Join(dir, "note.md")
	tab.Name = "note.md"
	tab.Code.Buffer.Set("# Title\n\n![示例图](assets/pic.png)\n\nAfter image\n")
	tab.Code.GoTo(editor.Pos{Line: 4})

	e := &editorWindow{model: w, sidebar: false}
	tt := ui.NewTester(e.view, 1100, 760)
	tt.Frame()

	// 1. Click image -> click "删除图片" -> removed cleanly, Undo restores it.
	if err := tt.Click("内联图片: 示例图"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("删除") {
		t.Fatalf("expected delete button on selected image toolbar, texts: %v", tt.Texts())
	}
	if err := tt.Click("删除图片"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if strings.Contains(tab.Code.Buffer.String(), "assets/pic.png") {
		t.Fatalf("image link still in buffer after delete: %q", tab.Code.Buffer.String())
	}
	if !strings.Contains(tab.Code.Buffer.String(), "After image") {
		t.Fatalf("surrounding text lost after image delete: %q", tab.Code.Buffer.String())
	}

	// Undo restores the image cleanly.
	tab.Code.Run(editor.Undo)
	tab.Code.GoTo(editor.Pos{Line: 4})
	tt.Frame()
	if !strings.Contains(tab.Code.Buffer.String(), "assets/pic.png") {
		t.Fatalf("undo did not restore deleted image: %q", tab.Code.Buffer.String())
	}

	// 2. Click image -> press Backspace key -> removes selected image directly!
	if err := tt.Click("内联图片: 示例图"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if strings.Contains(tab.Code.Buffer.String(), "assets/pic.png") {
		t.Fatalf("expected Backspace on selected image to delete it: %q", tab.Code.Buffer.String())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
}
