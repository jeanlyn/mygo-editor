package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
)

// Refined obsidian-slate dark palette and warm-paper light palette.
// Independent color systems tuned for long-session readability and crisp hierarchy.
var chromeTheme = func() *ui.Theme {
	t := ui.DarkTheme()
	t.Dark = true
	t.Background = s.Hex("#181b20")
	t.Surface = s.Hex("#1e2229")
	t.SurfaceHover = s.Hex("#282e38")
	t.SurfacePressed = s.Hex("#323a47")
	t.Border = s.Hex("#2c323d")
	t.BorderStrong = s.Hex("#3d4656")
	t.Text = s.Hex("#e2e7ef")
	t.TextMuted = s.Hex("#8b95a5")
	t.Accent = s.Hex("#6aa9ff")
	t.AccentHover = s.Hex("#84b9ff")
	t.AccentPressed = s.Hex("#5496f2")
	t.AccentText = s.Hex("#0d1522")
	t.Selection = s.Hex("#2b4263")
	t.Focus = s.Hex("#6aa9ff")
	t.Warning = s.Hex("#e5b567")
	t.Success = s.Hex("#73c991")
	t.Danger = s.Hex("#f07178")
	t.Inverse = s.Hex("#e8edf5")
	t.InverseText = s.Hex("#16191e")
	t.Radius = 6
	t.Spacing = 3
	t.FontSize = 12
	t.TooltipDelay = 350 * time.Millisecond
	return t
}()

var lightChromeTheme = func() *ui.Theme {
	t := ui.LightTheme()
	t.Dark = false
	t.Background = s.Hex("#f8f9fb")
	t.Surface = s.Hex("#ffffff")
	t.SurfaceHover = s.Hex("#eef2f7")
	t.SurfacePressed = s.Hex("#e1e7f0")
	t.Border = s.Hex("#dde3ec")
	t.BorderStrong = s.Hex("#c3ccd9")
	t.Text = s.Hex("#1b222c")
	t.TextMuted = s.Hex("#626e80")
	t.Accent = s.Hex("#2563eb")
	t.AccentHover = s.Hex("#1d4ed8")
	t.AccentPressed = s.Hex("#1e40af")
	t.AccentText = s.Hex("#ffffff")
	t.Selection = s.Hex("#cfe0fc")
	t.Focus = s.Hex("#2563eb")
	t.Warning = s.Hex("#b45309")
	t.Success = s.Hex("#15803d")
	t.Danger = s.Hex("#dc2626")
	t.Inverse = s.Hex("#1b222c")
	t.InverseText = s.Hex("#f8f9fb")
	t.Radius = 6
	t.Spacing = 3
	t.FontSize = 12
	t.TooltipDelay = 350 * time.Millisecond
	return t
}()

var codeTheme = func() *editor.Theme {
	t := editor.DefaultTheme(chromeTheme)
	t.Background = chromeTheme.Background
	t.ActiveLine = s.Hex("#20252e")
	t.ActiveLineGutter = s.Hex("#20252e")
	t.GutterBorder = s.Hex("#242933")
	t.LineNumber = s.Hex("#586274")
	t.ActiveLineNumber = s.Hex("#c8d2e0")
	t.IndentGuide = s.Hex("#272d37")
	t.WrapGuide = s.Hex("#242a33")
	for k, c := range map[editor.TokenKind]string{
		editor.TokenKeyword:  "#c7a4f0",
		editor.TokenOperator: "#a7b5c8",
		editor.TokenType:     "#e5be82",
		editor.TokenFunction: "#7cb3f7",
		editor.TokenString:   "#98cc8e",
		editor.TokenNumber:   "#e0a875",
		editor.TokenComment:  "#6c7788",
		editor.TokenProperty: "#a9c5e3",
		editor.TokenConstant: "#e0a875",
	} {
		t.Tokens[k].Color = s.Hex(c)
	}
	return t
}()

var lightCodeTheme = func() *editor.Theme {
	t := editor.DefaultTheme(lightChromeTheme)
	t.Background = lightChromeTheme.Background
	t.ActiveLine = s.Hex("#eef3fa")
	t.ActiveLineGutter = s.Hex("#eef3fa")
	t.GutterBorder = s.Hex("#e4e9f1")
	t.LineNumber = s.Hex("#94a0b2")
	t.ActiveLineNumber = s.Hex("#2c3645")
	t.IndentGuide = s.Hex("#e6ebf2")
	t.WrapGuide = s.Hex("#e6ebf2")
	for k, c := range map[editor.TokenKind]string{
		editor.TokenKeyword:  "#7c3aed",
		editor.TokenOperator: "#475569",
		editor.TokenType:     "#b45309",
		editor.TokenFunction: "#1d4ed8",
		editor.TokenString:   "#15803d",
		editor.TokenNumber:   "#c2410c",
		editor.TokenComment:  "#8896a8",
		editor.TokenProperty: "#0f766e",
		editor.TokenConstant: "#c2410c",
	} {
		t.Tokens[k].Color = s.Hex(c)
	}
	return t
}()

func (e *editorWindow) currentChromeTheme() *ui.Theme {
	if e.signalsReady && !e.darkMode.Peek() {
		return lightChromeTheme
	}
	return chromeTheme
}

func (e *editorWindow) currentCodeTheme() *editor.Theme {
	if e.signalsReady && !e.darkMode.Peek() {
		return lightCodeTheme
	}
	return codeTheme
}

