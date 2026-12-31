# 刻录终端 · KayDeck Terminal (v3.6.0)

> 原名「小刻 · 符号终端（KaySymbolTerminal）」，自 v3.2.0 起正式升级定位为多功能桌宠终端并启用 **刻录终端（KayDeck Terminal）** 品牌；完整定位与路线图见 `docs/PRODUCT_POSITIONING_AND_ROADMAP.md`，开发流程与最新节点总览见 `docs/DEVELOPMENT_WORKFLOW_AND_MILESTONES.md`。

## 版本说明

从加入简繁转换开始，程序统一归入 v2.0 系列。首次提供转换台和明暗主题的历史构建原标为 v1.8.0，在版本记录中记为 v2.0.0。此处未重发旧程序。

v2.0.1 更新了两种主题的抗锯齿、符号字形、指针跟随和设置布局。亮色模式使用机械表盘和白帽棕外套的小刻。暗色模式保留全息界面和蜜饼动作。

## 快速上手

先在旧版的设置页点击「退出程序」，再运行新版 EXE。若旧版勾选过开机自启，而且程序的路径或文件名改变，请在新版设置里将开机自启取消后重新勾选。新旧版共用原设置和最近符号，程序不需要联网或另装转换词库。

| 操作 | 按钮或键盘 |
| --- | --- |
| 切换符号与文字转换 | 顶部「符号」「简繁转换」，面板聚焦时按 Ctrl+Tab 或 F2 |
| 指定原文 | 右上四项，按实际原文选择。初始为大陆简体 |
| 指定目标 | 从上至下点击左栏，或按 Ctrl+1 通用繁体、Ctrl+2 香港繁体、Ctrl+3 台湾繁体、Ctrl+4 大陆简体 |
| 查看结果 | 输入、粘贴后自动更新。按 Tab 切换原文和结果框，Enter 在原文内换行 |
| 反向转换 | 点表盘下方「交换原文与结果」，原结果成为新原文 |
| 标出变动 | 「高亮改动」只修改结果显示。高亮可单独关闭 |
| 复制全文 | 「复制转换结果」或 Ctrl+Enter，按纯文本复制。也可在结果框选中一段后按 Ctrl+C |
| 亮色和暗色切换 | 右上方按钮显示要切换到的主题。设置里仍可开关光标跟随和减少动效 |
| 打开设置、返回、收起 | Ctrl+逗号 打开设置。Esc 从设置返回或收起面板 |

### 文字与地区用词

原文和目标有 12 个不同方向。若某一侧选中另一侧当前的类型，两个标签自动对调，输入框的内容保留。只有点交换键才会把结果填回原文框。程序按指定的原文类型转换，不会猜测地区。

例子「软件与鼠标在这里」在开启「地区用词」时，可转换为通用繁体「軟件與鼠標在這裏」、香港繁体「軟件與滑鼠在這裏」或台湾繁体「軟體與滑鼠在這裡」。若要保留「軟件」等原有用词，关闭「地区用词」即可。通用繁体与大陆简体直接互转时，仍会根据词组处理「頭髮」「發展」等一简多繁的字。

转换采用离线 OpenCC 1.2.0 字词表和程序内的最长匹配规则。台湾用词取自 OpenCC，香港用词另补充了有限的常见词条。通用繁体采用 OpenCC 的传统字形规范。人名、专有名词、多义词和混合地区的内容可能需要人工核对，同义词或合并字反向转换后可能不同于原文。

主题、文字方向、高亮、地区用词会保存。转换正文只留在本次运行的内存里，收起再打开仍会保留，点击「清空」或退出程序后不再显示。复制结果会写入 Windows 系统剪贴板。上限为 1,048,576 个 UTF-16 单元，达到上限后请分段处理。系统富文本组件无法使用时，结果区回退到纯文本并提示高亮不可用。

### 界面

符号和转换面板共用弧形分类卡、中心表盘、接线及分层展开动效。简繁转换和设置固定为正视角，回到符号面板时才按原偏好恢复跟随。亮色使用暖灰面板、橙色主键、金属表圈、玻璃内盘和四色嵌条，表盘展开与按键行程连续变化。

图形在常见缩放下先以双倍宽高绘制，经四点平均缩回屏幕尺寸，倾斜时再按亚像素位置做双线性采样。超大显示尺寸使用原生分辨率以限制显存与内存占用。符号使用独立的 132 像素字形资源，按当前大小采样。鼠标移动时复用静态图层，面板重绘由同一动画时钟调度。界面按当前缩放比例生成字体，并在透视投影完成后按整像素绘制文字。优先使用系统中文界面字体，另附扩展简繁字形的内置字体。

### 四个设置页

| 左侧分类 | 功能 |
| --- | --- |
| 基础设置 | 点击或悬停呼出、置顶、自动贴边隐藏、开机自启、退出程序 |
| 快捷键 | 录入或重置呼出快捷键、查看面板内快捷键 |
| 界面 | 明暗配色与桌宠、减少动效、符号面板光标跟随、界面语言 |
| 许可 | 版本号、角色说明、字体和词库等第三方许可与来源 |

## 符号与桌面伙伴

Windows 10 / 11 x64 的离线桌面符号伙伴。双击 KaySymbolTerminal-v2.0.1.exe 即可运行，程序文件与托盘共用小刻头像图标。先在目标应用中定位光标，再点击小刻，用中英文、分类、字符或 Unicode 编码检索。点选候选或按 Enter 插入，右键候选复制。面板保留检索结果与选中项，可连续选取。按 Tab 在搜索框与候选区之间切换。

点击 ×、Esc 或面板聚焦时按已绑定的快捷键即可收起。面板在后台时，快捷键会聚焦现有面板，便于继续输入。右键小刻打开设置，可切换点击或悬停触发、置顶、减少动效、简体中文或 English，并录入自定义快捷键。升级时先退出旧版，再运行新版，原设置与最近使用记录会继续生效。

左侧一次显示四张分类卡。把鼠标移到左侧滚动，或点分类栏下方的上下箭头，可查看全部分类。右侧仍可用滚轮或翻页键浏览候选。检视区以圆形玻璃内屏呈现符号、名称和 Unicode 编码。打开时引导环先展开，内屏、接线和符号逐层出现。两侧模块沿原有弧线滑动，连接线跟随当前行和按钮。底栏指示当前输出目标和键盘操作。

鼠标移入后，面板围绕中央检视环轻微透视倾斜，靠近光标的一侧略微前倾。中央检视环的中心固定。可在设置的「界面」中开关「光标跟随」，关闭时面板立即归正。移出时平滑归正，按住鼠标时角度固定。右侧候选卡片采用斜视角叠层，悬浮时轻抬并泛暖。提交插入时，卡片回到白色，明亮黄边先闪亮再沿边缘掠过。发送结果可在底栏查看。

## 连续输入

标准 Unicode 编辑框可直接替换当前选区并核对插入后的光标。其他程序通过系统键入事件接收符号。交接时，以目标顶层窗口及所属进程校验当前输入控件，在同一窗口就绪后发送，并缓存交接期间的搜索与选取按键。切换应用时会停下尚未发送的批次。若目标窗口暂不可写，面板会提示复制结果。发送结果待确认或剪贴板忙时，可用「复制待发」取回这一批。

