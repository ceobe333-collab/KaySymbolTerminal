# 刻录终端（KayDeck Terminal）开发流程与最新节点文档

> 文档版本：`v3.6.0`（更新日期：2026-12-29）  
> 品牌与定位：**刻录终端（KayDeck Terminal）** — 面向 Windows 的离线多功能桌宠终端（多角色桌面伙伴 × 全息时间备忘中枢 × 快捷符号/简繁转换工具 × 风格化磁带机声景主题系统）。

---

## 一、标准开发与交付流程

为保证跨阶段迭代、多人协作与二次接手时的可维护性，本项目统一遵循以下五步工程流程：

### Step 1 · 需求拆解与视觉基线对齐
1. 明确改动所属层次（**数据/状态层**、**几何布局层**、**渲染/动效层** 或 **Win32 窗口/音频交互层**）。
2. 涉及新界面、新主题或核心矢量标志（如磁带机、档案架、莱茵生命 Logo）时，先完成像素/比例/对比度校验（目标 WCAG 可读性与真实硬件比例），再进入编码。

### Step 2 · 平台无关逻辑与 Win32 渲染解耦实现
* **纯逻辑层（`*.go`，无 `_windows` 后缀）**：存放数据结构、状态机、布局计算、过滤排序与数学插值（如 `memo.go`、`tapedeck.go`、`panel_layout.go`、`panel_motion.go`、`preferences.go`）。严禁引入 `color`、`winRect` 或 Win32 `call(...)`，确保跨平台测试可直接运行。
* **Win32 渲染与交互层（`*_windows.go`）**：负责双倍超采样 DIB 绘制、SDF 抗锯齿矢量（`aa_windows.go`）、原生控件协调、音频合成/MCI 播放与主题令牌切换（如 `theme_windows.go`、`tapedeck_windows.go`、`memo_windows.go`、`panel_windows.go`、`buddy_windows.go`）。
* **动效与无障碍规范**：所有新增动效必须接入 `panelTween` / 统一 60Hz 动画时钟（`advancePanel` / `sceneMoving`），并严格遵循 `a.prefs.ReduceMotion` 无障碍降级。

### Step 3 · 自动化单元测试与静态校验
1. **单测覆盖**：新增状态机、布局几何或偏好字段必须同步补充单元测试（`*_test.go`），确保控件零重叠、不越界、重排 ID 锁定及旧配置无损迁移。
2. **代码与几何自检**：检查括号/字符串闭合、块级作用域未用变量、无未用 import、无重复顶层符号、`tapedeck.go`/`memo.go` 零 Win32 耦合以及 `testzip()` 包体完整性。

