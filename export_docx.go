package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// generateDOCX produces a valid, self-contained OOXML Word (.docx) document
// with headings, styled runs, lists, task checkboxes, blockquotes, shaded code
// blocks, bordered tables, and embedded PNG images (zero external dependencies).
func generateDOCX(doc exportDoc) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	type mediaItem struct {
		relID string
		name  string
		data  []byte
	}
	var media []mediaItem
	imgSeq := 0

	var body strings.Builder
	for _, blk := range doc.Blocks {
		switch blk.Kind {
		case expHeading:
			lvl := blk.Level
			if lvl < 1 {
				lvl = 1
			}
			if lvl > 6 {
				lvl = 6
			}
			fmt.Fprintf(&body, `<w:p><w:pPr><w:pStyle w:val="Heading%d"/></w:pPr>%s</w:p>`, lvl, docxRunsXML(blk.Runs, false))

		case expParagraph:
			fmt.Fprintf(&body, `<w:p><w:pPr><w:spacing w:after="140" w:line="320" w:lineRule="auto"/></w:pPr>%s</w:p>`, docxRunsXML(blk.Runs, false))

		case expListItem:
			indent := 360 + blk.Level*320
			prefix := "•  "
			if blk.IsTask {
				if blk.Checked {
					prefix = "☑  "
				} else {
					prefix = "☐  "
				}
			} else if blk.Ordered {
				prefix = blk.OrderNum + "  "
			}
			runs := append([]inlineRun{{Text: prefix}}, blk.Runs...)
			fmt.Fprintf(&body, `<w:p><w:pPr><w:ind w:left="%d" w:hanging="240"/><w:spacing w:after="80" w:line="300" w:lineRule="auto"/></w:pPr>%s</w:p>`, indent, docxRunsXML(runs, false))

		case expQuote:
			fmt.Fprintf(&body, `<w:p><w:pPr><w:pBdr><w:left w:val="single" w:sz="18" w:space="8" w:color="3B82F6"/></w:pBdr><w:shd w:val="clear" w:color="auto" w:fill="F3F6FA"/><w:ind w:left="240" w:right="160"/><w:spacing w:before="80" w:after="140" w:line="300" w:lineRule="auto"/></w:pPr>%s</w:p>`, docxRunsXML(blk.Runs, true))

		case expRule:
			body.WriteString(`<w:p><w:pPr><w:pBdr><w:bottom w:val="single" w:sz="6" w:space="1" w:color="CBD5E1"/></w:pBdr><w:spacing w:before="120" w:after="160"/></w:pPr></w:p>`)

		case expCode:
			codeText := strings.Join(blk.CodeLines, "\n")
			body.WriteString(`<w:p><w:pPr><w:pBdr><w:top w:val="single" w:sz="4" w:space="6" w:color="E2E8F0"/><w:bottom w:val="single" w:sz="4" w:space="6" w:color="E2E8F0"/><w:left w:val="single" w:sz="4" w:space="8" w:color="E2E8F0"/><w:right w:val="single" w:sz="4" w:space="8" w:color="E2E8F0"/></w:pBdr><w:shd w:val="clear" w:color="auto" w:fill="F6F8FA"/><w:spacing w:before="80" w:after="140" w:line="260" w:lineRule="auto"/></w:pPr>`)
			lines := strings.Split(codeText, "\n")
			for li, cl := range lines {
				if li > 0 {
					body.WriteString(`<w:r><w:br/></w:r>`)
				}
				fmt.Fprintf(&body, `<w:r><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas" w:eastAsia="PingFang SC"/><w:sz w:val="19"/><w:color w:val="1E293B"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`, xmlEscape(cl))
			}
			body.WriteString(`</w:p>`)

		case expTable:
			if len(blk.TableRows) == 0 {
				continue
			}
			body.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="9000" w:type="dxa"/><w:tblBorders><w:top w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:left w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:bottom w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:right w:val="single" w:sz="4" w:space="0" w:color="CBD5E1"/><w:insideH w:val="single" w:sz="4" w:space="0" w:color="E2E8F0"/><w:insideV w:val="single" w:sz="4" w:space="0" w:color="E2E8F0"/></w:tblBorders><w:tblCellMar><w:top w:w="90" w:type="dxa"/><w:left w:w="130" w:type="dxa"/><w:bottom w:w="90" w:type="dxa"/><w:right w:w="130" w:type="dxa"/></w:tblCellMar></w:tblPr>`)
			for rIdx, row := range blk.TableRows {
				body.WriteString(`<w:tr>`)
				for _, cell := range row {
					shade := ""
					runs := parseInlineRuns(cell)
					if rIdx == 0 {
						shade = `<w:shd w:val="clear" w:color="auto" w:fill="F1F5F9"/>`
						for k := range runs {
							runs[k].Bold = true
						}
					}
					fmt.Fprintf(&body, `<w:tc><w:tcPr>%s</w:tcPr><w:p><w:pPr><w:spacing w:after="0"/></w:pPr>%s</w:p></w:tc>`, shade, docxRunsXML(runs, false))
				}
				body.WriteString(`</w:tr>`)
			}
			body.WriteString(`</w:tbl><w:p><w:pPr><w:spacing w:after="100"/></w:pPr></w:p>`)

		case expImage:
			if len(blk.ImgPNG) == 0 || blk.ImgW <= 0 || blk.ImgH <= 0 {
				label := blk.ImgAlt
				if label == "" {
					label = blk.ImgPath
				}
				fmt.Fprintf(&body, `<w:p><w:r><w:rPr><w:color w:val="64748B"/><w:i/></w:rPr><w:t>[图片: %s]</w:t></w:r></w:p>`, xmlEscape(label))
				continue
			}
			imgSeq++
			relID := fmt.Sprintf("rIdImg%d", imgSeq)
			name := fmt.Sprintf("image%d.png", imgSeq)
			media = append(media, mediaItem{relID: relID, name: name, data: blk.ImgPNG})

			// Fit inside 6.0 in x 7.5 in page box (914400 EMU per inch, assuming 96 DPI base).
			const (
				emuPerPx = 9525
				maxCx    = int64(5486400) // 6.0 inches
				maxCy    = int64(6858000) // 7.5 inches
			)
			cx := int64(blk.ImgW) * emuPerPx
			cy := int64(blk.ImgH) * emuPerPx
			if cx > maxCx {
				cy = cy * maxCx / cx
				cx = maxCx
			}
			if cy > maxCy {
				cx = cx * maxCy / cy
				cy = maxCy
			}
			if cx < 91440 {
				cx = 91440
			}
			if cy < 91440 {
				cy = 91440
			}
			fmt.Fprintf(&body,
				`<w:p><w:pPr><w:spacing w:before="80" w:after="140"/></w:pPr><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"><wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="%s"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`,
				cx, cy, imgSeq, xmlEscape(name), imgSeq, xmlEscape(name), relID, cx, cy,
			)
		}
	}

	documentXML := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<w:body>` + body.String() +
		`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:right="1134" w:bottom="1134" w:left="1134"/></w:sectPr>` +
		`</w:body></w:document>`

	var rels strings.Builder
	rels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	rels.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	rels.WriteString(`<Relationship Id="rIdStyles" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`)
	for _, m := range media {
		fmt.Fprintf(&rels, `<Relationship Id="%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/%s"/>`, m.relID, m.name)
	}
	rels.WriteString(`</Relationships>`)

	files := []struct {
		name string
		data []byte
	}{
		{"[Content_Types].xml", []byte(docxContentTypesXML)},
		{"_rels/.rels", []byte(docxRootRelsXML)},
		{"word/styles.xml", []byte(docxStylesXML)},
		{"word/_rels/document.xml.rels", []byte(rels.String())},
		{"word/document.xml", []byte(documentXML)},
	}
	for _, m := range media {
		files = append(files, struct {
			name string
			data []byte
		}{"word/media/" + m.name, m.data})
	}
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		if _, err := w.Write(f.data); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func docxRunsXML(runs []inlineRun, muted bool) string {
	var sb strings.Builder
	for _, r := range runs {
		sb.WriteString(`<w:r><w:rPr>`)
		if r.Code {
			sb.WriteString(`<w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:eastAsia="PingFang SC"/><w:shd w:val="clear" w:color="auto" w:fill="EEF2F7"/><w:color w:val="0F172A"/>`)
		} else {
			sb.WriteString(`<w:rFonts w:ascii="Helvetica Neue" w:hAnsi="Helvetica Neue" w:eastAsia="PingFang SC"/>`)
			if muted {
				sb.WriteString(`<w:color w:val="475569"/>`)
			}
		}
		if r.Bold {
			sb.WriteString(`<w:b/>`)
		}
		if r.Italic {
			sb.WriteString(`<w:i/>`)
		}
		if r.Strike {
			sb.WriteString(`<w:strike/>`)
		}
		fmt.Fprintf(&sb, `</w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`, xmlEscape(r.Text))
	}
	return sb.String()
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

const docxContentTypesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Default Extension="png" ContentType="image/png"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`

const docxRootRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const docxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:docDefaults>
    <w:rPrDefault>
      <w:rPr>
        <w:rFonts w:ascii="Helvetica Neue" w:hAnsi="Helvetica Neue" w:eastAsia="PingFang SC"/>
        <w:sz w:val="22"/>
        <w:color w:val="1E293B"/>
      </w:rPr>
    </w:rPrDefault>
  </w:docDefaults>
  <w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:pPr><w:spacing w:before="280" w:after="140"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="40"/><w:color w:val="0F172A"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:pPr><w:spacing w:before="240" w:after="120"/><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:b/><w:sz w:val="32"/><w:color w:val="0F172A"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:pPr><w:spacing w:before="200" w:after="100"/><w:outlineLvl w:val="2"/></w:pPr><w:rPr><w:b/><w:sz w:val="26"/><w:color w:val="1E293B"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading4"><w:name w:val="heading 4"/><w:pPr><w:spacing w:before="160" w:after="80"/><w:outlineLvl w:val="3"/></w:pPr><w:rPr><w:b/><w:sz w:val="24"/><w:color w:val="334155"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading5"><w:name w:val="heading 5"/><w:pPr><w:spacing w:before="140" w:after="60"/><w:outlineLvl w:val="4"/></w:pPr><w:rPr><w:b/><w:sz w:val="22"/><w:color w:val="334155"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading6"><w:name w:val="heading 6"/><w:pPr><w:spacing w:before="120" w:after="60"/><w:outlineLvl w:val="5"/></w:pPr><w:rPr><w:b/><w:sz w:val="20"/><w:color w:val="475569"/></w:rPr></w:style>
</w:styles>`
