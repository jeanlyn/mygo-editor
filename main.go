package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
)

type editorWindow struct {
	win               *mygo.Window
	uiCtx             *ui.Context
	model             *workspace
	sidebar           bool
	busy              bool
	closingApproved   bool
	title             string
	project           *ProjectTree
	projectGeneration uint64

	// Reactive MyGo 1.0 UI state (initialized lazily in initSignals).
	signalsReady   bool
	rev            *ui.Signal[uint64]
	sidebarOpen    *ui.Signal[bool]
	sidebarWidth   *ui.Signal[float32]
	darkMode       *ui.Signal[bool]
	fontSize       *ui.Signal[float32]
	inlineImages   *ui.Signal[bool]
	livePreview    *ui.Signal[bool]
	selectedImgKey *ui.Signal[string]
	selectedImgTab uint64
	selectedImgLn  int
	selectedImgSrc string
	treeFilter     *ui.Signal[string]
	showHidden     *ui.Signal[bool]
	busySig        *ui.Signal[bool]
	dragOver       *ui.Signal[bool]
	langSig        *ui.Signal[string]
	palette        *command.State
	syncingLang    bool
	lightboxPath   *ui.Signal[string]
	lightboxTitle  *ui.Signal[string]
	imgCacheRev    *ui.Signal[uint64]
	shotStudioOpen *ui.Signal[bool]
	shotSession    *screenshotSession
}

var appWindow *editorWindow

func (e *editorWindow) initSignals() {
	if e.signalsReady {
		return
	}
	e.signalsReady = true
	e.rev = ui.NewSignal[uint64](1)
	e.sidebarOpen = ui.NewSignal(e.sidebar)
	e.sidebarWidth = ui.NewSignal[float32](244)
	e.darkMode = ui.NewSignal(true)
	e.fontSize = ui.NewSignal[float32](14)
	e.inlineImages = ui.NewSignal(true)
	e.livePreview = ui.NewSignal(true)
	e.selectedImgKey = ui.NewSignal("")
	e.treeFilter = ui.NewSignal("")
	e.showHidden = ui.NewSignal(true)
	e.busySig = ui.NewSignal(e.busy)
	e.dragOver = ui.NewSignal(false)
	initialLang := "自动"
	if t := e.model.Active(); t != nil && t.Language != "" {
		initialLang = t.Language
	}
	e.langSig = ui.NewSignal(initialLang)
	e.palette = command.NewState()
	e.palette.Label = "命令面板"
	e.palette.Placeholder = "输入命令、操作或切换标签…"
	e.palette.EmptyText = "没有匹配的命令"
	e.lightboxPath = ui.NewSignal("")
	e.lightboxTitle = ui.NewSignal("")
	e.imgCacheRev = ui.NewSignal[uint64](0)
	e.shotStudioOpen = ui.NewSignal(false)
}

func (e *editorWindow) bump() {
	e.initSignals()
	e.rev.Update(func(v uint64) uint64 { return v + 1 })
	e.syncActiveLangSignal()
	e.syncWindowTitle()
	if e.win != nil {
		e.win.Invalidate()
	}
}

func (e *editorWindow) syncActiveLangSignal() {
	if !e.signalsReady || e.model == nil {
		return
	}
	t := e.model.Active()
	if t == nil || t.Kind != tabKindText {
		return
	}
	if t.Language == "" {
		t.Language = "自动"
	}
	if e.langSig.Peek() != t.Language {
		e.syncingLang = true
		e.langSig.Set(t.Language)
		e.syncingLang = false
	}
}

func (e *editorWindow) syncWindowTitle() {
	if e.model == nil {
		return
	}
	tab := e.model.Active()
	title := "SnapNote"
	if tab != nil {
		title = e.model.DisambiguatedName(tab) + " — SnapNote"
		if tab.Dirty() {
			title = "● " + title
		}
	}
	if title != e.title {
		e.title = title
		if e.win != nil {
			e.win.SetTitle(title)
		}
	}
}

