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
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// ErrCaptureCanceled indicates the user dismissed an interactive capture (e.g. Escape).
var ErrCaptureCanceled = errors.New("已取消截图")

// CaptureMode selects how a screenshot is taken.
type CaptureMode uint8

const (
	CaptureRegion CaptureMode = iota
	CaptureFullScreen
	CaptureDelayed
)

// shotRect is a normalized [0..1] rectangle in source image coordinates.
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

// renderScreenshotOutput applies red highlight rectangle annotations and an
// optional crop region to src and returns encoded PNG bytes and output bounds.
func renderScreenshotOutput(src image.Image, crop *shotRect, boxes []shotRect) ([]byte, image.Rectangle, error) {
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

	// Scale stroke thickness modestly with resolution so Retina/4K annotations stay legible.
	stroke := max(3, min(w, h)/280)
	red := color.NRGBA{R: 239, G: 68, B: 68, A: 255}
	halo := color.NRGBA{R: 255, G: 255, B: 255, A: 210}
	for _, box := range boxes {
		if !box.valid() {
			continue
		}
		pr := box.toPixels(w, h)
		drawRectOutline(canvas, image.Rect(pr.Min.X-1, pr.Min.Y-1, pr.Max.X+1, pr.Max.Y+1), 1, halo)
		drawRectOutline(canvas, pr, stroke, red)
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

type screenshotSession struct {
	RawImage  image.Image
	Bitmap    *ui.Bitmap
	Width     int
	Height    int
	Tool      int // 0 = crop, 1 = red highlight box
	Crop      *shotRect
	Boxes     []shotRect
	StartMode CaptureMode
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
		Tool:      0,
		StartMode: mode,
	}, nil
}

// startScreenshot triggers a platform screen capture off the GUI thread.
// On Windows region capture, opens a native 1:1 full-screen WeChat/Snipaste-style
// overlay directly over the frozen desktop; otherwise opens the Crop & Annotate Studio.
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
				e.openSnipOverlay(sess, *targetDisp)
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
