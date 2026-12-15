package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	maxImageFileSize    = 32 << 20 // 32 MiB
	maxImageCacheItems  = 64
	inlineImageMaxWidth = 520
	inlineImageMaxH     = 300
)

var (
	reMarkdownImg = regexp.MustCompile(`!\[([^\]]*)\]\(\s*(?:<([^>]+)>|([^\s)]+))(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`)
	reHTMLImg     = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc\s*=\s*(?:"([^"]+)"|'([^']+)')`)
)

type imageRef struct {
	Line   int
	Alt    string
	RawSrc string
}

// extractImageRefs finds Markdown and HTML image references in buf, skipping
// fenced code blocks.
func extractImageRefs(buf *editor.Buffer) []imageRef {
	if buf == nil {
		return nil
	}
	var refs []imageRef
	fenced := false
	n := buf.LineCount()
	for i := 0; i < n; i++ {
		line := buf.Line(i)
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		for _, m := range reMarkdownImg.FindAllStringSubmatch(line, -1) {
			src := m[2]
			if src == "" {
				src = m[3]
			}
			src = strings.TrimSpace(src)
			if src != "" {
				refs = append(refs, imageRef{Line: i, Alt: strings.TrimSpace(m[1]), RawSrc: src})
			}
		}
		for _, m := range reHTMLImg.FindAllStringSubmatch(line, -1) {
			src := m[1]
			if src == "" {
				src = m[2]
			}
			src = strings.TrimSpace(src)
			if src != "" {
				refs = append(refs, imageRef{Line: i, Alt: filepath.Base(src), RawSrc: src})
			}
		}
	}
	return refs
}

func isRemoteImageURL(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:")
}

// resolveImagePath resolves a Markdown/HTML image target against the document
// directory, project root, and app scratchpad image directory.
func resolveImagePath(raw, docPath, projectRoot string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || isRemoteImageURL(raw) {
		return "", false
	}
	if strings.HasPrefix(strings.ToLower(raw), "file://") {
		if u, err := url.Parse(raw); err == nil && u.Path != "" {
			raw = u.Path
		}
	}
	if decoded, err := url.PathUnescape(raw); err == nil && decoded != "" {
		// Prefer unescaped path when it exists on disk.
		if _, err := os.Stat(decoded); err == nil {
			raw = decoded
		}
	}
	candidates := make([]string, 0, 4)
	if filepath.IsAbs(raw) {
		candidates = append(candidates, raw)
	} else {
		if docPath != "" {
			candidates = append(candidates, filepath.Join(filepath.Dir(docPath), raw))
		}
		if projectRoot != "" {
			candidates = append(candidates, filepath.Join(projectRoot, raw))
		}
		if scratch := scratchImageDir(); scratch != "" {
			candidates = append(candidates, filepath.Join(scratch, raw))
		}
		if abs, err := filepath.Abs(raw); err == nil {
			candidates = append(candidates, abs)
		}
	}
	for _, cand := range candidates {
		info, err := os.Stat(cand)
		if err == nil && info.Mode().IsRegular() {
			if canon, err := canonicalPath(cand); err == nil {
				return canon, true
			}
			return cand, true
		}
	}
	return "", false
}

func scratchImageDir() string {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "snapnote", "images")
}

// targetAssetDir chooses the cleanest directory for newly pasted or captured images.
func (e *editorWindow) targetAssetDir(tab *editorTab) (dir string, relBase string) {
	if tab != nil && tab.Path != "" {
		docDir := filepath.Dir(tab.Path)
		return filepath.Join(docDir, "assets"), docDir
	}
	if e.project != nil && e.project.Root != nil && e.project.Root.Path != "" {
		return filepath.Join(e.project.Root.Path, "assets"), e.project.Root.Path
	}
	return scratchImageDir(), ""
}

