package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrCaptureCanceled indicates the user dismissed an interactive capture (e.g. Escape).
var ErrCaptureCanceled = errors.New("已取消截图")

// CaptureMode selects how a screenshot is taken.
type CaptureMode uint8

const (
	CaptureRegion CaptureMode = iota
	CaptureRegionHide
	CaptureFullScreen
	CaptureDelayed
)

// Annotation tool identifiers shared by the 1:1 snip overlay and Studio modal.
const (
	shotToolSelect   = 0
	shotToolRect     = 1
	shotToolLine     = 2
	shotToolArrow    = 3
	shotToolFreehand = 4
	shotToolText     = 5
)

type annotationKind uint8

const (
	annRect annotationKind = iota
	annLine
	annArrow
	annFreehand
	annText
)

type shotPoint struct {
	X, Y float32
}

// shotAnnotation represents one drawable mark in normalized [0..1] image space.
type shotAnnotation struct {
	Kind   annotationKind
	Rect   shotRect    // used by annRect, annLine (start->end), annArrow (start->end), annText (X0,Y0 anchor)
	Points []shotPoint // used by annFreehand
	Text   string      // used by annText
	Color  color.NRGBA
}

var shotPalette = []struct {
	Name  string
	Hex   string
	Color color.NRGBA
}{
	{"红色", "#ef4444", color.NRGBA{R: 239, G: 68, B: 68, A: 255}},
	{"黄色", "#f59e0b", color.NRGBA{R: 245, G: 158, B: 11, A: 255}},
	{"蓝色", "#3b82f6", color.NRGBA{R: 59, G: 130, B: 246, A: 255}},
	{"绿色", "#22c55e", color.NRGBA{R: 34, G: 197, B: 94, A: 255}},
}

// shotRect is a normalized [0..1] rectangle or directional vector in source image coordinates.
type shotRect struct {
	X0, Y0, X1, Y1 float32
}

func (r shotRect) normalized() shotRect {
	x0, x1 := clamp01(r.X0), clamp01(r.X1)
	y0, y1 := clamp01(r.Y0), clamp01(r.Y1)
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	return shotRect{X0: x0, Y0: y0, X1: x1, Y1: y1}
}

func (r shotRect) valid() bool {
	n := r.normalized()
	return (n.X1-n.X0) >= 0.005 && (n.Y1-n.Y0) >= 0.005
}

func (r shotRect) validLine() bool {
	dx := float64(r.X1 - r.X0)
	dy := float64(r.Y1 - r.Y0)
	return math.Hypot(dx, dy) >= 0.006
}

func (r shotRect) toPixels(w, h int) image.Rectangle {
	n := r.normalized()
	x0 := int(math.Round(float64(n.X0) * float64(w)))
	y0 := int(math.Round(float64(n.Y0) * float64(h)))
	x1 := int(math.Round(float64(n.X1) * float64(w)))
	y1 := int(math.Round(float64(n.Y1) * float64(h)))
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > w {
		x1 = w
	}
	if y1 > h {
		y1 = h
	}
	if x1 <= x0 {
		x1 = min(w, x0+1)
	}
	if y1 <= y0 {
		y1 = min(h, y0+1)
	}
	return image.Rect(x0, y0, x1, y1)
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func annotationColor(c color.NRGBA) color.NRGBA {
	if c.A == 0 {
		return shotPalette[0].Color
	}
	return c
}

func nrgbaToStyle(c color.NRGBA) s.Color {
	c = annotationColor(c)
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255.0)
}

// renderScreenshotOutput applies all annotations (rectangles, lines, arrows,
// freehand strokes, and CJK-capable text labels) plus legacy boxes and optional
// crop region to src, returning encoded PNG bytes and output bounds.
func renderScreenshotOutput(src image.Image, crop *shotRect, boxes []shotRect) ([]byte, image.Rectangle, error) {
	anns := make([]shotAnnotation, 0, len(boxes))
	for _, b := range boxes {
		anns = append(anns, shotAnnotation{Kind: annRect, Rect: b, Color: shotPalette[0].Color})
	}
	return renderScreenshotWithAnnotations(src, crop, anns)
}