「已插入」表示标准编辑框的光标已推进。「符号已发送」表示 Windows 接受了键入事件，实际文本由接收应用处理。管理员窗口、只读输入框和不接收系统键入事件的控件可使用复制粘贴。

## 桌宠动作

### 亮色模式

白帽和棕色外套参考「无拘无束」服饰。待机时小刻双手插袋，眨眼或伸懒腰，大约 19 秒时举起相机拍照，再笑着放下。移入时扶帽、眨眼挥手，按下时挥手跃起，拖动时单脚腾空并随惯性摆动。打开面板时捧着相机，复制或插入时按下快门并显示反馈气泡。「减少动效」会关闭闪光和自动拍照。

### 暗色模式

小刻开始待机后先眨眼一次，随后每隔约 9 秒眨眼。待机时双耳偶尔一前一后地轻甩回弹，左右交替先动。每轮随机眨眼 3 或 4 次，连续待机约 24 或 29 秒后，小刻用右手拿出蜜饼，双手捧住，再分四口吃完。第一口后咀嚼约 1 秒，最后一口后咀嚼约半秒。吃完后小刻闭眼微笑、双手捧脸，轻轻歪头。脸颊泛红，头边闪出漫画星星，放下双手后睁眼。操作小刻或打开面板时会退出待机动作，回到待机后重新计时。

鼠标移入时小刻双手在身前，略微俯身露出期待表情。按下时举拳，拖动时身体悬起，腿脚和尾巴随移动摆动。松手后触地屈膝回稳。浏览和输入时左手托终端，右手食指悬停在屏幕上方。复制和插入时分别显示重叠便笺或回车键气泡，右手轻点终端并短暂微笑。

### 通用选项

角色和面板动效以每秒 60 帧为目标。「减少动效」保留光标跟随，直接更新倾斜角度与短暂的静态黄边，并保留小刻对应的静态姿势和气泡。

「基础设置」的「开机自启」默认关闭。勾选后，程序会在当前 Windows 用户登录时运行。移动或更换 EXE 后，可取消勾选再重新勾选，以更新启动路径。

## 自动贴边隐藏

在设置里勾选「自动贴边隐藏」，将小刻拖至屏幕可用区域的左边缘或右边缘附近，松手并移开鼠标。小刻会滑到边缘，仅露出一只耳朵。悬停在耳朵上时小刻探出头，亮色装会扶住帽檐，移开后收回。单击露出的部分会恢复全身，再次点击可打开面板。也可直接把露出的部分拖离边缘。揭开后会保持显示，继续拖动可重新贴边。

此功能默认关闭，开关和停留位置会随原有设置保留。贴边时按快捷键打开面板，小刻会完整现身。关闭面板后，小刻回到原来的贴边位置。若使用过程中拖动小刻，回贴边会取消，位置以拖放结果为准。单耳使用完整立绘中的兽耳，等比旋转，耳根接在屏幕边缘。露耳和半脸探头时，露出的兽耳都会偶尔轻抖两下。

## 构建

源码包含编译所需的词库、缩略图、字体、角色立绘、应用图标与 Windows 资源。构建使用 Go 1.25 或更新版本，无第三方 Go 模块。以下命令可在 Windows PowerShell 中执行。

```powershell
go test ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v2.0.1.exe .
```

Windows 资源的源文件在 winres。修改这些文件后，用 go-winres 0.3.3 执行 `go-winres make --arch amd64`，再重新构建。符号预览及检索索引的生成脚本位于 tools。使用 Go 运行 `go run tools/dial.go` 可重新绘制亮色表盘。符号字形已打包为 assets/glyphs.dat。在安装 Python、Pillow、fontTools 及脚本中的 Noto 和 DejaVu 字体的 Linux 环境下，执行 `python tools/generate_assets.py --glyphs-only` 可按现有符号索引生成字形。`tools/pack_companion.py` 将蜜饼原画对齐到已有立绘图集，并生成贴边用的完整头部素材。生成好的动作图集随源码提供。发行版内置离线素材和第三方许可，设置页可打开许可文件。

角色小刻属于原权利方。此应用为非官方同人制作。角色参考和第三方许可保存在 assets/Third-Party-Notices.txt。


### 词库和测试

普通构建直接使用已打包的 assets/variants.tsv.gz。若需重新打包，可从 https://github.com/BYVoid/OpenCC/tree/ver.1.2.0 获取源文件后执行 `python tools/pack_variants.py /path/to/OpenCC-ver.1.2.0`。授权及修改说明位于 assets/Third-Party-Notices.txt。字库生成脚本依赖 fontTools 和 NotoSansCJK-Regular.ttc。

跨平台测试覆盖所有符号字形解码、缩放与倾斜采样、桌宠姿势与交互、设置页分组、12 种方向、高亮、换行、emoji、地区用词、长文本、面板缩放、动效及偏好迁移。Windows 上运行 `go test -count=1 ./...` 还会额外创建隐藏的系统编辑器检查富文本回读、切换、清空和交换。该测试不会改动系统剪贴板或开机自启。


---

## v2.8.4 代码审查与结构清理记录（2026-12-24）

在进入下一阶段（主题扩展 / 桌宠互动菜单）前，对迁移与迭代后的全部 **54 个 Go 源文件** 进行了冗余结构审计与无损清理：

* **移除已废弃的旧函数（共 5 个）**：
  * `memo.go`：移除未被调用的 `dialAngleForTime`、`adjustTimerMinutes`、`memoComposeTypeSeg`（已由 `memoComposeTypeSegPaged` 与秒级步进接口替代）。
  * `memo_windows.go`：移除已被 `doneDetailGrayMix` 与 `panelButtonDetail` 统一替代的 `isDoneDetailView` 与 `panelButtonGray`。
* **保留兼容与测试依赖**：保留被单元测试引用的 `timerMinutesFromDialPoint`、`timerSecondsFromDialPoint`、`setTimerDurationMinutes`，以及底层通用辅助函数 `readImage`、`imageDIB`、`startShortcutRecording`。
* **零功能与动效变更**：完整保留 v2.8.2 事件详情全套交互动效（独立脉冲、悬停渐变、真实按下态、SDF 旋转刷新图标、4 段提醒微指示条、色彩/进度条/全彩↔灰度连续过渡、ID 锁定修复）与 v2.8.3 统一表盘大数字（`size = 50`、`lensY - 22`）、右侧列表翻页滑入动效及连线层序修复。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v2.8.4.exe .
  ```


---

## v2.9.0_RhineLab_P2 · 新主题扩展（莱茵生命 · 孤星）

复用了 P0 阶段抽离的 `themeTokens` 可插拔主题引擎，正式落地 **P2 莱茵生命 / 孤星 / 未许之地（磁带盒未来主义科研风）** 双主题实时切换：

* **双主题实时切换（`设置 → 界面`）**：
  * **终末地 · 工业机能（默认）**：暗色琥珀机能终端（保持既有视觉与动效不变）。
  * **莱茵生命 · 孤星**：莱茵标志性暖白 + 聚酯浅灰壳体、高亮航空橙主强调色、高对比 CRT 荧光黄绿辅色与 1970s VHS 四色条纹，搭配超细扫描线、瑞士网格背景与轻磨砂科研玻璃表盘。
* **全局视觉与材质联动**：
  * `preferences.json` 新增 `theme` 字段（默认 `"endfield"`，可选 `"rhinelab"`，向后兼容旧配置）。
  * 切换主题时实时重建材质纹理，并同步切换 **主面板全模块、提醒浮窗、原生输入框底色、桌宠白天立绘（`kay-day.png`）与复古浅灰 LCD 实时时间铭牌**。
* **无损保留 P1 全部能力**：完整保留任务列表、47 城世界时钟、同心双环秒级计时、日常提醒、自定义分类、事件详情全套动效与翻页滑入动效；`displayPage` 主题双卡零重叠。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v2.9.0-RhineLab.exe .
  ```