// Reusable style tokens for consistent rhythm, spacing, and crisp visual states.
var (
	styleRoot = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
		s.Position(s.Relative),
	)
	styleTopBar = s.Of(
		s.Height(42), s.Width(s.Fill),
		s.Padding(0, 12), s.Gap(4),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)
	styleDividerV = s.Of(
		s.Width(1), s.Height(16),
		s.Background(s.Palette.Border),
		s.NoShrink(true),
	)
	styleToolbarBtn = s.Of(
		s.Height(28), s.Padding(0, 8), s.Gap(5),
		s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	styleToolbarIconBtn = s.Of(
		s.Width(28), s.Height(28),
		s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	styleTinyIconBtn = s.Of(
		s.Width(24), s.Height(24),
		s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	styleStatusPill = s.Of(
		s.Height(22), s.Padding(0, 7), s.Gap(4),
		s.Radius(4), s.Align(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	styleIcon14 = s.Of(s.Width(14), s.Height(14), s.NoShrink(true))
	styleIcon13 = s.Of(s.Width(13), s.Height(13), s.NoShrink(true))
	styleIcon12 = s.Of(s.Width(12), s.Height(12), s.NoShrink(true))
	styleSidebarBg = s.LightDark(s.Hex("#f3f5f8"), s.Hex("#1a1e24"))
	styleActiveRow = s.LightDark(s.Hex("#e3ecfb"), s.Hex("#283344"))
)

func toolBtn(icon *ui.SVG, label, tip string, onClick func()) ui.Element {
	b := ui.ButtonBase().Style(styleToolbarBtn).OnClick(onClick).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(styleIcon14)
		}
		if label != "" {
			ui.Text(label).Style(s.FontSize(12), s.NoWrap(true))
		}
	})
	if label != "" {
		b.Label(label)
	}
	if tip != "" {
		b.Tooltip(tip)
	}
	return b
}

func iconBtn(icon *ui.SVG, label, tip string, compact bool, onClick func()) ui.Element {
	st := styleToolbarIconBtn
	ico := styleIcon14
	if compact {
		st = styleTinyIconBtn
		ico = styleIcon13
	}
	b := ui.ButtonBase().Label(label).Style(st).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(ico)
	})
	if tip != "" {
		b.Tooltip(tip)
	}
	return b
}

func (e *editorWindow) view() {
	c := ui.Current()
	e.uiCtx = c
	e.initSignals()
	e.syncActiveLangSignal()
	e.syncWindowTitle()

	// Apply initial theme and keep it synced with darkMode signal.
	c.SetTheme(e.currentChromeTheme())
	ui.Effect(func() {
		dark := e.darkMode.Get()
		ui.Untrack(func() struct{} {
			if dark {
				c.SetTheme(chromeTheme)
			} else {
				c.SetTheme(lightChromeTheme)
			}
			return struct{}{}
		})
	})

	// Keep active tab language synced with the status bar select.
	ui.Effect(func() {
		lang := e.langSig.Get()
		if e.syncingLang {
			return
		}
		ui.Untrack(func() struct{} {
			if t := e.model.Active(); t != nil && t.Kind == tabKindText && t.Language != lang {
				t.Language = lang
				applyTabLanguage(t)
				t.Code.Refresh()
				e.bump()
			}
			return struct{}{}
		})
	})

	// Track active tab ID cleanly so editor panes do not remount on unrelated updates.
	activeTabID := ui.NewMemo(func() uint64 {
		e.rev.Get()
		return e.model.ActiveID
	})

	// Keep window title dirty dot synced live as the user edits text.
	ui.Effect(func() {
		_ = activeTabID.Get()
		t := e.model.Active()
		if t != nil && t.Kind == tabKindText && t.Code != nil {
			t.Code.Version()
		}
		ui.Untrack(func() struct{} {
			e.syncWindowTitle()
			return struct{}{}
		})
	})

	// Global keyboard shortcuts inside the window.
	ui.Shortcut(ui.Cmd, ui.KeyK, e.openPalette)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyP, e.openPalette)
	ui.Shortcut(ui.Cmd, ui.KeyB, e.toggleSidebar)
	ui.Shortcut(ui.Cmd, ui.KeyE, e.toggleLivePreview)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyT, e.toggleTheme)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyI, e.insertImageFilesDialog)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyV, e.pasteImageFromClipboard)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyX, func() { e.startScreenshot(CaptureRegion) })
	ui.Shortcut(ui.Alt, ui.KeyZ, e.toggleWrap)
	ui.Shortcut(ui.Cmd, ui.KeyEqual, func() { e.adjustFontSize(1) })
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() { e.adjustFontSize(-1) })
	ui.Shortcut(ui.Cmd, ui.Key0, e.resetFontSize)

	root := ui.Column().Style(styleRoot).
		OnFileDragOver(func(over bool) { e.dragOver.Set(over) }).
		OnFileDrop(func(files []string) {
			e.dragOver.Set(false)
			e.handleDroppedFiles(files)
		})

	root.Children(func() {
		e.topBarView()

		collapsed := ui.NewMemo(func() bool { return !e.sidebarOpen.Get() })
		ui.Split(e.sidebarWidth, e.projectView, func() {
			e.editorPaneView(activeTabID)
		}).
			Collapsed(collapsed).
			Reset(244).
			Limits(ui.SplitLimits{FirstMin: 180, FirstMax: 440, SecondMin: 360}).
			Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))

		e.statusBarView(activeTabID)

		// Drag & drop visual overlay.
		ui.Show(e.dragOver, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
				s.ZIndex(50),
				s.Background(s.LightDark(s.RGBA(248, 249, 251, 0.86), s.RGBA(18, 21, 26, 0.84))),
				s.Align(s.Center), s.Justify(s.Center),
				s.Padding(24),
			).Children(func() {
				ui.Column().Style(
					s.Padding(24, 36), s.Gap(8), s.Radius(12),
					s.Align(s.Center),
					s.Background(s.Palette.Surface),
					s.BorderWidth(2), s.BorderColor(s.Palette.Accent),
				).Children(func() {
					ui.Icon(iconFile).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.Accent))
					ui.Text("释放以打开文件或插入图片").Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					ui.Text("支持文本/代码文件、文件夹与常见图片格式").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})

	// Command Palette, Image Lightbox & Screenshot Studio overlays.
	e.paletteView()
	e.lightboxDialogView()
	e.screenshotStudioDialogView()
}

