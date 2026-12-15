package main

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type snipOverlayCallbacks struct {
	OnInsert func(pngBytes []byte)
	OnCopy   func(pngBytes []byte)
	OnSave   func(pngBytes []byte)
	OnCancel func()
}

// openSnipOverlay opens a frameless, always-on-top 1:1 full-screen window
// covering disp so the user can drag-select and annotate directly on their
// frozen desktop just like WeChat / Snipaste.
func (e *editorWindow) openSnipOverlay(sess *screenshotSession, disp mygo.Display, wasHidden bool) {
	var overlayWin *mygo.Window
	var restoreOnce sync.Once
	restoreMain := func() {
		restoreOnce.Do(func() {
			if e.win != nil {
				if wasHidden {
					e.win.Show()
				}
				e.win.Focus()
			}
		})
	}
	closeOverlay := func() {
		if overlayWin != nil {
			w := overlayWin
			overlayWin = nil
			w.Close()
		}
		restoreMain()
	}

	cbs := snipOverlayCallbacks{
		OnInsert: func(pngBytes []byte) {
			closeOverlay()
			e.runOnUI(func() {
				e.insertScreenshotPNG(pngBytes)
			})
		},
		OnCopy: func(pngBytes []byte) {
			closeOverlay()
			go e.copyPNGBytes(pngBytes, "截图已复制到剪贴板")
		},
		OnSave: func(pngBytes []byte) {
			closeOverlay()
			e.saveScreenshotAsPNG(pngBytes)
		},
		OnCancel: func() {
			closeOverlay()
			e.runOnUI(func() { e.notify("已取消截图") })
		},
	}

	rect := overlayWindowRect(disp)
	pos := mygo.Point{X: rect.X, Y: rect.Y}
	overlayWin = mygo.NewWindow(mygo.WindowOptions{
		Title:             "区域截图",
		Position:          &pos,
		Width:             rect.Width,
		Height:            rect.Height,
		Frameless:         true,
		AlwaysOnTop:       true,
		DisableResize:     true,
		DisableMove:       true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableShadow:     true,
		SkipTaskbar:       true,
		BackgroundColor:   "#000000",
		Content: ui.View(func() {
			snipOverlayView(sess, cbs)
		}),
	})
	overlayWin.OnClose(func(_ *mygo.CloseEvent) {
		restoreMain()
	})
	overlayWin.Focus()
}