---

## v2.9.1_RhineLab_Access_P2 · 莱茵生命视觉全面精修（《特别映像 [莱茵生命：访问]》）

深度融合 2022 官方 PV **《特别映像 [莱茵生命：访问]》（SYNTHESIZE INFORMATION / ANALYSIS OS）** 与《孤星》的视觉语法，对莱茵生命主题的材质、字体、线条、表盘构图与色调层级进行全面精修（终末地主题保持零像素改动）：

* **修复浅色读数对比度 + 炭黑方碑色调重构**：
  * 将 `dialWhite` 纳入 `themeTokens` 体系（莱茵生命主题下映射为哑光炭黑 `rgb(20, 23, 26)`），彻底解决表盘中央大数字、倒计时、事件标题与提醒浮窗在浅色盘面下的可读性问题。
  * 色调重构为《访问》标志性的 **实验室暖白底板（`#EFEEEA`）× 磨砂半透亚克力浮层（`#FAF9F6`）× 高对比炭黑方碑（`#181B1E`，`CMPT CTRL` / `NRG` / `VISUALIZED` 风格）× 手术刀高饱和橙（`#E25612`）× 荧光黄绿（`#C4E430` / `#527610`）**。
* **材质与背景质感重构（`theme_windows.go`、`panel_wiring_windows.go`）**：
  * 背景搭载 **超细瑞士方格网格 + 45° 构图引导线 + 发光纯白光学 `+` 十字准星 + 右侧微弱六边形分子蜂巢**。
  * 按键与左侧模块卡切换为 **锐角磨砂亚克力档案片**（`NO.001` 风格：顶部纯白镜面高光 + 柔和浅影 + 四角微钉点），激活态翻转为炭黑方碑并缀以莱茵橙光条与荧光黄绿角标；连接线精简为 **1px 瑞士制图细线 + 实心方块 `■` 锚点**。
* **中央表盘重构（`PERMISSION AUTHORIZED` 光学环）**：
  * 盘面升级为轻磨砂暖白光学玻璃 + 同心刻度微环 + 右上角细斜线测绘纹理；外环重制为 **1.45px 锐利炭黑缺口旋转环 + 纯白内嵌光环 + 对称双弧括号 + 双枚莱茵橙轨道卫星点**，完整保留巡检旋转、切换脉冲与完成态灰度过渡。
* **瑞士无衬线字体与图标自适应（`draw_windows.go`）**：
  * `fontKey` 区分明暗主题，莱茵生命模式优先路由至 `Helvetica Neue` / `Inter` / `Manrope` / `Bahnschrift SemiBold`，同时严格保持表盘大数字 `size = 50`、`lensY - 22` 的全模块一体性；`memo` / `slot` 图标负空间自动根据前景亮度反色，确保在炭黑与白底上皆清晰锐利。
* **细节与桌宠联动**：顶栏升级为莱茵 `∞` 炭黑标识块与 `ANALYSIS OS` 标识；事件详情进度条升级为 1px 描边扁平实验室遥测条，状态胶囊补齐 `■` 锚点；桌宠脚下时间铭牌同步精修为迷你 `NO.001` 磨砂亚克力样式。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v2.9.1-RhineLabAccess.exe .
  ```


---

## v2.9.2_RhineLab_Access_P2_Fix · 符号搜索栏残影彻底修复

定位并根治了从备忘录切回符号页或悬停顶栏展开动画期间，符号搜索框内部偶发出现多枚放大镜拖影及「今日时刻 · 全息时间终端」内容残影的 Win32 渲染竞态：

* **禁用 `SetWindowPos` 旧像素位块拷贝（`SWP_NOCOPYBITS`）**：在 `panel_windows.go` 与 `convert_windows.go` 的原生 `EDIT` 定位调用中补齐 `swpNoCopyBits (0x0100)`，禁止 Windows 在移动/缩放子输入框时直接拷贝屏幕残留像素（例如旧帧放大镜图标或上一板块顶栏标题）并误标为有效区域。
* **同步重绘与全量擦除背景**：
  * 在 `editProcedure` 中显式处理 `WM_ERASEBKGND`，每次重绘用当前主题 `field` 画刷完整填充子窗口客户区。
  * 在 `paintPanel` 的 `EndPaint` 完成后立即调用 `flushNativeEdits()`（`RedrawWindow` + `RDW_INVALIDATE | RDW_ERASE | RDW_UPDATENOW`），杜绝 16ms 顶栏定时器或高频鼠标消息饿死子窗口 `WM_PAINT`。
* **消除动画末帧失步与时间戳漂移**：`paintPanel` 改为以同一帧时间戳 `now` 无条件调用 `positionSearchEditAt(now)`（依赖 `lastEditRect` 缓存零开销短路），确保顶栏展开/收起最后一帧与光标倾斜时输入框与外框像素级严格对齐；隐藏输入框时清空坐标缓存并在再次显示时强制全量重绘。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v2.9.2-RhineLabAccess.exe .
  ```


---

## v3.0.0_TapeDeck_ThemeMotion · 风格化磁带机、主题专属切换动效与小刻换装动画

