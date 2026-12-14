package main

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo"
)

type exportBlockKind uint8

const (
	expHeading exportBlockKind = iota
	expParagraph
	expListItem
	expQuote
	expCode
	expTable
	expImage
	expRule
)

type inlineRun struct {
	Text   string
	Bold   bool
	Italic bool
	Code   bool
	Strike bool
}

type exportBlock struct {
	Kind      exportBlockKind
	Level     int // heading level 1..6, or list indent depth
	Runs      []inlineRun
	Ordered   bool
	OrderNum  string
	IsTask    bool
	Checked   bool
	CodeLang  string
	CodeLines []string
	TableRows [][]string
	ImgAlt    string
	ImgPath   string
	ImgPNG    []byte
	ImgW      int
	ImgH      int
}

type exportDoc struct {
	Title  string
	Blocks []exportBlock
}

var (
	reOrderedList = regexp.MustCompile(`^(\s*)(\d+[.)]) (.*)$`)
	reInlineToken = regexp.MustCompile("(\\*\\*[^\\n*]+?\\*\\*|~~[^\\n~]+?~~|`[^\\n`]+?`|\\*[^\\n*]+?\\*|\\[[^\\]\\n]+\\]\\([^)\\n]*\\))")
)

// parseExportDoc converts Markdown (or plain source code) into structured
// blocks with resolved local image PNG bytes ready for PDF and Word export.
func parseExportDoc(title, text, docPath, projectRoot string, asMarkdown bool) exportDoc {
	doc := exportDoc{Title: title}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	if !asMarkdown {
		if title != "" {
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind:  expHeading,
				Level: 1,
				Runs:  []inlineRun{{Text: title}},
			})
		}
		lang := strings.TrimPrefix(strings.ToLower(filepath.Ext(docPath)), ".")
		doc.Blocks = append(doc.Blocks, chunkCodeBlock(lang, lines, 34)...)
		return doc
	}

	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			i++
			continue
		}

		// Fenced code block
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence := trimmed[:3]
			lang := strings.TrimSpace(trimmed[3:])
			i++
			var codeLines []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
				codeLines = append(codeLines, lines[i])
				i++
			}
			if i < len(lines) {
				i++ // skip closing fence
			}
			doc.Blocks = append(doc.Blocks, chunkCodeBlock(lang, codeLines, 28)...)
			continue
		}

		// Standalone image line
		if m := reMDImageLn.FindStringSubmatch(line); m != nil {
			rawSrc := m[2]
			if rawSrc == "" {
				rawSrc = m[3]
			}
			doc.Blocks = append(doc.Blocks, buildImageExportBlock(strings.TrimSpace(m[1]), strings.TrimSpace(rawSrc), docPath, projectRoot))
			i++
			continue
		}

		// Heading
		if m := reMDHeading.FindStringSubmatchIndex(line); m != nil {
			level := m[3] - m[2]
			content := strings.TrimSpace(line[m[1]:])
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind:  expHeading,
				Level: level,
				Runs:  parseInlineRuns(content),
			})
			i++
			continue
		}

		// Horizontal rule
		if reMDRule.MatchString(line) {
			doc.Blocks = append(doc.Blocks, exportBlock{Kind: expRule})
			i++
			continue
		}

		// Markdown table
		if strings.HasPrefix(trimmed, "|") && i+1 < len(lines) && reTableSepLn.MatchString(lines[i+1]) {
			var rows [][]string
			rows = append(rows, splitTableRow(line))
			i += 2 // skip header + separator
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				rows = append(rows, splitTableRow(lines[i]))
				i++
			}
			doc.Blocks = append(doc.Blocks, exportBlock{Kind: expTable, TableRows: rows})
			continue
		}

		// Task item
		if m := reMDTask.FindStringSubmatch(line); m != nil {
			indent := len(m[1]) / 2
			checked := m[2] == "x" || m[2] == "X"
			rest := strings.TrimSpace(line[len(m[0]):])
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind:    expListItem,
				Level:   indent,
				IsTask:  true,
				Checked: checked,
				Runs:    parseInlineRuns(rest),
			})
			i++
			continue
		}

		// Unordered bullet list
		if m := reMDBullet.FindStringSubmatch(line); m != nil {
			indent := len(m[1]) / 2
			rest := strings.TrimSpace(line[len(m[0]):])
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind:  expListItem,
				Level: indent,
				Runs:  parseInlineRuns(rest),
			})
			i++
			continue
		}

		// Ordered list
		if m := reOrderedList.FindStringSubmatch(line); m != nil {
			indent := len(m[1]) / 2
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind:     expListItem,
				Level:    indent,
				Ordered:  true,
				OrderNum: m[2],
				Runs:     parseInlineRuns(strings.TrimSpace(m[3])),
			})
			i++
			continue
		}

		// Blockquote (group consecutive quote lines)
		if m := reMDQuote.FindStringSubmatchIndex(line); m != nil {
			var qParts []string
			for i < len(lines) {
				qm := reMDQuote.FindStringSubmatchIndex(lines[i])
				if qm == nil {
					break
				}
				qParts = append(qParts, strings.TrimSpace(lines[i][qm[1]:]))
				i++
			}
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind: expQuote,
				Runs: parseInlineRuns(strings.Join(qParts, " ")),
			})
			continue
		}

		// Paragraph: also extract any inline/HTML images cleanly as following image blocks.
		var paraLines []string
		var trailingImages []exportBlock
		for i < len(lines) {
			cur := lines[i]
			ct := strings.TrimSpace(cur)
			if ct == "" ||
				strings.HasPrefix(ct, "```") || strings.HasPrefix(ct, "~~~") ||
				reMDHeading.MatchString(cur) || reMDRule.MatchString(cur) ||
				reMDTask.MatchString(cur) || reMDBullet.MatchString(cur) ||
				reOrderedList.MatchString(cur) || reMDQuote.MatchString(cur) ||
				reMDImageLn.MatchString(cur) ||
				(strings.HasPrefix(ct, "|") && i+1 < len(lines) && reTableSepLn.MatchString(lines[i+1])) {
				break
			}
			for _, im := range reMarkdownImg.FindAllStringSubmatch(cur, -1) {
				src := im[2]
				if src == "" {
					src = im[3]
				}
				trailingImages = append(trailingImages, buildImageExportBlock(strings.TrimSpace(im[1]), strings.TrimSpace(src), docPath, projectRoot))
			}
			for _, im := range reHTMLImg.FindAllStringSubmatch(cur, -1) {
				src := im[1]
				if src == "" {
					src = im[2]
				}
				trailingImages = append(trailingImages, buildImageExportBlock(filepath.Base(src), strings.TrimSpace(src), docPath, projectRoot))
			}
			clean := strings.TrimSpace(reHTMLImg.ReplaceAllString(reMarkdownImg.ReplaceAllString(cur, ""), ""))
			if clean != "" {
				paraLines = append(paraLines, clean)
			}
			i++
		}
		if len(paraLines) > 0 {
			doc.Blocks = append(doc.Blocks, exportBlock{
				Kind: expParagraph,
				Runs: parseInlineRuns(strings.Join(paraLines, " ")),
			})
		}
		doc.Blocks = append(doc.Blocks, trailingImages...)
	}

	if len(doc.Blocks) == 0 {
		doc.Blocks = append(doc.Blocks, exportBlock{
			Kind: expParagraph,
			Runs: []inlineRun{{Text: " "}},
		})
	}
	return doc
}

