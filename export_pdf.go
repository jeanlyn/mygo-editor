package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	pdfPageW     = 595 // A4 width in DIPs (matches 595.28 pt)
	pdfPageH     = 842 // A4 height in DIPs (matches 841.89 pt)
	pdfMarginX   = 46
	pdfMarginTop = 44
	pdfMarginBot = 40
	pdfFooterH   = 22
	pdfContentW  = pdfPageW - 2*pdfMarginX
	pdfUsableH   = pdfPageH - pdfMarginTop - pdfMarginBot - pdfFooterH
	pdfScale     = 2.0 // Crisp 2x Retina (1190x1684 px per A4 page)
)

type pdfPreparedBlock struct {
	block  exportBlock
	bitmap *ui.Bitmap
}

type pdfPageImg struct {
	jpeg []byte
	w, h int
}

// generatePDF renders doc into cleanly paginated A4 pages using MyGo's native
// text/CJK shaper & image renderer and packs them into a valid PDF 1.4 file
// with zero external dependencies.
func generatePDF(doc exportDoc) ([]byte, error) {
	prepared := make([]pdfPreparedBlock, len(doc.Blocks))
	for i, blk := range doc.Blocks {
		pb := pdfPreparedBlock{block: blk}
		if blk.Kind == expImage && len(blk.ImgPNG) > 0 {
			if bmp, err := ui.DecodeBitmap(blk.ImgPNG); err == nil {
				pb.bitmap = bmp
			}
		}
		prepared[i] = pb
	}

	// Pass 1: Measure each block's exact rendered height at A4 content width
	// so pagination never splits paragraphs, tables, or images mid-line.
	heights := measurePDFBlocks(prepared)
	pages := paginateBlocks(prepared, heights, pdfUsableH)

	// Pass 2: Render each A4 page at 2x scale and encode as high-quality JPEG.
	rendered := make([]pdfPageImg, 0, len(pages))
	totalPages := len(pages)
	for pIdx, pageBlocks := range pages {
		pageNum := pIdx + 1
		title := doc.Title
		rgba := ui.Render(func() {
			c := ui.Current()
			c.SetTheme(lightChromeTheme)
			ui.Column().Style(
				s.Width(pdfPageW), s.Height(pdfPageH),
				s.Background(s.Hex("#ffffff")),
				s.Padding(pdfMarginTop, pdfMarginX, pdfMarginBot, pdfMarginX),
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Gap(10), s.Overflow(s.Clip)).Children(func() {
					for _, pb := range pageBlocks {
						renderPDFBlock(pb)
					}
				})
				// Subtle page footer
				ui.Row().Style(
					s.Height(pdfFooterH), s.Width(s.Fill),
					s.Align(s.End),
					s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Hex("#e5e7eb")),
				).Children(func() {
					ui.Text(title).Style(s.FontSize(9), s.TextColor(s.Hex("#94a3b8")), s.Grow(1), s.SingleLine(true))
					ui.Text(fmt.Sprintf("第 %d / %d 页", pageNum, totalPages)).Style(s.FontSize(9), s.TextColor(s.Hex("#94a3b8")), s.NoWrap(true))
				})
			})
		}, pdfPageW, pdfPageH, pdfScale)

		jbytes, err := encodeJPEG(rgba, 92)
		if err != nil {
			return nil, err
		}
		rendered = append(rendered, pdfPageImg{
			jpeg: jbytes,
			w:    rgba.Bounds().Dx(),
			h:    rgba.Bounds().Dy(),
		})
	}

	return buildJPEGPagesPDF(rendered), nil
}

func measurePDFBlocks(items []pdfPreparedBlock) []float32 {
	els := make([]ui.Element, len(items))
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(lightChromeTheme)
		ui.Column().Style(s.Width(pdfContentW), s.Gap(10), s.Background(s.Hex("#ffffff"))).Children(func() {
			for i := range items {
				idx := i
				ui.Box().Ref(&els[idx]).Style(s.Width(s.Fill)).Children(func() {
					renderPDFBlock(items[idx])
				})
			}
		})
	}, pdfContentW, 32000)
	tt.Frame()

	heights := make([]float32, len(items))
	for i, el := range els {
		h := el.Bounds().H
		if h <= 0 {
			h = 20
		}
		heights[i] = h
	}
	return heights
}

