package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func fittedRect(box ui.Rect, imgW, imgH int) ui.Rect {
	if box.W <= 0 || box.H <= 0 || imgW <= 0 || imgH <= 0 {
		return box
	}
	fw, fh := float32(imgW), float32(imgH)
	scale := box.W / fw
	if box.H/fh < scale {
		scale = box.H / fh
	}
	dw, dh := fw*scale, fh*scale
	return ui.Rect{
		X: box.X + (box.W-dw)/2,
		Y: box.Y + (box.H-dh)/2,
		W: dw,
		H: dh,
	}
}

func (e *editorWindow) openScreenshotStudio(sess *screenshotSession) {
	e.initSignals()
	e.shotSession = sess
	e.shotStudioOpen.Set(true)
}

func (e *editorWindow) closeScreenshotStudio() {
	e.initSignals()
	e.shotStudioOpen.Set(false)
	e.shotSession = nil
}

func (e *editorWindow) screenshotStudioDialogView() {
	ui.Dialog(e.shotStudioOpen, func(panel ui.Element) {
		sess := e.shotSession
		if sess == nil {
			return
		}
		panel.Label("截图编辑").Style(
			s.Width(820), s.MaxWidth(980),
			s.Padding(16), s.Gap(12), s.Radius(12),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		)

		tool := ui.NewSignal(sess.Tool) // 0 = crop, 1 = red highlight box
		editRev := ui.NewSignal[uint64](0)
		var dragging bool
		var draft shotRect
		var canvasEl ui.Element

		bumpEdit := func() {
			editRev.Update(func(v uint64) uint64 { return v + 1 })
			canvasEl.Repaint()
		}

		// Header row
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconCamera).Style(styleIcon14, s.TextColor(s.Palette.Accent))
			ui.Text("截图工作台").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Text("拖拽画面进行裁剪或框选标注").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Grow(1))
			ui.Text(func() string {
				editRev.Get()
				if sess.Crop != nil && sess.Crop.valid() {
					pr := sess.Crop.toPixels(sess.Width, sess.Height)
					return fmt.Sprintf("裁剪输出: %d × %d px（原图 %d × %d）", pr.Dx(), pr.Dy(), sess.Width, sess.Height)
				}
				return fmt.Sprintf("输出: %d × %d px", sess.Width, sess.Height)
			}).Style(s.FontSize(11), s.TextColor(s.Palette.Accent), s.NoWrap(true))
			iconBtn(iconClose, "关闭截图工作台", "取消 (Esc)", true, e.closeScreenshotStudio)
		})

		// Mode & edit controls toolbar
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Segmented(tool, "裁剪区域", "红框标注").Label("截图工具模式")

			ui.Box().Style(styleDividerV)

			toolBtn(iconCrop, "重置裁剪", "恢复完整截图区域", func() {
				sess.Crop = nil
				bumpEdit()
			})
			toolBtn(iconUndo, "撤销标注", "撤销最后一个红框标注", func() {
				if len(sess.Boxes) > 0 {
					sess.Boxes = sess.Boxes[:len(sess.Boxes)-1]
					bumpEdit()
				}
			})
			ui.Text(func() string {
				editRev.Get()
				if len(sess.Boxes) == 0 {
					return ""
				}
				return fmt.Sprintf("已添加 %d 个标注框", len(sess.Boxes))
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

			ui.Box().Style(s.Grow(1))
		})

		// Interactive GPU-rendered canvas with DrawOver crop scrim & red highlight boxes
		ui.Box().Ref(&canvasEl).Label("截图画布").Style(
			s.Width(s.Fill), s.Height(440),
			s.Radius(8), s.Overflow(s.Clip),
			s.Background(s.LightDark(s.Hex("#e8ecf2"), s.Hex("#101318"))),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Cursor(s.CursorCrosshair),
		).OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 && ev.Kind != ui.PointerCancel {
				return
			}
			b := canvasEl.Bounds()
			localBox := ui.Rect{W: b.W, H: b.H}
			imgRect := fittedRect(localBox, sess.Width, sess.Height)
			if imgRect.W <= 0 || imgRect.H <= 0 {
				return
			}
			nx := clamp01((ev.X - imgRect.X) / imgRect.W)
			ny := clamp01((ev.Y - imgRect.Y) / imgRect.H)

			switch ev.Kind {
			case ui.PointerPress:
				dragging = true
				draft = shotRect{X0: nx, Y0: ny, X1: nx, Y1: ny}
				canvasEl.Repaint()
			case ui.PointerMove:
				if dragging {
					draft.X1 = nx
					draft.Y1 = ny
					canvasEl.Repaint()
				}
			case ui.PointerRelease:
				if dragging {
					dragging = false
					draft.X1 = nx
					draft.Y1 = ny
					if draft.valid() {
						norm := draft.normalized()
						if tool.Peek() == 0 {
							sess.Crop = &norm
						} else {
							sess.Boxes = append(sess.Boxes, norm)
						}
					}
					bumpEdit()
				}
			case ui.PointerCancel:
				if dragging {
					dragging = false
					canvasEl.Repaint()
				}
			}
		}).DrawOver(func(p *ui.Painter, r ui.Rect) {
			imgRect := fittedRect(r, sess.Width, sess.Height)
			toDip := func(sr shotRect) ui.Rect {
				n := sr.normalized()
				return ui.Rect{
					X: imgRect.X + n.X0*imgRect.W,
					Y: imgRect.Y + n.Y0*imgRect.H,
					W: (n.X1 - n.X0) * imgRect.W,
					H: (n.Y1 - n.Y0) * imgRect.H,
				}
			}

			// Draw finalized red highlight boxes
			red := s.Hex("#ef4444")
			whiteHalo := s.RGBA(255, 255, 255, 0.75)
			for _, box := range sess.Boxes {
				dr := toDip(box)
				p.Border(ui.Rect{X: dr.X - 1, Y: dr.Y - 1, W: dr.W + 2, H: dr.H + 2}, whiteHalo, 1, 2)
				p.Border(dr, red, 2.5, 2)
			}

			// Determine active crop rectangle (live draft overrides committed crop while dragging in crop mode)
			var activeCrop *shotRect
			if dragging && tool.Peek() == 0 && draft.valid() {
				norm := draft.normalized()
				activeCrop = &norm
			} else if sess.Crop != nil && sess.Crop.valid() {
				activeCrop = sess.Crop
			}

			if activeCrop != nil {
				cr := toDip(*activeCrop)
				scrim := s.RGBA(10, 12, 16, 0.56)
				// Four non-overlapping darkened bands outside the selected crop box
				p.Fill(ui.Rect{X: imgRect.X, Y: imgRect.Y, W: imgRect.W, H: cr.Y - imgRect.Y}, scrim, 0)
				p.Fill(ui.Rect{X: imgRect.X, Y: cr.Y + cr.H, W: imgRect.W, H: (imgRect.Y + imgRect.H) - (cr.Y + cr.H)}, scrim, 0)
				p.Fill(ui.Rect{X: imgRect.X, Y: cr.Y, W: cr.X - imgRect.X, H: cr.H}, scrim, 0)
				p.Fill(ui.Rect{X: cr.X + cr.W, Y: cr.Y, W: (imgRect.X + imgRect.W) - (cr.X + cr.W), H: cr.H}, scrim, 0)

				// Crisp selection outline + corner handles
				p.Border(cr, s.Palette.Accent, 2, 0)
				const hs = float32(7)
				corners := [][2]float32{
					{cr.X - hs/2, cr.Y - hs/2},
					{cr.X + cr.W - hs/2, cr.Y - hs/2},
					{cr.X - hs/2, cr.Y + cr.H - hs/2},
					{cr.X + cr.W - hs/2, cr.Y + cr.H - hs/2},
				}
				for _, pt := range corners {
					p.Fill(ui.Rect{X: pt[0], Y: pt[1], W: hs, H: hs}, s.Palette.Accent, 2)
				}
			}

			// Live red annotation box preview while dragging
			if dragging && tool.Peek() == 1 && draft.valid() {
				dr := toDip(draft)
				p.Border(dr, red, 2.5, 2)
			}
		}).Children(func() {
			ui.Image(sess.Bitmap).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
		})

		// Action footer
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Button("另存为 PNG…").OnClick(func() {
				pngBytes, _, err := renderScreenshotOutput(sess.RawImage, sess.Crop, sess.Boxes)
				if err != nil {
					e.report(err)
					return
				}
				e.closeScreenshotStudio()
				e.saveScreenshotAsPNG(pngBytes)
			})
			ui.Button("复制到剪贴板").OnClick(func() {
				pngBytes, _, err := renderScreenshotOutput(sess.RawImage, sess.Crop, sess.Boxes)
				if err != nil {
					e.report(err)
					return
				}
				e.closeScreenshotStudio()
				go e.copyPNGBytes(pngBytes, "截图已复制到剪贴板")
			})

			ui.Box().Style(s.Grow(1))

			ui.Button("取消").OnClick(e.closeScreenshotStudio)
			ui.PrimaryButton("插入到文档").OnClick(func() {
				pngBytes, _, err := renderScreenshotOutput(sess.RawImage, sess.Crop, sess.Boxes)
				if err != nil {
					e.report(err)
					return
				}
				e.closeScreenshotStudio()
				e.insertScreenshotPNG(pngBytes)
			})
		})
	})
}

func (e *editorWindow) insertScreenshotPNG(pngBytes []byte) {
	tab := e.model.LastTextTab()
	if tab == nil {
		tab = e.model.NewTab()
		e.configureTabEditor(tab)
	}
	dir, _ := e.targetAssetDir(tab)
	saved, err := saveImageAsset(dir, "screenshot", pngBytes, ".png")
	if err != nil {
		e.report(err)
		return
	}
	e.insertImageRefAtCursor(saved, "截图")
}

func (e *editorWindow) saveScreenshotAsPNG(pngBytes []byte) {
	if e.win == nil {
		return
	}
	defaultName := fmt.Sprintf("screenshot-%s.png", time.Now().Format("20060102-150405"))
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      e.win,
			Title:       "保存截图",
			DefaultPath: defaultName,
			Filters:     []mygo.FileFilter{{Name: "PNG 图片", Extensions: []string{"png"}}},
		})
		if err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		if path == "" {
			return
		}
		if filepath.Ext(path) == "" {
			path += ".png"
		}
		if err := os.WriteFile(path, pngBytes, 0o644); err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		e.runOnUI(func() { e.notify("截图已保存: " + filepath.Base(path)) })
	}()
}