func (e *editorWindow) topBarView() {
	c := ui.Current()
	titleBar := c.TitleBar()
	ui.Row().DragWindow().Style(
		styleTopBar,
		s.Dynamic(func() s.Attr {
			b := titleBar.Get()
			h := b.Height
			if h < 42 {
				h = 42
			}
			left := float32(12)
			if b.Left > 0 {
				left = b.Left + 10
			}
			right := float32(12)
			if b.Right > 0 {
				right = b.Right + 10
			}
			return s.Of(s.Height(h), s.Padding(0, right, 0, left))
		}),
	).Children(func() {
		// Brand mark
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(0, 4, 0, 0), s.NoShrink(true)).Children(func() {
			ui.Box().Style(
				s.Width(20), s.Height(20), s.Radius(5),
				s.Background(s.Palette.Accent),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Text("S").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
			})
		})

		// Sidebar toggle button (labeled "项目" for clarity and layout tests).
		ui.ButtonBase().Label("项目").
			Style(styleToolbarBtn, s.Dynamic(func() s.Attr {
				if e.sidebarOpen.Get() {
					return s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text))
				}
				return s.Attr{}
			})).
			Tooltip("切换项目侧边栏 (" + ui.ShortcutText(ui.Cmd, ui.KeyB) + ")").
			OnClick(e.toggleSidebar).
			Children(func() {
				ui.Icon(iconSidebar).Style(styleIcon14)
				ui.Text("项目").Style(s.FontSize(12), s.NoWrap(true))
			})

		ui.Box().Style(styleDividerV)

		toolBtn(iconPlus, "新建", "新建空白文件 ("+ui.ShortcutText(ui.Cmd, ui.KeyN)+")", e.newTab)
		toolBtn(iconFile, "打开", "打开文件… ("+ui.ShortcutText(ui.Cmd, ui.KeyO)+")", e.openFiles)
		toolBtn(iconFolder, "文件夹", "打开项目文件夹… ("+ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyO)+")", e.openFolder)

		// Save button highlights subtly when active tab has unsaved edits.
		ui.ButtonBase().Label("保存").
			Style(styleToolbarBtn, s.Dynamic(func() s.Attr {
				e.rev.Get()
				t := e.model.Active()
				dirty := false
				if t != nil && t.Kind == tabKindText && t.Code != nil {
					t.Code.Version()
					dirty = t.Dirty()
				}
				if dirty {
					return s.Of(s.TextColor(s.Palette.Accent), s.FontWeight(s.Medium))
				}
				return s.Attr{}
			})).
			Tooltip("保存当前文件 (" + ui.ShortcutText(ui.Cmd, ui.KeyS) + ")").
			OnClick(func() { e.save(false) }).
			Children(func() {
				ui.Icon(iconSave).Style(styleIcon14)
				ui.Text("保存").Style(s.FontSize(12), s.NoWrap(true))
			})

		ui.Box().Style(styleDividerV)

		toolBtn(iconImage, "插图", "插入图片文件 ("+ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyI)+")", e.insertImageFilesDialog)

		ui.MenuButton("", func(m *ui.Menu) {
			m.Item("区域截图").Shortcut(ui.Cmd|ui.Shift, ui.KeyX).OnClick(func() { e.startScreenshot(CaptureRegion) })
			m.Item("隐藏窗口后区域截图").OnClick(func() { e.startScreenshot(CaptureRegionHide) })
			m.Separator()
			m.Item("全屏截图（隐藏窗口）").OnClick(func() { e.startScreenshot(CaptureFullScreen) })
			m.Item("延时 3 秒截图").OnClick(func() { e.startScreenshot(CaptureDelayed) })
			m.Separator()
			m.Item("粘贴剪贴板图片").Shortcut(ui.Cmd|ui.Shift, ui.KeyV).OnClick(e.pasteImageFromClipboard)
		}).Label("截图").Style(styleToolbarBtn).Tooltip("1:1 框选截屏与标注 (" + ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyX) + ")").Children(func() {
			ui.Icon(iconCamera).Style(styleIcon14)
			ui.Text("截图").Style(s.FontSize(12), s.NoWrap(true))
		})

		ui.MenuButton("", func(m *ui.Menu) {
			m.Item("导出为 PDF (.pdf)…").OnClick(func() { e.exportActiveDoc("pdf") })
			m.Item("导出为 Word (.docx)…").OnClick(func() { e.exportActiveDoc("docx") })
		}).Label("导出").Style(styleToolbarBtn).Tooltip("将当前文档导出为 PDF 或 Word (.docx) 发给他人查看").Children(func() {
			ui.Icon(iconExport).Style(styleIcon14)
			ui.Text("导出").Style(s.FontSize(12), s.NoWrap(true))
		})

		ui.Box().Style(s.Grow(1))

		// Search / Replace / Go to line / Command Palette / Theme toggle
		iconBtn(iconSearch, "查找", "查找 ("+ui.ShortcutText(ui.Cmd, ui.KeyF)+")", false, func() { e.command(editor.Find) })
		iconBtn(iconReplace, "替换", "查找并替换 ("+ui.ShortcutText(ui.Cmd|ui.Alt, ui.KeyF)+")", false, func() { e.command(editor.FindReplace) })
		iconBtn(iconGoto, "跳转行", "跳转到行 (Ctrl+G)", false, func() { e.command(editor.GoToLine) })

		ui.Box().Style(styleDividerV)

		ui.ButtonBase().Label("命令面板").
			Style(s.Of(
				s.Height(26), s.Padding(0, 9), s.Gap(6),
				s.Radius(6), s.Align(s.Center),
				s.Background(s.Palette.Background),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.TextColor(s.Palette.TextMuted),
				s.Cursor(s.CursorPointer),
				s.Hover(s.BorderColor(s.Palette.BorderStrong), s.TextColor(s.Palette.Text)),
			)).
			Tooltip("打开命令面板 (" + ui.ShortcutText(ui.Cmd, ui.KeyK) + ")").
			OnClick(e.openPalette).
			Children(func() {
				ui.Icon(iconCommand).Style(styleIcon12)
				ui.Text("命令").Style(s.FontSize(11), s.NoWrap(true))
				ui.Text(ui.ShortcutText(ui.Cmd, ui.KeyK)).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})

		ui.ButtonBase().Label("切换主题").
			Style(styleToolbarIconBtn).
			Tooltip(func() string {
				if e.darkMode.Get() {
					return "切换为浅色主题 (" + ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyT) + ")"
				}
				return "切换为深色主题 (" + ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyT) + ")"
			}).
			OnClick(e.toggleTheme).
			Children(func() {
				ui.Dynamic(func() {
					if e.darkMode.Get() {
						ui.Icon(iconSun).Style(styleIcon14)
					} else {
						ui.Icon(iconMoon).Style(styleIcon14)
					}
				})
			})
	})
}

