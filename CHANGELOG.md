# Changelog

## 0.2.0

### Highlights
- **MyGo 1.0 Upgrade**: Migrated from immediate-mode pre-1.0 MyGo to retained, signal-based **MyGo v1.0.0-beta.13** (`CGO_ENABLED=0`, GPU-accelerated native UI).
- **UI & Interaction Overhaul**:
  - Refined **Obsidian Slate Dark** & **Warm Paper Light** themes with instant toggle (`Cmd/Ctrl+Shift+T`).
  - Resizable project sidebar (`ui.Split`) with double-click reset, live quick-filter search, hidden dotfiles toggle, collapse-all, and expand-preserving refresh.
  - Upgraded tab strip with `+` quick-new button, duplicate filename disambiguation, tooltips, and right-click context menu (Close, Close Others, Copy Path, Save As).
  - Command Palette (`Cmd/Ctrl+K` / `Cmd/Ctrl+Shift+P`), font size zoom (`Cmd/Ctrl+=/−/0`), clickable status bar pills (Go to Line, LF/CRLF toggle, selection count), toast feedback, and drag-and-drop overlay.
- **Image Support in Editor**:
  - Real-time **inline image preview blocks** right beneath Markdown/HTML image lines (`![alt](path)` / `<img src="...">`), supporting PNG, JPEG, GIF, WebP, and BMP with async decoding cache, Lightbox zoom modal, and one-click copy/open.
  - 4 ways to add images: clipboard paste (`Cmd/Ctrl+V` / `Cmd/Ctrl+Shift+V`), Insert Image file dialog (`Cmd/Ctrl+Shift+I`), drag-and-drop onto the editor, and dedicated **Image Viewer tabs** with zoom/fit/1:1/copy/insert controls.
- **Built-in Screenshot & Crop/Annotate Studio**:
  - Cross-platform zero-CGO screen capture: macOS (`screencapture`), Windows (pure-Go Win32 GDI `BitBlt` — zero PowerShell/external tools, works in restricted enterprise environments), and Linux (`grim`+`slurp`, `gnome-screenshot`, `xfce4-screenshooter`, `scrot`, `import`).
  - Region capture (`Cmd/Ctrl+Shift+X`), Full-screen capture (auto-hides editor briefly), and 3-second delayed capture.
  - Interactive GPU-drawn **Crop & Red Highlight Box Studio**: drag to crop, draw red highlight boxes with undo, then one-click Insert into Document, Copy to Clipboard, or Save as PNG.
- **NebulaDesk-Style Release & Packaging Pipeline**:
  - Added `mygo.json`, pure-Go 1024×1024 squircle icon generator (`scripts/genicon`), 5-platform CI & tag-driven GitHub Release workflows (macOS ARM64/Intel, Windows x64, Linux x64/ARM64), and local release/build helper scripts (`scripts/release.sh`, `scripts/build-local.sh`).

## 0.1.0

- Initial MyGo Editor workspace preview release with project tree, multi-tab editing, atomic save protection, and 3-platform CI packaging.
