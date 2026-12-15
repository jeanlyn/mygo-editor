<p align="center">
  <img src="resources/icon.png" alt="SnapNote 图标" width="96" height="96" />
</p>

<h1 align="center">SnapNote</h1>

<p align="center">
  <strong>纯 Go GPU 加速原生桌面代码与图文笔记编辑器</strong><br/>
  Obsidian 风格实时预览 · 极简内联图片 · 三端统一 1:1 截图标注 · 一键导出 PDF / Word<br/>
  基于 <a href="https://mygo.run/">MyGo 1.0</a> 构建（<code>CGO_ENABLED=0</code>，无 Electron、无 WebView，单文件约 14 MB）。
</p>

<p align="center">
  <a href="README.md">English</a> · <strong>简体中文</strong> · <a href="https://github.com/jeanlyn/snapnote/releases">下载安装包</a> · <a href="CHANGELOG.md">更新日志</a>
</p>

<p align="center">
  <a href="https://github.com/jeanlyn/snapnote/releases"><img src="https://img.shields.io/github/v/release/jeanlyn/snapnote?style=flat-square&color=3b82f6" alt="Release" /></a>
  <a href="https://github.com/jeanlyn/snapnote/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/jeanlyn/snapnote/ci.yml?style=flat-square&label=CI" alt="CI" /></a>
  <img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Windows%20%7C%20Linux-06b6d4?style=flat-square" alt="Platforms" />
  <img src="https://img.shields.io/badge/Go-CGO__ENABLED%3D0-10b981?style=flat-square" alt="Pure Go" />
</p>

---

## 界面预览

<p align="center">
  <img src="docs/screenshots/hero-markdown-dark.png" alt="SnapNote 深色主题与 Obsidian 风格 Markdown 实时预览" width="100%" />
</p>

> 直接在 GPU 上原生绘制（macOS Metal / Windows Direct3D 11 / Linux OpenGL & CPU）——秒级启动、一体化无冗余标题栏、Obsidian 风格实时预览、极简无噪音内联图片与原生表格渲染。

---

## 核心场景展示

### 三端统一 1:1 框选截屏与标注（macOS / Windows / Linux）

按下 `Cmd/Ctrl+Shift+X` 原地冻结当前桌面进入 1:1 无边框全屏蒙层（默认不隐藏 SnapNote 自身，另提供「隐藏窗口后区域截图」入口）。拖拽框选后**自动默认激活红框工具**，选区下方弹出悬浮标注工具栏，支持 **矩形框、直线、箭头、手写画笔、中英文文字输入、4 色切换、撤销（`Cmd/Ctrl+Z`）**，以及 **双击选区 / `Enter` 直接保存并插入文档**。

<p align="center">
  <img src="docs/screenshots/snip-overlay.png" alt="SnapNote 1:1 框选截屏与标注蒙层" width="100%" />
</p>

### Warm Paper 浅色主题与多语言代码编辑

一键切换 **Obsidian Slate 深色** 与 **Warm Paper 浅色** 双主题（`Cmd/Ctrl+Shift+T`），内置 35+ 语言语法高亮、多光标、正则查找替换、代码折叠、字号缩放与模糊检索 **命令面板**（`Cmd/Ctrl+K`）。

<p align="center">
  <img src="docs/screenshots/light-code-editor.png" alt="SnapNote 浅色主题与 Go 代码编辑" width="100%" />
</p>

### 独立图片查看标签页 & 点击展开内联图片

点击项目树中的 `.png` / `.jpg` / `.gif` / `.webp` / `.bmp` 文件可在独立 **图片标签页** 中浏览（支持自适应、1:1、缩放、复制、裁剪标注与一键插入当前文档）。在 Markdown 正文中，原始 `![alt](path)` 源码行与底部信息条平时自动隐藏，**点击图片**才展开尺寸信息与快捷操作。

<p align="center">
  <img src="docs/screenshots/image-viewer.png" alt="SnapNote 独立图片查看标签页" width="100%" />
</p>

---

## 为什么选择 SnapNote？

- **真正轻量、零外部依赖**：纯 Go（`CGO_ENABLED=0`）原生桌面应用，无 Electron、无浏览器内核，内存占用极低，在内网/受限办公环境下开箱即用。
- **为图文技术文档而生**：支持 `Cmd/Ctrl+V` 剪贴板粘贴图片、拖放插图与内置 1:1 截图标注，图片自动整理至文档同级 `assets/` 目录并使用便携相对路径。
- **一键输出可交付文档**：无需安装 Pandoc、LaTeX 或 Office，直接从顶部工具栏导出 **A4 分页 PDF（`.pdf`）** 或 **可编辑 Word 文档（`.docx`）**，完整支持中文排版、表格、代码块并自动内嵌本地图片。
- **可靠的原子写盘保护**：保留 UTF-8 BOM 与 LF/CRLF 换行符，通过同目录临时文件原子替换写盘，保存前检测外部修改冲突，关闭/退出逐标签确认未保存变更。

---

## 功能总览

