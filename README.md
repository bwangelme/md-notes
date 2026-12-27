# MD Notes

Go + Wails v3 + Vue 3 写的 Markdown 笔记软件，支持 macOS 和 Windows。文档就是所选目录里的普通 `.md` / `.markdown` / `.txt` 文件。

## 快捷键

| macOS | Windows | 作用 |
|---|---|---|
| Cmd+1–5 | Alt+1–5 | 切换到从左数第 1–5 个标签页 |
| Cmd+W | Alt+W | 关闭当前标签页，有未保存的内容时会提示确认 |
| Cmd+Shift+] | Alt+Shift+] | 切换到右侧相邻标签页 |
| Cmd+Shift+[ | Alt+Shift+[ | 切换到左侧相邻标签页 |
| Cmd+Z | Alt+Z | 撤销当前文档的修改 |
| Ctrl+1 / Ctrl+2 | Ctrl+1 / Ctrl+2 | 聚焦目录栏 / 导航栏 |
| Cmd+P | Alt+P | 快速打开文档 |
| Cmd+D | Alt+D | 打开今天的日记 `diary/YYYY-MM-DD.md` |
| Cmd+H | Alt+H | 打开笔记索引 `index.md` |
| Cmd+I | Alt+I | 打开日记索引 `diary/diary.md` |
| Cmd+G | Alt+G | 重新生成并打开日记索引 |
| Cmd+N | Alt+N | 新建空白标签页并开始编辑 |
| Cmd+S | Alt+S | 保存，首次保存时输入文件名 |
| Cmd+A / Cmd+F | Alt+A / Alt+F | 编辑器内全选 / 查找 |
| Ctrl+A / Ctrl+E | Ctrl+A / Ctrl+E | 移到行首 / 行尾 |
| Ctrl+F / Ctrl+B | Ctrl+F / Ctrl+B | 前进 / 后退一个字符 |
| Ctrl+N / Ctrl+P | Ctrl+N / Ctrl+P | 下移 / 上移一行 |
| ↑ ↓ ← → | ↑ ↓ ← → | 移动光标 |
| Ctrl+Space | Ctrl+Space | 给当前列表项添加任务框或切换完成状态 |
| Cmd+, | Alt+, | 设置 |
| Esc | Esc | 从目录、导航回到编辑区 |
| ← / → | ← / → | 目录中收起、展开 |
| F2 / Delete | F2 / Delete | 目录中重命名、删除 |

在 `- 读书` 这一行按 Ctrl+Space，会依次得到 `- [ ] 读书`、`- [x] 读书`、`- [ ] 读书`。只有 `-` 时也可以直接添加任务框。若系统或输入法占用 Ctrl+Space，应用可能收不到该按键。

## 日记与索引

所有路径都以当前笔记目录为起点。今天的日期取自电脑的本地时间。打开日记或索引时，如果目录或文件不存在，应用会自动创建。已打开的文档会直接切换到对应标签页。macOS 上仍可从应用菜单隐藏窗口，Cmd+H 用于打开笔记索引。

重新生成索引时，应用会先保存已打开的日记，再扫描 `diary/` 下以有效日期命名的 `YYYY-MM-DD.md` 文件。空文件和只有空白字符的文件会跳过。如果没有符合条件的日记，原索引保持不变。

生成的 `diary/diary.md` 以 `# Diary` 开头，按年份、英文月份分组，日期从新到旧排列。预览中可点击 `[2026-12-24](2026-12-24)` 这样的链接打开对应日记。生成会替换整份日记索引，可在该标签页中按 Cmd+Z 或 Alt+Z 撤销。如果索引有未保存的修改，应用会先提示保存。

## Windows MSI 安装

双击 `bin/md-notes-amd64.msi` 即可为当前 Windows 用户安装 x64 版。程序放在 `%LOCALAPPDATA%\Programs\MD Notes\`，桌面和开始菜单都会添加「MD Notes」快捷方式。安装包包含程序和图标，只需复制这一个 MSI 文件。

安装前请完全退出旧版 MD Notes。MSI 会在安装目录内创建以下结构。

```text
%LOCALAPPDATA%\Programs\MD Notes\
├── md-notes.exe
└── md-notes-data\
    ├── settings.json
    └── WebView2\
```

首次安装或从旧版升级时，MSI 会复制 `%APPDATA%\md-notes\settings.json` 和 `%APPDATA%\md-notes.exe\` 下的 WebView2 用户数据，原文件保留作备份。若旧版仍占用文件导致 WebView2 数据复制失败，新版会使用空的浏览器数据目录。日常使用时，MSI 版只更新安装目录中的数据。已有 `md-notes-data` 时，升级、修复和重装都会沿用它。笔记仍放在你设置的笔记目录。

如果电脑缺少 WebView2 运行时，安装程序会调用微软的引导程序联网安装。已有 WebView2 时会跳过这一步。卸载 MD Notes 会删除程序和快捷方式，保留笔记和 `md-notes-data`。

## 开发与构建

```bash
go test ./...                                  # 文件操作测试
cd frontend && npm test && cd ..               # 编辑器测试，使用支持直接运行 TypeScript 的 Node.js
wails3 dev -config ./build/config.yml            # 开发模式
wails3 task darwin:package                       # bin/md-notes.app
wails3 task windows:build ARCH=amd64             # bin/md-notes.exe，可在 macOS 上交叉编译
```

在 macOS 上制作 Windows x64 安装包需要 msitools 提供的 `wixl` 和 `msiinfo`。打包过程会检查生成的 MSI 中的升级顺序和数据初始化条件。MSI 版本取自 `build/windows/info.json` 的 `fixed.file_version`。

```bash
brew install msitools
wails3 task windows:package FORMAT=msi ARCH=amd64  # 重新编译并生成 bin/md-notes-amd64.msi
wails3 task windows:pack:msi                       # 直接打包已有的 x64 版 bin/md-notes.exe
```

## 数据

- macOS 的设置保存在 `~/Library/Application Support/md-notes/settings.json`。
- Windows 版优先使用程序旁的 `md-notes-data` 目录。单独运行 EXE 且旁边没有该目录时，沿用 `%APPDATA%\md-notes\settings.json` 和 `%APPDATA%\md-notes.exe\`。
- 环境变量 `MD_NOTES_DATA_DIR` 可以单独指定设置文件所在的目录。WebView2 运行时由系统单独管理。
- 未命名标签页只保存在内存里。切换标签、取消命名、窗口失焦都不会创建文件。关闭有内容的草稿或退出应用时会提示确认。
- 首次保存使用新建时选中的目录，省略扩展名会自动加 `.md`。尚未配置笔记目录时，首次保存会先让你选择目录。
- 已命名的文档从首次修改起每 30 秒自动保存一次，没有改动时停止计时。持续输入不会推迟保存，切换标签或窗口也不会提前保存。手动保存、关闭标签和退出应用时会立即保存。文件被其他程序改过时会提示选择保留哪一份。
- 删除的文档移到笔记目录下的 `.trash`。