func (e *editorWindow) editorPaneView(activeTabID *ui.Memo[uint64]) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		// Tab strip
		ui.Row().Style(
			s.Height(36), s.Width(s.Fill),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
			s.Align(s.Center),
		).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(36), s.Overflow(s.ScrollX), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					e.rev.Get()
					for _, item := range e.model.Tabs {
						t := item
						active := t.ID == e.model.ActiveID
						displayName := e.model.DisambiguatedName(t)
						tabTip := t.Path
						if tabTip == "" {
							tabTip = "未保存的空白文件"
						}
						tabRow := ui.Row().Style(
							s.Height(36), s.Padding(0, 6, 0, 10), s.Gap(6),
							s.Align(s.Center), s.NoShrink(true),
							s.BorderWidth(0, 1, 2, 0),
							func() s.Attr {
								if active {
									return s.Of(
										s.Background(s.Palette.Background),
										s.BorderColor(s.Palette.Border),
									)
								}
								return s.Of(
									s.Background(s.Palette.Surface),
									s.BorderColor(s.Palette.Border),
									s.Hover(s.Background(s.Palette.SurfaceHover)),
								)
							}(),
						).ContextMenu(func(m *ui.Menu) {
							m.Item("关闭标签").OnClick(func() { e.closeTab(t) })
							m.Item("关闭其他标签").Disabled(len(e.model.Tabs) <= 1).OnClick(func() { e.closeOtherTabs(t) })
							m.Separator()
							m.Item("复制路径").Disabled(t.Path == "").OnClick(func() {
								e.copyText(t.Path, "已复制文件路径")
							})
							if t.Kind == tabKindText {
								m.Item("另存为…").OnClick(func() {
									e.model.Activate(t.ID)
									e.bump()
									e.save(true)
								})
							}
						})
						tabRow.Children(func() {
							// Active top accent stripe via thin indicator dot + text button
							selectBtn := ui.ButtonBase().Label(displayName).
								Style(
									s.Height(34), s.Padding(0, 2), s.Gap(6),
									s.Align(s.Center), s.Cursor(s.CursorPointer),
								).
								Tooltip(tabTip).
								OnClick(func() {
									e.model.Activate(t.ID)
									e.bump()
								})
							selectBtn.Children(func() {
								if t.Kind == tabKindImage {
									ui.Icon(iconImage).Style(styleIcon12, s.TextColor(s.Palette.Accent))
								} else if active {
									ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Accent), s.NoShrink(true))
								}
								nameColor := s.Palette.TextMuted
								weight := s.Regular
								if active {
									nameColor = s.Palette.Text
									weight = s.Medium
								}
								ui.Text(displayName).Style(s.FontSize(12), s.FontWeight(weight), s.TextColor(nameColor), s.NoWrap(true))
								if t.Kind == tabKindText && t.Code != nil {
									ui.Show(func() bool {
										t.Code.Version()
										return t.Dirty()
									}, func() {
										ui.Text("●").Style(s.FontSize(8), s.TextColor(s.Palette.Warning))
									})
								}
							})

							ui.ButtonBase().Label("关闭 " + displayName).
								Style(
									s.Width(20), s.Height(20), s.Radius(4),
									s.Align(s.Center), s.Justify(s.Center),
									s.TextColor(s.Palette.TextMuted),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
								).
								Tooltip("关闭标签").
								OnClick(func() { e.closeTab(t) }).
								Children(func() {
									ui.Icon(iconClose).Style(s.Width(11), s.Height(11))
								})
						})
					}
				})
			})

			// New tab button pinned cleanly at the right edge of the tab bar
			ui.Box().Style(s.Padding(0, 6), s.NoShrink(true)).Children(func() {
				iconBtn(iconPlus, "新建标签", "新建标签 ("+ui.ShortcutText(ui.Cmd, ui.KeyN)+")", true, e.newTab)
			})
		})

		// Breadcrumb + quick editor controls bar
		ui.Row().Style(
			s.Height(30), s.Width(s.Fill),
			s.Padding(0, 14), s.Gap(8),
			s.Align(s.Center),
			s.Background(s.Palette.Background),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			crumbBtn := ui.ButtonBase().
				Style(
					s.Grow(1), s.MinWidth(0), s.Height(22), s.Padding(0, 4),
					s.Radius(4), s.Align(s.Center), s.Justify(s.Start),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).
				Tooltip("点击复制当前文件路径").
				OnClick(func() {
					if t := e.model.Active(); t != nil && t.Path != "" {
						e.copyText(t.Path, "已复制路径: "+t.Name)
					}
				})
			crumbBtn.Children(func() {
				ui.Text(func() string {
					e.rev.Get()
					return e.activeBreadcrumb()
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})

			// Obsidian Live Preview toggle (for Markdown & untitled tabs)
			ui.Show(func() bool {
				e.rev.Get()
				return isMarkdownLiveTab(e.model.Active())
			}, func() {
				ui.ButtonBase().Label("实时预览").
					Style(styleStatusPill, s.Dynamic(func() s.Attr {
						if e.livePreview.Get() {
							return s.TextColor(s.Palette.Accent)
						}
						return s.Attr{}
					})).
					Tooltip("切换 Obsidian 实时预览 / Markdown 源码 (" + ui.ShortcutText(ui.Cmd, ui.KeyE) + ")").
					OnClick(e.toggleLivePreview).
					Children(func() {
						ui.Icon(iconEye).Style(styleIcon12)
						ui.Text(func() string {
							if e.livePreview.Get() {
								return "实时预览"
							}
							return "源码模式"
						}).Style(s.FontSize(11), s.NoWrap(true))
					})
			})

			// Inline image preview toggle (for text tabs)
			ui.Show(func() bool {
				_ = activeTabID.Get()
				t := e.model.Active()
				return t != nil && t.Kind == tabKindText
			}, func() {
				ui.ButtonBase().Label("内联图片").
					Style(styleStatusPill, s.Dynamic(func() s.Attr {
						if e.inlineImages.Get() {
							return s.TextColor(s.Palette.Accent)
						}
						return s.Attr{}
					})).
					Tooltip("开启/关闭编辑器内图片实时预览").
					OnClick(e.toggleInlineImages).
					Children(func() {
						ui.Icon(iconImage).Style(styleIcon12)
						ui.Text(func() string {
							if e.inlineImages.Get() {
								return "图片预览: 开"
							}
							return "图片预览: 关"
						}).Style(s.FontSize(11), s.NoWrap(true))
					})
			})

			// Font zoom controls
			ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.ButtonBase().Label("缩小字号").
					Style(styleTinyIconBtn).
					Tooltip("缩小字号 (" + ui.ShortcutText(ui.Cmd, ui.KeyMinus) + ")").
					OnClick(func() { e.adjustFontSize(-1) }).
					Children(func() { ui.Text("A-").Style(s.FontSize(10), s.FontWeight(s.Medium)) })
				ui.ButtonBase().Label("重置字号").
					Style(s.Of(s.Height(22), s.Padding(0, 5), s.Radius(4), s.Align(s.Center), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))).
					Tooltip("重置为默认字号 14px (" + ui.ShortcutText(ui.Cmd, ui.Key0) + ")").
					OnClick(e.resetFontSize).
					Children(func() {
						ui.Text(func() string { return fmt.Sprintf("%.0fpx", e.fontSize.Get()) }).Style(s.FontSize(10), s.NoWrap(true))
					})
				ui.ButtonBase().Label("放大字号").
					Style(styleTinyIconBtn).
					Tooltip("放大字号 (" + ui.ShortcutText(ui.Cmd, ui.KeyEqual) + ")").
					OnClick(func() { e.adjustFontSize(1) }).
					Children(func() { ui.Text("A+").Style(s.FontSize(10), s.FontWeight(s.Medium)) })
			})
		})

		// Active editor viewport (only rebuilds when active tab ID actually changes!)
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				id := activeTabID.Get()
				var tab *editorTab
				for _, t := range e.model.Tabs {
					if t.ID == id {
						tab = t
						break
					}
				}
				if tab == nil {
					return
				}
				if tab.Kind == tabKindImage {
					e.imageTabView(tab)
					return
				}
				if tab.Kind == tabKindText && tab.Code != nil {
					e.configureTabEditor(tab)
					ui.Effect(func() {
						tab.Code.Version()
						_ = tab.Code.Selections()
						_, _, _ = tab.Code.MarkedRange()
						_ = e.inlineImages.Get()
						_ = e.livePreview.Get()
						_ = e.imgCacheRev.Get()
						_ = e.selectedImgKey.Get()
						_ = e.fontSize.Get()
						e.rev.Get()
						ui.Untrack(func() struct{} {
							e.applyEditorVisuals(tab)
							return struct{}{}
						})
					})
					editor.View(tab.Code).Style(s.Width(s.Fill), s.Height(s.Fill)).AutoFocus()
				}
			})
		})
	})
}