func (e *editorWindow) setSidebar(open bool) {
	e.initSignals()
	e.sidebar = open
	e.sidebarOpen.Set(open)
	e.bump()
}

func (e *editorWindow) toggleSidebar() {
	e.initSignals()
	e.setSidebar(!e.sidebarOpen.Peek())
}

func (e *editorWindow) toggleTheme() {
	e.initSignals()
	next := !e.darkMode.Peek()
	e.darkMode.Set(next)
	if e.win != nil {
		if next {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
	}
	e.refreshAllEditors()
	if next {
		e.notify("已切换为深色主题")
	} else {
		e.notify("已切换为浅色主题")
	}
}

func (e *editorWindow) adjustFontSize(delta float32) {
	e.initSignals()
	next := e.fontSize.Peek() + delta
	if next < 10 {
		next = 10
	}
	if next > 28 {
		next = 28
	}
	e.fontSize.Set(next)
	e.refreshAllEditors()
}

func (e *editorWindow) resetFontSize() {
	e.initSignals()
	e.fontSize.Set(14)
	e.refreshAllEditors()
}

func (e *editorWindow) refreshAllEditors() {
	if e.model == nil {
		return
	}
	theme := e.currentCodeTheme()
	size := float32(14)
	if e.signalsReady {
		size = e.fontSize.Peek()
	}
	for _, t := range e.model.Tabs {
		if t.Kind != tabKindText || t.Code == nil {
			continue
		}
		t.Code.Theme = theme
		t.Code.SoftWrap = t.Wrap
		t.Code.Font = editor.Font{Family: "monospace", Size: size}
		t.Code.LineHeight = 1.62
		t.Code.ReadOnly = e.busy
		applyTabLanguage(t)
		t.Code.Refresh()
	}
}

func applyTabLanguage(t *editorTab) {
	if t == nil || t.Kind != tabKindText || t.Code == nil {
		return
	}
	switch t.Language {
	case "", "自动":
		t.Code.Buffer.SetLanguage(editor.LanguageFor(t.Path))
	case "纯文本":
		t.Code.Buffer.SetLanguage(nil)
	default:
		t.Code.Buffer.SetLanguage(editor.LanguageNamed(t.Language))
	}
}

func (e *editorWindow) notify(msg string) {
	if e.uiCtx != nil && msg != "" {
		e.uiCtx.Toast(msg)
	}
}

func (e *editorWindow) copyText(text, toast string) {
	if text == "" {
		return
	}
	if e.uiCtx != nil {
		e.uiCtx.WriteClipboard(text)
	} else if e.win != nil {
		mygo.Clipboard.WriteText(text)
	}
	if toast != "" {
		e.notify(toast)
	}
}

func (e *editorWindow) runOnUI(fn func()) {
	if e.uiCtx != nil {
		e.uiCtx.Post(fn)
		return
	}
	if e.win != nil {
		mygo.RunOnMain(fn)
		return
	}
	fn()
}

func (e *editorWindow) invalidate() {
	e.bump()
}

func (e *editorWindow) action(fn func()) {
	e.initSignals()
	if e.busy {
		return
	}
	e.busy = true
	e.busySig.Set(true)
	for _, t := range e.model.Tabs {
		if t.Code != nil {
			t.Code.ReadOnly = true
			t.Code.Refresh()
		}
	}
	e.bump()
	go func() {
		defer e.runOnUI(func() {
			e.busy = false
			e.busySig.Set(false)
			for _, t := range e.model.Tabs {
				if t.Code != nil {
					t.Code.ReadOnly = false
					t.Code.Refresh()
				}
			}
			e.bump()
		})
		fn()
	}()
}

func (e *editorWindow) report(err error) {
	if err == nil || errors.Is(err, mygo.ErrCanceled) {
		return
	}
	if e.win != nil {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{Parent: e.win, Type: mygo.MessageError, Title: "操作未完成", Message: err.Error()})
	}
}