func renderScreenshotWithAnnotations(src image.Image, crop *shotRect, anns []shotAnnotation) ([]byte, image.Rectangle, error) {
	if src == nil {
		return nil, image.Rectangle{}, errors.New("没有可用的截图图像")
	}
	sb := src.Bounds()
	w, h := sb.Dx(), sb.Dy()
	if w <= 0 || h <= 0 {
		return nil, image.Rectangle{}, errors.New("截图尺寸无效")
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(canvas, canvas.Bounds(), src, sb.Min, draw.Src)

	stroke := max(3, min(w, h)/280)
	halo := color.NRGBA{R: 255, G: 255, B: 255, A: 210}

	for _, ann := range anns {
		col := annotationColor(ann.Color)
		switch ann.Kind {
		case annRect:
			if !ann.Rect.valid() {
				continue
			}
			pr := ann.Rect.toPixels(w, h)
			drawRectOutline(canvas, image.Rect(pr.Min.X-1, pr.Min.Y-1, pr.Max.X+1, pr.Max.Y+1), 1, halo)
			drawRectOutline(canvas, pr, stroke, col)

		case annLine:
			if !ann.Rect.validLine() {
				continue
			}
			x0, y0 := float64(ann.Rect.X0)*float64(w), float64(ann.Rect.Y0)*float64(h)
			x1, y1 := float64(ann.Rect.X1)*float64(w), float64(ann.Rect.Y1)*float64(h)
			drawThickSegment(canvas, x0, y0, x1, y1, float64(stroke), col)

		case annArrow:
			if !ann.Rect.validLine() {
				continue
			}
			x0, y0 := float64(ann.Rect.X0)*float64(w), float64(ann.Rect.Y0)*float64(h)
			x1, y1 := float64(ann.Rect.X1)*float64(w), float64(ann.Rect.Y1)*float64(h)
			drawArrow(canvas, x0, y0, x1, y1, float64(stroke), col)

		case annFreehand:
			if len(ann.Points) < 2 {
				continue
			}
			for i := 1; i < len(ann.Points); i++ {
				x0 := float64(ann.Points[i-1].X) * float64(w)
				y0 := float64(ann.Points[i-1].Y) * float64(h)
				x1 := float64(ann.Points[i].X) * float64(w)
				y1 := float64(ann.Points[i].Y) * float64(h)
				drawThickSegment(canvas, x0, y0, x1, y1, float64(stroke), col)
			}

		case annText:
			txt := strings.TrimSpace(ann.Text)
			if txt == "" {
				continue
			}
			px := int(math.Round(float64(ann.Rect.X0) * float64(w)))
			py := int(math.Round(float64(ann.Rect.Y0) * float64(h)))
			drawTextAnnotation(canvas, txt, px, py, col, w, h)
		}
	}

	outBounds := image.Rect(0, 0, w, h)
	var outImg image.Image = canvas
	if crop != nil && crop.valid() {
		cr := crop.toPixels(w, h)
		cropped := image.NewNRGBA(image.Rect(0, 0, cr.Dx(), cr.Dy()))
		draw.Draw(cropped, cropped.Bounds(), canvas, cr.Min, draw.Src)
		outImg = cropped
		outBounds = cropped.Bounds()
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, outImg); err != nil {
		return nil, image.Rectangle{}, err
	}
	return buf.Bytes(), outBounds, nil
}

func drawRectOutline(dst *image.NRGBA, r image.Rectangle, thickness int, c color.NRGBA) {
	b := dst.Bounds()
	if thickness < 1 {
		thickness = 1
	}
	fill := func(x0, y0, x1, y1 int) {
		rect := image.Rect(x0, y0, x1, y1).Intersect(b)
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				dst.SetNRGBA(x, y, c)
			}
		}
	}
	fill(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+thickness) // top
	fill(r.Min.X, r.Max.Y-thickness, r.Max.X, r.Max.Y) // bottom
	fill(r.Min.X, r.Min.Y, r.Min.X+thickness, r.Max.Y) // left
	fill(r.Max.X-thickness, r.Min.Y, r.Max.X, r.Max.Y) // right
}