func (e *editorWindow) activeBreadcrumb() string {
	tab := e.model.Active()
	if tab == nil {
		return ""
	}
	if tab.Path == "" {
		return "未保存的新文件"
	}
	if e.project != nil {
		if rel, err := filepath.Rel(e.project.Root.Path, tab.Path); err == nil && !strings.HasPrefix(rel, "..") {
			return e.project.Root.Name + "  /  " + strings.ReplaceAll(rel, string(filepath.Separator), "  /  ")
		}
	}
	return tab.Path
}

func (e *editorWindow) statusBarView(activeTabID *ui.Memo[uint64]) {
	ui.Row().Style(
		s.Height(28), s.Width(s.Fill),
		s.Padding(0, 12), s.Gap(10),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		// Left: live save status dot + message + tab count
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Dynamic(func() s.Attr {
				_ = activeTabID.Get()
				if e.busySig.Get() {
					return s.Background(s.Palette.Accent)
				}
				t := e.model.Active()
				if t != nil && t.Kind == tabKindText && t.Code != nil {
					t.Code.Version()
					if t.Path == "" || t.Dirty() {
						return s.Background(s.Palette.Warning)
					}
				}
				return s.Background(s.Palette.Success)
			}))
			ui.Text(func() string {
				_ = activeTabID.Get()
				if e.busySig.Get() {
					return "处理中 · 暂停编辑"
				}
				t := e.model.Active()
				if t == nil {
					return "就绪"
				}
				if t.Kind == tabKindImage {
					return fmt.Sprintf("图片 · %d × %d", t.ImageWidth, t.ImageHeight)
				}
				if t.Code != nil {
					t.Code.Version()
				}
				if t.Path == "" {
					return "尚未保存"
				}
				if t.Dirty() {
					return "未保存修改"
				}
				return "已保存"
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

			ui.Text("·").Style(s.FontSize(11), s.TextColor(s.Palette.BorderStrong))

			ui.Text(func() string {
				e.rev.Get()
				return fmt.Sprintf("%d 个标签", len(e.model.Tabs))
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		})

		ui.Box().Style(s.Grow(1))

		// Right: interactive cursor info, encoding/line ending, soft wrap, syntax language
		ui.Show(func() bool {
			_ = activeTabID.Get()
			t := e.model.Active()
			return t != nil && t.Kind == tabKindText && t.Code != nil
		}, func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				// Clickable cursor / line count pill -> GoToLine
				ui.ButtonBase().Label("光标位置").
					Style(styleStatusPill).
					Tooltip("点击跳转到指定行 (Ctrl+G)").
					OnClick(func() { e.command(editor.GoToLine) }).
					Children(func() {
						ui.Text(func() string {
							_ = activeTabID.Get()
							t := e.model.Active()
							if t == nil || t.Code == nil {
								return ""
							}
							t.Code.Version()
							pos := t.Code.CursorPos()
							line := t.Code.Buffer.Line(pos.Line)
							col := utf8.RuneCountInString(line[:min(pos.Col, len(line))]) + 1
							lines := t.Code.Buffer.LineCount()
							sel := t.Code.SelectedText()
							if sel != "" {
								return fmt.Sprintf("行 %d, 列 %d · 已选 %d 字符 · 共 %d 行", pos.Line+1, col, utf8.RuneCountInString(sel), lines)
							}
							return fmt.Sprintf("行 %d, 列 %d · 共 %d 行", pos.Line+1, col, lines)
						}).Style(s.FontSize(11), s.NoWrap(true))
					})

				// Clickable LF/CRLF pill
				ui.ButtonBase().Label("切换换行符").
					Style(styleStatusPill).
					Tooltip("点击切换 LF / CRLF 换行符").
					OnClick(e.toggleLineEnding).
					Children(func() {
						ui.Text(func() string {
							_ = activeTabID.Get()
							t := e.model.Active()
							if t == nil || t.Code == nil {
								return "UTF-8 · LF"
							}
							t.Code.Version()
							ending := "LF"
							if t.Code.Buffer.LineEnding() == "\r\n" {
								ending = "CRLF"
							}
							return "UTF-8 · " + ending
						}).Style(s.FontSize(11), s.NoWrap(true))
					})

				// Soft wrap toggle pill
				ui.ButtonBase().Label("自动换行").
					Style(styleStatusPill, s.Dynamic(func() s.Attr {
						e.rev.Get()
						if t := e.model.Active(); t != nil && t.Wrap {
							return s.TextColor(s.Palette.Accent)
						}
						return s.Attr{}
					})).
					Tooltip("切换自动换行 (Alt+Z)").
					OnClick(e.toggleWrap).
					Children(func() {
						ui.Icon(iconWrap).Style(styleIcon12)
						ui.Text(func() string {
							e.rev.Get()
							if t := e.model.Active(); t != nil && t.Wrap {
								return "换行: 开"
							}
							return "换行: 关"
						}).Style(s.FontSize(11), s.NoWrap(true))
					})

				ui.Select(e.langSig, languageOptions).
					Label("语法高亮语言").
					Style(s.Width(108), s.Height(22), s.FontSize(11))
			})
		})
	})
}