* **设置 → 界面：风格化磁带机主题控制台（`tapedeck.go`、`tapedeck_windows.go`、`panel_settings_windows.go`）**
  * 将原静态双卡升级为 **648×160 磁带机机身 + 磁带架（零滚动、零重叠）**：支持 **点击一键换带** 与 **拖拽磁带放入磁带仓**，配以退带弹仓、入仓滑入、落锁微震、双带盘旋转（终末地 6 齿精密齿轮 / 莱茵瑞士同心光学带盘）与 6 柱实时 VU 电平表。
  * **内置机械合成音效 + 官方预选主题曲槽位**：内存实时合成卡带锁止「咔哒+微电机启转」、退带弹出与微按键音（零外部依赖）；内置两盘磁带共 6 首官方预选曲目（终末地：`Protocol Flow` / `Initial Process` / `Protocolized Resonance`；莱茵生命：`Rhine Lab.LLC` / `Ad astra` / `Control's Wishes`），将对应 `.mp3`/`.wav` 放入 `./tapes/` 或 `%APPDATA%\KaySymbolTerminal\tapes\` 即可通过 Windows 原生 `mciSendStringW` 播放，无音频文件时仍支持完整磁带空转与 VU 预览。
* **两种主题专属全域切换动效（`tapedeck_windows.go`、`panel_projection_windows.go`）**
  * 磁带入仓落锁瞬间截取旧主题完整帧（含清晰文本层），随后执行 480ms 逐像素合成转场（严格遵循 `ReduceMotion`）：
    * **切入终末地**：12° 斜角工业重铸扫描闸门（琥珀金高能切割刃 + 渐隐拖尾 + 微扫描线错位）。
    * **切入莱茵生命**：《莱茵生命：访问》`PERMISSION AUTHORIZED` 风格光学圆环自磁带仓径向展开（锐利炭黑外环 + 纯白内缘 + 两枚公转莱茵橙卫星点）。
* **桌宠小刻主题换装动画（`buddy_windows.go`）**
  * 磁带落锁同步触发 520ms 换装动画：站立态执行「轻盈小跳 + 2.5D 水平转身压缩/弹性展开」，在中点瞬间完成立绘与脚下时间铭牌无重影置换，并叠加专属环光特效（终末地：琥珀/青全息扫描椭圆与棱形光点；莱茵生命：纯白/炭黑光学环、莱茵橙卫星点与荧光黄绿 `+` 星芒）；贴边停靠态自动切换为「缩边闪光换装探头」。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v3.0.0-TapeDeck.exe .
  ```


---

## v3.1.0_TapeDeck_V2 · 磁带机旗舰排版重构、立式抽拉翻转档案架与双态界面组件

* **双态组件化切换架构（`tapedeck.go`、`tapedeck_windows.go`、`panel_layout.go`）**
  * 彻底消除旧版上下拥挤问题，将 `设置 → 界面` 升级为参考实机与组件稿的双态布局：
    * **状态 A（默认主舞台）**：左侧 `394×258` 大比例雕塑感磁带机 + 右侧 `242×258` 5 槽立式档案架 + 底部 48px 收起态「界面偏好设置」条（带 L 形橙/琥珀竖脊与实时偏好摘要）。
    * **状态 B（点击底部偏好条切换）**：磁带机收起为顶部 48px 迷你播放控制条（含底部实时进度条与快捷播放/切歌按钮），下方舒展排布 64–66px 大卡片偏好开关与 `SIDE A + B` 实体分段拨键。
* **OP-1 × TP-7 × BASF 风格化磁带机材质与零件**
  * 保留各主题独立机身材质：终末地采用 **TP-7 Black 哑光黑钢 + CNC 微孔点阵 + 琥珀 OLED 小屏 + 6 齿精密齿轮**；莱茵生命采用 **OP-1/Access OS 暖白磨砂阳极铝 + 炭黑 OLED 凹窗 + 手术刀橙键帽 + 瑞士同心光学带盘**。
  * 仓内卡带按真实比例呈现：顶部暖纸签（黑方框面标 `A/B` + 粗体编号 `01/02` + 盒脊色条）、中部全圆角跑道带窗（**左右卷径随播放进度真实一厚一薄动态消长** + 百分比/刻度）与底部梯形磁头桥；底排四枚物理钢琴传输键（`⏮` `▶` `⏸` `⏏`）紧贴嵌于深炭凹槽内并具备 2px 锁定键程。
* **立式毛玻璃档案架：仅露顶部 → 悬停抽出翻转正面 → 点击装填**
  * 右侧 5 槽纵向档案架（`01 END-01`、`02 RL-02` + `03–05` 空白半透明毛玻璃预留槽）：鼠标未停留时仅露出每盘磁带的磨砂顶部盒脊与写保护缺口；鼠标悬停时以 210ms 两阶段 2.5D 动效**抽出并翻转为完整正面卡带**（带双轮与操作条），点击正面即触发退带/入仓机械音效与主题专属全屏转场。
* **暂停桌宠主题联动（`buddy_windows.go`）**
  * 按后续「不同主题对应不同桌宠角色（如莱茵→缪尔赛斯、水墨→祀），换装归入桌宠玩法」的新规划，自本版本起暂停主题切换对桌宠立绘与铭牌的联动更新，小刻保持默认常驻形象。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v3.1.0-TapeDeckV2.exe .
  ```


---

## v3.1.1_TapeDeck_V2_Fix · 磁带档案架图层/手风琴避让、在仓移出与中置音浪修复

* **修复 1（图层与文字透穿彻底消除）**：重构右侧档案架为严格限定在 `ARCHIVE RACK` 标题栏下方（`y = 154..378`）的手风琴布局，并在展开正面磁带绘制前调用 `d.maskTextRuns(card)`，彻底杜绝底栏与相邻磁带文字透穿到展开卡带正面。
* **修复 2（相邻磁带自动上下避让 + 未入仓磁带静止轴轮）**：悬停右侧档案架中任意磁带展开正面时，其上方磁带平滑上移、下方磁带平滑下移，全程无遮挡无裁剪；未插入磁带机的架上磁带正面固定 `reelAngle = 0`（无轴轮旋转动画）。
* **修复 3（在仓磁带从右侧架子移出）**：新增 `rackVisibleSlots()`，当前已装入磁带机的磁带会从右侧档案架中移出；当切换选择其他磁带（或点击退带）时，原磁带才重新回到右侧档案架中。
* **修复 4（去除百分比数字，中置对称音浪移入带窗）**：移除磁带带窗中央的百分比文字，将音浪可视化移至带窗中央双轮之间（9 柱中心对称实时波形，暂停/静音时收为极简基准点），同时释放底部传输栏空间并齐平对齐按钮组。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v3.1.1-TapeDeckV2.exe .
  ```


---

## v3.1.2_TapeDeck_V2_Polish · 磁带架越界修复、向上取出/回架动效与 03–06 主题磁带定调

* **修复 1（彻底根治展开避让时短暂越界）**：
  * 移除 `rackLayoutBoxes` 中对 `panelTween.at(now)` 的二次 `uiEase` 叠加，并在多槽同时过渡时按剩余可用高度归一化总展开量 + 整数舍入兜底，同时在 `paintVerticalArchiveRack` 中以 `tapeRackInnerBox` 硬裁剪，确保 5 盘（常规）与 6 盘（退带）快速扫过全程 **零越界、零重叠**。
* **修复 2（向上取出 / 向下回架对应动效）**：
  * 新增 `tapePhaseRackTake` 与 `tapePhaseReturning` 阶段并完善换带编排：
    * **换带（A ↔ B）**：先同步将旧磁带 A 向上退出磁带仓、新磁带 B 向上取出磁带架；随后新磁带 B 自上方落入磁带仓、旧磁带 A 自上方滑回磁带架，彻底消除旧版“原位置瞬间变成另一盘磁带”的跳变感。
    * **纯退带 / 空仓装入**：退带时旧磁带先向上离开仓口再自上方回落架中；空仓装入时目标磁带先向上离开磁带架再自上方落入仓内。