func chunkCodeBlock(lang string, lines []string, maxLines int) []exportBlock {
	if len(lines) == 0 {
		return []exportBlock{{Kind: expCode, CodeLang: lang, CodeLines: []string{""}}}
	}
	var out []exportBlock
	for start := 0; start < len(lines); start += maxLines {
		end := start + maxLines
		if end > len(lines) {
			end = len(lines)
		}
		chunk := append([]string(nil), lines[start:end]...)
		lbl := lang
		if start > 0 {
			lbl = ""
		}
		out = append(out, exportBlock{Kind: expCode, CodeLang: lbl, CodeLines: chunk})
	}
	return out
}

func buildImageExportBlock(alt, rawSrc, docPath, projectRoot string) exportBlock {
	blk := exportBlock{Kind: expImage, ImgAlt: alt, ImgPath: rawSrc}
	resolved, ok := resolveImagePath(rawSrc, docPath, projectRoot)
	if !ok {
		return blk
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return blk
	}
	pngBytes, err := encodeToPNG(data)
	if err != nil {
		return blk
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(pngBytes))
	if err != nil {
		return blk
	}
	blk.ImgPath = resolved
	blk.ImgPNG = pngBytes
	blk.ImgW = cfg.Width
	blk.ImgH = cfg.Height
	return blk
}

