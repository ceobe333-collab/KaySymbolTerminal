# 小刻终端 · KayDeck Terminal

> [!WARNING]
> **项目仍在早期重构，当前版本仅供体验与反馈。** 界面布局、功能入口和交互方式都可能大幅调整、移除或重做。现有截图、演示和开发计划只反映各自阶段的设计，最终版本可能与它们差别很大。
>
> **v4 暂无桌宠。** 如果你是看过小刻桌宠或弹窗工具的演示后来的，请先看下方的旧版说明。需要稳定日用或依赖准时提醒的用户，建议等后续版本。

## 下载前先选对版本

| 你想体验什么 | 对应版本 | 下载前须知 |
| --- | --- | --- |
| 小刻桌宠、独立弹窗和双主题 | [v3.6.0 · 旧版留档](https://github.com/ceobe333-collab/KaySymbolTerminal/releases/tag/v3.6.0) | 保留重构前的形态。GitHub 的 Latest 指向这一代，当前开发工作已转向 v4。 |
| 全桌面工作区、专注计时和快捷输入 | [v4.0.0-alpha.3 · 早期试用](https://github.com/ceobe333-collab/KaySymbolTerminal/releases/tag/v4.0.0-alpha.3) | 工具整合进主窗口，仅开放 END-01 主题。桌宠开发暂停，旧版独立工具面板已取消。 |

**试用前请备份。** 两版均为未签名的 Windows x64 程序。v4 尚未完成 Windows 实机全面验收，尤其是中文输入法、连续输入、多屏缩放和运行流畅度。建议先用临时文本和测试事项体验。后续版本的数据兼容性尚未确定。

切换前请从托盘彻底退出另一版。v3 使用 `%APPDATA%\KaySymbolTerminal`，v4 预览版使用 `%APPDATA%\KayDeckPreview4`。两版请分别备份，v4 不会自动迁移 v3 数据。

## v4.0.0-alpha.3 试用说明

以下操作只对应这一版。应用使用普通无边框窗口，每次在一块屏幕上显示，保留原有的 Windows 桌面、壁纸和图标。程序内中文名为「刻录终端」，仓库沿用 `KaySymbolTerminal`。

如果实际表现与下方说明不符，欢迎[提交反馈](https://github.com/ceobe333-collab/KaySymbolTerminal/issues)。请附上版本号、Windows 版本、屏幕缩放比例、操作步骤及实际结果，截图前请遮挡个人信息。

启动 `KayDeckTerminal-v4.0.0-alpha.3-Windows-x64.exe`。程序打开在鼠标所在屏幕，首次试用建议保持开机自启关闭。

| 想做什么 | 操作与边界 |
| --- | --- |
| 回到 Windows | 点击右上角「返回 Windows」。计时和播放继续。单击托盘图标可恢复，右键托盘可完全退出。 |
| 调整显示范围 | F11 切换全屏与保留任务栏。Ctrl+Alt+D 切换交互桌面。全局键冲突时使用托盘。 |
| 打开文件或切换窗口 | 在「文件与应用」中选择位置、桌面、应用或窗口。Ctrl+F 搜索当前列表，Enter 打开当前页首项，Backspace 返回上层，F5 刷新。仅打开可信项目。 |
| 安排一次专注 | 新建并选中事项，启动专注。中途改选其他事项不会改变本次绑定。到时只提醒一次，完成事项需手动确认。 |
| 选择工具 | F3 打开偏好工具，工具内 Ctrl+Tab 循环切换，Esc 逐层返回。编辑中的内容先保存或取消。 |
| 向外部编辑器插入 | 先将光标放入编辑器，默认 Ctrl+Alt+空格呼出九格快捷输入条。F2 带查询和目标进入完整检索。目标失效后停止发送。 |
| 只复制符号 | 从桌面直接进入符号页，未绑定外部目标时，选择符号即可复制。也可选择「复制并收起」。 |

## 当前试用范围与开发方向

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
