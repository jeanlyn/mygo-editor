package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var (
	reMDHeading  = regexp.MustCompile(`^(#{1,6}) `)
	reMDTask     = regexp.MustCompile(`^(\s*)[-*+] \[([ xX])\] `)
	reMDBullet   = regexp.MustCompile(`^(\s*)([-*+]) `)
	reMDQuote    = regexp.MustCompile(`^(\s*>\s?)`)
	reMDRule     = regexp.MustCompile(`^\s*(?:---+|\*\*\*+|___+)\s*$`)
	reMDInline   = regexp.MustCompile("(\\*\\*|~~|\\*|`)([^\\n*`~]+?)(\\*\\*|~~|\\*|`)")
	reMDLink     = regexp.MustCompile(`(^|[^!])(\[)([^\]\n]+)(\]\([^)\n]*\))`)
	reMDImageLn  = regexp.MustCompile(`^\s*!\[([^\]]*)\]\(\s*(?:<([^>]+)>|([^\s)]+))(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)\s*$`)
	reTableSepLn = regexp.MustCompile(`^\s*\|?[\s:]*-{3,}[\s:]*(?:\|[\s:]*-{3,}[\s:]*)+\|?\s*$`)
)

// isMarkdownLiveTab reports whether tab should use Obsidian-style Markdown
// Live Preview when livePreview mode is enabled.
func isMarkdownLiveTab(tab *editorTab) bool {
	if tab == nil || tab.Kind != tabKindText {
		return false
	}
	if tab.Language == "Markdown" {
		return true
	}
	if tab.Language == "纯文本" || (tab.Language != "" && tab.Language != "自动") {
		return false
	}
	if tab.Path == "" {
		// Untitled scratchpad defaults to Markdown-friendly Live Preview.
		return true
	}
	switch strings.ToLower(filepath.Ext(tab.Path)) {
	case ".md", ".markdown", ".mdx":
		return true
	}
	return false
}