func drawThickSegment(dst *image.NRGBA, x0, y0, x1, y1, thickness float64, c color.NRGBA) {
	radius := math.Max(1.0, thickness/2.0)
	b := dst.Bounds()
	minX := max(b.Min.X, int(math.Floor(math.Min(x0, x1)-radius-1)))
	maxX := min(b.Max.X-1, int(math.Ceil(math.Max(x0, x1)+radius+1)))
	minY := max(b.Min.Y, int(math.Floor(math.Min(y0, y1)-radius-1)))
	maxY := min(b.Max.Y-1, int(math.Ceil(math.Max(y0, y1)+radius+1)))

	dx, dy := x1-x0, y1-y0
	lenSq := dx*dx + dy*dy
	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			t := 0.0
			if lenSq > 0 {
				t = ((fx-x0)*dx + (fy-y0)*dy) / lenSq
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
			}
			dist := math.Hypot(fx-(x0+t*dx), fy-(y0+t*dy))
			cov := radius + 0.5 - dist
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			blendNRGBA(dst, px, py, c, cov)
		}
	}
}

func drawArrow(dst *image.NRGBA, x0, y0, x1, y1, thickness float64, c color.NRGBA) {
	drawThickSegment(dst, x0, y0, x1, y1, thickness, c)
	angle := math.Atan2(y1-y0, x1-x0)
	headLen := math.Max(12, thickness*4.2)
	const spread = 0.46 // ~26 degrees
	lx := x1 - headLen*math.Cos(angle-spread)
	ly := y1 - headLen*math.Sin(angle-spread)
	rx := x1 - headLen*math.Cos(angle+spread)
	ry := y1 - headLen*math.Sin(angle+spread)
	drawThickSegment(dst, x1, y1, lx, ly, thickness, c)
	drawThickSegment(dst, x1, y1, rx, ry, thickness, c)
}

func blendNRGBA(dst *image.NRGBA, x, y int, src color.NRGBA, cov float64) {
	sa := (float64(src.A) / 255.0) * cov
	if sa <= 0 {
		return
	}
	if sa >= 0.999 {
		dst.SetNRGBA(x, y, color.NRGBA{R: src.R, G: src.G, B: src.B, A: 255})
		return
	}
	cur := dst.NRGBAAt(x, y)
	inv := 1.0 - sa
	dst.SetNRGBA(x, y, color.NRGBA{
		R: uint8(math.Round(float64(src.R)*sa + float64(cur.R)*inv)),
		G: uint8(math.Round(float64(src.G)*sa + float64(cur.G)*inv)),
		B: uint8(math.Round(float64(src.B)*sa + float64(cur.B)*inv)),
		A: 255,
	})
}

// drawTextAnnotation renders crisp native Chinese/English text using MyGo's
// CPU renderer onto a transparent RGBA surface and composites it onto dst.
func drawTextAnnotation(dst *image.NRGBA, text string, px, py int, col color.NRGBA, imgW, imgH int) {
	fontSize := float32(max(16, min(imgW, imgH)/44))
	if fontSize > 34 {
		fontSize = 34
	}
	boxW := min(imgW-px, max(220, len([]rune(text))*int(fontSize)+48))
	if boxW < 80 {
		boxW = 240
	}
	boxH := int(fontSize*2.4) + 16
	rendered := ui.Render(func() {
		ui.Box().Style(s.Width(float32(boxW)), s.Height(float32(boxH)), s.Align(s.Start), s.Justify(s.Start)).Children(func() {
			ui.Box().Style(
				s.Padding(3, 8), s.Radius(4),
				s.Background(s.RGBA(18, 22, 28, 0.72)),
			).Children(func() {
				ui.Text(text).Style(
					s.FontSize(fontSize), s.FontWeight(s.Semibold),
					s.TextColor(nrgbaToStyle(col)),
				)
			})
		})
	}, boxW, boxH, 1)
	target := image.Rect(px, py, px+rendered.Bounds().Dx(), py+rendered.Bounds().Dy())
	draw.Draw(dst, target, rendered, image.Point{}, draw.Over)
}

