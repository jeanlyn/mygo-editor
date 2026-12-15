package main

import (
	"fmt"
	"sync"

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
// covering disp so the user can drag-select directly on their frozen desktop
// just like WeChat / Snipaste.
func (e *editorWindow) openSnipOverlay(sess *screenshotSession, disp mygo.Display) {
	var overlayWin *mygo.Window
	var restoreOnce sync.Once
	restoreMain := func() {
		restoreOnce.Do(func() {
			if e.win != nil {
				e.win.Show()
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
// surface with crosshair selection, live pixel badge, red-box annotation, and
// a floating action toolbar positioned right beneath the selected area.
func snipOverlayView(sess *screenshotSession, cbs snipOverlayCallbacks) {
	c := ui.Current()
	c.SetTheme(chromeTheme)

	tool := ui.NewSignal(0) // 0 = select/reselect region, 1 = red highlight box
	hasSelection := ui.NewSignal(false)
	draggingSig := ui.NewSignal(false)
	editRev := ui.NewSignal[uint64](0)
	barX := ui.NewSignal[float32](0)
	barY := ui.NewSignal[float32](0)
	sizeLabelX := ui.NewSignal[float32](0)
	sizeLabelY := ui.NewSignal[float32](0)
	sizeLabelText := ui.NewSignal("")

	var dragging bool
	var draft shotRect
	var canvasEl ui.Element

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

		// Pixel badge floats just above top-left of selection (or inside if near top edge).
		lx := cx
		ly := cy - 28
		if ly < 8 {
			ly = cy + 8
		}
		if lx+96 > b.W-8 {
			lx = b.W - 104
		}
		if lx < 8 {
			lx = 8
		}
		sizeLabelX.Set(lx)
		sizeLabelY.Set(ly)

		// Floating WeChat/Snipaste toolbar docks below bottom-right of selection.
		const estBarW = float32(368)
		const barH = float32(36)
		bx := cx + cw - estBarW
		if bx < 10 {
			bx = 10
		}
		if bx+estBarW > b.W-10 {
			bx = b.W - estBarW - 10
		}
		by := cy + ch + 8
		if by+barH > b.H-10 {
			// Flip above selection if near bottom edge, else tuck inside bottom-right.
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
		if fn == nil {
			return
		}
		pngBytes, _, err := renderScreenshotOutput(sess.RawImage, sess.Crop, sess.Boxes)
		if err != nil {
			if cbs.OnCancel != nil {
				cbs.OnCancel()
			}
			return
		}
		fn(pngBytes)
	}

	ui.Shortcut(0, ui.KeyEscape, func() {
		if cbs.OnCancel != nil {
			cbs.OnCancel()
		}
	})
	ui.Shortcut(0, ui.KeyEnter, func() {
		if sess.Crop != nil && sess.Crop.valid() {
			finishWith(cbs.OnInsert)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyC, func() {
		if sess.Crop != nil && sess.Crop.valid() {
			finishWith(cbs.OnCopy)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if sess.Crop != nil && sess.Crop.valid() {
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
			// Right-click: clear active selection first, or exit immediately if none (WeChat/Snipaste style).
			if ev.Button == 1 {
				if ev.Kind == ui.PointerRelease {
					if sess.Crop != nil && sess.Crop.valid() {
						sess.Crop = nil
						sess.Boxes = nil
						tool.Set(0)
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

			switch ev.Kind {
			case ui.PointerPress:
				// Double-click inside the active selection immediately confirms & inserts!
				if ev.Clicks >= 2 && tool.Peek() == 0 && sess.Crop != nil && sess.Crop.valid() {
					n := sess.Crop.normalized()
					if nx >= n.X0 && nx <= n.X1 && ny >= n.Y0 && ny <= n.Y1 {
						finishWith(cbs.OnInsert)
						return
					}
				}
				dragging = true
				draggingSig.Set(true)
				draft = shotRect{X0: nx, Y0: ny, X1: nx, Y1: ny}
				if tool.Peek() == 0 {
					sess.Boxes = nil
				}
				canvasEl.Repaint()

			case ui.PointerMove:
				if dragging {
					draft.X1 = nx
					draft.Y1 = ny
					if tool.Peek() == 0 && draft.valid() {
						norm := draft.normalized()
						syncHUD(&norm)
					}
					canvasEl.Repaint()
				}

			case ui.PointerRelease:
				if dragging {
					dragging = false
					draggingSig.Set(false)
					draft.X1 = nx
					draft.Y1 = ny
					if draft.valid() {
						norm := draft.normalized()
						if tool.Peek() == 0 {
							sess.Crop = &norm
							syncHUD(sess.Crop)
						} else {
							sess.Boxes = append(sess.Boxes, norm)
						}
					} else if tool.Peek() == 0 {
						syncHUD(sess.Crop)
					}
					editRev.Update(func(v uint64) uint64 { return v + 1 })
					canvasEl.Repaint()
				}

			case ui.PointerCancel:
				if dragging {
					dragging = false
					draggingSig.Set(false)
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

			var activeCrop *shotRect
			if dragging && tool.Peek() == 0 && draft.valid() {
				norm := draft.normalized()
				activeCrop = &norm
			} else if sess.Crop != nil && sess.Crop.valid() {
				activeCrop = sess.Crop
			}

			scrim := s.RGBA(0, 0, 0, 0.42)
			if activeCrop == nil {
				// Whole screen dimmed softly until the user starts dragging a region.
				p.Fill(r, scrim, 0)
			} else {
				cr := toDip(*activeCrop)
				// Four non-overlapping darkened bands outside the bright crystal-clear selection.
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: cr.Y - r.Y}, scrim, 0)
				p.Fill(ui.Rect{X: r.X, Y: cr.Y + cr.H, W: r.W, H: (r.Y + r.H) - (cr.Y + cr.H)}, scrim, 0)
				p.Fill(ui.Rect{X: r.X, Y: cr.Y, W: cr.X - r.X, H: cr.H}, scrim, 0)
				p.Fill(ui.Rect{X: cr.X + cr.W, Y: cr.Y, W: (r.X + r.W) - (cr.X + cr.W), H: cr.H}, scrim, 0)

				// Crisp accent selection outline + 8 anchor handles.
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

			// Draw committed + live red highlight boxes.
			red := s.Hex("#ef4444")
			whiteHalo := s.RGBA(255, 255, 255, 0.78)
			for _, box := range sess.Boxes {
				dr := toDip(box)
				p.Border(ui.Rect{X: dr.X - 1, Y: dr.Y - 1, W: dr.W + 2, H: dr.H + 2}, whiteHalo, 1, 2)
				p.Border(dr, red, 2.5, 2)
			}
			if dragging && tool.Peek() == 1 && draft.valid() {
				dr := toDip(draft)
				p.Border(dr, red, 2.5, 2)
			}
		}).Children(func() {
			ui.Image(sess.Bitmap).Fit(ui.FillBox).Style(s.Width(s.Fill), s.Height(s.Fill))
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
					ui.Text("拖拽框选截图区域 · 双击或 Enter 插入 · Esc / 右键取消").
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
			ui.Row().Label("截图浮动工具栏").Style(
				s.Position(s.Absolute), s.ZIndex(10),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Left(barX.Get()), s.Top(barY.Get()))
				}),
				s.Height(36), s.Padding(0, 8), s.Gap(4), s.Align(s.Center),
				s.Radius(8),
				s.Background(s.Hex("#1e2229")),
				s.BorderWidth(1), s.BorderColor(s.Hex("#3d4656")),
			).Children(func() {
				// Reselect vs Red Box mode
				ui.ButtonBase().Label("框选").Style(styleToolbarBtn, s.Dynamic(func() s.Attr {
					if tool.Get() == 0 {
						return s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent))
					}
					return s.Attr{}
				})).Tooltip("重新框选截图区域").OnClick(func() {
					tool.Set(0)
				}).Children(func() {
					ui.Icon(iconCrop).Style(styleIcon13)
					ui.Text("重选").Style(s.FontSize(11), s.NoWrap(true))
				})

				ui.ButtonBase().Label("红框").Style(styleToolbarBtn, s.Dynamic(func() s.Attr {
					if tool.Get() == 1 {
						return s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Hex("#ef4444")))
					}
					return s.Attr{}
				})).Tooltip("在选区内拖拽绘制红色标注框").OnClick(func() {
					tool.Set(1)
				}).Children(func() {
					ui.Icon(iconRect).Style(styleIcon13)
					ui.Text("红框").Style(s.FontSize(11), s.NoWrap(true))
				})

				ui.Show(func() bool {
					editRev.Get()
					return len(sess.Boxes) > 0
				}, func() {
					iconBtn(iconUndo, "撤销红框", "撤销上一个红框标注", true, func() {
						if len(sess.Boxes) > 0 {
							sess.Boxes = sess.Boxes[:len(sess.Boxes)-1]
							editRev.Update(func(v uint64) uint64 { return v + 1 })
							canvasEl.Repaint()
						}
					})
				})

				ui.Box().Style(styleDividerV)

				toolBtn(iconSave, "保存", "另存为 PNG ("+ui.ShortcutText(ui.Cmd, ui.KeyS)+")", func() {
					finishWith(cbs.OnSave)
				})
				toolBtn(iconCopy, "复制", "复制到剪贴板 ("+ui.ShortcutText(ui.Cmd, ui.KeyC)+")", func() {
					finishWith(cbs.OnCopy)
				})

				ui.PrimaryButton("完成").Style(s.Height(26), s.Padding(0, 12), s.FontSize(11)).
					Tooltip("插入到当前文档 (Enter / 双击选区)").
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