// applyEditorVisuals computes and applies Obsidian-style Live Preview
// replacements, line styles, and clean inline image/table/rule blocks.
func (e *editorWindow) applyEditorVisuals(tab *editorTab) {
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil {
		return
	}
	st := tab.Code
	buf := st.Buffer
	if buf == nil {
		return
	}

	inlineOn := true
	liveOn := true
	selectedKey := ""
	baseSize := float32(14)
	if e.signalsReady {
		inlineOn = e.inlineImages.Peek()
		liveOn = e.livePreview.Peek()
		selectedKey = e.selectedImgKey.Peek()
		baseSize = e.fontSize.Peek()
	}

	mdLive := liveOn && isMarkdownLiveTab(tab)
	if !inlineOn && !mdLive {
		st.SetReplacements(nil)
		st.SetBlocks(nil)
		st.SetLineStyles(nil)
		return
	}

	carets := map[int]bool{}
	for _, sel := range st.Selections() {
		startLine := buf.Pos(sel.Start()).Line
		endLine := buf.Pos(sel.End()).Line
		for ln := startLine; ln <= endLine; ln++ {
			carets[ln] = true
		}
	}
	// Only treat the line(s) actively being composed by an IME as touched —
	// never expand unrelated headings, images, or tables elsewhere in the document.
	if mStart, mEnd, ok := st.MarkedRange(); ok {
		startLine := buf.Pos(mStart).Line
		endLine := buf.Pos(mEnd).Line
		for ln := startLine; ln <= endLine; ln++ {
			carets[ln] = true
		}
	}

	projRoot := ""
	if e.project != nil && e.project.Root != nil {
		projRoot = e.project.Root.Path
	}

	var repls []editor.Replacement
	var blocks []editor.Block
	var lineStyles []editor.LineStyle

	fenced := false
	lineCount := buf.LineCount()
	for i := 0; i < lineCount; i++ {
		line := buf.Line(i)
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}

		lineStart := buf.Offset(editor.Pos{Line: i})
		onCaret := carets[i]

		// 1. Standalone Markdown image line: hide raw ![alt](path) when caret is elsewhere!
		if inlineOn {
			if m := reMDImageLn.FindStringSubmatch(line); m != nil {
				rawSrc := m[2]
				if rawSrc == "" {
					rawSrc = m[3]
				}
				rawSrc = strings.TrimSpace(rawSrc)
				if rawSrc != "" && !isRemoteImageURL(rawSrc) {
					hideSource := !onCaret && i+1 < lineCount
					if hideSource {
						repls = append(repls, editor.Replacement{
							Start: lineStart,
							End:   buf.Offset(editor.Pos{Line: i + 1}),
						})
					}
					blk := e.makeInlineImageBlock(tab, i, strings.TrimSpace(m[1]), rawSrc, projRoot, selectedKey)
					blocks = append(blocks, blk)
					continue
				}
			} else {
				// Inline/HTML image refs mixed with other text on the same line: show image block underneath.
				for _, m := range reMarkdownImg.FindAllStringSubmatch(line, -1) {
					src := m[2]
					if src == "" {
						src = m[3]
					}
					src = strings.TrimSpace(src)
					if src != "" && !isRemoteImageURL(src) {
						blocks = append(blocks, e.makeInlineImageBlock(tab, i, strings.TrimSpace(m[1]), src, projRoot, selectedKey))
					}
				}
				for _, m := range reHTMLImg.FindAllStringSubmatch(line, -1) {
					src := m[1]
					if src == "" {
						src = m[2]
					}
					src = strings.TrimSpace(src)
					if src != "" && !isRemoteImageURL(src) {
						blocks = append(blocks, e.makeInlineImageBlock(tab, i, filepath.Base(src), src, projRoot, selectedKey))
					}
				}
			}
		}

		if !mdLive {
			continue
		}

		// 2. Headings (# to ######): always apply Obsidian heading scale; hide "#" prefix off caret line.
		if m := reMDHeading.FindStringSubmatchIndex(line); m != nil {
			level := m[3] - m[2]
			scale := headingScale(level)
			weight := 700
			if level >= 3 {
				weight = 600
			}
			lineStyles = append(lineStyles, editor.LineStyle{
				Line:       i,
				Font:       editor.Font{Size: baseSize * scale, Weight: weight},
				LineHeight: 1.4,
			})
			if !onCaret {
				repls = append(repls, editor.Replacement{Start: lineStart, End: lineStart + m[1]})
			}
			continue
		}

		// 3. Markdown Tables: replace raw pipe lines with styled native table when caret is outside.
		if strings.HasPrefix(trimmed, "|") && i+1 < lineCount && reTableSepLn.MatchString(buf.Line(i+1)) {
			last := i + 1
			touched := carets[i] || carets[i+1]
			for last+1 < lineCount && strings.HasPrefix(strings.TrimSpace(buf.Line(last+1)), "|") {
				last++
				if carets[last] {
					touched = true
				}
			}
			if !touched && last+1 < lineCount {
				repls = append(repls, editor.Replacement{
					Start: lineStart,
					End:   buf.Offset(editor.Pos{Line: last + 1}),
				})
				blocks = append(blocks, markdownTableBlock(buf, i, last))
			}
			i = last
			continue
		}

		// 4. Horizontal rule (--- / *** / ___): crisp divider block off caret line.
		if !onCaret && reMDRule.MatchString(line) && i+1 < lineCount {
			repls = append(repls, editor.Replacement{
				Start: lineStart,
				End:   buf.Offset(editor.Pos{Line: i + 1}),
			})
			blocks = append(blocks, editor.Block{
				Line:   i,
				Height: 18,
				Label:  "分隔线",
				Content: func(el ui.Element, _ editor.Block) {
					el.Style(s.Padding(8, 0)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.BorderStrong))
					})
				},
			})
			continue
		}

		// 5. Interactive Task Checkbox (- [ ] / - [x]): clickable even off caret line!
		if m := reMDTask.FindStringSubmatchIndex(line); m != nil {
			if !onCaret {
				markStart := lineStart + m[3]
				markEnd := lineStart + m[1] - 1 // keep trailing space
				checked := line[m[4]:m[5]] == "x" || line[m[4]:m[5]] == "X"
				repls = append(repls, markdownTaskCheckbox(st, markStart, markEnd, lineStart+m[4], checked))
			}
		} else if !onCaret {
			// 6. Bullet list (- / * / +) -> crisp bullet dot
			if m := reMDBullet.FindStringSubmatchIndex(line); m != nil {
				repls = append(repls, editor.Replacement{
					Start: lineStart + m[4],
					End:   lineStart + m[5],
					Text:  "•",
				})
			} else if m := reMDQuote.FindStringSubmatchIndex(line); m != nil {
				// 7. Blockquote (> ) -> clean vertical accent bar
				repls = append(repls, editor.Replacement{
					Start: lineStart + m[2],
					End:   lineStart + m[3],
					Text:  "│ ",
				})
			}
		}

		// 8. Inline emphasis / inline code / strike / links off caret line.
		if !onCaret {
			for _, m := range reMDInline.FindAllStringSubmatchIndex(line, -1) {
				if line[m[2]:m[3]] == line[m[6]:m[7]] {
					repls = append(repls,
						editor.Replacement{Start: lineStart + m[2], End: lineStart + m[3]},
						editor.Replacement{Start: lineStart + m[6], End: lineStart + m[7]},
					)
				}
			}
			for _, m := range reMDLink.FindAllStringSubmatchIndex(line, -1) {
				repls = append(repls,
					editor.Replacement{Start: lineStart + m[4], End: lineStart + m[5]},
					editor.Replacement{Start: lineStart + m[8], End: lineStart + m[9]},
				)
			}
		}
	}

	st.SetReplacements(repls)
	st.SetBlocks(blocks)
	st.SetLineStyles(lineStyles)
}