func (e *editorWindow) newTab() {
	if e.busy {
		return
	}
	t := e.model.NewTab()
	e.configureTabEditor(t)
	e.bump()
}

func (e *editorWindow) configureTabEditor(t *editorTab) {
	if t == nil || t.Kind != tabKindText || t.Code == nil {
		return
	}
	e.initSignals()
	t.Code.Theme = e.currentCodeTheme()
	t.Code.SoftWrap = t.Wrap
	t.Code.Font = editor.Font{Family: "monospace", Size: e.fontSize.Peek()}
	t.Code.LineHeight = 1.62
	t.Code.ReadOnly = e.busy
	t.Code.OnInput = func(ev editor.InputEvent) bool {
		if e.signalsReady && e.selectedImgKey.Peek() != "" {
			if ev.Kind == editor.InputKeyDown && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && e.selectedImgTab == t.ID {
				e.deleteInlineImage(t, e.selectedImgLn, e.selectedImgSrc)
				return true
			}
			if ev.Kind == editor.InputPointerDown || ev.Kind == editor.InputText || (ev.Kind == editor.InputKeyDown && ev.Key == ui.KeyEscape) {
				e.clearSelectedImage()
				if ev.Kind == editor.InputKeyDown && ev.Key == ui.KeyEscape {
					return true
				}
			}
		}
		if (ev.Kind == editor.InputCommand && (ev.Text == "paste" || ev.Text == "pasteAndMatchStyle")) ||
			(ev.Kind == editor.InputKeyDown && ev.Key == ui.KeyV && ev.Mods == ui.Cmd) {
			return e.tryInterceptImagePaste(t, false)
		}
		return false
	}
	t.Code.ContextMenu = func(m *ui.Menu) {
		m.Separator()
		m.Item("插入图片…").Shortcut(ui.Cmd|ui.Shift, ui.KeyI).OnClick(e.insertImageFilesDialog)
		m.Item("粘贴剪贴板图片").Shortcut(ui.Cmd|ui.Shift, ui.KeyV).OnClick(e.pasteImageFromClipboard)
		m.Item("区域截图").Shortcut(ui.Cmd|ui.Shift, ui.KeyX).OnClick(func() { e.startScreenshot(CaptureRegion) })
		if isMarkdownLiveTab(t) {
			m.Separator()
			m.Item("粗体 (**…**)").OnClick(func() { e.wrapMarkdownSelection("**", "粗体文本") })
			m.Item("斜体 (*…*)").OnClick(func() { e.wrapMarkdownSelection("*", "斜体文本") })
			m.Item("行内代码 (`…`)").OnClick(func() { e.wrapMarkdownSelection("`", "code") })
			m.Item("切换待办复选框").OnClick(e.toggleMarkdownTaskLine)
			m.Item("插入表格").OnClick(e.insertMarkdownTable)
		}
	}
	t.Code.OnCompletion = func(r editor.CompletionRequest) {
		if e.busy {
			return
		}
		start, items := e.buildCompletions(t, r)
		if len(items) > 0 {
			t.Code.ShowCompletions(start, items)
		}
	}
	t.Code.OnHover = func(r editor.HoverRequest) {
		if !e.busy {
			e.onEditorHover(t, r)
		}
	}
	applyTabLanguage(t)
}

func (e *editorWindow) command(cmd editor.Command) {
	if e.busy {
		return
	}
	t := e.model.Active()
	if t == nil || t.Kind != tabKindText || t.Code == nil {
		return
	}
	if e.win != nil {
		e.win.Update(func() {
			if !e.busy {
				t.Code.Run(cmd)
			}
		})
	} else {
		t.Code.Run(cmd)
	}
}

func (e *editorWindow) toggleLineEnding() {
	if e.busy {
		return
	}
	t := e.model.Active()
	if t == nil || t.Kind != tabKindText || t.Code == nil {
		return
	}
	if t.Code.Buffer.LineEnding() == "\r\n" {
		t.Code.Buffer.SetLineEnding("\n")
		e.notify("换行符已切换为 LF")
	} else {
		t.Code.Buffer.SetLineEnding("\r\n")
		e.notify("换行符已切换为 CRLF")
	}
	e.bump()
}