* **新增 03–06 主题磁带命名与磁带架专属外观（仅磁带架呈现，不改动全局界面）**：
  * **03 `DQR-03` 祀的画**（终末地「丹青渡」风格）：宣纸素白外壳、青绿渐染纸签、朱砂「祀」方章与水墨远山带窗。
  * **04 `CLS-04` 可露希尔**（「卫戍协议：规程」个人主题风格）：深霓虹紫黑外壳、洋红/荧光薄荷双色标、`TV` 小电视像素徽章与 CRT 扫描线带窗。
  * **05 `SRC-05` 叙拉古人**（「叙拉古人」&「揭幕者们」风格）：冷黑胶片外壳、做旧羊皮金纸签、暗酒红天鹅绒脊与鎏金菱形面具纹章。
  * **06 `KZM-06` 卡西米尔**（「长夜临光」风格）：曜石黑甲外壳、耀骑士流金与商业竞技场霓虹粉紫双段条、菱星耀光纹章与流金带盘。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v3.1.2-TapeDeckV2.exe .
  ```


---

## v3.1.3_TapeDeck_CasePosters · 真实比例磁带机、主题 Logo、保护壳海报与产品定位规划

* **磁带机比例与两侧硬件精修（`tapedeck.go`、`tapedeck_windows.go`）**：
  * 将磁带仓收束居中为 `250×154`，仓内卡带调整为贴近真实标准盒带（1.57:1）的 **`234×140`（1.67:1）** 比例，双轴间距同步缩短至自然比例（带窗 `156×44`，中置 7 柱实时音浪波形留白充裕）。
  * 磁带机左右两侧补齐 **对称机械硬件侧翼（各 `52×154`）**：左侧内置 CNC 滚花阻尼拨轮（播放时微微联动）与 `PWR / RUN / CrO2` 三枚微状态灯；右侧内置声学格栅槽与随退带/入仓联动的实体机械锁止滑块（`LOCK / HI-FI`）。
  * 磁带左上角不再显示 `"A"` / `"B"`，统一替换为新增 `drawThemeLogo` 绘制的 **矢量主题 Logo**（终末地斜切企业徽标、莱茵生命莫比乌斯双环徽标等全 6 套专属矢量标）。
* **立式磁带档案架：加高盒脊、右侧主题 Logo 与保护壳风格海报**：
  * 未展开磁带盒脊高度由 `29px` 提升至 **`38px`**（常规 5 盘；退带 6 盘为 `34px`），右侧引导符号替换为对应 **主题矢量 Logo**；架内两侧增加物理滑轨，盒体收窄至居中 `206px`。
  * 展开后高度提升至 **`124px`（`206×124`，1.66:1 真实保护壳比例）**，不再展示带轮轴内部结构，改为带左侧铰链脊与半透斜向玻璃高光的 **磁带保护壳**，正面呈现全 6 套主题定制风格海报（`01 终末地`、`02 莱茵生命`、`03 祀的画 · 丹青渡`、`04 可露希尔 · 卫戍协议：规程`、`05 叙拉古人 · 揭幕者们`、`06 卡西米尔 · 长夜临光`），完整保留向上取出/向下回架交互动效与零越界避让约束。
* **产品定位与重命名规划文档**：
  * 新增 `docs/PRODUCT_POSITIONING_AND_ROADMAP.md`，系统整理从「符号终端」向「多功能桌宠终端」转型的定位定义、4 组中英文命名候选（如 *泰拉 · 桌面终端 / TerraDesk*、*刻录终端 / KayDeck* 等）、旧配置无缝迁移策略以及 P3/P4 多角色桌宠与主题扩展路线图。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KaySymbolTerminal-v3.1.3-TapeDeckPosters.exe .
  ```


---

## v3.2.0_KayDeck_InteractiveDeck · 「刻录终端」品牌升级、原作莱茵徽标、全互动磁带机与双态切换动效

* **正式品牌升级（方案 B：刻录终端 / `KayDeck Terminal`）**：
  * 主程序窗口标题、面板顶栏、系统托盘、关于/许可页与通知标题全面升级为 **刻录终端（`KayDeck Terminal`）**；底层配置目录保持兼容 `%APPDATA%\KaySymbolTerminal\` 并扩展识别 `%APPDATA%\KayDeckTerminal\tapes\`，确保老用户数据零丢失。
  * 同步更新 `docs/PRODUCT_POSITIONING_AND_ROADMAP.md` 与 `README.md`。
* **还原原作莱茵生命 Logo（`theme_windows.go`、`tapedeck_windows.go`）**：
  * 新增 `drawRhineLabEmblem`，严格按官方《莱茵生命：访问》与原作设定绘制：**左侧完整几何圆环内嵌 `+` 号 + 右侧左上缺口圆环内嵌 `−` 号 + 左上至右下的连贯斜向交叉丝带**，统一应用于莱茵主题顶栏徽标、磁带纸签徽标、档案架盒脊与保护壳海报。
* **磁带机全组件可互动化与面板去冗余简化（`tapedeck.go`、`tapedeck_windows.go`、`panel_windows.go`）**：
  * **左侧面板**：`GAIN` 升级为真实垂直音量滑轨（支持点击、上下拖动与鼠标滚轮 ±5% 微调，实时驱动 MCI 音量并在顶栏 OLED 浮现 `VOL xx%`）；`PWR` 指示灯亮/暗实时反映声音开关且**点击可直接静音/开启**；`RUN` 指示灯亮/暗反映播放态且**点击可直接播放/暂停**；移除无交互功能的 `CrO2` 指示灯。
  * **右侧面板**：移除纯装饰性的 `DECK` 标题、6 条假散热孔与 `HI-FI` 字样，仅保留两枚真实可交互部件——**`LOCK` 物理舱门锁止滑杆**（点击直接执行退带/推入装仓）与 **`LOOP` 播放模式拨键**（点击切换 `1·REP` 单曲循环 / `ALL` 顺序轮播，预览与音频播放同步生效）。
  * **顶部 OLED 栏**：移除纯装饰的 3×6 点阵孔，将单色 OLED 拉通至与两侧侧翼完全齐平（`370px`），点击可快速切歌。
* **补齐磁带机 ↔ 界面偏好设置双态切换动效（`tapedeck_windows.go`）**：
  * 启用 `viewTween`（240ms），切换状态 A/B 时以发光机械分割轨（`splitY`）平滑上下滑移：磁带机与档案架在上方裁剪区内平稳收拢并切换为顶部 48px 迷你磁带条，下方界面偏好卡片按阶梯式错峰淡入滑出（严格遵循 `ReduceMotion`）。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.2.0.exe .
  ```


---

## v3.2.1_RhineLogo_Docs · 莱茵生命 Logo 精确复刻与开发流程/节点文档更新