func (e *editorWindow) paletteView() {
	items := ui.NewMemoFunc(func() []command.Item {
		e.rev.Get()
		dark := e.darkMode.Get()
		sidebar := e.sidebarOpen.Get()
		themeLabel := "切换为浅色主题"
		if !dark {
			themeLabel = "切换为深色主题"
		}
		sidebarLabel := "隐藏项目侧边栏"
		if !sidebar {
			sidebarLabel = "显示项目侧边栏"
		}
		out := []command.Item{
			{ID: "new", Title: "新建空白文件", Detail: "创建新的编辑标签", Keywords: "new file tab", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyN}},
			{ID: "open", Title: "打开文件…", Detail: "从磁盘打开一个或多个文件", Keywords: "open file", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}},
			{ID: "folder", Title: "打开项目文件夹…", Detail: "在侧边栏浏览项目目录", Keywords: "open folder workspace project", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyO}},
			{ID: "save", Title: "保存当前文件", Keywords: "save write", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
			{ID: "save-as", Title: "另存为…", Keywords: "save as export", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}},
			{ID: "export-pdf", Title: "导出为 PDF (.pdf)…", Detail: "将当前文档及内联图片排版分页导出为 PDF", Keywords: "export pdf print share"},
			{ID: "export-docx", Title: "导出为 Word (.docx)…", Detail: "将当前文档及图片打包为可编辑的 Word 文档", Keywords: "export word docx doc share"},
			{ID: "insert-image", Title: "插入图片…", Detail: "选择本地图片并插入到当前文档（支持内联预览）", Keywords: "insert image photo picture", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyI}},
			{ID: "paste-image", Title: "粘贴剪贴板图片", Detail: "将剪贴板中的图片保存到 assets 并插入文档", Keywords: "paste image clipboard", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyV}},
			{ID: "shot-region", Title: "区域截图（不隐藏当前窗口）", Detail: "直接进入 1:1 全屏框选蒙层，支持红框/线条/箭头/手写/文字标注", Keywords: "screenshot capture region snip", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyX}},
			{ID: "shot-region-hide", Title: "隐藏窗口后区域截图", Detail: "先隐藏 SnapNote 再进入 1:1 全屏框选蒙层", Keywords: "screenshot capture region hide behind"},
			{ID: "shot-full", Title: "全屏截图（隐藏窗口）", Detail: "短暂隐藏编辑器并截取整个桌面，进入裁剪工作台", Keywords: "screenshot capture fullscreen desktop"},
			{ID: "shot-delay", Title: "延时 3 秒截图", Detail: "等待 3 秒切换到其他应用后自动截屏", Keywords: "screenshot capture delay timer"},
			{ID: "toggle-live-preview", Title: "切换 Obsidian 实时预览 / 源码模式", Detail: "Markdown 标题、粗斜体、复选框、表格与图片即写即见", Keywords: "obsidian markdown live preview source", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyE}},
			{ID: "md-bold", Title: "Markdown: 粗体 (**text**)", Keywords: "markdown bold strong"},
			{ID: "md-italic", Title: "Markdown: 斜体 (*text*)", Keywords: "markdown italic emphasis"},
			{ID: "md-code", Title: "Markdown: 行内代码 (`code`)", Keywords: "markdown inline code"},
			{ID: "md-strike", Title: "Markdown: 删除线 (~~text~~)", Keywords: "markdown strikethrough"},
			{ID: "md-task", Title: "Markdown: 切换待办复选框 (- [ ])", Keywords: "markdown task todo checkbox"},
			{ID: "md-table", Title: "Markdown: 插入表格模板", Keywords: "markdown table insert"},
			{ID: "md-callout", Title: "Markdown: 插入提示引用块", Keywords: "markdown callout quote"},
			{ID: "toggle-inline-images", Title: "切换编辑器内联图片预览", Keywords: "inline image preview toggle"},
			{ID: "find", Title: "查找文本", Keywords: "find search", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyF}},
			{ID: "replace", Title: "查找并替换", Keywords: "replace substitute", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Alt, Key: ui.KeyF}},
			{ID: "goto", Title: "跳转到指定行", Keywords: "goto line jump", Shortcut: command.Shortcut{Mods: ui.Ctrl, Key: ui.KeyG}},
			{ID: "complete", Title: "触发代码补全 / Markdown 模板", Detail: "显示当前语言关键字、代码片段与标识符建议", Keywords: "autocomplete completion snippet suggest", Shortcut: command.Shortcut{Mods: ui.Ctrl, Key: ui.KeySpace}},
			{ID: "sidebar", Title: sidebarLabel, Keywords: "sidebar tree explorer", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyB}},
			{ID: "wrap", Title: "切换自动换行", Keywords: "wrap soft wrap", Shortcut: command.Shortcut{Mods: ui.Alt, Key: ui.KeyZ}},
			{ID: "eol", Title: "切换换行符 (LF / CRLF)", Keywords: "line ending lf crlf"},
			{ID: "theme", Title: themeLabel, Keywords: "theme dark light appearance", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyT}},
			{ID: "font-up", Title: "放大编辑器字号", Keywords: "font zoom larger", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyEqual}},
			{ID: "font-down", Title: "缩小编辑器字号", Keywords: "font zoom smaller", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyMinus}},
			{ID: "font-reset", Title: "重置编辑器字号 (14px)", Keywords: "font zoom reset", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key0}},
			{ID: "close-tab", Title: "关闭当前标签", Keywords: "close tab", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyW}},
			{ID: "close-others", Title: "关闭其他标签", Keywords: "close other tabs", Disabled: len(e.model.Tabs) <= 1},
		}
		for _, t := range e.model.Tabs {
			detail := t.Path
			if detail == "" {
				detail = "未保存的标签"
			}
			out = append(out, command.Item{
				ID:       fmt.Sprintf("tab:%d", t.ID),
				Title:    "切换到: " + e.model.DisambiguatedName(t),
				Detail:   detail,
				Keywords: "switch tab " + t.Name,
			})
		}
		return out
	}, nil)

	command.Palette(e.palette, items, func(id string) {
		switch {
		case id == "new":
			e.newTab()
		case id == "open":
			e.openFiles()
		case id == "folder":
			e.openFolder()
		case id == "save":
			e.save(false)
		case id == "save-as":
			e.save(true)
		case id == "export-pdf":
			e.exportActiveDoc("pdf")
		case id == "export-docx":
			e.exportActiveDoc("docx")
		case id == "insert-image":
			e.insertImageFilesDialog()
		case id == "paste-image":
			e.pasteImageFromClipboard()
		case id == "shot-region":
			e.startScreenshot(CaptureRegion)
		case id == "shot-region-hide":
			e.startScreenshot(CaptureRegionHide)
		case id == "shot-full":
			e.startScreenshot(CaptureFullScreen)
		case id == "shot-delay":
			e.startScreenshot(CaptureDelayed)
		case id == "toggle-live-preview":
			e.toggleLivePreview()
		case id == "md-bold":
			e.wrapMarkdownSelection("**", "粗体文本")
		case id == "md-italic":
			e.wrapMarkdownSelection("*", "斜体文本")
		case id == "md-code":
			e.wrapMarkdownSelection("`", "code")
		case id == "md-strike":
			e.wrapMarkdownSelection("~~", "删除线")
		case id == "md-task":
			e.toggleMarkdownTaskLine()
		case id == "md-table":
			e.insertMarkdownTable()
		case id == "md-callout":
			e.insertMarkdownCallout()
		case id == "toggle-inline-images":
			e.toggleInlineImages()
		case id == "find":
			e.command(editor.Find)
		case id == "replace":
			e.command(editor.FindReplace)
		case id == "goto":
			e.command(editor.GoToLine)
		case id == "complete":
			e.command(editor.ShowCompletions)
		case id == "sidebar":
			e.toggleSidebar()
		case id == "wrap":
			e.toggleWrap()
		case id == "eol":
			e.toggleLineEnding()
		case id == "theme":
			e.toggleTheme()
		case id == "font-up":
			e.adjustFontSize(1)
		case id == "font-down":
			e.adjustFontSize(-1)
		case id == "font-reset":
			e.resetFontSize()
		case id == "close-tab":
			if t := e.model.Active(); t != nil {
				e.closeTab(t)
			}
		case id == "close-others":
			if t := e.model.Active(); t != nil {
				e.closeOtherTabs(t)
			}
		case strings.HasPrefix(id, "tab:"):
			var tid uint64
			if _, err := fmt.Sscanf(id, "tab:%d", &tid); err == nil {
				e.model.Activate(tid)
				e.bump()
			}
		}
	})
}

