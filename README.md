<p align="center">
  <img src="resources/icon.png" alt="SnapNote Icon" width="96" height="96" />
</p>

<h1 align="center">SnapNote</h1>

<p align="center">
  <strong>A fast, GPU-accelerated, pure-Go native desktop code &amp; Markdown note editor</strong><br/>
  Obsidian-style Live Preview · Inline Images · 1:1 Desktop Snipping &amp; Annotation · One-Click PDF / Word Export<br/>
  Built with <a href="https://mygo.run/">MyGo 1.0</a> (<code>CGO_ENABLED=0</code>, zero Electron, zero WebView, ~14 MB single binary).
</p>

<p align="center">
  <strong>English</strong> · <a href="README.zh-CN.md">简体中文</a> · <a href="https://github.com/jeanlyn/snapnote/releases">Downloads</a> · <a href="CHANGELOG.md">Changelog</a>
</p>

<p align="center">
  <a href="https://github.com/jeanlyn/snapnote/releases"><img src="https://img.shields.io/github/v/release/jeanlyn/snapnote?style=flat-square&color=3b82f6" alt="Release" /></a>
  <a href="https://github.com/jeanlyn/snapnote/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/jeanlyn/snapnote/ci.yml?style=flat-square&label=CI" alt="CI" /></a>
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-06b6d4?style=flat-square" alt="Platforms" />
  <img src="https://img.shields.io/badge/Go-CGO__ENABLED%3D0-10b981?style=flat-square" alt="Pure Go" />
</p>

---

## Preview

<p align="center">
  <img src="docs/screenshots/hero-markdown-dark.png" alt="SnapNote Obsidian-style Markdown Live Preview in Dark Theme" width="100%" />
</p>

> Rendered directly on the GPU (Metal on macOS, Direct3D 11 on Windows, OpenGL/CPU on Linux) — instant startup, unified inset title bar, Obsidian-style Live Preview, distraction-free inline images, and native tables.

---

## Visual Tour

### 1:1 Region Snipping & Annotation Overlay (macOS / Windows / Linux)

Press `Cmd/Ctrl+Shift+X` to freeze your screen in a 1:1 frameless overlay — no shrunk modal, no third-party capture tools required. After selecting a region, SnapNote automatically activates the **Red Box** tool and docks a compact floating toolbar supporting **rectangle, straight line, arrow, freehand pen, inline CJK/English text, 4 colors, undo (`Cmd/Ctrl+Z`)**, and **double-click / `Enter` to save and insert**.

<p align="center">
  <img src="docs/screenshots/snip-overlay.png" alt="SnapNote 1:1 Region Snipping and Annotation Overlay" width="100%" />
</p>

### Warm Paper Light Theme & Multi-Language Code Editing

Switch effortlessly between **Obsidian Slate Dark** and **Warm Paper Light** (`Cmd/Ctrl+Shift+T`), with 35+ built-in syntax highlighters, multi-cursor editing, find/replace with regex, code folding, font zoom, and a fuzzy **Command Palette** (`Cmd/Ctrl+K`).

<p align="center">
  <img src="docs/screenshots/light-code-editor.png" alt="SnapNote Warm Paper Light Theme and Go Code Editing" width="100%" />
</p>

### Dedicated Image Viewer & Click-to-Reveal Inline Images

Click any `.png`, `.jpg`, `.gif`, `.webp`, or `.bmp` file in the project tree to inspect it in a dedicated **Image Viewer tab** (Fit / 1:1 / Zoom / Copy / Crop & Annotate / Insert into Document). Inside Markdown documents, raw `![alt](path)` lines and image info bars stay hidden until you click the image or move your caret onto the line.

<p align="center">
  <img src="docs/screenshots/image-viewer.png" alt="SnapNote Dedicated Image Viewer Tab" width="100%" />
</p>

---

## Why SnapNote?

- **Zero Electron, Zero WebView**: Pure Go (`CGO_ENABLED=0`) native desktop UI. Instant cold start, tiny memory footprint, and works smoothly even in locked-down or air-gapped enterprise environments.
- **Built for Visual Technical Notes**: Paste screenshots directly from your clipboard (`Cmd/Ctrl+V`), drag-and-drop images, or capture and annotate on the spot — images are automatically stored in portable relative `assets/` folders next to your note.
- **Ready to Share with Anyone**: Export any note or code file directly to a cleanly paginated **PDF (`.pdf`)** or editable **Word document (`.docx`)** with full CJK/English typography, tables, shaded code blocks, and embedded images — no Pandoc, LaTeX, or external dependencies needed.
- **Safe Atomic File Handling**: Preserves UTF-8 BOM and LF/CRLF endings, writes via same-directory temp files + sync + atomic rename, detects external disk conflicts before overwriting, and prompts per dirty tab before closing.

---

## Key Features

