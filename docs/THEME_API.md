# 主题扩展接口规范

[返回首页](../README.md) · END-01 · 内部 Go 接口草案 1

## 现有行为

**只开放终末地**。展示编号 01 对应下标 0、ID `endfield`。02 为莱茵生命预留，03–06 仅占位。保留 `rhinelab` 的历史曲库和录制元数据，不据此开放界面。当前没有可安装的主题包、网络下载或外部插件接口。

| 入口 | 当前职责 |
| --- | --- |
| `desktop_core.go` 的 `resolvedTheme` 与 `slotEnabled` | 读取配置时统一解析为 endfield。装载时只接受已开放的下标。 |
| `preferences.go` 的 `loadPreferences` 与 `save` | 读写偏好都经过主题解析。只处理界面偏好，不批量改写录制和曲库的历史标签。 |
| `tapedeck.go` 的 `requestLoad`、`switchLoadedThemeReset` | 两层都检查槽位。拒绝时不重置播放、音量或动画。当前有效槽位数为 1，总数为 6。 |
| `theme_windows.go` 的 `themeByID`、`applyTheme` | 查询固定返回 `endfieldTheme`。应用时写入 `activeTheme` 和现有颜色变量。 |
| `tapedeck_windows.go` 的 `commitThemeWithTransition` | 仅接受 endfield，同主题直接返回。现有过渡代码处理画面快照、偏好、调色和重绘。 |

**两种失败处理需要分开**。加载未知配置时回退到 END-01，用户点击锁定槽位时直接拒绝。不得先把槽位请求回退成 01 再执行装载，否则可能改变播放状态。

## 视觉基准

| 用途 | alpha.3 的取值 | 后续检查 |
| --- | --- | --- |
| 背景 / 页头 / 正文 | `base #16181B`、`header #202328`、`ink #EBEDEF` | 全桌面、工具与系统编辑框的文字层级一致 |
| 强调 / 辅助 | `amber #F5BE44`、`aqua #5CCED6` | 选中、悬停和错误另有边框、标记或文字 |
| 候选卡片 | `candidateFace #EBEBE4`、`candidateHoverFace #F4EAC6`、`candidateSelectedEdge #F5BE44` | 悬停与按下反馈可区分，移出后恢复 |
| 交互 | 悬浮 130 ms、抬升 4 个设计单位、闪烁 360 ms、指针过渡 155 ms | 沿用现有 `panel_motion.go`，禁止动效移动命中区 |

**尚未贯通的地方**。`themeTokens` 已定义 `easeBias` 和 `easeTail`，但 `uiEase` 在通用代码中仍固定使用 0.65 / 0.35。`dayMode` 也是编译期常量。仅新增一套颜色无法切换完整动效和明暗分支。

## 建议接口，尚未实现

保留现有 `themeTokens` 和主窗口。在根包增加纯数据描述与查询，Windows 颜色实现继续留在平台文件。以下签名为设计草案，不能直接当作现有 API 调用。

```go
// theme_registry.go — portable, no HWND or color handles
type motionProfile struct {
    Bias, Tail float64
    HoverMS, FlashMS, PointerMS int
    Lift int
}
type themeSpec struct {
    ID, NameZH, NameEN string
    Slot int // zero-based
    Enabled bool
    Motion motionProfile
}
type themeRegistry interface {
    ResolvePreference(id string) themeSpec
    LookupSlot(slot int) (themeSpec, bool)
}

// theme_registry_windows.go — only resolve a verified, enabled ID
type paletteSource interface {
    Tokens(id string) (themeTokens, bool)
}
```

| 契约 | 输入及输出 | 禁止的副作用 |
| --- | --- | --- |
| ResolvePreference | 已启用 ID 返回自身，空、未知或停用值返回 END-01 | 查询不写磁盘，不初始化播放器 |
| LookupSlot | 只允许 0–5 且已启用的槽位。拒绝时返回零值和 false | 不保存偏好，不切换磁带，不改变动画 |
| Tokens | 找到已启用且字段完整的调色板才返回 true。缺失时保留当前画面并记录原因 | 不修改全局颜色，不加载窗口、网络或桌宠 |
| 应用阶段 | UI 线程消费已通过校验的描述和调色板，同 ID 重复请求直接结束 | 不改输入目标、计时绑定、草稿、录音或快捷键 |

注册时检查 ID 与槽位唯一、默认项存在且启用、名称非空、时间和抬升非负、权重有限且非负、权重和为 1（容差 1e-6）。现阶段注册表只能启用槽位 0。通过显式传参把动效参数交给通用缓动函数，避免其依赖 Windows 的全局 `activeTheme`。系统或用户的减弱动效选项优先，关闭倾斜和简繁输入期间的跟随限制优先于主题设定。

## 未来开放步骤

1. 用唯一的 END-01 描述替换分散的常量读取，先证明颜色、时长、命中和播放行为一致。槽位仍只开 01。
2. 先解析并校验数据，再决定是否应用。在输入法组合、写入或拖动未结束时推迟变更。失败则保留当前主题，避免半套颜色写入。
3. 如要引入真实切换，先明确区分视觉切换与主动装载磁带。现有 `switchLoadedThemeReset` 在更换有效磁带时会重置曲目和进度。纯视觉更新不得走此路径。
4. 在 UI 线程刷新配色、失效旧缓存、原生编辑控件和桌面缓冲，安排重绘。保存失败要显示未保存状态。只在正常动效模式下取过渡快照。
5. 基础功能与性能复测完成，并另行确认新主题范围后，再改动槽位、加载、配置和提交入口。新增主题不自动恢复桌宠。

## 回归契约

- **现有**　`TestSlotsRejectWithoutSideEffects`、`TestEndfieldStartupHasNoSecondBank`、`TestThemeAndDirectionMigration`、`TestTapeDeckEndfieldBaselineAndHoverAccordionRack`、`TestMotionPreservesTargetsAndSettles`。
- **建议补测**　重复 ID、重复槽位、缺失默认项、非法缓动权重、缺色、保存失败、快速重复请求、切换前后播放器与输入会话快照。
- **实机**　按[验收清单](ACCEPTANCE.md) P1-04、P1-07 与显示矩阵复测，观察静止后是否仍在持续重绘。