func (e *editorWindow) toggleWrap() {
	t := e.model.Active()
	if t == nil || t.Kind != tabKindText || t.Code == nil {
		return
	}
	t.Wrap = !t.Wrap
	t.Code.SoftWrap = t.Wrap
	t.Code.Refresh()
	e.bump()
}

func (e *editorWindow) saveTab(t *editorTab, as bool) bool {
	if t == nil || t.Kind != tabKindText {
		return true
	}
	path := t.Path
	if as || path == "" {
		var err error
		path, err = mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: e.win, Title: "保存文件", DefaultPath: t.Name})
		if err != nil {
			e.report(err)
			return false
		}
		if path == "" {
			return false
		}
	}
	target, pathErr := canonicalPath(path)
	if pathErr != nil {
		e.report(pathErr)
		return false
	}
	targetInfo, _ := os.Stat(target)
	var duplicate bool
	mygo.RunOnMain(func() {
		for _, other := range e.model.Tabs {
			if other != t && (other.Path == target || (targetInfo != nil && other.Identity != nil && os.SameFile(targetInfo, other.Identity))) {
				duplicate = true
			}
		}
	})
	if duplicate {
		e.report(fmt.Errorf("目标已在另一个标签中打开，请切换到该标签或使用其他文件名"))
		return false
	}
	var req saveRequest
	var err error
	mygo.RunOnMain(func() { req, err = t.PrepareSave(target, false) })
	if err != nil {
		e.report(err)
		return false
	}
	result, err := saveFile(req)
	if errors.Is(err, ErrDiskChanged) {
		answer, aerr := mygo.Dialog.Message(mygo.MessageOptions{Parent: e.win, Type: mygo.MessageWarning, Title: "文件已改变", Message: "磁盘文件已被其他程序修改，或目标文件已经存在。", Detail: "覆盖会替换磁盘上的内容。你也可以取消后另存为。", Buttons: []string{"取消", "覆盖"}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1}})
		if aerr != nil || answer.Button != 1 {
			return false
		}
		mygo.RunOnMain(func() { req, err = t.PrepareSave(target, true) })
		if err == nil {
			result, err = saveFile(req)
		}
	}
	if err != nil {
		e.report(err)
		return false
	}
	mygo.RunOnMain(func() {
		t.ApplySave(result)
		applyTabLanguage(t)
		t.Code.Refresh()
		e.bump()
		e.notify("已保存 " + t.Name)
	})
	return true
}

func (e *editorWindow) save(as bool) {
	t := e.model.Active()
	if t == nil || t.Kind != tabKindText {
		return
	}
	e.action(func() { e.saveTab(t, as) })
}

func (e *editorWindow) mayClose(t *editorTab) (content, bool) {
	if t == nil || t.Kind != tabKindText {
		return content{}, true
	}
	var snapshot content
	var dirty bool
	mygo.RunOnMain(func() { snapshot = t.Snapshot(); dirty = t.Dirty() })
	if !dirty {
		return snapshot, true
	}
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{Parent: e.win, Type: mygo.MessageWarning, Title: "保存更改？", Message: "“" + t.Name + "”有未保存的修改。", Buttons: []string{"取消", "不保存", "保存"}, DefaultButton: 2, CancelButton: 0, DestructiveButtons: []int{1}})
	if err != nil {
		e.report(err)
		return content{}, false
	}
	switch answer.Button {
	case 1:
		return snapshot, true
	case 2:
		if !e.saveTab(t, false) {
			return content{}, false
		}
		mygo.RunOnMain(func() { snapshot = t.Snapshot(); dirty = t.Dirty() })
		return snapshot, !dirty
	default:
		return content{}, false
	}
}