// formatImageLink formats a Markdown image reference using a portable relative
// path when possible and angle brackets when the path contains spaces.
func formatImageLink(alt, absImagePath, docPath, projectRoot string) string {
	if strings.TrimSpace(alt) == "" {
		base := filepath.Base(absImagePath)
		alt = strings.TrimSuffix(base, filepath.Ext(base))
		if alt == "" {
			alt = "图片"
		}
	}
	target := absImagePath
	baseDir := ""
	if docPath != "" {
		baseDir = filepath.Dir(docPath)
	} else if projectRoot != "" {
		baseDir = projectRoot
	}
	if baseDir != "" {
		if resolvedBase, err := filepath.EvalSymlinks(baseDir); err == nil {
			baseDir = resolvedBase
		}
		resolvedImg := absImagePath
		if r, err := filepath.EvalSymlinks(absImagePath); err == nil {
			resolvedImg = r
		}
		if rel, err := filepath.Rel(baseDir, resolvedImg); err == nil && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
			target = filepath.ToSlash(rel)
		}
	}
	if strings.ContainsAny(target, " \t()") {
		return fmt.Sprintf("![%s](<%s>)", alt, target)
	}
	return fmt.Sprintf("![%s](%s)", alt, target)
}

// saveImageAsset writes PNG/image bytes into the target asset directory with a
// timestamped unique filename and returns its canonical path.
func saveImageAsset(dir, prefix string, data []byte, ext string) (string, error) {
	if len(data) == 0 {
		return "", errors.New("图片数据为空")
	}
	if len(data) > maxImageFileSize {
		return "", errors.New("图片超过 32 MiB 限制")
	}
	if ext == "" {
		ext = ".png"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405")
	sum := sha256.Sum256(data)
	shortHash := fmt.Sprintf("%x", sum[:3])
	name := fmt.Sprintf("%s-%s-%s%s", prefix, stamp, shortHash, ext)
	full := filepath.Join(dir, name)
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return "", err
	}
	if canon, err := canonicalPath(full); err == nil {
		return canon, nil
	}
	return full, nil
}