// snipOverlayView renders the 1:1 WeChat/Snipaste-style full-screen capture
// surface with crosshair selection, auto-switch to Red Box after selection,
// full annotation tools (rect, line, arrow, freehand pen, text input),
// color palette, undo, double-click save, and floating action toolbar.
func snipOverlayView(sess *screenshotSession, cbs snipOverlayCallbacks) {
	c := ui.Current()
	c.SetTheme(chromeTheme)

	tool := ui.NewSignal(shotToolSelect)
	colorIdx := ui.NewSignal(0) // default red
	hasSelection := ui.NewSignal(false)
	draggingSig := ui.NewSignal(false)
	editRev := ui.NewSignal[uint64](0)
	barX := ui.NewSignal[float32](0)
	barY := ui.NewSignal[float32](0)
	sizeLabelX := ui.NewSignal[float32](0)
	sizeLabelY := ui.NewSignal[float32](0)
	sizeLabelText := ui.NewSignal("")

	// Inline text annotation input state
	textActive := ui.NewSignal(false)
	textDraft := ui.NewSignal("")
	textAnchorX := ui.NewSignal[float32](0) // DIPs for input box
	textAnchorY := ui.NewSignal[float32](0)
	var textNormX, textNormY float32

	var dragging bool
	var draft shotRect
	var draftPoints []shotPoint
	var canvasEl ui.Element
	var lastTapAt time.Time
	var lastTapX, lastTapY float32

	activeColor := func() (idx int) {
		idx = colorIdx.Peek()
		if idx < 0 || idx >= len(shotPalette) {
			idx = 0
		}
		return idx
	}

	commitPendingText := func() {
		if !textActive.Peek() {
			return
		}
		txt := strings.TrimSpace(textDraft.Peek())
		textActive.Set(false)
		textDraft.Set("")
		if txt != "" {
			sess.Annotations = append(sess.Annotations, shotAnnotation{
				Kind:  annText,
				Rect:  shotRect{X0: textNormX, Y0: textNormY},
				Text:  txt,
				Color: shotPalette[activeColor()].Color,
			})
			editRev.Update(func(v uint64) uint64 { return v + 1 })
			canvasEl.Repaint()
		}
	}

	undoAnnotation := func() {
		if textActive.Peek() {
			textActive.Set(false)
			textDraft.Set("")
			return
		}
		if len(sess.Annotations) > 0 {
			sess.Annotations = sess.Annotations[:len(sess.Annotations)-1]
			editRev.Update(func(v uint64) uint64 { return v + 1 })
			canvasEl.Repaint()
		}
	}

	syncHUD := func(crop *shotRect) {
		b := canvasEl.Bounds()
		if crop == nil || !crop.valid() || b.W <= 0 || b.H <= 0 {
			hasSelection.Set(false)
			sizeLabelText.Set("")
			return
		}
		n := crop.normalized()
		pr := n.toPixels(sess.Width, sess.Height)
		sizeLabelText.Set(fmt.Sprintf("%d × %d", pr.Dx(), pr.Dy()))

		cx := n.X0 * b.W
		cy := n.Y0 * b.H
		cw := (n.X1 - n.X0) * b.W
		ch := (n.Y1 - n.Y0) * b.H

		// Pixel badge floats just above top-left of selection.
		lx := cx
		ly := cy - 28
		if ly < 8 {
			ly = cy + 8
		}
		if lx+104 > b.W-8 {
			lx = b.W - 112
		}
		if lx < 8 {
			lx = 8
		}
		sizeLabelX.Set(lx)
		sizeLabelY.Set(ly)

		// Floating toolbar docks below bottom-right of selection, clamping cleanly inside viewport.
		const estBarW = float32(556)
		const barH = float32(38)
		bx := cx + cw - estBarW
		if bx < 10 {
			bx = 10
		}
		if bx+estBarW > b.W-10 {
			bx = b.W - estBarW - 10
		}
		if bx < 8 {
			bx = 8
		}
		by := cy + ch + 8
		if by+barH > b.H-10 {
			if cy-barH-8 >= 10 {
				by = cy - barH - 8
			} else {
				by = cy + ch - barH - 8
				if by < 10 {
					by = 10
				}
			}
		}
		barX.Set(bx)
		barY.Set(by)
		hasSelection.Set(true)
	}

	finishWith := func(fn func([]byte)) {
		commitPendingText()
		if fn == nil {
			return
		}
		pngBytes, _, err := renderScreenshotWithAnnotations(sess.RawImage, sess.Crop, sess.allAnnotations())
		if err != nil {
			if cbs.OnCancel != nil {
				cbs.OnCancel()
			}
			return
		}
		fn(pngBytes)
	}

	ui.Shortcut(0, ui.KeyEscape, func() {
		if textActive.Peek() {
			textActive.Set(false)
			textDraft.Set("")
			return
		}
		if cbs.OnCancel != nil {
			cbs.OnCancel()
		}
	})
	ui.Shortcut(0, ui.KeyEnter, func() {
		if textActive.Peek() {
			commitPendingText()
			return
		}
		if sess.Crop != nil && sess.Crop.valid() {
			finishWith(cbs.OnInsert)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyZ, undoAnnotation)
	ui.Shortcut(ui.Cmd, ui.KeyC, func() {
		if !textActive.Peek() && sess.Crop != nil && sess.Crop.valid() {
			finishWith(cbs.OnCopy)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if !textActive.Peek() && sess.Crop != nil && sess.Crop.valid() {
			finishWith(cbs.OnSave)
		}
	})

	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative), s.Overflow(s.Clip)).Children(func() {
		// Full-screen 1:1 frozen desktop canvas
		ui.Box().Ref(&canvasEl).Label("全屏截图画布").Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Cursor(s.CursorCrosshair),
		).OnPointer(func(ev ui.PointerEvent) {
			b := canvasEl.Bounds()
			if b.W <= 0 || b.H <= 0 {
				return
			}
			// Right-click: cancel text -> clear active selection -> exit overlay.
			if ev.Button == 1 {
				if ev.Kind == ui.PointerRelease {
					if textActive.Peek() {
						textActive.Set(false)
						textDraft.Set("")
						return
					}
					if sess.Crop != nil && sess.Crop.valid() {
						sess.Crop = nil
						sess.Boxes = nil
						sess.Annotations = nil
						tool.Set(shotToolSelect)
						syncHUD(nil)
						editRev.Update(func(v uint64) uint64 { return v + 1 })
						canvasEl.Repaint()
					} else if cbs.OnCancel != nil {
						cbs.OnCancel()
					}
				}
				return
			}
			if ev.Button != 0 && ev.Kind != ui.PointerCancel {
				return
			}

			nx := clamp01(ev.X / b.W)
			ny := clamp01(ev.Y / b.H)
			curTool := tool.Peek()

			switch ev.Kind {
			case ui.PointerPress:
				now := c.Now()
				isDouble := ev.Clicks >= 2 || (!lastTapAt.IsZero() && now.Sub(lastTapAt) <= 400*time.Millisecond && math.Hypot(float64(ev.X-lastTapX), float64(ev.Y-lastTapY)) <= 8)
				lastTapAt = now
				lastTapX, lastTapY = ev.X, ev.Y

				// Double-click inside the active selection immediately saves/inserts (works in all non-text tools!).
				if isDouble && curTool != shotToolText && sess.Crop != nil && sess.Crop.valid() {
					n := sess.Crop.normalized()
					if nx >= n.X0 && nx <= n.X1 && ny >= n.Y0 && ny <= n.Y1 {
						dragging = false
						draggingSig.Set(false)
						lastTapAt = time.Time{}
						finishWith(cbs.OnInsert)
						return
					}
				}

				if curTool == shotToolText && sess.Crop != nil && sess.Crop.valid() {
					commitPendingText()
					tx := ev.X
					ty := ev.Y
					if tx+190 > b.W-8 {
						tx = b.W - 198
					}
					if ty+34 > b.H-8 {
						ty = b.H - 42
					}
					if tx < 8 {
						tx = 8
					}
					if ty < 8 {
						ty = 8
					}
					textNormX = clamp01(tx / b.W)
					textNormY = clamp01(ty / b.H)
					textAnchorX.Set(tx)
					textAnchorY.Set(ty)
					textDraft.Set("")
					textActive.Set(true)
					return
				}

				if textActive.Peek() {
					commitPendingText()
				}
				dragging = true
				draggingSig.Set(true)
				draft = shotRect{X0: nx, Y0: ny, X1: nx, Y1: ny}
				if curTool == shotToolFreehand {
					draftPoints = []shotPoint{{X: nx, Y: ny}}
				} else {
					draftPoints = nil
				}
				if curTool == shotToolSelect {
					sess.Annotations = nil
					sess.Boxes = nil
				}
				canvasEl.Repaint()

			case ui.PointerMove:
				if dragging {
					draft.X1 = nx
					draft.Y1 = ny
					switch curTool {
					case shotToolSelect:
						if draft.valid() {
							norm := draft.normalized()
							syncHUD(&norm)
						}
					case shotToolFreehand:
						if len(draftPoints) == 0 {
							draftPoints = append(draftPoints, shotPoint{X: nx, Y: ny})
						} else {
							last := draftPoints[len(draftPoints)-1]
							if math.Hypot(float64(nx-last.X), float64(ny-last.Y)) >= 0.002 {
								draftPoints = append(draftPoints, shotPoint{X: nx, Y: ny})
							}
						}
					}
					canvasEl.Repaint()
				}

			case ui.PointerRelease:
				if dragging {
					dragging = false
					draggingSig.Set(false)
					draft.X1 = nx
					draft.Y1 = ny
					col := shotPalette[activeColor()].Color

					switch curTool {
					case shotToolSelect:
						if draft.valid() {
							norm := draft.normalized()
							sess.Crop = &norm
							syncHUD(sess.Crop)
							// Automatically default active tool to Red Box right after selecting a region!
							tool.Set(shotToolRect)
						} else {
							syncHUD(sess.Crop)
						}
					case shotToolRect:
						if draft.valid() {
							sess.Annotations = append(sess.Annotations, shotAnnotation{
								Kind:  annRect,
								Rect:  draft.normalized(),
								Color: col,
							})
						}
					case shotToolLine:
						if draft.validLine() {
							sess.Annotations = append(sess.Annotations, shotAnnotation{
								Kind:  annLine,
								Rect:  draft,
								Color: col,
							})
						}
					case shotToolArrow:
						if draft.validLine() {
							sess.Annotations = append(sess.Annotations, shotAnnotation{
								Kind:  annArrow,
								Rect:  draft,
								Color: col,
							})
						}
					case shotToolFreehand:
						draftPoints = append(draftPoints, shotPoint{X: nx, Y: ny})
						if len(draftPoints) >= 2 {
							pts := append([]shotPoint(nil), draftPoints...)
							sess.Annotations = append(sess.Annotations, shotAnnotation{
								Kind:   annFreehand,
								Points: pts,
								Color:  col,
							})
						}
						draftPoints = nil
					}
					editRev.Update(func(v uint64) uint64 { return v + 1 })
					canvasEl.Repaint()
				}

			case ui.PointerCancel:
				if dragging {
					dragging = false
					draggingSig.Set(false)
					draftPoints = nil
					canvasEl.Repaint()
				}
			}
		}).DrawOver(func(p *ui.Painter, r ui.Rect) {
			toDip := func(sr shotRect) ui.Rect {
				n := sr.normalized()
				return ui.Rect{
					X: r.X + n.X0*r.W,
					Y: r.Y + n.Y0*r.H,
					W: (n.X1 - n.X0) * r.W,
					H: (n.Y1 - n.Y0) * r.H,
				}
			}
			ptDip := func(nx, ny float32) (float32, float32) {
				return r.X + nx*r.W, r.Y + ny*r.H
			}
			paintLine := func(x0, y0, x1, y1 float32, col s.Color, arrow bool) {
				var path ui.Path
				path.MoveTo(x0, y0).LineTo(x1, y1)
				p.StrokePath(&path, 2.6, col)
				if arrow {
					ang := math.Atan2(float64(y1-y0), float64(x1-x0))
					const headLen = 13.0
					const spread = 0.46
					lx := x1 - float32(headLen*math.Cos(ang-spread))
					ly := y1 - float32(headLen*math.Sin(ang-spread))
					rx := x1 - float32(headLen*math.Cos(ang+spread))
					ry := y1 - float32(headLen*math.Sin(ang+spread))
					var head ui.Path
					head.MoveTo(lx, ly).LineTo(x1, y1).LineTo(rx, ry)
					p.StrokePath(&head, 2.6, col)
				}
			}
			paintFreehand := func(pts []shotPoint, col s.Color) {
				if len(pts) < 2 {
					return
				}
				var path ui.Path
				x0, y0 := ptDip(pts[0].X, pts[0].Y)
				path.MoveTo(x0, y0)
				for i := 1; i < len(pts); i++ {
					x, y := ptDip(pts[i].X, pts[i].Y)
					path.LineTo(x, y)
				}
				p.StrokePath(&path, 2.6, col)
			}

			var activeCrop *shotRect
			if dragging && tool.Peek() == shotToolSelect && draft.valid() {
				norm := draft.normalized()
				activeCrop = &norm
			} else if sess.Crop != nil && sess.Crop.valid() {
				activeCrop = sess.Crop
			}

			scrim := s.RGBA(0, 0, 0, 0.42)
			if activeCrop == nil {
				p.Fill(r, scrim, 0)
			} else {
				cr := toDip(*activeCrop)
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: cr.Y - r.Y}, scrim, 0)
				p.Fill(ui.Rect{X: r.X, Y: cr.Y + cr.H, W: r.W, H: (r.Y + r.H) - (cr.Y + cr.H)}, scrim, 0)
				p.Fill(ui.Rect{X: r.X, Y: cr.Y, W: cr.X - r.X, H: cr.H}, scrim, 0)
				p.Fill(ui.Rect{X: cr.X + cr.W, Y: cr.Y, W: (r.X + r.W) - (cr.X + cr.W), H: cr.H}, scrim, 0)

				p.Border(cr, s.Palette.Accent, 2, 0)
				const hs = float32(7)
				anchors := [][2]float32{
					{cr.X - hs/2, cr.Y - hs/2},
					{cr.X + cr.W/2 - hs/2, cr.Y - hs/2},
					{cr.X + cr.W - hs/2, cr.Y - hs/2},
					{cr.X - hs/2, cr.Y + cr.H/2 - hs/2},
					{cr.X + cr.W - hs/2, cr.Y + cr.H/2 - hs/2},
					{cr.X - hs/2, cr.Y + cr.H - hs/2},
					{cr.X + cr.W/2 - hs/2, cr.Y + cr.H - hs/2},
					{cr.X + cr.W - hs/2, cr.Y + cr.H - hs/2},
				}
				for _, pt := range anchors {
					p.Fill(ui.Rect{X: pt[0], Y: pt[1], W: hs, H: hs}, s.Palette.Accent, 2)
				}
			}

			// Draw committed annotations (rect / line / arrow / freehand).
			whiteHalo := s.RGBA(255, 255, 255, 0.78)
			for _, ann := range sess.Annotations {
				col := nrgbaToStyle(ann.Color)
				switch ann.Kind {
				case annRect:
					dr := toDip(ann.Rect)
					p.Border(ui.Rect{X: dr.X - 1, Y: dr.Y - 1, W: dr.W + 2, H: dr.H + 2}, whiteHalo, 1, 2)
					p.Border(dr, col, 2.5, 2)
				case annLine:
					x0, y0 := ptDip(ann.Rect.X0, ann.Rect.Y0)
					x1, y1 := ptDip(ann.Rect.X1, ann.Rect.Y1)
					paintLine(x0, y0, x1, y1, col, false)
				case annArrow:
					x0, y0 := ptDip(ann.Rect.X0, ann.Rect.Y0)
					x1, y1 := ptDip(ann.Rect.X1, ann.Rect.Y1)
					paintLine(x0, y0, x1, y1, col, true)
				case annFreehand:
					paintFreehand(ann.Points, col)
				}
			}

			// Draw live drag preview.
			if dragging {
				col := nrgbaToStyle(shotPalette[activeColor()].Color)
				switch tool.Peek() {
				case shotToolRect:
					if draft.valid() {
						p.Border(toDip(draft), col, 2.5, 2)
					}
				case shotToolLine:
					if draft.validLine() {
						x0, y0 := ptDip(draft.X0, draft.Y0)
						x1, y1 := ptDip(draft.X1, draft.Y1)
						paintLine(x0, y0, x1, y1, col, false)
					}
				case shotToolArrow:
					if draft.validLine() {
						x0, y0 := ptDip(draft.X0, draft.Y0)
						x1, y1 := ptDip(draft.X1, draft.Y1)
						paintLine(x0, y0, x1, y1, col, true)
					}
				case shotToolFreehand:
					paintFreehand(draftPoints, col)
				}
			}
		}).Children(func() {
			ui.Image(sess.Bitmap).Fit(ui.FillBox).Style(s.Width(s.Fill), s.Height(s.Fill))
		})

		// Committed text annotations rendered cleanly at their exact overlay positions.
		ui.Dynamic(func() {
			editRev.Get()
			b := canvasEl.Bounds()
			if b.W <= 0 || b.H <= 0 {
				return
			}
			for _, ann := range sess.Annotations {
				if ann.Kind != annText || strings.TrimSpace(ann.Text) == "" {
					continue
				}
				tx := ann.Rect.X0 * b.W
				ty := ann.Rect.Y0 * b.H
				col := nrgbaToStyle(ann.Color)
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(tx), s.Top(ty), s.ZIndex(7),
					s.Padding(3, 8), s.Radius(4),
					s.Background(s.RGBA(18, 22, 28, 0.72)),
				).Children(func() {
					ui.Text(ann.Text).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(col))
				})
			}
		})

		// Inline text input popup when the user clicks in Text annotation mode.
		ui.Show(textActive, func() {
			ui.Row().Label("文字标注输入").Style(
				s.Position(s.Absolute), s.ZIndex(12),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Left(textAnchorX.Get()), s.Top(textAnchorY.Get()))
				}),
				s.Gap(4), s.Padding(4), s.Radius(6),
				s.Background(s.Hex("#1e2229")),
				s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
				s.Align(s.Center),
			).Children(func() {
				ui.TextInput(textDraft).
					Placeholder("输入标注文字，回车确认…").
					OnSubmit(commitPendingText).
					Label("标注文字").
					AutoFocus().
					Style(s.Width(176), s.Height(26), s.FontSize(12))
				ui.PrimaryButton("确定").Style(s.Height(26), s.Padding(0, 8), s.FontSize(11)).OnClick(commitPendingText)
			})
		})

		// Top-center onboarding hint before selection is made.
		ui.Show(func() bool { return !hasSelection.Get() && !draggingSig.Get() }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(18), s.Left(0), s.Right(0),
				s.Align(s.Center), s.Justify(s.Center), s.ZIndex(8),
			).Children(func() {
				ui.Row().Style(
					s.Height(30), s.Padding(0, 14), s.Gap(8), s.Align(s.Center),
					s.Radius(15), s.Background(s.RGBA(22, 26, 33, 0.88)),
					s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
				).Children(func() {
					ui.Icon(iconCamera).Style(styleIcon13, s.TextColor(s.Palette.Accent))
					ui.Text("拖拽框选区域 · 双击选区或 Enter 保存 · Esc / 右键取消").
						Style(s.FontSize(12), s.TextColor(s.Hex("#edf2f7")), s.NoWrap(true))
				})
			})
		})

		// Live pixel size badge floating above the selection box.
		ui.Show(func() bool { return sizeLabelText.Get() != "" }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.ZIndex(9),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Left(sizeLabelX.Get()), s.Top(sizeLabelY.Get()))
				}),
				s.Height(22), s.Padding(0, 8), s.Radius(4),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.RGBA(18, 22, 28, 0.88)),
			).Children(func() {
				ui.Text(sizeLabelText).Style(s.FontSize(11), s.TextColor(s.Hex("#f1f5f9")), s.NoWrap(true))
			})
		})

		// Floating WeChat/Snipaste action toolbar right beneath the finalized selection.
		ui.Show(func() bool { return hasSelection.Get() && !draggingSig.Get() }, func() {
			toolToggle := func(id int, icon *ui.SVG, label, tip string) {
				ui.ButtonBase().Label(label).Style(styleToolbarIconBtn, s.Dynamic(func() s.Attr {
					if tool.Get() == id {
						return s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(nrgbaToStyle(shotPalette[colorIdx.Get()].Color)))
					}
					return s.Attr{}
				})).Tooltip(tip).OnClick(func() {
					commitPendingText()
					tool.Set(id)
				}).Children(func() {
					ui.Icon(icon).Style(styleIcon14)
				})
			}

			ui.Row().Label("截图浮动工具栏").Style(
				s.Position(s.Absolute), s.ZIndex(10),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Left(barX.Get()), s.Top(barY.Get()))
				}),
				s.Height(38), s.Padding(0, 8), s.Gap(3), s.Align(s.Center),
				s.Radius(8),
				s.Background(s.Hex("#1e2229")),
				s.BorderWidth(1), s.BorderColor(s.Hex("#3d4656")),
			).Children(func() {
				// Re-select crop
				ui.ButtonBase().Label("框选").Style(styleToolbarIconBtn, s.Dynamic(func() s.Attr {
					if tool.Get() == shotToolSelect {
						return s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent))
					}
					return s.Attr{}
				})).Tooltip("重新框选截图区域").OnClick(func() {
					commitPendingText()
					tool.Set(shotToolSelect)
				}).Children(func() {
					ui.Icon(iconCrop).Style(styleIcon14)
				})

				ui.Box().Style(styleDividerV)

				// Full annotation tools: Rect (default!), Line, Arrow, Freehand Pen, Text
				toolToggle(shotToolRect, iconRect, "红框", "矩形框标注（选区后默认）")
				toolToggle(shotToolLine, iconLine, "线条", "直线标注")
				toolToggle(shotToolArrow, iconArrow, "箭头", "箭头标注")
				toolToggle(shotToolFreehand, iconPen, "画笔", "手写涂鸦画笔")
				toolToggle(shotToolText, iconTextT, "文字", "点击画面输入文字标注")

				ui.Box().Style(styleDividerV)

				// Compact color swatches
				ui.Row().Style(s.Gap(4), s.Padding(0, 3), s.Align(s.Center)).Children(func() {
					for i, sw := range shotPalette {
						idx := i
						swHex := sw.Hex
						swName := sw.Name
						ui.ButtonBase().Label("颜色: " + swName).Style(
							s.Width(16), s.Height(16), s.Radius(8),
							s.Align(s.Center), s.Justify(s.Center),
							s.Cursor(s.CursorPointer),
							s.BorderWidth(2),
							s.Dynamic(func() s.Attr {
								if colorIdx.Get() == idx {
									return s.BorderColor(s.Hex("#ffffff"))
								}
								return s.BorderColor(s.Transparent)
							}),
						).Tooltip("标注颜色: " + swName).OnClick(func() {
							colorIdx.Set(idx)
						}).Children(func() {
							ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Hex(swHex)))
						})
					}
				})

				ui.Show(func() bool {
					editRev.Get()
					return len(sess.Annotations) > 0
				}, func() {
					iconBtn(iconUndo, "撤销标注", "撤销上一步标注 ("+ui.ShortcutText(ui.Cmd, ui.KeyZ)+")", true, undoAnnotation)
				})

				ui.Box().Style(styleDividerV)

				iconBtn(iconSave, "保存", "另存为 PNG ("+ui.ShortcutText(ui.Cmd, ui.KeyS)+")", false, func() {
					finishWith(cbs.OnSave)
				})
				iconBtn(iconCopy, "复制", "复制到剪贴板 ("+ui.ShortcutText(ui.Cmd, ui.KeyC)+")", false, func() {
					finishWith(cbs.OnCopy)
				})

				ui.PrimaryButton("完成").Style(s.Height(26), s.Padding(0, 12), s.FontSize(11)).
					Tooltip("保存并插入到当前文档 (双击选区 / Enter)").
					OnClick(func() { finishWith(cbs.OnInsert) })

				iconBtn(iconClose, "取消截图", "取消 (Esc)", true, func() {
					if cbs.OnCancel != nil {
						cbs.OnCancel()
					}
				})
			})
		})
	})
}