func headingScale(level int) float32 {
	switch level {
	case 1:
		return 1.72
	case 2:
		return 1.44
	case 3:
		return 1.24
	case 4:
		return 1.12
	default:
		return 1.04
	}
}

func markdownTaskCheckbox(st *editor.State, start, end, checkCharOffset int, checked bool) editor.Replacement {
	label := "未完成任务"
	glyph := "☐"
	color := s.Palette.TextMuted
	if checked {
		label = "已完成任务"
		glyph = "☑"
		color = s.Palette.Accent
	}
	return editor.Replacement{
		Start:       start,
		End:         end,
		Label:       label,
		Interactive: true,
		Width:       20,
		Content: func(el ui.Element, r editor.Replacement) {
			el.Children(func() {
				ui.ButtonBase().Label(label).KeepFocus().
					Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
					).
					OnClick(func() {
						next := "x"
						if checked {
							next = " "
						}
						off := r.End - 2
						if off >= 0 && off+1 <= st.Buffer.Len() {
							st.Buffer.Edit(editor.Edit{Start: off, End: off + 1, Text: next})
						} else if checkCharOffset >= 0 && checkCharOffset+1 <= st.Buffer.Len() {
							st.Buffer.Edit(editor.Edit{Start: checkCharOffset, End: checkCharOffset + 1, Text: next})
						}
					}).
					Children(func() {
						ui.Text(glyph).Style(s.FontSize(14), s.TextColor(color))
					})
			})
		},
	}
}

func markdownTableBlock(buf *editor.Buffer, first, last int) editor.Block {
	var rows [][]string
	for i := first; i <= last; i++ {
		if i == first+1 {
			continue // separator row
		}
		cells := splitTableRow(buf.Line(i))
		if len(cells) > 0 {
			rows = append(rows, cells)
		}
	}
	estH := float32(len(rows)*30 + 14)
	return editor.Block{
		Line:   first,
		Height: estH,
		Label:  "Markdown 表格",
		Content: func(el ui.Element, _ editor.Block) {
			el.Style(s.Padding(6, 0)).Children(func() {
				ui.Column().Style(
					s.Width(540), s.MaxWidth(640),
					s.Radius(8), s.Overflow(s.Clip),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Surface),
				).Children(func() {
					for rIdx, row := range rows {
						rowBg := s.Palette.Background
						if rIdx == 0 {
							rowBg = s.Palette.Surface
						} else if rIdx%2 == 0 {
							rowBg = s.LightDark(s.Hex("#f7f9fc"), s.Hex("#1b1f26"))
						}
						borderTop := float32(1)
						if rIdx == 0 {
							borderTop = 0
						}
						ui.Row().Style(
							s.Width(s.Fill), s.Padding(6, 10), s.Gap(10),
							s.Background(rowBg),
							s.BorderWidth(borderTop, 0, 0, 0), s.BorderColor(s.Palette.Border),
						).Children(func() {
							for _, cell := range row {
								weight := s.Regular
								col := s.Palette.Text
								if rIdx == 0 {
									weight = s.Semibold
								}
								ui.Text(cell).Style(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.FontWeight(weight), s.TextColor(col))
							}
						})
					}
				})
			})
		},
	}
}