// encodeToPNG ensures arbitrary decoded image bytes can be written to the
// clipboard as valid PNG bytes.
func encodeToPNG(data []byte) ([]byte, error) {
	if _, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
		return data, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// loadedImage represents a decoded image file ready to open in an Image Viewer tab.
type loadedImage struct {
	Path, Name string
	Bitmap     *ui.Bitmap
	Bytes      []byte
	Width      int
	Height     int
	Format     string
	Size       int64
	Identity   os.FileInfo
}

func readImageFile(path string) (loadedImage, error) {
	p, err := canonicalPath(path)
	if err != nil {
		return loadedImage{}, err
	}
	info, err := os.Stat(p)
	if err != nil {
		return loadedImage{}, err
	}
	if !info.Mode().IsRegular() {
		return loadedImage{}, errors.New("只能打开普通图片文件")
	}
	if info.Size() > maxImageFileSize {
		return loadedImage{}, errors.New("图片超过 32 MiB，暂不支持直接预览")
	}
	f, err := os.Open(p)
	if err != nil {
		return loadedImage{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImageFileSize+1))
	if err != nil {
		return loadedImage{}, err
	}
	if len(data) > maxImageFileSize {
		return loadedImage{}, errors.New("图片超过 32 MiB，暂不支持直接预览")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return loadedImage{}, fmt.Errorf("无法解析图片: %w", err)
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return loadedImage{}, fmt.Errorf("无法解码图片: %w", err)
	}
	return loadedImage{
		Path:     p,
		Name:     filepath.Base(p),
		Bitmap:   bmp,
		Bytes:    data,
		Width:    cfg.Width,
		Height:   cfg.Height,
		Format:   strings.ToUpper(format),
		Size:     info.Size(),
		Identity: info,
	}, nil
}

// ApplyOpenImage opens a loaded image in a dedicated Image Viewer tab, reusing
// an existing tab if the same image file is already open.
func (w *workspace) ApplyOpenImage(img loadedImage) *editorTab {
	for _, t := range w.Tabs {
		if t.Path == img.Path || (t.Identity != nil && img.Identity != nil && os.SameFile(t.Identity, img.Identity)) {
			if t.Kind == tabKindImage {
				t.ImageBitmap = img.Bitmap
				t.ImageBytes = img.Bytes
				t.ImageWidth = img.Width
				t.ImageHeight = img.Height
				t.ImageFormat = img.Format
				t.ImageSize = img.Size
			}
			w.ActiveID = t.ID
			return t
		}
	}
	w.nextID++
	t := &editorTab{
		ID:          w.nextID,
		Kind:        tabKindImage,
		Path:        img.Path,
		Name:        img.Name,
		Identity:    img.Identity,
		ImageBitmap: img.Bitmap,
		ImageBytes:  img.Bytes,
		ImageWidth:  img.Width,
		ImageHeight: img.Height,
		ImageFormat: img.Format,
		ImageSize:   img.Size,
	}
	w.Tabs = append(w.Tabs, t)
	w.ActiveID = t.ID
	return t
}

// --- Async decoded bitmap cache for inline editor image blocks ---

type cachedBitmap struct {
	key      string
	bitmap   *ui.Bitmap
	width    int
	height   int
	err      error
	loading  bool
	lastUsed int64
}

type bitmapCache struct {
	mu      sync.Mutex
	entries map[string]*cachedBitmap
	seq     int64
}

var inlineImgCache = &bitmapCache{entries: map[string]*cachedBitmap{}}

func (bc *bitmapCache) lookup(path string, onReady func()) (*cachedBitmap, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	key := fmt.Sprintf("%s|%d|%d", path, info.Size(), info.ModTime().UnixNano())

	bc.mu.Lock()
	bc.seq++
	if ent, ok := bc.entries[key]; ok {
		ent.lastUsed = bc.seq
		cp := *ent
		bc.mu.Unlock()
		return &cp, true
	}
	ent := &cachedBitmap{key: key, loading: true, lastUsed: bc.seq}
	bc.entries[key] = ent
	bc.evictLocked()
	bc.mu.Unlock()

	go func() {
		loaded, loadErr := readImageFile(path)
		bc.mu.Lock()
		if cur, ok := bc.entries[key]; ok {
			cur.loading = false
			if loadErr != nil {
				cur.err = loadErr
			} else {
				cur.bitmap = loaded.Bitmap
				cur.width = loaded.Width
				cur.height = loaded.Height
			}
		}
		bc.mu.Unlock()
		if onReady != nil {
			onReady()
		}
	}()
	return &cachedBitmap{key: key, loading: true}, true
}

// preloadSync decodes and caches an image synchronously (helpful for tests or
// immediate post-capture display so there's zero frame delay).
func (bc *bitmapCache) preloadSync(path string) (*cachedBitmap, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s|%d|%d", path, info.Size(), info.ModTime().UnixNano())
	loaded, err := readImageFile(path)
	if err != nil {
		return nil, err
	}
	bc.mu.Lock()
	bc.seq++
	ent := &cachedBitmap{
		key:      key,
		bitmap:   loaded.Bitmap,
		width:    loaded.Width,
		height:   loaded.Height,
		lastUsed: bc.seq,
	}
	bc.entries[key] = ent
	bc.evictLocked()
	bc.mu.Unlock()
	cp := *ent
	return &cp, nil
}

func (bc *bitmapCache) evictLocked() {
	if len(bc.entries) <= maxImageCacheItems {
		return
	}
	var oldestKey string
	var oldestSeq int64 = 1<<62 - 1
	for k, v := range bc.entries {
		if !v.loading && v.lastUsed < oldestSeq {
			oldestSeq = v.lastUsed
			oldestKey = k
		}
	}
	if oldestKey != "" {
		delete(bc.entries, oldestKey)
	}
}

// --- Inline editor blocks & UI helpers ---

func fitDimensions(w, h int, maxW, maxH float32) (float32, float32) {
	if w <= 0 || h <= 0 {
		return 240, 140
	}
	fw, fh := float32(w), float32(h)
	scale := float32(1)
	if fw > maxW {
		scale = maxW / fw
	}
	if fh*scale > maxH {
		scale = maxH / fh
	}
	dw := fw * scale
	dh := fh * scale
	if dw < 64 {
		dw = 64
	}
	if dh < 48 {
		dh = 48
	}
	return dw, dh
}

// makeInlineImageBlock constructs a clean inline image block for a single
// image reference. By default only the crisp image itself is rendered (no
// noisy caption/action footer); clicking the image reveals its dimensions and
// quick actions (zoom, copy, crop/annotate, reveal source, open in tab).
func (e *editorWindow) makeInlineImageBlock(tab *editorTab, line int, alt, rawSrc, projRoot, selectedKey string) editor.Block {
	resolved, ok := resolveImagePath(rawSrc, tab.Path, projRoot)
	caption := alt
	if caption == "" {
		caption = filepath.Base(rawSrc)
	}
	if !ok {
		raw := rawSrc
		return editor.Block{
			Line:   line,
			Height: 34,
			Label:  "图片未找到: " + raw,
			Content: func(el ui.Element, _ editor.Block) {
				el.Style(s.Padding(4, 0)).Children(func() {
					ui.Row().Style(
						s.Height(26), s.Padding(0, 10), s.Gap(6), s.Align(s.Center),
						s.Radius(6), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Icon(iconImage).Style(styleIcon12, s.TextColor(s.Palette.Warning))
						ui.Text("图片未找到: " + raw).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
				})
			},
		}
	}

	ent, found := inlineImgCache.lookup(resolved, func() {
		e.runOnUI(func() {
			e.initSignals()
			e.imgCacheRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	})
	if !found || ent.loading {
		return editor.Block{
			Line:   line,
			Height: 54,
			Label:  "正在加载图片: " + caption,
			Content: func(el ui.Element, _ editor.Block) {
				el.Style(s.Padding(4, 0)).Children(func() {
					ui.Row().Style(
						s.Width(200), s.Height(44), s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
						s.Radius(8), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Icon(iconImage).Style(styleIcon14, s.TextColor(s.Palette.Accent))
						ui.Text("加载图片中…").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					})
				})
			},
		}
	}
	if ent.err != nil || ent.bitmap == nil {
		errMsg := "图片无法解码"
		if ent.err != nil {
			errMsg = ent.err.Error()
		}
		return editor.Block{
			Line:   line,
			Height: 34,
			Label:  errMsg,
			Content: func(el ui.Element, _ editor.Block) {
				el.Style(s.Padding(4, 0)).Children(func() {
					ui.Row().Style(
						s.Height(26), s.Padding(0, 10), s.Gap(6), s.Align(s.Center),
						s.Radius(6), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Danger),
					).Children(func() {
						ui.Icon(iconImage).Style(styleIcon12, s.TextColor(s.Palette.Danger))
						ui.Text(errMsg).Style(s.FontSize(11), s.TextColor(s.Palette.Danger))
					})
				})
			},
		}
	}

	bmp := ent.bitmap
	imgW, imgH := ent.width, ent.height
	dispW, dispH := fitDimensions(imgW, imgH, inlineImageMaxWidth, inlineImageMaxH)
	selKey := imageSelectionKey(tab.ID, line, resolved)
	imgPath := resolved
	imgLine := line
	imgRawSrc := rawSrc
	blockH := dispH + 14

	return editor.Block{
		Line:        line,
		Height:      blockH,
		Interactive: true,
		Label:       "图片块: " + caption,
		Content: func(el ui.Element, _ editor.Block) {
			el.Style(s.Padding(6, 0)).Children(func() {
				ui.Column().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
					// Pure clean image frame — click to toggle info & quick actions reactively!
					ui.ButtonBase().Label("内联图片: " + caption).KeepFocus().Style(
						s.Width(dispW+2), s.Height(dispH+2),
						s.Radius(8), s.Overflow(s.Clip),
						s.Align(s.Center), s.Justify(s.Center),
						s.BorderWidth(1),
						s.Dynamic(func() s.Attr {
							if e.selectedImgKey.Get() == selKey {
								return s.BorderColor(s.Palette.Accent)
							}
							return s.BorderColor(s.Palette.Border)
						}),
						s.Cursor(s.CursorPointer),
					).Tooltip("点击显示图片操作（选中后按 Backspace / Delete 可直接删除）").OnClick(func() {
						if e.selectedImgKey.Peek() == selKey {
							e.clearSelectedImage()
						} else {
							e.selectInlineImage(selKey, tab.ID, imgLine, imgRawSrc)
						}
					}).Children(func() {
						ui.Image(bmp).Fit(ui.Contain).Style(s.Width(dispW), s.Height(dispH))
					})

					// Revealed reactively only when the user clicks the image.
					ui.Show(func() bool { return e.selectedImgKey.Get() == selKey }, func() {
						ui.Row().Style(
							s.Height(28), s.Padding(0, 8), s.Gap(4),
							s.Align(s.Center), s.Radius(7),
							s.Background(s.Palette.Surface),
							s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
						).Children(func() {
							ui.Text(fmt.Sprintf("%s · %d×%d", caption, imgW, imgH)).
								Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(0, 4, 0, 2), s.NoWrap(true))

							ui.Box().Style(s.Width(1), s.Height(12), s.Background(s.Palette.Border))

							ui.ButtonBase().Label("放大预览").KeepFocus().
								Style(styleStatusPill).Tooltip("全屏放大查看").
								OnClick(func() { e.openLightbox(imgPath, caption) }).
								Children(func() {
									ui.Icon(iconMax).Style(styleIcon12)
									ui.Text("放大").Style(s.FontSize(11), s.NoWrap(true))
								})

							ui.ButtonBase().Label("复制图片").KeepFocus().
								Style(styleStatusPill).Tooltip("复制图片到剪贴板").
								OnClick(func() { e.copyImageFile(imgPath) }).
								Children(func() {
									ui.Icon(iconCopy).Style(styleIcon12)
									ui.Text("复制").Style(s.FontSize(11), s.NoWrap(true))
								})

							ui.ButtonBase().Label("裁剪标注").KeepFocus().
								Style(styleStatusPill).Tooltip("在截图工作台中裁剪或红框标注").
								OnClick(func() { e.openImageInStudio(imgPath) }).
								Children(func() {
									ui.Icon(iconCrop).Style(styleIcon12)
									ui.Text("裁剪").Style(s.FontSize(11), s.NoWrap(true))
								})

							ui.ButtonBase().Label("编辑源码").
								Style(styleStatusPill).Tooltip("展开 Markdown 源码行进行编辑").
								OnClick(func() {
									e.clearSelectedImage()
									if tab.Code != nil {
										tab.Code.GoTo(editor.Pos{Line: imgLine})
									}
								}).
								Children(func() {
									ui.Text("源码").Style(s.FontSize(11), s.NoWrap(true))
								})

							ui.ButtonBase().Label("新标签打开图片").KeepFocus().
								Style(styleTinyIconBtn).Tooltip("在独立图片标签页中打开").
								OnClick(func() { e.openPath(imgPath) }).
								Children(func() { ui.Icon(iconImage).Style(styleIcon12) })

							ui.Box().Style(s.Width(1), s.Height(12), s.Background(s.Palette.Border))

							ui.ButtonBase().Label("删除图片").KeepFocus().
								Style(styleStatusPill, s.TextColor(s.Palette.Danger)).
								Tooltip("从文档中移除此图片（支持 Cmd/Ctrl+Z 撤销）").
								OnClick(func() { e.deleteInlineImage(tab, imgLine, imgRawSrc) }).
								Children(func() {
									ui.Icon(iconTrash).Style(styleIcon12)
									ui.Text("删除").Style(s.FontSize(11), s.NoWrap(true))
								})
						})
					})
				})
			})
		},
	}
}