type screenshotSession struct {
	RawImage    image.Image
	Bitmap      *ui.Bitmap
	Width       int
	Height      int
	Tool        int
	Crop        *shotRect
	Boxes       []shotRect
	Annotations []shotAnnotation
	StartMode   CaptureMode
}

func (s *screenshotSession) allAnnotations() []shotAnnotation {
	out := make([]shotAnnotation, 0, len(s.Boxes)+len(s.Annotations))
	for _, b := range s.Boxes {
		out = append(out, shotAnnotation{Kind: annRect, Rect: b, Color: shotPalette[0].Color})
	}
	out = append(out, s.Annotations...)
	return out
}

func newScreenshotSession(pngData []byte, mode CaptureMode) (*screenshotSession, error) {
	img, _, err := image.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, fmt.Errorf("解析截图失败: %w", err)
	}
	bmp, err := ui.DecodeBitmap(pngData)
	if err != nil {
		return nil, fmt.Errorf("解码截图位图失败: %w", err)
	}
	sb := img.Bounds()
	return &screenshotSession{
		RawImage:  img,
		Bitmap:    bmp,
		Width:     sb.Dx(),
		Height:    sb.Dy(),
		Tool:      shotToolSelect,
		StartMode: mode,
	}, nil
}

// startScreenshot triggers a platform screen capture off the GUI thread.
// Region capture opens the unified 1:1 WeChat/Snipaste-style overlay directly
// without hiding SnapNote unless CaptureRegionHide is explicitly requested.
func (e *editorWindow) startScreenshot(mode CaptureMode) {
	if e.busy {
		return
	}
	hideWin := shouldHideWindowForCapture(mode)
	useOverlay := useFullScreenSnipOverlay(mode)
	if mode == CaptureDelayed {
		e.notify("3 秒后自动截屏，请切换到目标界面…")
	}

	go func() {
		if mode == CaptureDelayed {
			time.Sleep(3 * time.Second)
		}

		var targetDisp *mygo.Display
		if e.win != nil {
			mygo.RunOnMain(func() {
				pt := mygo.Screen.CursorScreenPoint()
				d := mygo.Screen.DisplayNearestPoint(pt)
				if d.Bounds.Width <= 0 || d.Bounds.Height <= 0 {
					d = mygo.Screen.PrimaryDisplay()
				}
				if d.Bounds.Width > 0 && d.Bounds.Height > 0 {
					cp := d
					targetDisp = &cp
				}
				if hideWin {
					e.win.Hide()
				}
			})
			if hideWin {
				time.Sleep(240 * time.Millisecond)
			}
		}

		pngBytes, err := captureScreenPlatform(mode, targetDisp)

		if err != nil {
			if hideWin && e.win != nil {
				mygo.RunOnMain(func() {
					e.win.Show()
					e.win.Focus()
				})
			}
			if errors.Is(err, ErrCaptureCanceled) {
				e.runOnUI(func() { e.notify("已取消截图") })
				return
			}
			e.runOnUI(func() { e.report(err) })
			return
		}

		sess, err := newScreenshotSession(pngBytes, mode)
		if err != nil {
			if hideWin && e.win != nil {
				mygo.RunOnMain(func() {
					e.win.Show()
					e.win.Focus()
				})
			}
			e.runOnUI(func() { e.report(err) })
			return
		}

		if useOverlay && e.win != nil && targetDisp != nil {
			mygo.RunOnMain(func() {
				e.openSnipOverlay(sess, *targetDisp, hideWin)
			})
			return
		}

		if hideWin && e.win != nil {
			mygo.RunOnMain(func() {
				e.win.Show()
				e.win.Focus()
			})
		}
		e.runOnUI(func() {
			e.openScreenshotStudio(sess)
		})
	}()
}

// openImageInStudio loads an existing image file into the Crop & Annotate Studio.
func (e *editorWindow) openImageInStudio(path string) {
	go func() {
		data, err := os.ReadFile(path)
		if err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		pngBytes, err := encodeToPNG(data)
		if err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		sess, err := newScreenshotSession(pngBytes, CaptureFullScreen)
		if err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		e.runOnUI(func() {
			e.openScreenshotStudio(sess)
		})
	}()
}
