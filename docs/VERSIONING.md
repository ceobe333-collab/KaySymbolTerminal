# 版本管理与构建验证

[返回首页](../README.md) · 适用于 v4.0.0 预览周期

## 现有标识

| 位置 | alpha.3 实值 | 后续约定 |
| --- | --- | --- |
| `desktop_core.go` 中的 `appVersion` | `4.0.0-alpha.3` | 产品版本唯一来源，不带 v。 |
| `winres/winres.json` 的 manifest identity.version | `4.0.0.3` | 四段数字，与固定版本一起更新。 |
| RT_VERSION 的 fixed.file_version、fixed.product_version、info.FileVersion | `4.0.0.3` | 四段数字，第四段为同一核心版本内递增的构建号。 |
| RT_VERSION 的 info.ProductVersion | `4.0.0` | 沿用三段展示值。完整预发布标识由程序和产物名给出。 |
| `rsrc_windows_amd64.syso` | 清单及文件版本可读为 `4.0.0.3` | JSON 更新后重建并同步核对。Go 构建直接链接对象。 |
| 模块、设置与自启 | `kaysymbolterminal`、`KayDeckPreview4` | 保留模块名、预览目录与同名启动项。更名或正式版迁移单独设计。 |

## 建议的发布规则

v3.6.0 是桌宠与弹窗时代的固定快照。v4.0.0-alpha.3 是全桌面主线的首个仓库基线。后续版本建议遵循以下规则。

- 保留 `main`。每次只处理一组关联变更，例如 `fix/native-editor-host`、`perf/desktop-redraw`。提交摘要可写成 `fix(input): preserve destination on F2`。记录受影响的验收编号。
- 迭代顺序为 `4.0.0-alpha.N` → `4.0.0-beta.N` → `4.0.0-rc.N` → `4.0.0`。每个预发布阶段从 1 开始，阶段内递增。Windows 构建号跨阶段继续递增，范围 1–65535。新核心版本可从 1 开始。
- 例如下一次预览可用 `4.0.0-alpha.4` 与 `4.0.0.4`。如果再下一次进入 beta.1，资源号使用 `4.0.0.5`。这两个例子均未发布。
- Git 标签采用 `v<appVersion>`，只标记与源码、资源和验证记录一一对应的提交。只有文档的提交不标应用发行标签。已分发的编号不覆盖，修复后递增。
- 保持 `KayDeckTerminal-v<appVersion>-Windows-x64.exe` 和 `KayDeckTerminal-v<appVersion>-Source.zip`。交付记录保留完整提交号、Go 版本、SHA-256、签名状态和未测项。仅修改文档无需提升应用版本。
- 正式版后，兼容修复递增补丁号，兼容功能递增次版本，不兼容的数据或接口变更先提供迁移和回退方案，再评估主版本。

## 每次构建

1. 同步上表、首页、文件名与变更记录。在完整工程中运行 `python scripts/check_baseline.py`。可加 `--previous-build 3` 检查同一核心版本下的新构建号。脚本只读取文件，检查清单、资源对象、必需输入和版本，不生成资源。
2. 本快照提供预编译对象，未提供锁定版本的资源生成工具或生成脚本。版本或图标变动时，先在工程内确认生成器、版本和命令，重建对象并记录步骤。只改 JSON 会留下旧 EXE 元数据。未解决前保留原编号用于内部复现。
3. 运行下面的原生测试和跨平台检查。任一失败均先记录再修复。预检不能取代 Go 测试。Windows 原生编辑器夹具风险见[验收 W01](ACCEPTANCE.md)。
4. 按[首页](../README.md)构建，输出文件名使用实际版本。核对资源管理器「详细信息」、图标、程序内版本和摘要。完整验收结果归档于私有记录，仅提交脱敏摘要。

### Linux 主机，Bash，工程根目录

```bash
set -euo pipefail
mkdir -p artifacts
go version
go test -count=1 -buildvcs=false -v ./... | tee artifacts/linux-tests.txt
go vet -buildvcs=false ./...
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go vet -buildvcs=false ./...
go test -buildvcs=false -c -o artifacts/KayDeck.test.exe .
go build -buildvcs=false -trimpath -ldflags "-H=windowsgui -s -w" -o artifacts/KayDeck-smoke.exe .
```

交叉编译只检查 Windows 程序和测试能否生成。若缺 FFmpeg 或 ffprobe，`TestIndependentDecode` 会跳过，需单列记录。

### Windows x64，PowerShell，工程根目录

```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go version
go test -buildvcs=false -count=1 -run '^TestNativeEditorRoundTrip$' -v .
if ($LASTEXITCODE -ne 0) { throw "W01 failed" }
go test -buildvcs=false -count=1 -v ./...
if ($LASTEXITCODE -ne 0) { throw "Windows tests failed" }
```

### 构建后核对，以下以 alpha.3 为例

```powershell
$exe = ".\dist\KayDeckTerminal-v4.0.0-alpha.3-Windows-x64.exe"
(Get-Item $exe).VersionInfo | Format-List FileVersion,ProductVersion,OriginalFilename
Get-FileHash $exe -Algorithm SHA256
```

## 版本记录与回退

建议每次复制下表一行。以下为历史快照，不能据此声称已通过 Windows 验收。

| 应用版本 | 构建号 | 来源 | 变化 | 验证与遗留 |
| --- | --- | --- | --- | --- |
| 4.0.0-alpha.3 | 3 | 全桌面源码快照 | 工具并入全桌面，停用桌宠，保留快捷条 | 随包 Linux 日志 102 项通过。W01、实机交互和性能待核。 |

回退时先关闭当前预览版的开机自启，从托盘完全退出。另存当前数据，按需要恢复匹配旧版的整个预览目录，再运行保留的上一版 EXE。核对偏好、事项、曲库和录制后再启用自启。遇到单文件损坏时，先保留损坏副本与 .bak，验证备份可以解析再手动恢复。不要让不同版本同时写同一目录。