func (e *editorWindow) selectInlineImage(selKey string, tabID uint64, line int, rawSrc string) {
	e.initSignals()
	e.selectedImgTab = tabID
	e.selectedImgLn = line
	e.selectedImgSrc = rawSrc
	e.selectedImgKey.Set(selKey)
}

func (e *editorWindow) clearSelectedImage() {
	if !e.signalsReady {
		return
	}
	e.selectedImgTab = 0
	e.selectedImgLn = -1
	e.selectedImgSrc = ""
	e.selectedImgKey.Set("")
}

// deleteInlineImage removes the clicked/selected image reference cleanly from
// the document buffer (preserving full Undo support via Cmd/Ctrl+Z).
func (e *editorWindow) deleteInlineImage(tab *editorTab, line int, rawSrc string) {
	if e.busy || tab == nil || tab.Kind != tabKindText || tab.Code == nil {
		return
	}
	buf := tab.Code.Buffer
	if buf == nil || line < 0 || line >= buf.LineCount() {
		e.clearSelectedImage()
		return
	}
	text := buf.Line(line)
	lineStart := buf.Offset(editor.Pos{Line: line})
	e.clearSelectedImage()

	// Standalone image line: remove the entire line cleanly (including its newline).
	if reMDImageLn.MatchString(text) {
		end := lineStart + len(text)
		start := lineStart
		if line+1 < buf.LineCount() {
			end = buf.Offset(editor.Pos{Line: line + 1})
		} else if line > 0 {
			// Last line with no trailing newline: remove the preceding newline too.
			start = lineStart - 1
			if start < 0 {
				start = 0
			}
		}
		buf.Edit(editor.Edit{Start: start, End: end, Text: ""})
		tab.Code.GoTo(editor.Pos{Line: min(line, max(0, buf.LineCount()-1))})
	} else {
		// Mixed line: remove only the matching Markdown or HTML image token.
		removed := false
		for _, m := range reMarkdownImg.FindAllStringSubmatchIndex(text, -1) {
			src := ""
			if m[4] >= 0 && m[5] >= 0 {
				src = strings.TrimSpace(text[m[4]:m[5]])
			} else if m[6] >= 0 && m[7] >= 0 {
				src = strings.TrimSpace(text[m[6]:m[7]])
			}
			if rawSrc == "" || src == rawSrc {
				buf.Edit(editor.Edit{Start: lineStart + m[0], End: lineStart + m[1], Text: ""})
				removed = true
				break
			}
		}
		if !removed {
			for _, m := range reHTMLImg.FindAllStringSubmatchIndex(text, -1) {
				src := ""
				if m[2] >= 0 && m[3] >= 0 {
					src = strings.TrimSpace(text[m[2]:m[3]])
				} else if m[4] >= 0 && m[5] >= 0 {
					src = strings.TrimSpace(text[m[4]:m[5]])
				}
				if rawSrc == "" || src == rawSrc {
					buf.Edit(editor.Edit{Start: lineStart + m[0], End: lineStart + m[1], Text: ""})
					break
				}
			}
		}
	}

	e.bump()
	if e.uiCtx != nil {
		e.uiCtx.ToastAction("已删除图片", "撤销", func() {
			if tab.Code != nil {
				tab.Code.Run(editor.Undo)
				e.bump()
			}
		})
	}
}