| 模块 | 能力详情 |
| --- | --- |
| **一体化原生工作区** | 融合式隐藏标题栏（`TitleBarHiddenInset`）；可拖拽宽度侧边栏（`ui.Split`），支持实时文件筛选、隐藏文件开关、全部折叠与**保留展开状态的刷新**；多标签栏支持 `+` 新建、同名文件父目录消歧与右键菜单；深浅双主题（`Cmd/Ctrl+Shift+T`）；命令面板（`Cmd/Ctrl+K`）；可点击状态栏（跳转行、LF/CRLF 切换、选中字数统计）。 |
| **Obsidian 风格实时预览** | 一键切换实时预览 / 源码模式（`Cmd/Ctrl+E`）：标题分级字号加粗、非光标行自动隐藏 Markdown 标记并精准感知中文输入法 `MarkedRange`（打拼音绝不惊动无关行）、可直接点击勾选的 `- [ ]`/`- [x]` 待办复选框、原生表格渲染、引用块、分隔线及常用格式化命令。 |
| **图片内联 & 图片标签页** | 支持 PNG / JPEG / GIF / WebP / BMP 异步解码缓存；默认隐藏原始图片语法行与信息栏，点击图片弹出悬浮条（Lightbox 放大、复制、裁剪标注、展开源码、新标签打开）；支持剪贴板粘贴、选图插入（`Cmd/Ctrl+Shift+I`）、拖放插图与独立图片查看页。 |
| **三端统一 1:1 截图标注** | macOS / Windows / Linux 三端统一微信/Snipaste 风格 1:1 框选蒙层（Windows 采用纯 Go Win32 GDI `CreateDIBSection` + `BitBlt`，无需 PowerShell）。默认区域截图不隐藏窗口，另提供「隐藏窗口后区域截图」「全屏截图」「延时 3 秒截图」。框选后自动默认红框，内置矩形、直线、箭头、手写画笔、中英文文字、4 色切换、撤销（`Cmd/Ctrl+Z`）与双击保存。 |
| **导出 PDF & Word** | 纯 Go 零依赖导出：`.docx` 生成标准 OOXML（含标题样式、表格、代码块及打包进 `word/media/` 的高清原图）；`.pdf` 采用原生中文字体引擎按块精确测量高度自动 A4 分页并附页码页脚。 |

---

## 安装与下载

前往 [GitHub Releases](https://github.com/jeanlyn/snapnote/releases) 下载对应平台安装包：

- **macOS**：`snapnote-<版本>-arm64.dmg`（Apple Silicon）/ `snapnote-<版本>-amd64.dmg`（Intel）
- **Windows**：`snapnote-setup-<版本>-amd64.exe`（NSIS 免管理员权限安装包）与 `SnapNote-windows-amd64.exe`（绿色单文件）
- **Linux**：`.tar.gz` / `.deb` / `.rpm`（`amd64` 与 `arm64`）

### macOS 首次打开提示（Gatekeeper）

由于开源版本尚未经过付费 Apple Developer 公证，将 `SnapNote.app` 拖入 `/Applications` 后，如遇安全提示请执行：

```bash
xattr -cr /Applications/SnapNote.app
```

或在 **系统设置 → 隐私与安全性** 中点击 **仍要打开**。

> **Windows SmartScreen 提示**：如弹出「Windows 已保护你的电脑」，点击 **更多信息** → **仍要运行** 即可。

---

## 快捷键

| 功能 | 快捷键 |
| --- | --- |
| 命令面板 | `Cmd/Ctrl + K` 或 `Cmd/Ctrl + Shift + P` |
| 新建 / 打开文件 | `Cmd/Ctrl + N` / `Cmd/Ctrl + O` |
| 打开文件夹 | `Cmd/Ctrl + Shift + O` |
| 保存 / 另存为 | `Cmd/Ctrl + S` / `Cmd/Ctrl + Shift + S` |
| 区域截图（1:1 框选蒙层） | `Cmd/Ctrl + Shift + X` |
| 插入图片 / 粘贴剪贴板图片 | `Cmd/Ctrl + Shift + I` / `Cmd/Ctrl + Shift + V` |
| 切换 Obsidian 实时预览 / 源码 | `Cmd/Ctrl + E` |
| 显示 / 隐藏项目侧边栏 | `Cmd/Ctrl + B` |
| 切换深色 / 浅色主题 | `Cmd/Ctrl + Shift + T` |
| 切换自动换行 | `Alt + Z` |
| 放大 / 缩小 / 重置字号 | `Cmd/Ctrl + =` / `-` / `0` |
| 查找 / 替换 / 跳转到行 | `Cmd/Ctrl + F` / `Cmd/Ctrl + Alt + F` / `Ctrl + G` |
| 行注释 / 缩进 / 减少缩进 | `Cmd/Ctrl + /` · `Cmd/Ctrl + ]` / `[` |
| 关闭标签 / 切换标签 | `Cmd/Ctrl + W` · `Ctrl + Tab` / `Ctrl + Shift + Tab` |

---

## 从源码构建

需要 **Go 1.27.3+**（无需 C 编译器与 Node.js）：

```bash
# 直接运行
CGO_ENABLED=0 go run . ./samples

# 打包本地原生应用（macOS .app）
./scripts/build-local.sh --skip-dmg

# 快速编译单文件二进制
./scripts/build-local.sh --bare
```

### 测试与文档截图生成

```bash
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=0 go vet ./...
python3 -m unittest discover -s scripts -p "test_*.py" -v

# 使用纯合成演示数据重新生成 docs/screenshots 全部高清截图：
SNAPNOTE_SNAPSHOT_DIR=docs/screenshots CGO_ENABLED=0 go test -count=1 -v -run TestRenderReadmeScreenshots .
```

### 发版流程

仓库配置了 `.github/workflows/ci.yml` 与 `.github/workflows/release.yml` 自动测试与 5 平台发布流水线：

```bash
# 1. 在 CHANGELOG.md 补充 ## X.Y.Z 更新说明并提交
# 2. 本地预演（跑 vet、全量测试、5 平台交叉编译）：
./scripts/release.sh vX.Y.Z --dry-run

# 3. 同步 mygo.json、打 annotated tag 并推送触发 GitHub Release：
./scripts/release.sh vX.Y.Z --push
```

第三方组件与开源许可说明见 [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) 与 [`licenses/`](licenses/)。