func paginateBlocks(items []pdfPreparedBlock, heights []float32, maxH float32) [][]pdfPreparedBlock {
	if len(items) == 0 {
		return [][]pdfPreparedBlock{{{block: exportBlock{Kind: expParagraph, Runs: []inlineRun{{Text: " "}}}}}}
	}
	const gap = float32(10)
	var pages [][]pdfPreparedBlock
	var cur []pdfPreparedBlock
	var curH float32

	for i, item := range items {
		h := heights[i]
		add := h
		if len(cur) > 0 {
			add += gap
		}
		if len(cur) > 0 && curH+add > maxH {
			pages = append(pages, cur)
			cur = nil
			curH = 0
			add = h
		}
		cur = append(cur, item)
		curH += add
	}
	if len(cur) > 0 {
		pages = append(pages, cur)
	}
	return pages
}

func renderPDFBlock(pb pdfPreparedBlock) {
	blk := pb.block
	switch blk.Kind {
	case expHeading:
		size := float32(22)
		weight := s.Bold
		switch blk.Level {
		case 1:
			size = 22
		case 2:
			size = 17
		case 3:
			size = 14.5
			weight = s.Semibold
		case 4:
			size = 13
			weight = s.Semibold
		default:
			size = 12
			weight = s.Semibold
		}
		ui.Box().Style(s.Width(s.Fill), s.Padding(6, 0, 2, 0)).Children(func() {
			ui.Text(runsPlainText(blk.Runs)).Style(
				s.FontSize(size), s.FontWeight(weight),
				s.TextColor(s.Hex("#0f172a")),
			)
		})

	case expParagraph:
		renderPDFRichText(blk.Runs, 11.5, s.Hex("#1e293b"))

	case expListItem:
		indent := float32(blk.Level * 16)
		marker := "•"
		markerCol := s.Hex("#475569")
		if blk.IsTask {
			if blk.Checked {
				marker = "☑"
				markerCol = s.Hex("#2563eb")
			} else {
				marker = "☐"
			}
		} else if blk.Ordered {
			marker = blk.OrderNum
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 0, 0, indent), s.Gap(7), s.Align(s.Start)).Children(func() {
			ui.Text(marker).Style(s.FontSize(11.5), s.TextColor(markerCol), s.NoShrink(true))
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				renderPDFRichText(blk.Runs, 11.5, s.Hex("#1e293b"))
			})
		})

	case expQuote:
		ui.Box().Style(
			s.Width(s.Fill), s.Padding(8, 12), s.Radius(4),
			s.Background(s.Hex("#f4f7fb")),
			s.BorderWidth(0, 0, 0, 3), s.BorderColor(s.Hex("#3b82f6")),
		).Children(func() {
			renderPDFRichText(blk.Runs, 11, s.Hex("#475569"))
		})

	case expRule:
		ui.Box().Style(s.Width(s.Fill), s.Padding(6, 0)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Hex("#cbd5e1")))
		})

	case expCode:
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(10, 12), s.Radius(6), s.Gap(2),
			s.Background(s.Hex("#f6f8fa")),
			s.BorderWidth(1), s.BorderColor(s.Hex("#e2e8f0")),
		).Children(func() {
			if blk.CodeLang != "" {
				ui.Text(blk.CodeLang).Style(s.FontSize(9), s.TextColor(s.Hex("#64748b")), s.Padding(0, 0, 4, 0))
			}
			ui.Text(strings.Join(blk.CodeLines, "\n")).Style(
				s.Font("monospace"), s.FontSize(9.5),
				s.TextColor(s.Hex("#1e293b")),
			)
		})

	case expTable:
		if len(blk.TableRows) == 0 {
			return
		}
		ui.Column().Style(
			s.Width(s.Fill), s.Radius(6), s.Overflow(s.Clip),
			s.BorderWidth(1), s.BorderColor(s.Hex("#cbd5e1")),
		).Children(func() {
			for rIdx, row := range blk.TableRows {
				bg := s.Hex("#ffffff")
				if rIdx == 0 {
					bg = s.Hex("#f1f5f9")
				} else if rIdx%2 == 0 {
					bg = s.Hex("#f8fafc")
				}
				topW := float32(1)
				if rIdx == 0 {
					topW = 0
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Padding(6, 10), s.Gap(8),
					s.Background(bg),
					s.BorderWidth(topW, 0, 0, 0), s.BorderColor(s.Hex("#e2e8f0")),
				).Children(func() {
					for _, cell := range row {
						weight := s.Regular
						if rIdx == 0 {
							weight = s.Semibold
						}
						ui.Text(cell).Style(s.Grow(1), s.MinWidth(0), s.FontSize(10.5), s.FontWeight(weight), s.TextColor(s.Hex("#1e293b")))
					}
				})
			}
		})

	case expImage:
		if pb.bitmap == nil || blk.ImgW <= 0 || blk.ImgH <= 0 {
			lbl := blk.ImgAlt
			if lbl == "" {
				lbl = blk.ImgPath
			}
			ui.Text("[图片: "+lbl+"]").Style(s.FontSize(10.5), s.TextColor(s.Hex("#64748b")))
			return
		}
		dw, dh := fitDimensions(blk.ImgW, blk.ImgH, float32(pdfContentW), 440)
		ui.Box().Style(
			s.Width(dw+2), s.Height(dh+2), s.Radius(6), s.Overflow(s.Clip),
			s.BorderWidth(1), s.BorderColor(s.Hex("#e2e8f0")),
		).Children(func() {
			ui.Image(pb.bitmap).Fit(ui.Contain).Style(s.Width(dw), s.Height(dh))
		})
	}
}