| Area | Capabilities |
| --- | --- |
| **Unified Native Workspace** | Hidden inset title bar (`TitleBarHiddenInset`), resizable split sidebar (`ui.Split`) with live file filter, hidden-files toggle, collapse-all, and expand-preserving refresh; multi-tab bar with `+` quick-new, duplicate-name disambiguation, and right-click context menu; Dark & Light themes (`Cmd/Ctrl+Shift+T`); Command Palette (`Cmd/Ctrl+K`); clickable status bar pills (Go to Line, LF/CRLF toggle, selection count). |
| **Obsidian-Style Live Preview** | Toggle Live Preview / Source mode (`Cmd/Ctrl+E`): scaled headings (`#`–`######`), hidden inline syntax off the caret line with IME `MarkedRange`-scoped awareness (typing Chinese never disturbs unrelated lines), clickable `- [ ]`/`- [x]` task checkboxes, native rendered tables, blockquotes, horizontal rules, and quick Markdown formatting commands. |
| **Inline Images & Image Tab** | Supports PNG, JPEG, GIF, WebP, and BMP with async bitmap caching. Raw `![alt](path)` lines and image footers stay hidden by default; click any inline image to reveal dimensions, Lightbox zoom, Copy, Crop/Annotate, Edit Source, or Open in Tab. Insert via clipboard paste, file picker (`Cmd/Ctrl+Shift+I`), drag-and-drop, or Image Viewer tab. |
| **1:1 Screenshot & Annotations** | Unified WeChat/Snipaste-style 1:1 full-screen overlay across macOS, Windows (pure-Go Win32 GDI `CreateDIBSection` + `BitBlt`, zero PowerShell), and Linux (`grim` / `gnome-screenshot` / `xfce4-screenshooter` / `scrot` / `import`). Default region capture does not hide SnapNote (with a dedicated **Hide Window & Region Capture** option, plus Full-Screen and 3-second Delayed capture). Auto-selects Red Box after cropping; supports Rect, Line, Arrow, Freehand Pen, CJK/English Text, 4 colors, Undo (`Cmd/Ctrl+Z`), and double-click / `Enter` save. |
| **PDF & Word (`.docx`) Export** | Pure-Go, zero-dependency export from the top toolbar, File menu, or Command Palette. `.docx` bundles full OOXML styles, tables, code blocks, and embedded PNGs in `word/media/`; `.pdf` uses MyGo's native font shaper with block-aware A4 pagination and page footers. |

---

## Download

Download pre-built installers and binaries for **macOS (Apple Silicon & Intel)**, **Windows (x64)**, and **Linux (x64 & ARM64)** from [GitHub Releases](https://github.com/jeanlyn/snapnote/releases):

- **macOS**: `snapnote-<ver>-arm64.dmg` (Apple Silicon) / `snapnote-<ver>-amd64.dmg` (Intel)
- **Windows**: `snapnote-setup-<ver>-amd64.exe` (per-user NSIS installer, **no admin privileges required**) & `SnapNote-windows-amd64.exe` (portable single executable)
- **Linux**: `.tar.gz` / `.deb` / `.rpm` (`amd64` & `arm64`)

### macOS Gatekeeper Note

Because SnapNote is not yet notarized with an Apple Developer ID, macOS may show a warning on first launch. After dragging `SnapNote.app` to `/Applications`, run:

```bash
xattr -cr /Applications/SnapNote.app
```

Or open **System Settings → Privacy & Security** and click **Open Anyway**.

> **Windows SmartScreen**: If Windows shows *"Windows protected your PC"*, click **More info** → **Run anyway**.

---

## Keyboard Shortcuts

| Action | Shortcut |
| --- | --- |
| Command Palette | `Cmd/Ctrl + K` or `Cmd/Ctrl + Shift + P` |
| New / Open File | `Cmd/Ctrl + N` / `Cmd/Ctrl + O` |
| Open Folder | `Cmd/Ctrl + Shift + O` |
| Save / Save As | `Cmd/Ctrl + S` / `Cmd/Ctrl + Shift + S` |
| Region Screenshot (1:1 Overlay) | `Cmd/Ctrl + Shift + X` |
| Insert Image / Paste Clipboard Image | `Cmd/Ctrl + Shift + I` / `Cmd/Ctrl + Shift + V` |
| Toggle Obsidian Live Preview / Source | `Cmd/Ctrl + E` |
| Toggle Project Sidebar | `Cmd/Ctrl + B` |
| Switch Dark / Light Theme | `Cmd/Ctrl + Shift + T` |
| Toggle Soft Wrap | `Alt + Z` |
| Zoom Font In / Out / Reset | `Cmd/Ctrl + =` / `-` / `0` |
| Find / Replace / Go to Line | `Cmd/Ctrl + F` / `Cmd/Ctrl + Alt + F` / `Ctrl + G` |
| Toggle Line Comment / Indent / Outdent | `Cmd/Ctrl + /` · `Cmd/Ctrl + ]` / `[` |
| Close / Switch Tabs | `Cmd/Ctrl + W` · `Ctrl + Tab` / `Ctrl + Shift + Tab` |

---

## Build from Source

Requires **Go 1.27.3+** (no C compiler or Node.js required):

```bash
# Run directly
CGO_ENABLED=0 go run . ./samples

# Build native local app bundle (macOS .app without DMG)
./scripts/build-local.sh --skip-dmg

# Fast bare binary build
./scripts/build-local.sh --bare
```

### Tests & Reproducible Screenshots

```bash
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=0 go vet ./...
python3 -m unittest discover -s scripts -p "test_*.py" -v

# Regenerate all synthetic README screenshots deterministically:
SNAPNOTE_SNAPSHOT_DIR=docs/screenshots CGO_ENABLED=0 go test -count=1 -v -run TestRenderReadmeScreenshots .
```

### Release Workflow

Tag-driven CI/CD pipelines live in `.github/workflows/ci.yml` and `.github/workflows/release.yml`:

```bash
# 1. Add ## X.Y.Z notes to CHANGELOG.md and commit
# 2. Dry-run full checks (vet, tests, 5-platform cross-compile):
./scripts/release.sh vX.Y.Z --dry-run

# 3. Sync mygo.json, create annotated tag, and push to trigger GitHub Release:
./scripts/release.sh vX.Y.Z --push
```

Third-party component licenses are listed in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) and [`licenses/`](licenses/).