func (e *editorWindow) toggleInlineImages() {
	e.initSignals()
	next := !e.inlineImages.Peek()
	e.inlineImages.Set(next)
	if next {
		e.notify("已开启编辑器内联图片预览")
	} else {
		e.notify("已关闭编辑器内联图片预览")
	}
}

func (e *editorWindow) openLightbox(path, title string) {
	e.initSignals()
	e.lightboxTitle.Set(title)
	e.lightboxPath.Set(path)
}

func (e *editorWindow) copyImageFile(path string) {
	go func() {
		data, err := os.ReadFile(path)
		if err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		pngBytes, err := encodeToPNG(data)
		if err != nil {
			e.runOnUI(func() { e.report(err) })
			return
		}
		e.copyPNGBytes(pngBytes, "已复制图片到剪贴板")
	}()
}

func (e *editorWindow) copyPNGBytes(pngBytes []byte, toast string) {
	if len(pngBytes) == 0 {
		return
	}
	if e.win == nil {
		e.runOnUI(func() { e.notify(toast) })
		return
	}
	if err := mygo.Clipboard.WriteImage(pngBytes); err != nil {
		e.runOnUI(func() { e.report(err) })
		return
	}
	e.runOnUI(func() { e.notify(toast) })
}

// insertImageRefAtCursor inserts a Markdown image reference into the target
// (or active/last) text tab, ensuring inline preview renders immediately.
func (e *editorWindow) insertImageRefAtCursor(absPath, alt string) {
	tab := e.model.LastTextTab()
	if tab == nil {
		tab = e.model.NewTab()
		e.configureTabEditor(tab)
	}
	e.model.Activate(tab.ID)
	projRoot := ""
	if e.project != nil && e.project.Root != nil {
		projRoot = e.project.Root.Path
	}
	link := formatImageLink(alt, absPath, tab.Path, projRoot)
	pos := tab.Code.CursorPos()
	line := tab.Code.Buffer.Line(pos.Line)
	prefix := ""
	suffix := "\n"
	if strings.TrimSpace(line) != "" {
		prefix = "\n"
	}
	tab.Code.Insert(prefix + link + suffix)
	// Clear any previous image selection and preload cache so the raw markdown
	// line immediately collapses into the clean inline image on the next frame.
	e.selectedImgKey.Set("")
	_, _ = inlineImgCache.preloadSync(absPath)
	e.imgCacheRev.Update(func(v uint64) uint64 { return v + 1 })
	e.bump()
	e.notify("已插入图片: " + filepath.Base(absPath))
}

