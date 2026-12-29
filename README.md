<img align="right" src="build/appicon.png" alt="MD Notes 图标" width="96" />

# MD Notes

一款适用于 macOS 和 Windows 的本地 Markdown 笔记应用。选一个文件夹就能开始写，已有的笔记可以直接打开。文档始终是普通文本文件，也可以用其他编辑器处理，或用 Git 管理版本。

[快速上手](#快速上手) · [日记与索引](#日记与索引) · [快捷键](#快捷键) · [安装与数据](#安装与数据) · [从源码构建](#从源码构建)

## 快速上手

1. **选一个笔记目录。** 首次启动时选择已有的笔记文件夹，或者直接新建草稿，首次保存时再选目录。
2. **先写，后命名。** 按 `Cmd+N`（Windows 用 `Alt+N`）打开空白标签页。写完按 `Cmd+S` 或 `Alt+S`，输入文件名。省略扩展名时会自动补上 `.md`。
3. **边写边看。** 在窗口顶部切换「编辑」「双栏」「预览」。双栏模式会同步滚动，预览支持代码高亮和本地图片。长文档可从左侧「导航」按标题跳转。
4. **找回上一份文档。** 按 `Cmd+P` 或 `Alt+P`，输入文件名或路径片段进行模糊搜索。留空时优先显示最近打开的文档，直接按回车就能切回上一篇。

**粘贴图片**　在编辑区按系统粘贴键（`Cmd+V`，Windows 用 `Ctrl+V`）。剪贴板里只有图片时，图片会存到笔记目录的 `assets/imgs/`，并在光标处插入 `![](...)` 链接。PNG、GIF、JPEG 按原格式保存；同时有文字和图片时只粘贴文字。不支持粘贴复制的文件。撤销会去掉链接，但不会删除图片。

**保存规则**　未命名草稿只保存在内存中。已命名文档从首次修改起每 30 秒自动保存一次，持续输入不会推迟保存。切换标签页不会提前保存，关闭标签页或退出时会尝试立即保存。如果磁盘上的文件同时被其他程序修改，应用会提示你选择保留哪个版本。

### 把列表变成待办事项

把光标放在列表项上，按 `Ctrl+Space` 增加任务框，再按一次切换完成状态。即使这一行只有一个 `-`，也能先创建任务框再输入内容。

| 当前行 | 按一次 `Ctrl+Space` 后 |
| --- | --- |
| `- 整理读书笔记` | `- [ ] 整理读书笔记` |
| `- [ ] 整理读书笔记` | `- [x] 整理读书笔记` |
| `- [x] 整理读书笔记` | `- [ ] 整理读书笔记` |

如果按键触发了输入法切换，请检查系统或输入法是否占用了这个组合键。

## 日记与索引

日记采用 VimWiki 风格的目录结构。按电脑的本地日期打开当天的日记，文件不存在时自动创建，已经打开时直接切换到对应标签页。

| 操作 | macOS | Windows | 相对于笔记目录的路径 |
| --- | --- | --- | --- |
| 写今天的日记 | `Cmd+D` | `Alt+D` | `diary/YYYY-MM-DD.md` |
| 打开笔记首页 | `Cmd+H` | `Alt+H` | `README.md` |
| 打开日记索引 | `Cmd+I` | `Alt+I` | `diary/README.md` |
| 重新生成并打开日记索引 | `Cmd+G` | `Alt+G` | `diary/README.md` |

生成索引时，应用先保存已打开的日记，再扫描 `diary/` 下以有效日期命名的 `.md` 文件。空白日记会被跳过。如果所有日记都为空，原索引会保留。

索引按年份和英文月份分组，日期从新到旧排列。在预览中点击日期，就能打开对应的 Markdown 文件。

```markdown
# Diary

## 2026

### December

- [2026-12-24](2026-12-24)
- [2026-12-23](2026-12-23)

### November

- [2026-11-30](2026-11-30)
```

> **注意**　重新生成会替换整份 `diary/README.md`。建议把手写的导航和说明放在 `README.md`。如果日记索引中有未保存的修改，应用会提示先保存。生成后可以在该标签页按 `Cmd+Z` 或 `Alt+Z` 撤销。

旧版的索引文件是 `index.md` 和 `diary/diary.md`。首次打开对应索引时，如果还没有 `README.md`，应用会把旧文件改名，内容保持不变，指向旧文件名的链接仍能打开。如果同时使用 VimWiki，请在 `g:vimwiki_list` 中设置 `'index': 'README'` 和 `'diary_index': 'README'`。

## 用链接组织笔记

在编辑区选中文字，按 `Cmd+Enter`（Windows 用 `Alt+Enter`），文字会变成链接，对应的文档同时建好。再按一次就能打开它。

| 选中的文字 | 变成 | 新建的文档 |
| --- | --- | --- |
| `读书笔记` | `[读书笔记](读书笔记.md)` | `读书笔记.md` |
| `项目/` | `[项目/](项目/)` | `项目/README.md` |
| `项目/计划` | `[项目/计划](项目/计划.md)` | `项目/计划.md` |

路径相对于当前文档所在的目录。目标已经存在时只添加链接，不改动原文件。撤销会去掉链接，但不会删除新建的文档。

没有选中文字时，按同一快捷键会打开光标处的链接。链接可以省略 `.md`，指向目录时打开其中的 `README.md`，目标不存在时自动新建。网页链接用系统浏览器打开。

## 快捷键

应用快捷键在 macOS 上使用 `Cmd`，在 Windows 上使用 `Alt`。以 `Ctrl` 开头的组合键在两个平台上相同。

| 文档和标签页 | macOS | Windows |
| --- | --- | --- |
| 新建草稿 | `Cmd+N` | `Alt+N` |
| 保存当前文档 | `Cmd+S` | `Alt+S` |
| 快速打开 | `Cmd+P` | `Alt+P` |
| 切换到第 1 至 5 个标签页 | `Cmd+1` 至 `Cmd+5` | `Alt+1` 至 `Alt+5` |
| 切换到左侧相邻标签页 | `Cmd+Shift+[` | `Alt+Shift+[` |
| 切换到右侧相邻标签页 | `Cmd+Shift+]` | `Alt+Shift+]` |
| 关闭当前标签页 | `Cmd+W` | `Alt+W` |
| 撤销 | `Cmd+Z` | `Alt+Z` |
| 全选 / 查找 | `Cmd+A` / `Cmd+F` | `Alt+A` / `Alt+F` |
| 加粗 / 取消加粗选中内容 | `Cmd+B` | `Alt+B` |
| 打开链接 / 把选中文字变成链接 | `Cmd+Enter` | `Alt+Enter` |
| 切换编辑 / 预览模式 | `Cmd+Shift+R` | `Alt+Shift+R` |
| 打开设置 | `Cmd+,` | `Alt+,` |

| 编辑和导航 | 两个平台通用 |
| --- | --- |
| 行首 / 行尾 | `Ctrl+A` / `Ctrl+E` |
| 后退 / 前进一个字符 | `Ctrl+B` / `Ctrl+F` |
| 上移 / 下移一行 | `Ctrl+P` / `Ctrl+N` |
| 删除到行尾 / 行首 | `Ctrl+K` / `Ctrl+U` |
| 将当前行滚动到编辑区中间 | `Ctrl+L` |
| 移动光标 | `↑` `↓` `←` `→` |
| 添加任务框或切换完成状态 | `Ctrl+Space` |
| 聚焦目录 / 标题导航 | `Ctrl+1` / `Ctrl+2` |
| 从侧栏回到编辑区 | `Esc` |
| 收起 / 展开目录 | `←` / `→` |
| 重命名 / 删除选中项 | `F2` / `Delete` |

在 macOS 上，`Cmd+H` 用于打开笔记首页。要隐藏应用，可从应用菜单选择「隐藏 MD Notes」。

## 安装与数据

仓库包含源码和打包配置。需要自己生成应用或安装包时，请参阅[从源码构建](#从源码构建)。

### macOS

将 `md-notes.app` 拖入「应用程序」文件夹。偏好设置保存在 `~/Library/Application Support/md-notes/settings.json`。

### Windows x64

完全退出旧版 MD Notes，双击 `md-notes-amd64.msi`，在安装向导里选择 Install，完成后从开始菜单打开 MD Notes。在应用的「设置」右上角可以查看当前版本。安装程序会为当前用户创建桌面和开始菜单快捷方式。若系统缺少 WebView2 运行时，安装时需要联网下载。

```text
%LOCALAPPDATA%\Programs\MD Notes\
├── md-notes.exe
└── md-notes-data\
    ├── settings.json
    └── WebView2\
```

首次安装时，MSI 会将旧版的 `%APPDATA%\md-notes\settings.json` 和 `%APPDATA%\md-notes.exe\` 中的浏览器数据复制到新目录，保留原文件。如果旧版占用文件导致复制失败，新版会使用空的 WebView2 数据目录。升级和重装会沿用已有的 `md-notes-data`，卸载也会保留它。

单独运行 `md-notes.exe` 时，如果程序旁没有 `md-notes-data` 目录，会继续使用上述两个 `%APPDATA%` 路径。

### 笔记与设置

- 支持 UTF-8 编码的 `.md`、`.markdown` 和 `.txt` 文件，单个文件最大 10 MiB。
- 切换笔记目录不会移动原文件。删除的文档会移到笔记目录下的 `.trash/`。
- 两个平台都可以通过环境变量 `MD_NOTES_DATA_DIR` 指定 `settings.json` 所在的目录。该变量不改变笔记或 WebView2 数据的位置。

## 从源码构建

后端使用 Go 和 Wails v3，前端使用 Vue 3、TypeScript 和 CodeMirror 6。建议使用 Go 1.26、Node.js 24 和 npm。构建 macOS 应用还需要 Xcode 命令行工具。

### 准备环境

```bash
git clone https://github.com/bwangelme/md-notes.git
cd md-notes
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
npm --prefix frontend ci
npm --prefix frontend run build
```

确保 `wails3` 在 `PATH` 中。首次构建前端后，Go 会将 `frontend/dist` 嵌入应用。

### 开发与测试

```bash
wails3 dev -config ./build/config.yml
```

在项目根目录运行文件操作和编辑器快捷键测试。

```bash
go test ./...
npm --prefix frontend test
```

### 打包

#### macOS 一键打包并安装

准备好构建环境后，在 Finder 中双击仓库根目录的 [`install-macos.command`](install-macos.command)，或在项目根目录运行以下命令。

```bash
./install-macos.command
```

脚本按锁文件同步前端依赖，生成并校验本机架构的 `bin/md-notes.dmg`，再将应用安装到 `/Applications/md-notes.app` 并启动。需要对「应用程序」目录有写入权限。

如果 MD Notes 正在运行，脚本会请求它正常退出。请在应用中处理未保存的草稿。等待 60 秒后仍未退出时，脚本会停止安装。更新前的应用会备份到 `bin/md-notes-previous.zip`，只保留最近一次备份。替换或启动失败时，脚本会尝试恢复旧版。

#### Windows 一键打包

安装 Node.js、Go、`wails3` 和 [WiX Toolset 3.14](https://github.com/wixtoolset/wix3/releases) 后，在资源管理器中双击仓库根目录的 [`package-windows.cmd`](package-windows.cmd)，或在项目根目录运行以下命令。

```bat
package-windows.cmd
```

脚本会检查所需工具，按锁文件同步前端依赖，运行前端测试，再生成带安装向导的 `bin\md-notes-amd64.msi`。它会自动查找 `wails3` 和 WiX 的默认安装目录，不必手动加入 `PATH`。脚本只打包，不会安装应用。在其他脚本中调用时，加上 `--no-pause` 可以跳过结束时的按键等待。

#### 单独构建

| 目标 | 命令 | 产物 |
| --- | --- | --- |
| macOS 当前架构 | `wails3 task darwin:package` | `bin/md-notes.app` |
| macOS 磁盘映像 | `wails3 task darwin:package:dmg` | `bin/md-notes.dmg` |
| Windows x64 可执行文件 | `wails3 task windows:build ARCH=amd64` | `bin/md-notes.exe` |
| Windows x64 安装包 | `wails3 task windows:package FORMAT=msi ARCH=amd64` | `bin/md-notes-amd64.msi` |

Windows 上制作带安装向导的 MSI 时，请将 WiX Toolset 3.14 加入 `PATH`。在 macOS 上可交叉编译 Windows x64 版，并用 `brew install msitools` 安装 `wixl` 和 `msiinfo` 制作基础安装包。如果已生成 x64 版 `bin/md-notes.exe`，可以运行 `wails3 task windows:pack:msi` 单独打包。

MSI 版本来自 [build/windows/info.json](build/windows/info.json) 的 `fixed.file_version`。打包时会检查安装步骤的执行顺序和数据初始化条件。