func (e *editorWindow) closeTab(t *editorTab) {
	if t == nil {
		return
	}
	if e.win == nil {
		// Headless test fast path for clean tabs.
		if !t.Dirty() {
			_ = e.model.Close(t.ID, true)
			if len(e.model.Tabs) == 0 {
				nt := e.model.NewTab()
				e.configureTabEditor(nt)
			}
			e.bump()
		}
		return
	}
	e.action(func() {
		snapshot, ok := e.mayClose(t)
		if !ok {
			return
		}
		mygo.RunOnMain(func() {
			if t.Kind == tabKindText && t.Snapshot() != snapshot {
				return
			} // Never discard an edit arriving after the decision.
			_ = e.model.Close(t.ID, true)
			if len(e.model.Tabs) == 0 {
				nt := e.model.NewTab()
				e.configureTabEditor(nt)
			}
			e.bump()
		})
	})
}

func (e *editorWindow) closeOtherTabs(keep *editorTab) {
	if keep == nil || e.busy {
		return
	}
	var others []*editorTab
	for _, t := range e.model.Tabs {
		if t != keep {
			others = append(others, t)
		}
	}
	if len(others) == 0 {
		return
	}
	if e.win == nil {
		for _, t := range others {
			if !t.Dirty() {
				_ = e.model.Close(t.ID, true)
			}
		}
		e.model.Activate(keep.ID)
		e.bump()
		return
	}
	e.action(func() {
		approved := make(map[*editorTab]content, len(others))
		for _, t := range others {
			snapshot, ok := e.mayClose(t)
			if !ok {
				return
			}
			approved[t] = snapshot
		}
		mygo.RunOnMain(func() {
			for _, t := range others {
				if t.Kind == tabKindText && t.Snapshot() != approved[t] {
					continue
				}
				_ = e.model.Close(t.ID, true)
			}
			e.model.Activate(keep.ID)
			e.bump()
		})
	})
}

func (e *editorWindow) requestClose(quit bool) {
	if e.busy {
		return
	}
	tabs := append([]*editorTab(nil), e.model.Tabs...)
	e.action(func() {
		approved := make(map[*editorTab]content, len(tabs))
		for _, t := range tabs {
			snapshot, ok := e.mayClose(t)
			if !ok {
				return
			}
			approved[t] = snapshot
		}
		mygo.RunOnMain(func() {
			for _, t := range tabs {
				if t.Kind == tabKindText && t.Snapshot() != approved[t] {
					return
				}
			}
			e.closingApproved = true
			if quit {
				mygo.App.Quit()
			} else {
				e.win.Close()
			}
		})
	})
}

func (e *editorWindow) openPath(path string) { e.action(func() { e.loadPath(path) }) }

func (e *editorWindow) loadPath(path string) {
	if IsImagePath(path) {
		loaded, err := readImageFile(path)
		if err != nil {
			e.report(err)
			return
		}
		e.runOnUI(func() {
			if len(e.model.Tabs) == 1 {
				first := e.model.Tabs[0]
				if first.Kind == tabKindText && first.Path == "" && !first.Dirty() && first.Code.Buffer.Len() == 0 {
					_ = e.model.Close(first.ID, true)
				}
			}
			e.model.ApplyOpenImage(loaded)
			e.bump()
		})
		return
	}
	loaded, err := readFile(path)
	if err != nil {
		e.report(err)
		return
	}
	e.runOnUI(func() {
		if len(e.model.Tabs) == 1 {
			first := e.model.Tabs[0]
			if first.Kind == tabKindText && first.Path == "" && !first.Dirty() && first.Code.Buffer.Len() == 0 {
				_ = e.model.Close(first.ID, true)
			}
		}
		t := e.model.ApplyOpen(loaded)
		e.configureTabEditor(t)
		e.bump()
	})
}

func (e *editorWindow) openFiles() {
	e.action(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: e.win, Title: "打开文件", Multiple: true})
		if err != nil {
			e.report(err)
			return
		}
		for _, p := range paths {
			e.loadPath(p)
		}
	})
}

