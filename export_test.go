package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportDOCXAndPDFWithChineseAndImages(t *testing.T) {
	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(assets, "arch.png")
	if err := os.WriteFile(imgPath, makeSamplePNG(t, 360, 220), 0o644); err != nil {
		t.Fatal(err)
	}

	md := strings.Join([]string{
		"# 系统设计说明",
		"",
		"这是一段包含 **粗体**、*斜体* 和 `inlineCode` 的中文正文。",
		"",
		"- [x] 支持图片内联展示",
		"- [ ] 支持更多导出样式",
		"",
		"> 提示：所有本地图片都会自动打包进导出文档。",
		"",
		"![架构图](assets/arch.png)",
		"",
		"| 模块 | 负责人 | 状态 |",
		"| --- | --- | --- |",
		"| 编辑器 | SnapNote | 已完成 |",
		"",
		"```go",
		"package main",
		"func main() { println(\"hello\") }",
		"```",
		"",
		"---",
	}, "\n")

	doc := parseExportDoc("系统设计说明.md", md, filepath.Join(dir, "design.md"), dir, true)

	// 1. Validate Word (.docx) generation
	docxBytes, err := generateDOCX(doc)
	if err != nil {
		t.Fatalf("generateDOCX failed: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		t.Fatalf("invalid docx zip: %v", err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = b
	}
	for _, want := range []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/styles.xml", "word/_rels/document.xml.rels", "word/media/image1.png"} {
		if _, ok := files[want]; !ok {
			t.Fatalf("missing %s inside docx archive", want)
		}
	}
	docXML := string(files["word/document.xml"])
	for _, substr := range []string{"系统设计说明", "粗体", "inlineCode", "☑", "rIdImg1", "架构", "已完成", "<w:tbl>"} {
		if substr == "架构" {
			// Image is embedded via drawing + rIdImg1; check drawing tag.
			if !strings.Contains(docXML, "<w:drawing>") {
				t.Fatal("missing embedded <w:drawing> in docx")
			}
			continue
		}
		if !strings.Contains(docXML, substr) {
			t.Fatalf("expected %q in word/document.xml", substr)
		}
	}

	// 2. Validate PDF (.pdf) generation
	pdfBytes, err := generatePDF(doc)
	if err != nil {
		t.Fatalf("generatePDF failed: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4\n")) {
		t.Fatalf("missing PDF 1.4 header")
	}
	if !bytes.Contains(pdfBytes, []byte("/Filter /DCTDecode")) {
		t.Fatalf("expected JPEG page stream in PDF")
	}
	if !bytes.Contains(pdfBytes, []byte("%%EOF")) {
		t.Fatalf("missing %%EOF trailer in PDF")
	}
	if len(pdfBytes) < 4000 {
		t.Fatalf("unexpectedly small PDF output: %d bytes", len(pdfBytes))
	}
}

func TestExportPDFMultiPagePagination(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("# 长文档分页测试\n\n")
	for i := 0; i < 65; i++ {
		sb.WriteString("这是用于验证 A4 多页自动分页的段落内容，确保每一页都能干净截断且不会在文字中间硬裁。\n\n")
	}
	doc := parseExportDoc("long.md", sb.String(), "", "", true)
	pdfBytes, err := generatePDF(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(pdfBytes, []byte("/Count 2")) && !bytes.Contains(pdfBytes, []byte("/Count 3")) && !bytes.Contains(pdfBytes, []byte("/Count 4")) {
		t.Fatalf("expected multi-page PDF (/Count >= 2)")
	}
}