// insertImageFilesDialog opens a native picker to insert one or more images into
// the current document.
func (e *editorWindow) insertImageFilesDialog() {
	if e.busy {
		return
	}
	e.action(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   e.win,
			Title:    "选择要插入的图片",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "图片文件", Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "bmp"}},
			},
		})
		if err != nil {
			e.report(err)
			return
		}
		if len(paths) == 0 {
			return
		}
		e.runOnUI(func() {
			for _, p := range paths {
				canon, err := canonicalPath(p)
				if err != nil {
					canon = p
				}
				e.insertImageRefAtCursor(canon, "")
			}
		})
	})
}

// tryInterceptImagePaste checks whether the system clipboard holds an image
// without plain text (or always when force=true) and inserts it as an asset.
func (e *editorWindow) tryInterceptImagePaste(tab *editorTab, force bool) bool {
	if e.busy || e.win == nil || tab == nil || tab.Kind != tabKindText {
		return false
	}
	formats := mygo.Clipboard.Formats()
	hasImage := false
	hasText := false
	for _, f := range formats {
		switch f {
		case transfer.PNG:
			hasImage = true
		case transfer.Text:
			hasText = true
		}
	}
	if !hasImage {
		if force {
			e.notify("剪贴板中没有图片")
		}
		return false
	}
	if hasText && !force {
		return false
	}
	data := mygo.Clipboard.ReadImage()
	if len(data) == 0 {
		if force {
			e.notify("剪贴板中没有可用图片")
		}
		return false
	}
	dir, _ := e.targetAssetDir(tab)
	saved, err := saveImageAsset(dir, "img", data, ".png")
	if err != nil {
		e.report(err)
		return true
	}
	e.insertImageRefAtCursor(saved, "图片")
	return true
}