* **精确单遍 SDF 复刻莱茵生命官方 Logo（`theme_windows.go`、`tapedeck_windows.go`）**：
  * 对照清晰基准图测绘几何参数，使用单遍解析 SDF 重写 `drawRhineLabEmblem`：还原 **`2.204:1` 标准无限双环丝带（`∞`）、`43°` 居中斜向交叉、右上入环腿部的 90° 平齐垂直缺口** 以及左右环心加粗的 **`+` / `−`** 符号，彻底消除旧版两圆拼凑的生硬感与描边重叠缝隙。
  * 为莱茵生命磁带纸签徽标（`30×22`）、档案架盒脊右侧徽标（`24–30px` 宽）、顶栏左标及保护壳海报统一适配 `2.2:1` 横向比例槽位，大小尺寸下均锐利清晰。
* **开发流程与最新节点文档更新**：
  * 新增 `docs/DEVELOPMENT_WORKFLOW_AND_MILESTONES.md`（含 5 步标准开发与交付流程、57 文件架构职责速查表、v2.0.1–v3.2.1 全量版本节点表及下一阶段入口）。
  * 同步更新 `docs/PRODUCT_POSITIONING_AND_ROADMAP.md` 与 `README.md` 至最新节点 **`v3.2.1`**。
* **构建命令（Windows PowerShell）**：
  ```powershell
  go test -count=1 ./...
  $env:CGO_ENABLED = '0'
  $env:GOOS = 'windows'
  $env:GOARCH = 'amd64'
  go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.2.1.exe .
  ```


---

### v3.3.0_DeckStudio_Endfield · 一级「刻录台」升格、TE 风格终末地合成器与顶栏 3+N 动态排序
* **一级主板块「刻录台 / Deck Studio」全画幅升格（`deck_synth.go`、`deck_studio_windows.go`）**：
  * 磁带机模块从二级「设置 → 界面」正式升格为与符号检索、全息备忘中枢并列的第三大核心玩法，独占 `872×422` 全画幅硬件舞台。
  * **双机彻底解耦**：上左「独立磁带录放机」（新增 OLED 实时示波器、`SIDE A/B` 翻面开关与暗红 `● REC` 刻录键）与下层「Teenage Engineering 简化风格合成器台」完全独立开关、独立调音、独立运行。
  * **方案 B 宽屏双模舱（上右 `448×242`）**：顶部支持 `[01 磁带档案架]` / `[02 曲目翻录]` / `[03 16步音序]` 独立视角切换；档案架左侧为 6 槽竖式脊轨、右侧为独立 `202×122` 透明保护壳海报展陈台，彻底告别同屏拥挤。
  * **Teenage Engineering OP-1 / OP-XY 终末地简化合成器（下层 `872×170`）**：涵盖顶排微动功能键（独立电源/音量/音序/4 声部/Scale Lock `D Dorian`/ARP/八度/琴键条切换）、左侧 `144×120` 矢量图形 OLED 屏（实时波形 + 拧旋钮自动切入 FM/失真/滤波/空间几何图）、中部 `1×4` 水平四色编码 SDF 旋钮（`PROTO`/`GRIT`/`FILT`/`SPACE`，支持拖拽/滚轮/右键归中），以及右侧 `440×120` 铣削微动琴键床（经典 10+7 琴键 / 12 格等宽音阶条 / 2×4 工业打击垫三态无缝切换，支持鼠标点按与电脑键盘 `Z–/` 即时演奏内置终末地电子预览音色）。
* **顶栏 3 常驻入口 + 展开抽屉 + 设置自由排序（`preferences.go`、`panel_layout.go`、`panel_settings_windows.go`）**：
  * 顶栏左侧固定展示用户排序的前 3 个主板块（默认：`符号` · `备忘录` · `刻录台`）+ 1 枚展开钮；点击展开钮滑出战术悬浮抽屉收纳第 4 位及后续板块（激活非常驻板块时展开钮自动伸展为高亮胶囊）；后台播放音频时，收起态「刻录台」图标自动显示 3 柱实时微型律动音浪。
  * 原「设置 → 界面」彻底减负回归为 5 行舒展偏好页，新增「顶栏入口排序（`◂ / ▸` 实时换位）」及「呼出优先显示 → 刻录台」。
* **终末地单主题基线锁定**：本版本先集中打磨并定型终末地（`END-01`）全模块基线；`02 莱茵生命` 与 `03–06` 磁带完整保留于档案架海报展陈位与底层主题底座，待终末地基线全部就绪后统一延伸实装。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.3.0.exe .
```


---

### v3.3.1_DeckStudio_3Stage · 三段式分屏减负重构 & 恢复悬停手风琴磁带档案架
* **三段式硬件开关分屏（降低非音乐人上手门槛）**：
  * 将原先同屏融合的播放器、合成器、音序与曲库拆分为三个清晰、舒展的独立子舞台，通过顶部 **`01 磁带与档案`** / **`02 合成演奏台`** / **`03 节拍与曲库`** 三段式按键一键切换，右侧保留「磁带 / 节拍」双引擎独立快启胶囊，跨页随时掌控播放状态。
* **Stage 01 · 磁带与档案（恢复 v3.2.1 悬停展陈交互）**：
  * 左侧升级为 `554×376` 宽敞雕塑感磁带机（内置 `268×160` 真实比例盒带、大尺寸 OLED 示波器与 5 键传输台，并附一键打开 `tapes/` 音频目录引导）。
  * 右侧完整恢复 **v3.2.1 悬停手风琴立式保护壳档案架**（`304×376`）：常态展示磨砂磁带脊，鼠标悬停丝滑抽出展开为 `256×156` 透明保护壳主题海报并平滑避让邻槽（零越界），出仓/装带保留向上取出与向下落槽动效。
* **Stage 02 · 合成演奏台（零乐理门槛 · Teenage Engineering 舒展布局）**：
  * 全画幅独占 `872×376`：上方为 `300×160` 矢量图形 OLED 屏 + 4 枚 `134×160` 大旋钮，全部配备直白中文名称与功能副标（`金属泛音` / `工业颗粒` / `音色明暗` / `空间回响`）；中排提供直白的「防跑调 · D调」「简化音阶条 / 标准琴键」「1 主音 / 2 低音 / 3 氛围 / 4 鼓点」切换；下方为超大 `872×158` 铣削微动琴键床。
* **Stage 03 · 节拍与曲库**：
  * 左侧为大块 4 轨×16 步进新手节拍器（中文轨名 + A/B/C 预置节奏 + 一键刻录至磁带 B 面）；右侧为舒展的 SIDE A / SIDE B 歌单卡片与本地音频目录管理。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.3.1.exe .
```


---

### v3.3.2_Motion_Arc_Slot · 面板全域切换动效、圆弧旋钮对齐、设置钮定宽与 SLOT 直达下拉
* **全域面板/子舞台切换动效（`panel_projection_windows.go`、`tapedeck.go`）**：
  * 新增方向感知跨面板像素平滑过渡引擎 `panelTransitionState`（`210ms` 滑动交融 + 顶部终末地琥珀动态扫描微光，遵循 `ReduceMotion` 无障碍降级），全面覆盖：顶栏主面板切换（符号 ↔ 备忘录 ↔ 刻录台 ↔ 简繁转换 ↔ 设置）、刻录台三段子舞台切换（`01 磁带与档案` ↔ `02 合成演奏台` ↔ `03 节拍与曲库`，并联动顶部三段琥珀滑块平滑位移 `stageSlide`）及设置左侧四页切换。
  * 顶栏展开抽屉 / SLOT 下拉栏升级为 `150ms` 顺滑垂直展开动效（`navDrawerTween`）。