func (e *editorWindow) handleDroppedFiles(paths []string) {
	if len(paths) == 0 || e.busy {
		return
	}
	activeIsText := false
	if active := e.model.Active(); active != nil && active.Kind == tabKindText {
		activeIsText = true
	}
	e.action(func() {
		for _, p := range paths {
			info, err := os.Stat(p)
			if err != nil {
				e.report(err)
				continue
			}
			if info.IsDir() {
				e.runOnUI(func() { e.setProject(p) })
			} else if IsImagePath(p) && activeIsText {
				canon, cerr := canonicalPath(p)
				if cerr != nil {
					canon = p
				}
				e.runOnUI(func() { e.insertImageRefAtCursor(canon, "") })
			} else {
				e.loadPath(p)
			}
		}
	})
}

func (e *editorWindow) openPalette() {
	e.initSignals()
	e.palette.Open.Set(true)
}

func menuItem(label, key string, fn func()) *mygo.MenuItem {
	return &mygo.MenuItem{Label: label, Accelerator: key, Click: func(_ *mygo.MenuItem, _ *mygo.Window) { fn() }}
}

func (e *editorWindow) setupMenu() {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			menuItem("新建文件", "CmdOrCtrl+N", e.newTab),
			menuItem("打开文件…", "CmdOrCtrl+O", e.openFiles),
			menuItem("打开文件夹…", "CmdOrCtrl+Shift+O", e.openFolder),
			{Type: mygo.MenuItemSeparator},
			menuItem("保存", "CmdOrCtrl+S", func() { e.save(false) }),
			menuItem("另存为…", "CmdOrCtrl+Shift+S", func() { e.save(true) }),
			{Type: mygo.MenuItemSeparator},
			menuItem("导出为 PDF…", "", func() { e.exportActiveDoc("pdf") }),
			menuItem("导出为 Word (.docx)…", "", func() { e.exportActiveDoc("docx") }),
			{Type: mygo.MenuItemSeparator},
			menuItem("关闭标签", "CmdOrCtrl+W", func() {
				if t := e.model.Active(); t != nil {
					e.closeTab(t)
				}
			}),
			menuItem("关闭其他标签", "", func() {
				if t := e.model.Active(); t != nil {
					e.closeOtherTabs(t)
				}
			}),
			{Label: "退出", Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "代码", Submenu: []*mygo.MenuItem{
			menuItem("命令面板…", "CmdOrCtrl+K", e.openPalette),
			{Type: mygo.MenuItemSeparator},
			menuItem("插入图片…", "CmdOrCtrl+Shift+I", e.insertImageFilesDialog),
			menuItem("粘贴剪贴板图片", "CmdOrCtrl+Shift+V", e.pasteImageFromClipboard),
			menuItem("区域截图", "CmdOrCtrl+Shift+X", func() { e.startScreenshot(CaptureRegion) }),
			menuItem("隐藏窗口后区域截图", "", func() { e.startScreenshot(CaptureRegionHide) }),
			menuItem("全屏截图（隐藏本窗口）", "", func() { e.startScreenshot(CaptureFullScreen) }),
			menuItem("延时 3 秒截图", "", func() { e.startScreenshot(CaptureDelayed) }),
			{Type: mygo.MenuItemSeparator},
			menuItem("Markdown 粗体", "", func() { e.wrapMarkdownSelection("**", "粗体文本") }),
			menuItem("Markdown 斜体", "", func() { e.wrapMarkdownSelection("*", "斜体文本") }),
			menuItem("Markdown 行内代码", "", func() { e.wrapMarkdownSelection("`", "code") }),
			menuItem("Markdown 切换待办事项", "", e.toggleMarkdownTaskLine),
			menuItem("Markdown 插入表格", "", e.insertMarkdownTable),
			{Type: mygo.MenuItemSeparator},
			menuItem("查找", "CmdOrCtrl+F", func() { e.command(editor.Find) }),
			menuItem("替换", "CmdOrCtrl+Alt+F", func() { e.command(editor.FindReplace) }),
			menuItem("跳转行", "Ctrl+G", func() { e.command(editor.GoToLine) }),
			menuItem("触发代码补全", "Ctrl+Space", func() { e.command(editor.ShowCompletions) }),
			{Type: mygo.MenuItemSeparator},
			menuItem("切换行注释", "CmdOrCtrl+/", func() { e.command(editor.ToggleComment) }),
			menuItem("缩进", "CmdOrCtrl+]", func() { e.command(editor.Indent) }),
			menuItem("减少缩进", "CmdOrCtrl+[", func() { e.command(editor.Outdent) }),
		}},
		{Label: "视图", Submenu: []*mygo.MenuItem{
			menuItem("切换项目树", "CmdOrCtrl+B", e.toggleSidebar),
			menuItem("切换自动换行", "Alt+Z", e.toggleWrap),
			menuItem("切换 Obsidian 实时预览", "CmdOrCtrl+E", e.toggleLivePreview),
			menuItem("切换内联图片预览", "", e.toggleInlineImages),
			menuItem("切换浅色/深色主题", "CmdOrCtrl+Shift+T", e.toggleTheme),
			{Type: mygo.MenuItemSeparator},
			menuItem("放大字号", "CmdOrCtrl+=", func() { e.adjustFontSize(1) }),
			menuItem("缩小字号", "CmdOrCtrl+-", func() { e.adjustFontSize(-1) }),
			menuItem("重置字号", "CmdOrCtrl+0", e.resetFontSize),
			{Type: mygo.MenuItemSeparator},
			menuItem("下一个标签", "Ctrl+Tab", func() { e.cycleTab(1) }),
			menuItem("上一个标签", "Ctrl+Shift+Tab", func() { e.cycleTab(-1) }),
		}},
		{Role: mygo.RoleWindowMenu},
	}))
}