func (e *editorWindow) pasteImageFromClipboard() {
	tab := e.model.LastTextTab()
	if tab == nil {
		tab = e.model.NewTab()
		e.configureTabEditor(tab)
		e.bump()
	}
	e.tryInterceptImagePaste(tab, true)
}

func formatByteSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// imageTabView renders the dedicated Image Viewer tab with zoom, copy, and insert controls.
func (e *editorWindow) imageTabView(tab *editorTab) {
	zoom := ui.NewSignal(tab.ImageZoom) // 0 = fit-to-window
	setZoom := func(z float32) {
		if z < 0 {
			z = 0
		}
		if z > 6 {
			z = 6
		}
		tab.ImageZoom = z
		zoom.Set(z)
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		// Image viewer toolbar
		ui.Row().Style(
			s.Height(36), s.Width(s.Fill), s.Padding(0, 12), s.Gap(6),
			s.Align(s.Center),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(fmt.Sprintf("%s  ·  %d × %d px  ·  %s", tab.ImageFormat, tab.ImageWidth, tab.ImageHeight, formatByteSize(tab.ImageSize))).
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

			ui.Box().Style(s.Grow(1))

			iconBtn(iconZoomOut, "缩小图片", "缩小显示比例", true, func() {
				cur := zoom.Peek()
				if cur == 0 {
					cur = 1
				}
				next := cur * 0.8
				if next < 0.2 {
					next = 0.2
				}
				setZoom(next)
			})
			ui.Text(func() string {
				z := zoom.Get()
				if z <= 0 {
					return "适应窗口"
				}
				return fmt.Sprintf("%.0f%%", z*100)
			}).Style(s.Width(58), s.FontSize(11), s.TextColor(s.Palette.Text), s.NoWrap(true))
			iconBtn(iconZoomIn, "放大图片", "放大显示比例", true, func() {
				cur := zoom.Peek()
				if cur == 0 {
					cur = 1
				}
				setZoom(cur * 1.25)
			})
			toolBtn(nil, "适应", "自适应窗口大小", func() { setZoom(0) })
			toolBtn(nil, "1:1", "原始像素尺寸", func() { setZoom(1) })

			ui.Box().Style(styleDividerV)

			toolBtn(iconCopy, "复制图片", "复制图片到剪贴板", func() {
				if len(tab.ImageBytes) > 0 {
					go func() {
						pngBytes, err := encodeToPNG(tab.ImageBytes)
						if err != nil {
							e.runOnUI(func() { e.report(err) })
							return
						}
						e.copyPNGBytes(pngBytes, "已复制图片到剪贴板")
					}()
				}
			})
			toolBtn(iconCrop, "裁剪/标注", "在截图工作台中裁剪或添加红框标注", func() {
				if tab.Path != "" {
					e.openImageInStudio(tab.Path)
				}
			})
			toolBtn(iconImage, "插入到文档", "将此图片以 Markdown 格式插入到当前文本文档", func() {
				e.insertImageRefAtCursor(tab.Path, strings.TrimSuffix(tab.Name, filepath.Ext(tab.Name)))
			})
		})

		// Canvas area: clipped container in Fit mode so ui.Image fills cleanly;
		// scrollable container when zoomed in to a fixed pixel scale.
		ui.Box().Style(
			s.Grow(1), s.Width(s.Fill), s.MinHeight(0),
			s.Background(s.LightDark(s.Hex("#eceff4"), s.Hex("#12151a"))),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Dynamic(func() {
				z := zoom.Get()
				if tab.ImageBitmap == nil {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("无法显示图片").Style(s.TextColor(s.Palette.TextMuted))
					})
					return
				}
				if z <= 0 {
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(24),
						s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Image(tab.ImageBitmap).Fit(ui.ScaleDown).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
					return
				}
				w := float32(tab.ImageWidth) * z
				h := float32(tab.ImageHeight) * z
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Overflow(s.ScrollBoth),
					s.Padding(24),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Box().Style(
						s.Radius(6), s.Overflow(s.Clip),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Image(tab.ImageBitmap).Fit(ui.Contain).Style(s.Width(w), s.Height(h))
					})
				})
			})
		})
	})
}