// parseInlineRuns splits a Markdown line into styled inline spans.
func parseInlineRuns(s string) []inlineRun {
	matches := reInlineToken.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return []inlineRun{{Text: s}}
	}
	var out []inlineRun
	pos := 0
	for _, m := range matches {
		if m[0] > pos {
			out = append(out, inlineRun{Text: s[pos:m[0]]})
		}
		tok := s[m[0]:m[1]]
		switch {
		case strings.HasPrefix(tok, "**") && strings.HasSuffix(tok, "**") && len(tok) > 4:
			out = append(out, inlineRun{Text: tok[2 : len(tok)-2], Bold: true})
		case strings.HasPrefix(tok, "~~") && strings.HasSuffix(tok, "~~") && len(tok) > 4:
			out = append(out, inlineRun{Text: tok[2 : len(tok)-2], Strike: true})
		case strings.HasPrefix(tok, "`") && strings.HasSuffix(tok, "`") && len(tok) > 2:
			out = append(out, inlineRun{Text: tok[1 : len(tok)-1], Code: true})
		case strings.HasPrefix(tok, "*") && strings.HasSuffix(tok, "*") && len(tok) > 2:
			out = append(out, inlineRun{Text: tok[1 : len(tok)-1], Italic: true})
		case strings.HasPrefix(tok, "["):
			if mid := strings.Index(tok, "]("); mid > 1 {
				out = append(out, inlineRun{Text: tok[1:mid]})
			} else {
				out = append(out, inlineRun{Text: tok})
			}
		default:
			out = append(out, inlineRun{Text: tok})
		}
		pos = m[1]
	}
	if pos < len(s) {
		out = append(out, inlineRun{Text: s[pos:]})
	}
	return out
}

func runsPlainText(runs []inlineRun) string {
	var sb strings.Builder
	for _, r := range runs {
		sb.WriteString(r.Text)
	}
	return sb.String()
}

func defaultExportName(tab *editorTab, ext string) string {
	base := "未命名文档"
	if tab != nil && tab.Name != "" && tab.Name != "未命名" {
		stem := strings.TrimSuffix(tab.Name, filepath.Ext(tab.Name))
		if stem != "" {
			base = stem
		}
	}
	return base + ext
}

func (e *editorWindow) exportActiveDoc(format string) {
	if e.busy {
		return
	}
	tab := e.model.Active()
	if tab == nil {
		return
	}

	ext := ".pdf"
	filterName := "PDF 文档"
	filterExt := "pdf"
	title := "导出为 PDF"
	if format == "docx" {
		ext = ".docx"
		filterName = "Word 文档 (.docx)"
		filterExt = "docx"
		title = "导出为 Word 文档"
	}

	// Snapshot active tab content on the UI thread before launching async save dialog.
	var doc exportDoc
	projRoot := ""
	if e.project != nil && e.project.Root != nil {
		projRoot = e.project.Root.Path
	}
	if tab.Kind == tabKindImage {
		doc = exportDoc{
			Title:  tab.Name,
			Blocks: []exportBlock{buildImageExportBlock(tab.Name, tab.Path, tab.Path, projRoot)},
		}
	} else if tab.Code != nil {
		doc = parseExportDoc(tab.Name, tab.Code.Buffer.String(), tab.Path, projRoot, isMarkdownLiveTab(tab))
	}
	defName := defaultExportName(tab, ext)

	e.action(func() {
		outPath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      e.win,
			Title:       title,
			DefaultPath: defName,
			Filters:     []mygo.FileFilter{{Name: filterName, Extensions: []string{filterExt}}},
		})
		if err != nil {
			e.report(err)
			return
		}
		if outPath == "" {
			return
		}
		if strings.ToLower(filepath.Ext(outPath)) != ext {
			outPath += ext
		}

		var data []byte
		if format == "docx" {
			data, err = generateDOCX(doc)
		} else {
			// PDF rendering uses MyGo's native font/raster engine; invoke cleanly on the main thread.
			if e.win != nil {
				mygo.RunOnMain(func() {
					data, err = generatePDF(doc)
				})
			} else {
				data, err = generatePDF(doc)
			}
		}
		if err != nil {
			e.report(fmt.Errorf("导出失败: %w", err))
			return
		}
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			e.report(fmt.Errorf("写入文件失败: %w", err))
			return
		}
		e.runOnUI(func() {
			e.notify("已导出 " + filepath.Base(outPath))
		})
	})
}