* **全程序按钮与拨动开关交互动效补全**：
  * 修复深色终末地主题下 `d.pressing` 未生效的问题，使全程序按钮统一获得 `2px` 实体按压键程、悬停提亮与释放瞬态琥珀微光脉冲（`clickFlash`）。
  * 设置页全部拨动开关（`switchRow`）升级为 `140ms` 滑块平移 + 色彩插值动效。
* **全程序控件操作方式与视觉形态严格对齐**：
  * 抽离通用 270° 圆弧旋钮解算器 `rotaryArcValue`（含中心防抖死区与底部 90° 缺口迟滞防跳变），将 **刻录台 Stage 02 全部 4 枚 TE 旋钮** 与 **备忘录新建页 2 枚工业阻尼旋钮（紧急程度 / 提前提醒）** 全部由旧版上下拖拽升级为**真实圆弧点击/旋转交互**；竖向滑轨（`GAIN`）、横向滑轨（合成器音量 / 备忘分类条）与圆形表盘保持各自视觉对应的操作方式。
* **两项顶栏交互精修**：
  1. **右上角设置按钮取消悬停展开**：固定为 `42×39` 精密齿轮图标按钮，悬停不再挤压中区搜索/状态条，点击仅呈现高亮激活态。
  2. **SLOT 次级功能直达下拉**：取消原先点击 `SLOT 01` 进入中间过渡页（`standby`）的设计；无论 `SLOT 01` 位于展开抽屉还是被用户置顶至前 3 常驻位，点击均直接下拉陈列全部次级功能板块（如 `简繁文字转换` 一键直达，以及 `P4` 规划入口）。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.3.2.exe .
```


---

### v3.4.0_RhineLab_Complete · 莱茵生命完整主题全模块落地 & 复古实验室合成器引擎
* **解锁「终末地 · 工业机能（END-01）」↔「莱茵生命 · 访问 OS（RL-02）」双主题实时换带切换**：
  * 恢复 `02 莱茵生命 · 访问` 磁带现役装载与持久化配置（`preferences.go`、`tapedeck.go`、`tapedeck_windows.go`）；在「01 磁带与档案」悬停展开保护壳海报点击装入后，自动触发向上取出/向下落槽物理换带、机械锁止声与主题专属全域动态转场（莱茵光学圆环扩散 / 终末地 12° 斜角扫描闸门）。
  * 莱茵磁带官方推荐曲目新增 EP 曲目 **`Just Another Inch Higher`**（与 `Rhine Lab.LLC`、`Ad astra`、`Control's Wishes` 共 4 首完整对应曲库 4 槽位）。
* **全量 v3.3.x 新界面莱茵生命科研美学适配（暖白磨砂亚克力 × 炭黑方碑 × 莱茵高视橙 × 荧光酸绿）**：
  * **刻录台顶部三段开关 & 快启胶囊**：磨砂铝白槽体 + 炭黑方碑滑动主块（莱茵高视橙顶边与纯白文字）+ 酸绿/橙色状态灯。
  * **Stage 01 磁带机与悬停档案架**：OP-1 Field 暖白阳极铝机身、炭黑 OLED 酸绿示波器、暖白凹陷卡座与立式保护壳档案架。
  * **Stage 02 莱茵 × OP-1 Field 复古实验室合成演奏台**：纯黑 OLED 窗 + 4 枚博朗/OP-1 Field 浅铝色码大旋钮（**光学钴蓝 / 实验赭黄 / 阳极冷灰 / 莱茵国际橙**）+ 暖象牙白自然键/炭黑半音键 + 磨砂复古鼓垫。
  * **Stage 03 节拍与曲库、顶栏下拉抽屉、中区遥测胶囊、界面设置排序卡与跨面板扫描转场**：全部完成高对比度浅色科研风精修，杜绝暗色残留。
* **莱茵生命专属「复古实验室」声音与乐理引擎（`deck_synth.go`、`deck_studio_windows.go`）**：
  * 切入 `RL-02` 磁带时，合成器台自动切换至 **F Lydian 调式 · 98 BPM**（自带升腾希望感的航天复古美学），并在主题间独立保存各自的旋钮与节拍编排。
  * 四枚旋钮自动切换为 **`模拟暖度 (WARMTH)`**（BBD 合唱）、**`磁带漂移 (DRIFT)`**（Wow & Flutter 微抖晃）、**`复古滤波 (FILTER)`**（12dB 暖低通）与 **`星际混响 (SPACE)`**，联动 OLED 专属矢量动画（双相合唱波 / 摇晃双磁带轴 / 暖低通斜坡 / 轨道光环）。
  * 四轨音色切换为 **`1 电钢`（Rhodes EP）**、**`2 模拟低音`（Moog）**、**`3 弦乐铺底`（Solina）** 与 **`4 复古鼓机`（CR-78 8 件套：暖底鼓/木质边击/复古军鼓/沙锤/电钢钟/磁带噪）**，并预置 3 套 98 BPM 复古实验室节奏型（Pattern A/B/C）。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.4.0.exe .
```


---

### v3.4.1_RhineLab_DualStem · 《Make a Little Room》双分轨实装、人声/伴奏热切换与 Gm/B♭ 伴奏同步
* **开箱即响双分轨音频实装（`./tapes/make_a_little_room_inst.wav` & `make_a_little_room.wav`）**：
  * 收录原创复古灵魂放克曲目 **`Make a Little Room`** 为莱茵生命（`RL-02`）磁带首曲，随包附带经桌面扬声器母带优化（38Hz 轻高通、85Hz 暖低频收敛、3.5kHz 铜管光泽微提、双轨 RMS 响度匹配仅差 0.28dB、24kHz Stereo 16-bit PCM 无编解码器依赖）的 **伴奏专注版（INST）** 与 **完整人声版（VOCAL）** 双分轨音频。
* **莱茵磁带专属「人声 / 伴奏（VOCAL / INST）」无缝切换开关（`tapedeck.go`、`tapedeck_windows.go`、`deck_studio_windows.go`）**：
  * Stage 01 底部音频条与 Stage 03 曲目行新增双轨切换开关；默认以 `INST` 伴奏专注态播放（保留副歌和声、不抢夺办公注意力），点击切换 `VOCAL` 时自动通过 `mciQuery` 读取毫秒级播放进度并原地续播，实现同拍无缝切入/消去主唱人声。
* **Stage 02 合成演奏台「伴奏同步（JAM SYNC · Gm/B♭ · 120 BPM）」联动（`deck_synth.go`、`deck_studio_windows.go`）**：
  * 中排控制条新增 **`伴奏同步`** 开关：莱茵模式下点击一键将调式与速度由默认 `F Lydian · 98 BPM` 同步至《Make a Little Room》同调同速的 **`G Minor / B♭ Major · 120 BPM`**，并切入预置的 **Pattern D（Motown 灵魂放克节奏型）**。
  * 经典琴键床白键与黑键双向接入防跑调视觉锁（自动点亮 `E♭`、`B♭` 两个黑键并霜化锁定 `E`、`B` 白键）；`简化音阶条` 同步重映射为 `G3–D5` 纯 Gm/B♭ 十二音阶，开启伴奏即可零门槛跟着乐队即兴叠弹 Rhodes 电钢。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.4.1.exe .
```


