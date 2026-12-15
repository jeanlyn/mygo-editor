# Changelog

## 0.2.3

### Highlights
- **Enhanced 1:1 Screenshot Annotation Suite**: Added straight line, arrow, freehand pen drawing, inline CJK/English text input, 4-color swatch picker (Red / Amber / Blue / Green), and unified Undo (`Cmd/Ctrl+Z`) directly on the 1:1 snipping overlay.
- **Faster Snipping Ergonomics**:
  - Region capture (`Cmd/Ctrl+Shift+X`) no longer hides SnapNote by default for zero-delay snipping; added a dedicated **Hide Window & Region Capture** menu/palette action when capturing behind SnapNote.
  - Active annotation tool automatically defaults to **Red Box** immediately after dragging a selection region.
  - Double-clicking inside the selection saves and inserts directly across all non-text drawing tools.

## 0.2.2

### Highlights
- **Rebranded to SnapNote**: Renamed the application, Go module (`github.com/jeanlyn/snapnote`), bundle identifier (`io.github.jeanlyn.snapnote`), app icon (`resources/icon.png`), build/release scripts, and documentation from MyGo Editor to **SnapNote**.
- **Unified 1:1 WeChat/Snipaste-Style Region Snipping (macOS / Windows / Linux)**: All three desktop platforms now share the native 1:1 full-screen overlay snipper (`Cmd/Ctrl+Shift+X`) with crosshair drag selection, live pixel size badge, floating action toolbar (reselect, red-box annotation + undo, save, copy, insert), double-click/Enter confirm, and two-step right-click/Esc cancel.

## 0.2.1

### Bug Fixes
- **Windows Screenshot (`GetDIBits`)**: Switched Win32 GDI screen capture to `CreateDIBSection` + `BitBlt` + `GdiFlush` (with a properly deselected `GetDIBits` fallback, `runtime.LockOSThread()` affinity, and `SRCCOPY` fallback for RDP/virtual display drivers).
- **Windows Region Capture UX**: Briefly hides the editor window before capturing the desktop in all Windows capture modes so the built-in Crop & Annotate Studio captures underlying desktop content cleanly.

## 0.2.0

### Highlights
- **MyGo 1.0 Upgrade**: Migrated from immediate-mode pre-1.0 MyGo to retained, signal-based **MyGo v1.0.0-beta.13** (`CGO_ENABLED=0`, GPU-accelerated native UI).
- **UI & Interaction Overhaul**:
  - Unified hidden title bar (`TitleBarHiddenInset`) integrating macOS/Windows/Linux window controls directly into the top toolbar.
  - Refined **Obsidian Slate Dark** & **Warm Paper Light** themes with instant toggle (`Cmd/Ctrl+Shift+T`).
  - Resizable project sidebar (`ui.Split`) with double-click reset, live quick-filter search, hidden dotfiles toggle, collapse-all, and expand-preserving refresh.
  - Upgraded tab strip with `+` quick-new button, duplicate filename disambiguation, tooltips, and right-click context menu (Close, Close Others, Copy Path, Save As).
  - Command Palette (`Cmd/Ctrl+K` / `Cmd/Ctrl+Shift+P`), font size zoom (`Cmd/Ctrl+=/−/0`), clickable status bar pills (Go to Line, LF/CRLF toggle, selection count), toast feedback, and drag-and-drop overlay.
- **Obsidian-Style Markdown Live Preview & Clean Inline Images**:
  - Real-time **Obsidian Live Preview** (`Cmd/Ctrl+E` to switch between Live Preview and Source mode): scaled headings, hidden syntax delimiters off the caret line (with IME `MarkedRange`-scoped updates so typing Chinese never disturbs unrelated lines), clickable task checkboxes (`- [ ]` / `- [x]`), native rendered Markdown tables, blockquotes, horizontal rules, and formatting commands.
  - Clean **click-to-reveal inline images**: raw `![alt](path)` source lines hide automatically off the caret line and render only the crisp image; click any image to reveal dimensions and quick actions (Lightbox zoom, copy, crop/annotate, edit source, open in tab).
  - 4 ways to add images: clipboard paste (`Cmd/Ctrl+V` / `Cmd/Ctrl+Shift+V`), Insert Image file dialog (`Cmd/Ctrl+Shift+I`), drag-and-drop onto the editor, and dedicated **Image Viewer tabs** with zoom/fit/1:1/copy/insert controls.
- **Export to PDF & Word (`.docx`)**:
  - Pure-Go, zero-dependency export for sharing documents with users: `.docx` (OOXML with headings, styled text, tables, code blocks, and embedded PNG images) and paginated A4 `.pdf` (full CJK/Chinese typography, tables, code blocks, embedded images, and page footers).
- **Built-in Screenshot & Crop/Annotate Studio**:
  - Cross-platform zero-CGO screen capture: macOS (`screencapture`), Windows (pure-Go Win32 GDI `BitBlt` — zero PowerShell/external tools, works in restricted enterprise environments), and Linux (`grim`+`slurp`, `gnome-screenshot`, `xfce4-screenshooter`, `scrot`, `import`).
  - Region capture (`Cmd/Ctrl+Shift+X`), Full-screen capture (auto-hides editor briefly), and 3-second delayed capture.
  - Interactive GPU-drawn **Crop & Red Highlight Box Studio**: drag to crop, draw red highlight boxes with undo, then one-click Insert into Document, Copy to Clipboard, or Save as PNG.
- **NebulaDesk-Style Release & Packaging Pipeline**:
  - Added `mygo.json`, pure-Go 1024×1024 squircle icon generator (`scripts/genicon`), 5-platform CI & tag-driven GitHub Release workflows (macOS ARM64/Intel, Windows x64, Linux x64/ARM64), and local release/build helper scripts (`scripts/release.sh`, `scripts/build-local.sh`).

## 0.1.0

- Initial MyGo Editor workspace preview release with project tree, multi-tab editing, atomic save protection, and 3-platform CI packaging.