func splitTableRow(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	parts := strings.Split(t, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

// --- Obsidian-style Markdown editing helpers ---

func (e *editorWindow) toggleLivePreview() {
	e.initSignals()
	next := !e.livePreview.Peek()
	e.livePreview.Set(next)
	if !next {
		e.selectedImgKey.Set("")
		e.notify("已切换为 Markdown 源码模式")
	} else {
		e.notify("已切换为 Obsidian 实时预览模式")
	}
}

// wrapMarkdownSelection wraps or unwraps the active selection with marker (e.g. "**", "*", "`", "~~").
func (e *editorWindow) wrapMarkdownSelection(marker, placeholder string) {
	if e.busy {
		return
	}
	tab := e.model.Active()
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil {
		return
	}
	st := tab.Code
	buf := st.Buffer
	sel := st.Selection()
	start, end := sel.Start(), sel.End()
	if start == end {
		text := marker + placeholder + marker
		buf.Edit(editor.Edit{Start: start, End: end, Text: text})
		st.Select(start+len(marker), start+len(marker)+len(placeholder))
		return
	}
	selected := buf.Slice(start, end)
	// Case 1: markers are inside the selection (|**hello**|)
	if strings.HasPrefix(selected, marker) && strings.HasSuffix(selected, marker) && len(selected) >= 2*len(marker) {
		unwrapped := selected[len(marker) : len(selected)-len(marker)]
		buf.Edit(editor.Edit{Start: start, End: end, Text: unwrapped})
		st.Select(start, start+len(unwrapped))
		return
	}
	// Case 2: markers immediately surround the selection (**|hello|**), as in Obsidian.
	mlen := len(marker)
	if start >= mlen && end+mlen <= buf.Len() &&
		buf.Slice(start-mlen, start) == marker && buf.Slice(end, end+mlen) == marker {
		buf.Edit(editor.Edit{Start: start - mlen, End: end + mlen, Text: selected})
		st.Select(start-mlen, end-mlen)
		return
	}
	wrapped := marker + selected + marker
	buf.Edit(editor.Edit{Start: start, End: end, Text: wrapped})
	st.Select(start+mlen, end+mlen)
}

// toggleMarkdownTaskLine cycles the current line between normal text, `- [ ] `, and `- [x] `.
func (e *editorWindow) toggleMarkdownTaskLine() {
	if e.busy {
		return
	}
	tab := e.model.Active()
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil {
		return
	}
	st := tab.Code
	buf := st.Buffer
	lineIdx := st.CursorPos().Line
	line := buf.Line(lineIdx)
	lineStart := buf.Offset(editor.Pos{Line: lineIdx})
	switch {
	case strings.HasPrefix(line, "- [ ] "):
		buf.Edit(editor.Edit{Start: lineStart, End: lineStart + 6, Text: "- [x] "})
	case strings.HasPrefix(line, "- [x] "), strings.HasPrefix(line, "- [X] "):
		buf.Edit(editor.Edit{Start: lineStart, End: lineStart + 6, Text: ""})
	default:
		buf.Edit(editor.Edit{Start: lineStart, End: lineStart, Text: "- [ ] "})
	}
}

func (e *editorWindow) insertMarkdownTable() {
	if e.busy {
		return
	}
	tab := e.model.Active()
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil {
		return
	}
	tmpl := "\n| 列 1 | 列 2 | 列 3 |\n| --- | --- | --- |\n| 内容 | 内容 | 内容 |\n\n"
	tab.Code.Insert(tmpl)
}

func (e *editorWindow) insertMarkdownCallout() {
	if e.busy {
		return
	}
	tab := e.model.Active()
	if tab == nil || tab.Kind != tabKindText || tab.Code == nil {
		return
	}
	tab.Code.Insert("\n> **提示**：在此输入重点说明\n\n")
}

func imageSelectionKey(tabID uint64, line int, resolved string) string {
	return fmt.Sprintf("%d:%d:%s", tabID, line, resolved)
}
