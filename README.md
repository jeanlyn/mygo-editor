# MyGo Editor · 工作区版

Go + [egoist/mygo 1.0](https://github.com/egoist/mygo)（`v1.0.0-beta.13`）纯 Go GPU 加速原生桌面代码与笔记编辑器。没有 WebView、Electron、Monaco 或 JavaScript 前端，`CGO_ENABLED=0` 零外部运行时依赖。

## 运行

需要 **Go 1.27.3+**：

```sh
go mod download
CGO_ENABLED=0 go run .
# 文件夹、文本文件和图片文件可一并传入：
CGO_ENABLED=0 go run . ./samples ./samples/hello.go ./samples/config.json
```

Windows PowerShell：`$env:CGO_ENABLED="0"; go run .`。

本地打包（参考 NebulaDesk，使用 `mygo build` 生成原生 `.app`/`.dmg`/安装包，或 `--bare` 仅编译单文件二进制）：

```sh
./scripts/build-local.sh            # 原生桌面应用包
./scripts/build-local.sh --bare     # 快速单文件二进制
```

## 核心功能

- **MyGo 1.0 原生保留式界面**：
  - 一体化无冗余标题栏（`TitleBarHiddenInset`），系统窗口按钮融入顶部工具栏，支持空白处拖拽移动窗口与双击缩放。
  - 支持 **深色（Obsidian Slate）** 与 **浅色（Warm Paper）** 双主题一键切换（`Cmd/Ctrl+Shift+T`）。
  - 可拖拽调整宽度的项目侧栏（`ui.Split`，双击分割线恢复默认宽度），支持实时文件筛选、隐藏文件开关、全部折叠与**保留展开状态的刷新**。
  - 升级标签栏：支持 `+` 快捷新建标签、同名文件自动区分父目录、悬停路径提示、右键菜单（关闭 / 关闭其他标签 / 复制路径 / 另存为）。
  - 内置 **命令面板**（`Cmd/Ctrl+K` 或 `Cmd/Ctrl+Shift+P`）、字号缩放（`Cmd/Ctrl+=/−/0`）、可点击状态栏（跳转行、LF/CRLF 切换、选中字数统计）、Toast 反馈与文件拖放遮罩。
- **Obsidian 风格 Markdown 实时预览 & 极简内联图片**：
  - 支持 **实时预览 / 源码模式** 一键切换（`Cmd/Ctrl+E`）：标题分级字号渲染、非光标行自动隐藏 Markdown 语法符号（兼容中文输入法 `MarkedRange` 局部感知，打拼音不惊动无关行）、可点击切换的 `- [ ]`/`- [x]` 待办复选框、原生表格渲染以及常用 Markdown 快捷格式命令。
  - **极简点击展开图片**：非光标行自动隐藏原始 `![alt](path)` 源码行，平时仅展示干净圆角图片；点击图片后才展开尺寸信息与快捷操作（Lightbox 放大、复制、裁剪标注、展开源码、新标签打开）。
  - **4 种放图方式**：
    1. 剪贴板粘贴图片（`Cmd/Ctrl+V` 自动检测纯图片剪贴板，或 `Cmd/Ctrl+Shift+V` 强制粘贴剪贴板图片），自动落盘到文档旁 `assets/` 目录并插入便携相对路径。
    2. 工具栏 / 快捷键插入本地图片（`Cmd/Ctrl+Shift+I`）。
    3. 直接将本地图片拖放到编辑器窗口插入。
    4. 点击项目树中的图片文件在 **独立图片查看标签页** 中打开（支持缩放、适应窗口、1:1、复制、裁剪/标注、一键插入当前文档）。
- **导出 PDF 与 Word (`.docx`) 文档**：
  - 顶部工具栏「导出」菜单或文件菜单一键导出 `.pdf` / `.docx`，纯 Go 零外部依赖，完整支持中文排版、表格、代码块与**自动内嵌本地图片**，方便发给他人直接查阅。
- **内置跨平台截图与裁剪标注工具**：
  - 支持 **区域截图**（`Cmd/Ctrl+Shift+X`）、**全屏截图（自动短暂隐藏本窗口）**、**延时 3 秒截图**。
  - 零 CGO 实现：macOS 使用系统 `screencapture`；Windows 使用纯 Go Win32 GDI `BitBlt`（不依赖 PowerShell 或第三方截图软件，适合受限/内网环境）；Linux 自动适配 `grim`+`slurp`、`gnome-screenshot`、`xfce4-screenshooter`、`scrot`、`import`。
  - 截图完成后自动进入内置 **截图工作台**：支持鼠标拖拽 **裁剪区域**、绘制 **红框标注**（支持撤销），一键 **插入到文档**、**复制到剪贴板** 或 **另存为 PNG**。
- **代码编辑与保存安全**：
  - 多语言高亮、查找/替换（含正则）、跳转行、撤销重做、缩进、注释、行号、括号补全、折叠、多光标、自动换行。
  - 保留 UTF-8 BOM 与 LF/CRLF；同目录临时文件原子替换、保存前指纹冲突检测、关闭/退出逐标签保存确认，拒绝非 UTF-8 二进制与特殊设备文件。

## 快捷键

| 功能 | 快捷键 |
| --- | --- |
| 命令面板 | Cmd/Ctrl+K 或 Cmd/Ctrl+Shift+P |
| 新建 / 打开文件 | Cmd/Ctrl+N / O |
| 打开文件夹 | Cmd/Ctrl+Shift+O |
| 保存 / 另存为 | Cmd/Ctrl+S / Shift+S |
| 插入图片 / 粘贴剪贴板图片 | Cmd/Ctrl+Shift+I / Shift+V |
| 区域截图 | Cmd/Ctrl+Shift+X |
| 关闭标签 | Cmd/Ctrl+W |
| 切换标签 | Ctrl+Tab / Ctrl+Shift+Tab |
| 显示/隐藏项目树 | Cmd/Ctrl+B |
| 切换 Obsidian 实时预览 / 源码 | Cmd/Ctrl+E |
| 切换浅色/深色主题 | Cmd/Ctrl+Shift+T |
| 切换自动换行 | Alt+Z |
| 放大 / 缩小 / 重置字号 | Cmd/Ctrl+= / - / 0 |
| 查找 / 替换 | Cmd/Ctrl+F / Alt+F |
| 跳转到行 | Ctrl+G |
| 行注释 / 缩进 | Cmd/Ctrl+/ · Cmd/Ctrl+] / [ |

## 验证

```sh
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=0 go vet ./...
python3 -m unittest discover -s scripts -p "test_*.py" -v
```

依赖通过 `go.mod`/`go.sum` 锁定为 `github.com/egoist/mygo v1.0.0-beta.13`。第三方组件通知见 `THIRD_PARTY_NOTICES.md`。

## 发版流程（参考 NebulaDesk）

仓库配置了两套 GitHub Actions 工作流：

1. **`.github/workflows/ci.yml`**：推送 `main` 或 PR 时自动运行 `go vet`、`go test`、脚本测试以及 5 平台交叉编译验证（macOS ARM64/Intel、Windows x64、Linux x64/ARM64）。
2. **`.github/workflows/release.yml`**：推送 `v*` 标签或手动 `workflow_dispatch` 时，先执行完整测试，再使用 `mygo build` 构建 5 平台原生安装包（`.dmg`/`.app.zip`、Windows `.exe`/`.zip`、Linux `.tar.gz`/`.deb`），生成统一 `SHA256SUMS.txt` 并自动发布 GitHub Release。

推荐使用一键发版准备脚本：

```sh
# 1. 在 CHANGELOG.md 中补充 ## X.Y.Z 更新说明并提交
# 2. 本地预演检查（跑测试、vet、5 平台交叉编译，不修改 git 状态）：
./scripts/release.sh v0.2.0 --dry-run

# 3. 正式同步 mygo.json 版本并打 annotated tag：
./scripts/release.sh v0.2.0

# 4. 推送触发 GitHub Actions 自动构建并发布 Release（或直接加 --push）：
git push origin main v0.2.0
```

> 仍保留旧版 `scripts/release.py` 与 `.github/workflows/build.yml` 以便手动按 Actions run ID 校验发布。
> macOS 如遇未公证提示，将 `MyGo Editor.app` 拖入 `/Applications` 后执行 `xattr -cr "/Applications/MyGo Editor.app"`，或在「系统设置 → 隐私与安全性」中选择「仍要打开」。