### Step 4 · Windows 本地构建与实机验收
在 Windows PowerShell 解压发布包并执行：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.2.1.exe .
```
重点验收项：
* 双主题实时切换无闪烁、搜索框无残影、文本无透穿；
* 磁带机各交互部件（`GAIN` / `PWR` / `RUN` / `LOCK` / `LOOP` / `OLED` / 底部传输键）响应准确；
* 档案架 5/6 盘手风琴避让零越界、向上取出/向下回架衔接自然；
* 中英双语切换与 `ReduceMotion` 降级正常。

### Step 5 · 节点封版与文档同步
每次关键节点定型后，同步更新：
1. `main_windows.go` 中的 `appVersion`；
2. `README.md` 版本增量记录与最新构建命令；
3. `docs/DEVELOPMENT_WORKFLOW_AND_MILESTONES.md` 最新节点表与 `docs/PRODUCT_POSITIONING_AND_ROADMAP.md` 演进状态。

---

## 二、核心代码结构速查表（57 个 Go 源文件，零第三方依赖）

| 领域模块 | 核心文件 | 职责说明 |
| --- | --- | --- |
| **应用入口与窗口调度** | `main_windows.go`、`win_windows.go`、`panel_windows.go`、`panel_projection_windows.go` | Win32 消息循环、单实例锁、双倍超采样合成、透视投影与全局动画时钟 |
| **图形渲染与抗锯齿** | `draw_windows.go`、`aa_windows.go`、`panel_render_windows.go`、`panel_lens_windows.go`、`panel_wiring_windows.go` | GDI/DIB 混合绘制、SDF 抗锯齿图元、中央全息/光学表盘与连接线 |
| **主题引擎与徽标** | `theme_windows.go` | `themeTokens` 可插拔双主题（终末地 / 莱茵访问 OS）、材质生成、精确单遍 SDF 莱茵徽标 `drawRhineLabEmblem` |
| **磁带机与声景系统** | `tapedeck.go`、`tapedeck_windows.go`、`tapedeck_test.go` | 真实比例盒带、全互动侧翼部件、6 槽立式保护壳海报档案架、机械合成音效、本地 `tapes/` MCI 播放、主题专属全屏转场、双态分屏切换 |
| **今日时刻与备忘中枢** | `memo.go`、`memo_windows.go`、`memo_test.go`、`alert_windows.go` | 备忘事件/事件详情全套交互动效、自定义分类、47 城世界时钟、同心双环秒级计时器、日常打卡与双通道提醒 |
| **符号检索与简繁转换** | `catalog.go`、`insertion_windows.go`、`handoff_windows.go`、`variants.go`、`convert_windows.go` | Unicode 17 / CLDR 48 离线符号搜索、无焦点抢占连续输入、SLOT 01 离线 OpenCC 12 向简繁转换 |
| **桌宠与贴边停靠** | `buddy_windows.go`、`companion*.go`、`docking_windows.go` | 透明常驻桌宠、待机/互动动作、贴边藏耳探头、脚下实时 LCD 时间铭牌（主题切换联动已解耦暂停） |
| **偏好设置与快捷键** | `preferences.go`、`panel_layout.go`、`panel_settings_windows.go`、`shortcut*.go`、`language_windows.go`、`startup_windows.go` | 4 页设置布局、作用域快捷键录制/冲突检测、中英本地化、开机自启与配置持久化 |

---

## 三、全量版本节点演进记录（截至 v3.2.1）

| 阶段 / 版本 | 核心交付内容 | 状态 |
| --- | --- | --- |
| **P0 / v2.0–v2.7** | 符号终端基础框架、双倍超采样渲染、OpenCC 简繁转换、`themeTokens` 引擎抽离、作用域快捷键与 `SLOT 01` 扩展舱 | 已完成 |
| **P1 / v2.8.0–v2.8.1** | 全息时间备忘中枢（任务列表/世界时钟/双环秒级计时/日常打卡）、双通道独立提醒与中英全量国际化 | 已完成 |
| **P1+ / v2.8.2–v2.8.4** | 事件详情全套交互动效与 ID 锁定修复、大板块统一表盘大数字（`size=50, lensY-22`）、列表翻页动效、连线层序修复及 54 文件冗余审计清理 | 已完成 |
| **P2 / v2.9.0–v2.9.2** | 莱茵生命主题落地并按 2022 PV《莱茵生命：访问》全面精修材质/字体/光学表盘/炭黑方碑色调；根治符号搜索栏 `SWP_NOCOPYBITS` 残影竞态 | 已完成 |
| **P2+ / v3.0.0** | 风格化磁带机控制台初版、内置机械换带合成音效、6 首官方预选曲目 MCI 播放架构、终末地斜角扫描闸门与莱茵光学圆环全屏转场 | 已完成 |
| **P2+ / v3.1.0–v3.1.3** | 双态界面组件架构（磁带机主舞台 ↔ 舒展偏好设置）、真实比例盒带（`234×140`）与短轴距 7 柱中置音浪、立式 6 槽手风琴档案架（向上取出/向下回架、零越界）、01–06 全套主题矢量徽标与透明保护壳风格海报、暂停桌宠主题联动 | 已完成 |
| **P3A / v3.2.0** | 确立正式品牌 **「刻录终端 / KayDeck Terminal」**、磁带机全组件互动化（`GAIN` 音量滑轨、`PWR` / `RUN` / `LOCK` / `LOOP` / `OLED`）与去冗余简化、补齐 240ms 分屏幕帘切换动效 | 已完成 |
| **最新节点 · v3.2.1** | 对照官方基准图以**单遍精确解析 SDF** 重制莱茵生命 Logo（`2.204:1` 标准无限丝带、`43°` 斜向交叉、右上平滑垂直切口缺口、加粗 `+` / `−`），同步调整顶栏/磁带纸签/档案架盒脊/保护壳海报宽比例槽位，并归档开发流程与节点总览文档 | **当前最新节点** |

---

## 四、当前最新节点（v3.2.1）状态与下一阶段入口

* **当前稳定基线**：`KayDeckTerminal_v3.2.1_RhineLogo_Docs.zip`（`appVersion = "3.2.1"`，主包 57 个 `.go` 源文件，零第三方依赖，静态校验 0 错误）。
* **数据兼容说明**：配置与备忘继续沿用 `%APPDATA%\KaySymbolTerminal\` 目录，本地音频支持同时检索 `./tapes/`、`%APPDATA%\KayDeckTerminal\tapes\` 与 `%APPDATA%\KaySymbolTerminal\tapes\`。
* **下一阶段推荐推进顺序**：
  1. **Phase 3B（新主题实装）**：按 `03 祀的画（丹青渡）` → `04 可露希尔（卫戍协议：规程）` → `05 叙拉古人` → `06 卡西米尔（长夜临光）` 顺序逐套补齐 `themeTokens` 全局主题与专属切换转场。
  2. **Phase 3C（音频体验增强）**：为磁带机增加可拖动播放进度条（联动带窗卷径）与本地 `tapes/` 目录一键打开入口。
  3. **Phase 4（多角色桌宠生态）**：确立「主题默认绑定独立角色（终末地→小刻、莱茵→缪尔赛斯、丹青渡→祀、卫戍规程→可露希尔等）」与「独立桌宠换装/喂食/摸头互动菜单」框架。