func (e *editorWindow) cycleTab(delta int) {
	if len(e.model.Tabs) <= 1 {
		return
	}
	for i, t := range e.model.Tabs {
		if t.ID == e.model.ActiveID {
			n := (i + delta + len(e.model.Tabs)) % len(e.model.Tabs)
			e.model.Activate(e.model.Tabs[n].ID)
			e.bump()
			return
		}
	}
}

func main() {
	mygo.App.SetName("SnapNote")
	mygo.Theme.SetSource(mygo.ThemeDark)
	mygo.App.WhenReady(func() {
		e := &editorWindow{model: &workspace{}, sidebar: true}
		e.initSignals()
		appWindow = e
		nt := e.model.NewTab()
		e.configureTabEditor(nt)
		e.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           "SnapNote",
			Width:           1280,
			Height:          840,
			MinWidth:        760,
			MinHeight:       480,
			BackgroundColor: "#181b20",
			TitleBarStyle:   mygo.TitleBarHiddenInset,
			TitleBarHeight:  42,
			StateKey:        "workspace",
			Content:         ui.View(e.view),
		})
		e.setupMenu()
		e.win.OnClose(func(ev *mygo.CloseEvent) {
			if e.closingApproved {
				return
			}
			ev.PreventDefault()
			e.requestClose(false)
		})
		mygo.App.OnBeforeQuit(func(ev *mygo.QuitEvent) {
			if e.closingApproved {
				return
			}
			ev.PreventDefault()
			e.requestClose(true)
		})
		if len(os.Args) > 1 {
			e.action(func() {
				for _, arg := range os.Args[1:] {
					p, err := filepath.Abs(arg)
					if err != nil {
						e.report(err)
						continue
					}
					info, err := os.Stat(p)
					if err != nil {
						e.report(err)
						continue
					}
					if info.IsDir() {
						e.runOnUI(func() { e.setProject(p) })
					} else {
						e.loadPath(p)
					}
				}
			})
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

var languageOptions = []string{"自动", "纯文本", "Go", "JavaScript", "TypeScript", "JSON", "Python", "Rust", "C", "C++", "Java", "Shell", "YAML", "TOML", "SQL", "HTML", "CSS", "Markdown"}