func (e *editorWindow) openFolder() {
	e.action(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: e.win, Title: "打开项目文件夹", Directory: true})
		if err != nil {
			e.report(err)
			return
		}
		if len(paths) > 0 {
			e.runOnUI(func() { e.setProject(paths[0]) })
		}
	})
}

func (e *editorWindow) refreshProject() {
	if e.project == nil {
		return
	}
	expanded := e.project.ExpandedPaths()
	e.setProjectWithExpanded(e.project.Root.Path, expanded)
}

func (e *editorWindow) setProject(path string) {
	e.setProjectWithExpanded(path, nil)
}

func (e *editorWindow) setProjectWithExpanded(path string, restoreExpanded map[string]bool) {
	e.projectGeneration++
	generation := e.projectGeneration
	go func() {
		tree, err := NewProjectTree(path)
		if err != nil {
			e.report(err)
			return
		}
		e.runOnUI(func() {
			if generation != e.projectGeneration {
				return
			}
			e.project = tree
			e.setSidebar(true)
			e.loadNodeWithRestore(tree, tree.Root, restoreExpanded)
			e.bump()
		})
	}()
}

func (e *editorWindow) loadNode(tree *ProjectTree, node *treeNode) {
	e.loadNodeWithRestore(tree, node, nil)
}

func (e *editorWindow) loadNodeWithRestore(tree *ProjectTree, node *treeNode, restoreExpanded map[string]bool) {
	if !tree.BeginLoad(node) {
		return
	}
	e.bump()
	go func() {
		children, truncated, err := ReadTreeDirectory(node.Path, DefaultTreeEntryLimit)
		e.runOnUI(func() {
			if e.project != tree {
				return
			}
			tree.ApplyLoad(node, children, truncated, err)
			if err == nil && len(restoreExpanded) > 0 {
				for _, child := range children {
					if child.IsDir && restoreExpanded[child.Path] {
						tree.SetExpanded(child, true)
						e.loadNodeWithRestore(tree, child, restoreExpanded)
					}
				}
			}
			e.bump()
		})
	}()
}