func renderPDFRichText(runs []inlineRun, size float32, baseColor s.Color) {
	if len(runs) == 1 && !runs[0].Bold && !runs[0].Italic && !runs[0].Code && !runs[0].Strike {
		ui.Text(runs[0].Text).Style(s.FontSize(size), s.TextColor(baseColor))
		return
	}
	spans := make([]ui.Span, 0, len(runs))
	for _, r := range runs {
		attrs := []s.Attr{s.FontSize(size), s.TextColor(baseColor)}
		if r.Bold {
			attrs = append(attrs, s.FontWeight(s.Bold))
		}
		if r.Italic {
			attrs = append(attrs, s.Italic(true))
		}
		if r.Strike {
			attrs = append(attrs, s.Strikethrough(true))
		}
		if r.Code {
			attrs = append(attrs,
				s.Font("monospace"), s.FontSize(size-1),
				s.TextColor(s.Hex("#0f172a")),
				s.Background(s.Hex("#eef2f7")), s.Padding(1, 4), s.Radius(3),
			)
		}
		spans = append(spans, ui.Span{Text: r.Text, Style: s.Of(attrs...)})
	}
	ui.RichText(func() { ui.Spans(spans) })
}

func encodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// buildJPEGPagesPDF writes a minimal, 100% standards-compliant PDF 1.4 file
// embedding one full-bleed A4 JPEG XObject per page.
func buildJPEGPagesPDF(pages []pdfPageImg) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xff\xff\xff\xff\n")

	// Object numbering:
	// 1 = Catalog
	// 2 = Pages
	// For page i (0-based):
	//   pageObj    = 3 + i*3
	//   contentObj = 4 + i*3
	//   imageObj   = 5 + i*3
	totalObjs := 2 + len(pages)*3
	offsets := make([]int, totalObjs+1)

	writeObj := func(id int, body []byte) {
		offsets[id] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n", id)
		out.Write(body)
		if len(body) == 0 || body[len(body)-1] != '\n' {
			out.WriteByte('\n')
		}
		out.WriteString("endobj\n")
	}

	writeObj(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))

	var kids strings.Builder
	for i := range pages {
		fmt.Fprintf(&kids, "%d 0 R ", 3+i*3)
	}
	writeObj(2, []byte(fmt.Sprintf("<< /Type /Pages /Kids [ %s] /Count %d >>", kids.String(), len(pages))))

	const (
		a4W = "595.28"
		a4H = "841.89"
	)
	for i, pg := range pages {
		pageID := 3 + i*3
		contentID := 4 + i*3
		imgID := 5 + i*3

		pageDict := fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /XObject << /Im0 %d 0 R >> >> /Contents %d 0 R >>",
			a4W, a4H, imgID, contentID,
		)
		writeObj(pageID, []byte(pageDict))

		stream := fmt.Sprintf("q %s 0 0 %s 0 0 cm /Im0 Do Q\n", a4W, a4H)
		contentObj := fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream)
		writeObj(contentID, []byte(contentObj))

		var imgObj bytes.Buffer
		fmt.Fprintf(&imgObj,
			"<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
			pg.w, pg.h, len(pg.jpeg),
		)
		imgObj.Write(pg.jpeg)
		imgObj.WriteString("\nendstream")
		writeObj(imgID, imgObj.Bytes())
	}

	xrefPos := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", totalObjs+1)
	out.WriteString("0000000000 65535 f \n")
	for id := 1; id <= totalObjs; id++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", totalObjs+1, xrefPos)
	return out.Bytes()
}
