# 源码基线与目录规范

[返回首页](../README.md) · 2026-12-31 · v4.0.0-alpha.3

## 01　核对来源

| 对象 | 本次核对结果 |
| --- | --- |
| [GitHub 初始提交](https://github.com/ceobe333-collab/KaySymbolTerminal/commit/1e80c9cca4c5cc8418f0cc6d9d051d054995478f) | 2026-11-24，查询到一个分支 main。提交仅增加两行 README。它不包含 v4 的源码。 |
| 导入前的源码包 | `KayDeckTerminal-v4.0.0-alpha.3-Source.zip`，解压后一个同名版本目录，内部 114 个文件，其中 88 个 Go 文件含 24 个测试文件。模块名 `kaysymbolterminal`，根包 `main`。 |
| 版本与窗口 | `desktop_core.go` 为 4.0.0-alpha.3，资源清单和对象显示 4.0.0.3。工具页共用桌面窗口。 |
| 历史文本 | 源码包内 `docs/PRODUCT_POSITIONING_AND_ROADMAP.md`、`docs/DEVELOPMENT_WORKFLOW_AND_MILESTONES.md` 和早期功能冻结稿反映 alpha.1 阶段。沿用其数据保护和性能测试思路。常驻条、独立工具窗和桌宠模式不再作为当前验收要求。 |

原 ZIP 的 SHA-256 如下。用于确认导入的是同一份快照，重新打包后需另记摘要。

```text
325446561bfad8a2f78ca64a180d4d77efa03e4073b0efab3dd1c23ceed828c6
```

## 02　先保留现有根包

**当前规范**　以含 `go.mod` 的目录作为仓库根。保持 Go 文件在同一目录，沿用 `_windows.go`、`_test.go` 和 `_windows_test.go` 的约束。通用状态和几何运算不引入 Win32 类型。改动原生消息处理时，同时添加或更新对应的状态测试与 Windows 验证项。

| 责任 | 现有文件 | 修改时要守住的边界 |
| --- | --- | --- |
| 进程与系统 | `main_windows.go`、`win_windows.go`、`startup_windows.go`、`shortcut_windows.go` | 单实例、静态图标、托盘、热键和启动项。隐藏的 `a.buddy` 仍接收系统消息，不能因桌宠停用就删除。 |
| 桌面与启动器 | `desktop_windows.go`、`desktop_state.go`、`desktop_scene.go`、`surface*.go` | `desk.board` 持有主窗口。目录扫描、启动与前台切换在系统层，场景布局与命中可独立测试。 |
| 工具承载 | `workspace.go`、`workspace_windows.go`、`panel_*.go` | `fullToolFor` 映射入口，`workID` 反映当前工具。绘制、原生编辑框和点击共用视口换算。退出工具时保留主窗口。 |
| 符号和输入 | `catalog.go`、`glyph_pixels.go`、`symbol_strip_windows.go`、`input_session.go`、`insertion_windows.go`、`handoff_windows.go` | 从快捷条展开时保留目标、查询、当前项和分页。外部目标失效时拒发。 |
| 文字与时间 | `variants.go`、`convert*_windows.go`、`memo.go`、`memo_windows.go`、`alert_windows.go` | 简繁规则与富文本呈现分开。事项按 ID 绑定，提醒和计时由同一份状态驱动。 |
| 播放与创作 | `tapedeck*.go`、`tapes_library.go`、`lyrics*.go`、`deck_*.go`、`synth_export*.go`、`export_*.go` | 保留曲目身份、录制与导出错误处理。音频设备差异交给 Windows 实测。 |
| 视觉与交互 | `theme_windows.go`、`draw_windows.go`、`panel_motion.go`、`surface_motion.go` | 复用表盘、透视和候选反馈。视觉位移不改变实际点击目标。 |
| 本地存储 | `preferences.go`、`local_store.go` | 修改字段先测旧偏好加载与重开。合法 JSON 写入前保留上一份有效文件，损坏时拒绝覆盖。 |
| 暂停开发 | `companion*.go`、`buddy_windows.go`、`docking_windows.go` 及相应测试 | 保留历史实现和测试素材。`allowBuddy()` 维持关闭，工具路由不加入角色入口。 |

## 03　文件放置

| 位置 | 处理规则 |
| --- | --- |
| `assets/` | 保留 `ui.otf`、`catalog.json.gz`、`variants.tsv.gz`、`glyphs.dat` 与声明。前者涉及通配嵌入，额外的 TXT、GZ、OTF 也可能进入程序。四张 kay 系列 PNG 是回归资源，保持原路径。 |
| `winres/`、根目录 `rsrc_windows_amd64.syso` | 保留清单、图标源和 amd64 资源对象。资产许可需同时覆盖编译后的对象。 |
| `docs/` | 新规范与开发文档放这里。保留原 `TESTS.txt` 作为历史快照，新测试写入 `artifacts/`。 |
| `scripts/` | 本次新增可选预检。后续脚本应从自身位置或显式参数定位工程，不依赖个人盘符。 |
| `dist/`、`artifacts/` | 新约定，分别放可执行文件和临时日志、性能采样、校样。均忽略。 |
| `%APPDATA%\KayDeckPreview4` | 运行时目录，位于仓库外。偏好、事项、录制、曲库路径和备份不入库。 |

## 04　版本归档

主线使用 v4.0.0-alpha.3 的工程根目录，保留全部 Go 源码和资源。原始首页存入 [ALPHA_3_ORIGINAL.md](ALPHA_3_ORIGINAL.md)，新增开发规范和预检。原始说明中的分发范围反映导入前的快照。

v3.6.0 是跨代停留版，保留桌宠、双主题、弹窗工具与 tapes 目录。两版数据目录分离，切换前退出另一版本。请从对应标签检出完整工程，不要把两代文件叠加到同一目录。原始 v3.6.0 工程的资源版本仍为 2.0.1.0，请以程序内版本和发行说明为准。

新检出后运行 `python scripts/check_baseline.py` 和[构建验证](VERSIONING.md)。运行时个人数据不应提交。

## 05　以后拆包的条件

当前没有 `cmd/` 或 `internal/` 目录。先补齐 Windows 回归，再按独立变更逐项迁移。优先考虑没有窗口依赖的 JSON 存储和纯转换规则。每次只拆一个职责，保留旧调用层到行为对照通过。最后才评估入口迁移。移动入口还会影响资源对象链接、嵌入路径、测试夹具和构建命令，需一起验证。
