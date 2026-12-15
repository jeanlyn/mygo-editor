package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// makeSyntheticDiagramPNG renders a clean, purely synthetic architecture
// diagram PNG (zero personal data) for README screenshots.
func makeSyntheticDiagramPNG(t *testing.T) []byte {
	t.Helper()
	rgba := ui.Render(func() {
		c := ui.Current()
		c.SetTheme(chromeTheme)
		ui.Column().Style(
			s.Width(680), s.Height(210),
			s.Padding(20, 24), s.Gap(16),
			s.Background(s.Hex("#141820")),
			s.Justify(s.Center),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(s.Hex("#6aa9ff")))
				ui.Text("SnapNote Document Pipeline").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#e2e7ef")))
				ui.Box().Style(s.Grow(1))
				ui.Text("Pure Go · CGO_ENABLED=0").Style(s.FontSize(10), s.TextColor(s.Hex("#73c991")))
			})
			card := func(title, sub, accent string) {
				ui.Column().Style(
					s.Grow(1), s.MinWidth(0), s.Padding(14, 14), s.Gap(6),
					s.Radius(10), s.Background(s.Hex("#1e2430")),
					s.BorderWidth(1), s.BorderColor(s.Hex(accent)),
				).Children(func() {
					ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Hex("#f1f5f9")))
					ui.Text(sub).Style(s.FontSize(10), s.TextColor(s.Hex("#94a3b8")))
				})
			}
			arrow := func() {
				ui.Text("→").Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Hex("#6aa9ff")), s.NoShrink(true))
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				card("1. Capture & Paste", "1:1 Snip · Clipboard · Drop", "#3b82f6")
				arrow()
				card("2. Live Preview", "Obsidian MD · Inline Images", "#8b5cf6")
				arrow()
				card("3. Deliver Anywhere", "Native PDF · Word (.docx)", "#22c55e")
			})
		})
	}, 680, 210, 2)

	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// makeSyntheticDesktopPNG renders a clean, purely synthetic mock desktop
// backdrop (zero personal data) for demonstrating the 1:1 snipping overlay.
func makeSyntheticDesktopPNG(t *testing.T) []byte {
	t.Helper()
	rgba := ui.Render(func() {
		c := ui.Current()
		c.SetTheme(lightChromeTheme)
		ui.Column().Style(
			s.Width(1280), s.Height(800),
			s.Padding(42, 64), s.Gap(24),
			s.Background(s.Hex("#e8eef6")),
		).Children(func() {
			// Synthetic mock app window on desktop
			ui.Column().Style(
				s.Grow(1), s.Width(s.Fill),
				s.Radius(14), s.Overflow(s.Clip),
				s.Background(s.Hex("#ffffff")),
				s.BorderWidth(1), s.BorderColor(s.Hex("#cbd5e1")),
			).Children(func() {
				ui.Row().Style(
					s.Height(44), s.Width(s.Fill), s.Padding(0, 18), s.Gap(8),
					s.Align(s.Center), s.Background(s.Hex("#f8fafc")),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Hex("#e2e8f0")),
				).Children(func() {
					ui.Box().Style(s.Width(11), s.Height(11), s.Radius(6), s.Background(s.Hex("#f87171")))
					ui.Box().Style(s.Width(11), s.Height(11), s.Radius(6), s.Background(s.Hex("#fbbf24")))
					ui.Box().Style(s.Width(11), s.Height(11), s.Radius(6), s.Background(s.Hex("#4ade80")))
					ui.Text("Release Dashboard — Demo Workspace").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#334155")), s.Padding(0, 0, 0, 12))
				})
				ui.Column().Style(s.Padding(28, 36), s.Gap(22), s.Grow(1)).Children(func() {
					ui.Text("Quarterly Engineering Metrics").Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(s.Hex("#0f172a")))
					ui.Text("Synthetic demo preview for illustrating SnapNote's 1:1 desktop capture and annotation overlay.").
						Style(s.FontSize(13), s.TextColor(s.Hex("#64748b")))

					metricCard := func(label, value, delta, accent string) {
						ui.Column().Style(
							s.Grow(1), s.Padding(18, 20), s.Gap(6), s.Radius(10),
							s.Background(s.Hex("#f8fafc")),
							s.BorderWidth(1), s.BorderColor(s.Hex("#e2e8f0")),
						).Children(func() {
							ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Hex("#64748b")))
							ui.Text(value).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(s.Hex("#0f172a")))
							ui.Text(delta).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Hex(accent)))
						})
					}
					ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
						metricCard("Cold Startup", "42 ms", "Pure-Go Native GPU", "#16a34a")
						metricCard("Binary Size", "14 MB", "Zero Electron / WebView", "#2563eb")
						metricCard("Platforms", "5 Targets", "macOS · Windows · Linux", "#7c3aed")
					})

					ui.Column().Style(
						s.Width(s.Fill), s.Padding(18, 20), s.Gap(10), s.Radius(10),
						s.Background(s.Hex("#0f172a")),
					).Children(func() {
						ui.Text("build.sh — Cross-Platform Release Verification").Style(s.FontSize(11), s.TextColor(s.Hex("#94a3b8")))
						ui.Text("✓ darwin/arm64   snapnote-0.2.3-arm64.dmg       5.3 MB").Style(s.Font("monospace"), s.FontSize(12), s.TextColor(s.Hex("#86efac")))
						ui.Text("✓ windows/amd64  snapnote-setup-0.2.3-amd64.exe 5.4 MB").Style(s.Font("monospace"), s.FontSize(12), s.TextColor(s.Hex("#93c5fd")))
						ui.Text("✓ linux/amd64    snapnote_0.2.3_amd64.deb       6.7 MB").Style(s.Font("monospace"), s.FontSize(12), s.TextColor(s.Hex("#fde68a")))
					})
				})
			})
		})
	}, 1280, 800, 1)

	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func saveRGBAAsPNG(t *testing.T, outPath string, img image.Image) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// TestRenderReadmeScreenshots exports deterministic, synthetic-data PNG