// lightboxDialogView renders the modal preview lightbox when clicking an inline image.
func (e *editorWindow) lightboxDialogView() {
	ui.DialogFor(e.lightboxPath, func(imgPath string, panel ui.Element) {
		panel.Label("图片预览").Style(
			s.Width(760), s.MaxWidth(960),
			s.Padding(16), s.Gap(12), s.Radius(12),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		)
		loaded, err := readImageFile(imgPath)
		title := e.lightboxTitle.Peek()
		if title == "" {
			title = filepath.Base(imgPath)
		}

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(iconImage).Style(styleIcon14, s.TextColor(s.Palette.Accent))
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1), s.SingleLine(true))
			if err == nil {
				ui.Text(fmt.Sprintf("%d × %d px · %s", loaded.Width, loaded.Height, formatByteSize(loaded.Size))).
					Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			}
			iconBtn(iconClose, "关闭预览", "关闭 (Esc)", true, func() { e.lightboxPath.Set("") })
		})

		ui.Box().Style(
			s.Width(s.Fill), s.Height(460),
			s.Radius(8), s.Overflow(s.Clip),
			s.Background(s.LightDark(s.Hex("#edf0f5"), s.Hex("#111419"))),
			s.Align(s.Center), s.Justify(s.Center),
			s.Padding(12),
		).Children(func() {
			if err != nil {
				ui.Text("无法预览图片: " + err.Error()).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			} else {
				ui.Image(loaded.Bitmap).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(imgPath).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			ui.Button("复制图片").OnClick(func() { e.copyImageFile(imgPath) })
			ui.Button("新标签打开").OnClick(func() {
				e.lightboxPath.Set("")
				e.openPath(imgPath)
			})
			ui.PrimaryButton("关闭").OnClick(func() { e.lightboxPath.Set("") })
		})
	})
}
