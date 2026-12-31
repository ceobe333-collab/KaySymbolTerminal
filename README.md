# 小刻终端 · KayDeck Terminal

**Windows 全桌面交互应用**　|　v4.0.0-alpha.3　|　Windows x64　|　END-01

在同一块桌面上打开文件、安排事项、计时、播放本地音频和处理文字。需要在其他应用里输入符号时，可直接呼出快捷输入条，连续输入后再收起。

当前为开发预览。应用使用普通无边框窗口，每次显示在一块屏幕上。它保留 Explorer、原壁纸和桌面图标。仓库沿用 `KaySymbolTerminal`，程序内中文名为「刻录终端」。当前主线为全桌面预览版。

## 版本选择

| 版本 | 适合的使用方式 | 获取 |
| --- | --- | --- |
| **v4.0.0-alpha.3** | 全桌面交互，桌宠暂停，END-01 单主题 | [Windows x64 预览版](https://github.com/ceobe333-collab/KaySymbolTerminal/releases/tag/v4.0.0-alpha.3) · [原版说明](docs/ALPHA_3_ORIGINAL.md) |
| **v3.6.0** | 保留桌宠、弹窗工具与双主题的跨代停留版，独立保留 | [Windows x64 旧版](https://github.com/ceobe333-collab/KaySymbolTerminal/releases/tag/v3.6.0) · [源码快照](https://github.com/ceobe333-collab/KaySymbolTerminal/tree/v3.6.0) |

两个版本均为未签名程序。切换前请从托盘彻底退出另一版，避免全局快捷键冲突。v3 使用 `%APPDATA%\KaySymbolTerminal`，v4 预览版使用 `%APPDATA%\KayDeckPreview4`。请分别备份，勿直接覆盖配置。

## 上手

先从托盘退出正在运行的旧版，备份 `%APPDATA%\KayDeckPreview4`。已有预览程序时，启动 `KayDeckTerminal-v4.0.0-alpha.3-Windows-x64.exe`。程序打开在鼠标所在屏幕，首次试用建议保持开机自启关闭。

| 想做什么 | 操作与边界 |
| --- | --- |
| 回到 Windows | 点击右上角「返回 Windows」。计时和播放继续。单击托盘图标可恢复，右键托盘可完全退出。 |
| 调整显示范围 | F11 切换全屏与保留任务栏。Ctrl+Alt+D 切换交互桌面。全局键冲突时使用托盘。 |
| 打开文件或切换窗口 | 在「文件与应用」中选择位置、桌面、应用或窗口。Ctrl+F 搜索当前列表，Enter 打开当前页首项，Backspace 返回上层，F5 刷新。仅打开可信项目。 |
| 安排一次专注 | 新建并选中事项，启动专注。中途改选其他事项不会改变本次绑定。到时只提醒一次，完成事项需手动确认。 |
| 选择工具 | F3 打开偏好工具，工具内 Ctrl+Tab 循环切换，Esc 逐层返回。编辑中的内容先保存或取消。 |
| 向外部编辑器插入 | 先将光标放入编辑器，默认 Ctrl+Alt+空格呼出九格快捷输入条。F2 带查询和目标进入完整检索。目标失效后停止发送。 |
| 只复制符号 | 从桌面直接进入符号页，未绑定外部目标时，选择符号即可复制。也可选择「复制并收起」。 |

## 本轮范围

- **全桌面**。事项、专注、磁带机、曲库、世界时钟、日常提醒、符号输入、简繁转换、声音创作和设置共用主窗口。沿用原有表盘、卡片悬浮、点击反馈和可关闭的倾斜。v3.6.0 独立工具弹窗已退役。
- **保留的独立窗口**。快捷输入条、到时提醒、可选歌词条及系统文件选择器各有独立用途。桌宠交互与动画暂停，静态图标、托盘和全局热键保留。
- **本地数据**。偏好、事项、曲库和录制按需写入预览目录。曲库保存路径，文件移走后需重新导入。预览版不自动迁移 v3 数据，损坏的文件需要人工恢复。
- **本地音频**。不附曲目。播放依赖系统解码器，创作默认导出 WAV，MP3 导出需 FFmpeg 支持 libmp3lame。
- **开发次序**。先处理错发、丢数据、焦点和计时播放中断，再测流畅度。当前仅开放终末地 END-01。基础面板验收后再评估桌宠和新主题。

## 从源码构建

请完整检出仓库，工程根目录应包含 `go.mod`、Go 源码、`assets/`、`winres/` 和 `rsrc_windows_amd64.syso`。模块声明 Go 1.25，源码包记录的工具链为 Go 1.25.5。以下命令在 Windows x64 的 PowerShell 工程根目录执行。

```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go vet -buildvcs=false ./...
if ($LASTEXITCODE -ne 0) { throw "go vet failed" }
New-Item -ItemType Directory -Force -Path .\dist | Out-Null
go build -buildvcs=false -trimpath -ldflags "-H=windowsgui -s -w" -o .\dist\KayDeckTerminal-v4.0.0-alpha.3-Windows-x64.exe .
if ($LASTEXITCODE -ne 0) { throw "build failed" }
```

**验证状态**　随包 Linux 日志记录 102 项通过。Windows 原生编辑器测试的窗口初始化仍需修正和复测，混合 DPI、中文输入法、音频设备和交互延迟也需要实机记录。构建成功只代表产物可生成。

## 开发入口

| 文档 | 用途 |
| --- | --- |
| [源码与目录](docs/SOURCE_LAYOUT.md) | 核对来源、导入工程、定位窗口和业务代码 |
| [版本管理](docs/VERSIONING.md) | 同步版本与资源，执行测试，准备回退 |
| [验收清单](docs/ACCEPTANCE.md) | 按优先级验证操作、数据和帧时间 |
| [主题接口](docs/THEME_API.md) | 保持 END-01 单主题，约束未来扩展 |
| [静态预检](scripts/check_baseline.py) | 可选，使用 Python 3.9+ 检查源码完整性与版本 |

非官方同人项目。完整工程的第三方声明位于 `assets/Third-Party-Notices.txt`。角色、字体、图标、数据与音频保留各自的权利与许可条件。