// screenshots for documentation when SNAPNOTE_SNAPSHOT_DIR is set.
func TestRenderReadmeScreenshots(t *testing.T) {
	outDir := os.Getenv("SNAPNOTE_SNAPSHOT_DIR")
	if outDir == "" {
		t.Skip("set SNAPNOTE_SNAPSHOT_DIR=docs/screenshots to render README screenshots")
	}

	// Build a clean synthetic workspace in a temp directory named "demo-workspace".
	root := filepath.Join(t.TempDir(), "demo-workspace")
	assetsDir := filepath.Join(root, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	diagramPath := filepath.Join(assetsDir, "pipeline-flow.png")
	if err := os.WriteFile(diagramPath, makeSyntheticDiagramPNG(t), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := inlineImgCache.preloadSync(diagramPath)
	if err != nil {
		t.Fatal(err)
	}

	archMD := strings.Join([]string{
		"# SnapNote Architecture Overview",
		"",
		"SnapNote pairs a **pure-Go GPU editor** with **Obsidian Live Preview** and one-click `PDF` / `Word` export.",
		"",
		"- [x] Unified hidden title bar with Dark & Light themes",
		"- [x] 1:1 region snipping with rect, arrow, pen, and text annotations",
		"- [ ] Share release notes as `.pdf` or `.docx`",
		"",
		"![Pipeline Diagram](assets/pipeline-flow.png)",
		"",
		"| Capability | Format / Engine | Platforms |",
		"| --- | --- | --- |",
		"| Markdown Live Preview | Native GPU Blocks | macOS / Windows / Linux |",
		"| Screenshot Overlay | 1:1 Frameless Capture | macOS / Windows / Linux |",
		"| Document Export | Pure-Go PDF & OOXML | macOS / Windows / Linux |",
		"",
		"> Tip: Click any inline image to reveal zoom, copy, crop, or source controls.",
		"",
		"",
	}, "\n")
	archPath := filepath.Join(root, "architecture.md")
	if err := os.WriteFile(archPath, []byte(archMD), 0o644); err != nil {
		t.Fatal(err)
	}

	serverGo := strings.Join([]string{
		"package main",
		"",
		"import (",
		"\t\"fmt\"",
		"\t\"net/http\"",
		"\t\"time\"",
		")",
		"",
		"type HealthStatus struct {",
		"\tService string `json:\"service\"`",
		"\tReady   bool   `json:\"ready\"`",
		"\tUptime  string `json:\"uptime\"`",
		"}",
		"",
		"func main() {",
		"\tstarted := time.Now()",
		"\tmux := http.NewServeMux()",
		"\tmux.HandleFunc(\"/health\", func(w http.ResponseWriter, _ *http.Request) {",
		"\t\tuptime := time.Since(started).Round(time.Second)",
		"\t\tfmt.Fprintf(w, `{\"service\":\"snapnote-demo\",\"ready\":true,\"uptime\":%q}`, uptime)",
		"\t})",
		"\tfmt.Println(\"Listening on :8080\")",
		"\t_ = http.ListenAndServe(\":8080\", mux)",
		"}",
		"",
	}, "\n")
	serverPath := filepath.Join(root, "server.go")
	if err := os.WriteFile(serverPath, []byte(serverGo), 0o644); err != nil {
		t.Fatal(err)
	}

	configJSON := "{\n  \"app\": \"SnapNote\",\n  \"theme\": \"obsidian-slate\",\n  \"livePreview\": true,\n  \"export\": [\"pdf\", \"docx\"]\n}\n"
	configPath := filepath.Join(root, "config.json")
	if err := os.WriteFile(configPath, []byte(configJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Build and hydrate synthetic ProjectTree (with assets/ expanded).
	tree, err := NewProjectTree(root)
	if err != nil {
		t.Fatal(err)
	}
	tree.BeginLoad(tree.Root)
	children, cut, err := ReadTreeDirectory(tree.Root.Path, DefaultTreeEntryLimit)
	if err != nil {
		t.Fatal(err)
	}
	tree.ApplyLoad(tree.Root, children, cut, nil)
	for _, ch := range children {
		if ch.IsDir && ch.Name == "assets" {
			tree.SetExpanded(ch, true)
			tree.BeginLoad(ch)
			sub, subCut, serr := ReadTreeDirectory(ch.Path, DefaultTreeEntryLimit)
			if serr != nil {
				t.Fatal(serr)
			}
			tree.ApplyLoad(ch, sub, subCut, nil)
		}
	}

	// 1. Hero Dark Theme + Obsidian Live Preview + Inline Diagram + Rendered Table
	w := &workspace{}
	mdTab, err := w.Open(archPath)
	if err != nil {
		t.Fatal(err)
	}
	goTab, err := w.Open(serverPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Open(configPath); err != nil {
		t.Fatal(err)
	}
	w.Activate(mdTab.ID)
	mdTab.Code.GoTo(editor.Pos{Line: mdTab.Code.Buffer.LineCount() - 1})

	e := &editorWindow{model: w, sidebar: true, project: tree}
	tt := ui.NewTester(e.view, 1280, 800)
	tt.SetScale(2)
	tt.Frame()
	tt.Frame()
	saveRGBAAsPNG(t, filepath.Join(outDir, "hero-markdown-dark.png"), tt.Image())

	// 2. Warm Paper Light Theme + Go Code Editing
	w.Activate(goTab.ID)
	goTab.Code.GoTo(editor.Pos{Line: 18, Col: 2})
	e.bump()
	e.toggleTheme() // switch to Light theme
	tt.Advance(5 * time.Second)
	tt.Frame()
	saveRGBAAsPNG(t, filepath.Join(outDir, "light-code-editor.png"), tt.Image())

	// 3. Dedicated Image Viewer Tab (Dark Theme)
	e.toggleTheme() // back to Dark theme
	loadedImg, err := readImageFile(diagramPath)
	if err != nil {
		t.Fatal(err)
	}
	w.ApplyOpenImage(loadedImg)
	e.bump()
	tt.Advance(5 * time.Second)
	tt.Frame()
	saveRGBAAsPNG(t, filepath.Join(outDir, "image-viewer.png"), tt.Image())

	// 4. 1:1 WeChat/Snipaste-Style Region Snipping & Annotation Overlay
	desktopPNG := makeSyntheticDesktopPNG(t)
	sess, err := newScreenshotSession(desktopPNG, CaptureRegion)
	if err != nil {
		t.Fatal(err)
	}
	ttSnip := ui.NewTester(func() {
		snipOverlayView(sess, snipOverlayCallbacks{})
	}, 1280, 800)
	ttSnip.SetScale(2)
	ttSnip.Frame()
	// Drag selection tightly framing the metrics cards and build output panel.
	ttSnip.Drag(ui.Point{X: 90, Y: 196}, ui.Point{X: 1190, Y: 472})
	ttSnip.Frame()
	// Default tool is Red Box -> highlight the "Cold Startup / 42 ms" card.
	ttSnip.Drag(ui.Point{X: 102, Y: 206}, ui.Point{X: 454, Y: 314})
	ttSnip.Frame()
	// Switch to Arrow + Blue color -> point cleanly at the Windows NSIS installer line.
	_ = ttSnip.Click("箭头")
	_ = ttSnip.Click("颜色: 蓝色")
	ttSnip.Frame()
	ttSnip.Drag(ui.Point{X: 760, Y: 394}, ui.Point{X: 590, Y: 400})
	ttSnip.Frame()
	// Add a crisp red text label right next to the arrow tail.
	_ = ttSnip.Click("文字")
	_ = ttSnip.Click("颜色: 红色")
	ttSnip.Frame()
	ttSnip.ClickAt(ui.Point{X: 774, Y: 378})
	ttSnip.Frame()
	ttSnip.Type("Per-user Windows installer")
	ttSnip.Frame()
	_ = ttSnip.Click("确定")
	ttSnip.Frame()
	ttSnip.Frame()
	saveRGBAAsPNG(t, filepath.Join(outDir, "snip-overlay.png"), ttSnip.Image())
}