---

### v3.5.0_Player_Lyrics · 标准播放器交互重构、自由加歌歌单与桌宠悬浮 OLED 歌词副窗
* **常规音乐播放器核心逻辑全面重构（`tapedeck.go`、`tapedeck_windows.go`、`deck_studio_windows.go`）**：
  * **真暂停与原位衔接**：暂停不再关闭 MCI 句柄，改用原生 `pause` 并记录毫秒级 `pausedPosMs`，再次点击播放直接 `resume` 无缝衔接，彻底消除重头重播问题。
  * **零误触发自动播放 + 切主题默认曲**：切换顶栏模块、刻录台子舞台均不改变播放状态；在档案架更换主题磁带时重置至新主题默认首曲（`trackIdx=0`），若原为暂停态则保持静音暂停，绝不突然出声。
  * **标准 5 键物理传输 + 长按倒带/快进 + OLED 拖拽进度轴**：合并播放/暂停为单键，补齐标准 `[◄◄ 上一曲/倒带] [►/❚❚ 播放/暂停] [►► 下一曲/快进] [● 刻录] [⏏ 出仓]`；短按 `◄◄`（>3s 回曲首，≤3s 切上曲），长按 `◄◄/►►` 触发 `±5s` 连续倒带/快进并伴随高速卷轴动效；顶部 OLED 升级为实时真进度显示（`01:24/04:08`），支持点击、横向拖拽及滚轮精准定位。
  * **4 态真实播放顺序**：右侧翼 `顺序 (MODE)` 拨钮支持 **`顺序 (ALL)` / `单曲 (1·REP)` / `随机 (SHUF · Fisher-Yates 洗牌队列与历史回溯)` / `播完停 (ONCE)`**，由真实 MCI 播完事件驱动切歌。
* **自由加入本地歌曲与可滚动持久化歌单（`tapes_library.go`）**：
  * 支持点击 **`+ 添加歌曲`** 调用 Windows 原生多选文件框（`GetOpenFileNameW`）或直接**拖拽音频文件/文件夹至主面板（`WM_DROPFILES`）**加入当前主题歌单，持久化保存至 `%APPDATA%\KayDeckTerminal	apes_library.json`（仅存路径索引、零重复拷贝，自动解析 `歌手 - 歌名` 与真实时长）；右键仍可快捷打开 `tapes/` 目录。
  * Stage 03 歌单支持滚轮平滑滚动、滚动条指示及自选曲目悬停 `[↑]` 上移 / `[×]` 移出。
* **桌宠时间板下方独立透明 OLED 歌名与歌词副窗（方案 B · `lyrics.go`、`lyrics_windows.go`）**：
  * 随包附带精准时间轴歌词 `tapes/make_a_little_room.lrc`；原生 `.lrc` 解析器自动匹配任意歌曲同目录同名 `.lrc`（双分轨伴奏自动兼容共享主曲 `.lrc`）。
  * 独立 `WS_EX_LAYERED` 无焦点透明副窗吸附于桌宠 `clockPlate` 正下方 `4px` 处（自动避让屏幕底边与贴边隐藏），采用离屏亮度 Alpha 提取技术呈现无毛边清晰中英文字体；有歌词为 `268×40` 双行（歌名 + 实时同步歌词 + 进度细线），无歌词优雅收缩为 `228×26` 单行歌名胶囊；鼠标悬停浮现 `[◄][❚❚/►][►]` 微型快控钮。
  * 「设置 → 界面」第 3 行新增 **`桌宠歌词`** 开关，可随时显隐。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.5.0.exe .
```


---

### v3.6.0_Sampler_MP3 · 歌词 2× 超采样清晰度精修、播放器去重与机械滑轨、合成采样录音及 `.mp3` 导出
* **桌宠歌词副窗清晰度全面精修（`lyrics_windows.go`）**：
  * 升级为 **2× 超采样离屏光栅化 + 真实亮度加权下采样 + 光学 Gamma `1.25` 修正**，彻底消除透明层下文字发糊、笔画粘连与重字重发胖问题；中英文自动按 `isASCII` 分流字体（英文采用清爽拉丁字体，中文采用 `Noto Sans CJK SC`）。
  * 副窗微扩至 `292×44`（紧凑单行 `240×28`），莱茵主题标题色改为低眩光暖橙、正文 `12px` 纯白；接入 `GetTextExtentPoint32W` 实测像素宽度，超长歌词停留 `1.15s` 后自动平滑走马灯滚动，不再截断为 `...`。
* **Stage 01 播放器去重 & 机械硬件感升级（`tapedeck.go`、`deck_studio_windows.go`）**：
  * 全屏歌曲标题严格去重至顶部 OLED 唯一一处。
  * 中排 `194×46` 区域重构为三枚独立硬件键：**`[« -10s]` 专用倒带**（短按退 10 秒 / 长按高速反向卷带）· **`[01/04]` 纯数字歌单跳转** · **`[» +10s]` 专用快进**（短按进 10 秒 / 长按高速正向卷带）。
  * 底部人声/伴奏区改造为 **物理机械横向滑动开关**（`伴奏 INST ◀━━[ ||| ]━━▶ 人声 VOCAL`），带凹槽金属导轨、左右状态灯、3 道防滑纹铝滑块与 `145ms` 平滑跟手滑移，支持点击或直接横向拖动切换。
* **Stage 02 / 03 合成台采样录音、循环叠录、保存/删除与 `.mp3` 导出（`synth_export.go`、`synth_export_windows.go`）**：
  * Stage 02 OLED 下方嵌入 `300×30` 采样控制条：**`[● 录音 / ■ 停止]`**（实时捕获鼠标/键盘演奏事件）、**`[⟳ 循环]`**（无缝循环回放并支持直接叠录第二轨）、**`[保存]`**（持久化写入 `%APPDATA%\KayDeckTerminal\synth_recordings.json` 至 SIDE B）、**`[清空]`**。
  * Stage 03 `SIDE B · 我的刻录` 支持滚轮滚动、点击行离线合成即时试听、右侧 **`[×]` 永久删除** 及 **`[MP3]` 一键导出**（调用 Windows 原生保存框 `GetSaveFileNameW`，优先静默调用系统 `ffmpeg` 输出 LAME MP3，未安装时自动切换至内置零依赖 ISO/IEC 11172-3 320kbps MPEG-1 + ID3v2.3 编码器，100% 离线可用，并同步支持 `.wav` 导出）。
* **构建命令（Windows PowerShell）**：
```powershell
go test -count=1 ./...
$env:CGO_ENABLED = '0'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -buildvcs=false -trimpath -ldflags '-H=windowsgui -s -w' -o KayDeckTerminal-v3.6.0.exe .
```