func (e *editorWindow) projectView() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(styleSidebarBg),
	).Children(func() {
		// Sidebar header
		ui.Row().Style(
			s.Height(36), s.Width(s.Fill),
			s.Padding(0, 8, 0, 12), s.Gap(2),
			s.Align(s.Center),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text("项目文件").Style(
				s.FontSize(11), s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.TextMuted), s.Grow(1),
			)
			ui.ButtonBase().Label("切换隐藏文件").
				Style(styleTinyIconBtn, s.Dynamic(func() s.Attr {
					if !e.showHidden.Get() {
						return s.TextColor(s.Palette.Accent)
					}
					return s.Attr{}
				})).
				Tooltip(func() string {
					if e.showHidden.Get() {
						return "隐藏以点开头的隐藏文件"
					}
					return "显示隐藏文件"
				}).
				OnClick(func() { e.showHidden.Update(func(v bool) bool { return !v }) }).
				Children(func() {
					ui.Dynamic(func() {
						if e.showHidden.Get() {
							ui.Icon(iconEye).Style(styleIcon13)
						} else {
							ui.Icon(iconEyeOff).Style(styleIcon13)
						}
					})
				})
			iconBtn(iconCollapse, "全部折叠", "折叠所有子目录", true, func() {
				if e.project != nil {
					e.project.CollapseAll()
					e.bump()
				}
			})
			iconBtn(iconRefresh, "刷新", "刷新项目目录（保持展开状态）", true, e.refreshProject)
		})

		// Filter box when a project is open
		ui.Show(func() bool {
			e.rev.Get()
			return e.project != nil
		}, func() {
			ui.Box().Style(s.Padding(8, 8, 4, 8), s.Width(s.Fill)).Children(func() {
				ui.TextInput(e.treeFilter).
					Placeholder("筛选文件或目录…").
					Label("筛选项目文件").
					Style(s.Width(s.Fill), s.Height(26), s.FontSize(11))
			})
		})

		// Tree content or empty state
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				e.rev.Get()
				query := e.treeFilter.Get()
				hidden := e.showHidden.Get()
				if e.project == nil {
					ui.Column().Style(s.Padding(20, 14), s.Gap(12), s.Align(s.Center)).Children(func() {
						ui.Icon(iconFolderO).Style(s.Width(28), s.Height(28), s.TextColor(s.Palette.TextMuted))
						ui.Text("尚未打开项目文件夹").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
						ui.Text("打开本地目录以浏览代码与图片，或直接拖入文件。").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						ui.PrimaryButton("打开文件夹…").Style(s.Height(28), s.Padding(0, 14), s.FontSize(12)).OnClick(e.openFolder)
					})
					return
				}
				tree := e.project
				rows := tree.VisibleRowsFiltered(query, hidden)
				ui.Column().Style(s.Width(s.Fill), s.Padding(4, 6), s.Gap(1)).Children(func() {
					activePath := ""
					if t := e.model.Active(); t != nil {
						activePath = t.Path
					}
					for _, row := range rows {
						n, depth := row.Node, row.Depth
						isActive := activePath != "" && activePath == n.Path
						padLeft := float32(8 + depth*16)
						rowStyle := s.Of(
							s.Height(26), s.Width(s.Fill),
							s.Justify(s.Start), s.Align(s.Center),
							s.Padding(0, 8, 0, padLeft), s.Gap(6),
							s.Radius(5), s.Cursor(s.CursorPointer),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
						)
						if isActive {
							rowStyle = s.Of(rowStyle, s.Background(styleActiveRow))
						}
						b := ui.ButtonBase().Label(n.Name).Style(rowStyle).OnClick(func() {
							if n.IsDir {
								tree.SetExpanded(n, !n.Expanded)
								if n.Expanded && !n.Loaded {
									e.loadNode(tree, n)
								}
								e.bump()
							} else {
								e.openPath(n.Path)
							}
						})
						b.Children(func() {
							// Fixed 16px leading icon box guarantees identical X alignment
							// for every same-level directory and file label.
							ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								switch {
								case n.IsDir && n.Expanded:
									ui.Icon(iconChevD).Style(styleIcon12, s.TextColor(s.Palette.Accent))
								case n.IsDir:
									ui.Icon(iconChevR).Style(styleIcon12, s.TextColor(s.Palette.TextMuted))
								case n.Symlink:
									ui.Icon(iconLink).Style(styleIcon12, s.TextColor(s.Palette.Accent))
								case IsImagePath(n.Name):
									ui.Icon(iconImage).Style(styleIcon12, s.TextColor(s.Palette.Success))
								default:
									ui.Icon(iconFile).Style(styleIcon12, s.TextColor(s.Palette.TextMuted))
								}
							})
							labelColor := s.Palette.Text
							if strings.HasPrefix(n.Name, ".") {
								labelColor = s.Palette.TextMuted
							}
							ui.Text(n.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(12), s.TextColor(labelColor))
						})
						if n.Loading {
							ui.Text("加载中…").Style(s.Padding(2, 0, 2, padLeft+22), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						}
						if n.Err != nil {
							ui.Text("无法读取目录（可刷新重试）").Style(s.Padding(2, 0, 2, padLeft+22), s.FontSize(10), s.TextColor(s.Palette.Warning))
						}
						if n.Expanded && n.Truncated {
							ui.Text("仅显示前 1000 项").Style(s.Padding(2, 0, 2, padLeft+22), s.FontSize(10), s.TextColor(s.Palette.Warning))
						}
					}
					if len(rows) <= 1 && strings.TrimSpace(query) != "" {
						ui.Text("没有匹配“" + strings.TrimSpace(query) + "”的项目").Style(s.Padding(12, 8), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})

		// Compact workspace footer
		ui.Row().Style(
			s.Height(28), s.Width(s.Fill),
			s.Padding(0, 12), s.Align(s.Center), s.Gap(6),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(func() string {
				e.rev.Get()
				if e.project != nil {
					return e.project.Root.Name
				}
				return "本地工作区"
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
			ui.Text(ui.ShortcutText(ui.Cmd, ui.KeyK) + " 命令").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		})
	})
}
