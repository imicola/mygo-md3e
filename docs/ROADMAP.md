# mygo-md3e 演进路线图（Phase 3 Roadmap：M16 – M22）

> **当前阶段定位（Phase 3）**：Phase 1（M1–M8）建成了纯 Go MD3E 基础规范与控件库；Phase 2（M9–M15，已全部完成并归档于文末）补齐了密度系统、图表、媒体、文档、虚拟表格与零分配治理。
>
> **Phase 3（M16 – M22）的核心使命**：**先冻结窗口、文档、浮层三种状态所有权，再重塑无框桌面 MD3E 皮肤与统一动效编排**，将 `mygo-md3e` 升级为 **“视觉审美直追顶级桌面客户端、动效细腻可控、完整撑起多页面/多文档桌面应用交互架构的生产级框架”**，并紧跟最新上游 `github.com/egoist/mygo` 与 Zero-Bloat DCE 纪律。
>
> **权威架构依据**：全部 10 条核心架构裁决（ADR-01 ~ ADR-10）、候选上游核验、数值级色彩/动效精校、五大骨架 Go-First API 蓝图与 15 项 P1/P2 隐蔽 Bug 清单均沉淀于 [phase3-architecture-review.md](phase3-architecture-review.md)，本路线图与该评审报告保持 1:1 同步。

---

## 1. Phase 3 核心工程原则（ADR-01 ~ ADR-10 精要）

1. **状态所有权先行（ADR-01 ~ ADR-05）**：
   - **单一外壳布局内核**：`AppShell` 与 `AdaptiveScaffold` 共享同一私有布局核心，`WindowTitleBar` 独占系统按钮安全区与拖窗；
   - **稳定字符串身份**：`NavigationSidebar` / `NavigationRail` / 底部 `NavigationBar` 投影同一份 `NavGroup`/`NavItem` 数据，业务状态、收起偏好与当前路径解耦；
   - **历史与文档所有权清晰**：单页应用用一个 `*ui.Router`，需每文档独立 `Back()` 的多文档工作区每个 Tab 持有一个 `*ui.Router`；文档模型持久持有草稿、编辑缓冲、`ScrollState`/`ListState`、选区与焦点槽（跨越上游 10 页视图缓存上限），`TabStrip` 仅派发文档意图；
   - **单一关闭裁判**：轻浮层逻辑关闭立即释放输入，重模态根遮罩独占模态与关闭，父层退出同帧清理子浮层。
2. **上游 `mygo` 可重放锁版（ADR-10）**：
   - M16 第一步已将根模块与 `examples/m2-demo` 共同升级锁定至已核验上游提交 `v0.10.1-0.20261126131133-611bbf74402f`（原生提供 `SplitSecond`/`SplitLimits`/`SplitGap`、`Truncated()`、`Accordion` 禁用头跳过、Router `%2F` 保留等能力），**单独提交升级**并跑通旧消费者兼容夹具与性能基线，严禁无记录飘移。
3. **无框 Tonal 皮肤与单一时钟动效（ADR-06 ~ ADR-07）**：
   - 保持公开 Go API 兼容，升级默认无框 Tonal 表面层次并新增 `tokens.SurfaceStyle`（`SurfaceNeutral` 低色度干净表面），对不透明合成 sRGB 执行完整对比度矩阵门禁；
   - **每个自由度仅受一个时钟控制**（L1 `paintRamp` / L2 锚定 `ElementTransition` / L3 `presence` 模态宿 / L4 `Collapse` 与 `CollapsibleBase` 单通道 / L5 `RouterView` 独占过场），杜绝双重驱动与退场过冲。
4. **根包按需链接与输入语义复用（ADR-08 ~ ADR-09）**：
   - 仅依赖 `github.com/egoist/mygo/ui` 主包的新桌面骨架与表单组件统一落地根包 `md3e`，严禁包级 `init()` 与全局注册表；`dce_test.go` 最小 `Button` 的 `nm` 禁表须同步纳入新增壳、选择器、Toast、RouterView 与 TabStrip。

---

## 2. 完整桌面应用 6 域交互骨架与上游对齐矩阵

| 骨架域 | 解决的核心桌面问题 | 规划组件（根包 `md3e`） | 上游 `mygo/ui` 对齐原语 | 落地波次 |
| :--- | :--- | :--- | :--- | :---: |
| **A. 外壳与可收起侧栏** | 一体化窗口框架、极简折叠导航、溢出工具栏、底栏感知 | `AppShell`（与 `AdaptiveScaffold` 共享内核）、`WindowTitleBar`、`NavigationRail`（56–64dp 纯图标态 + 折叠钮 + Footer）、`NavigationSidebar`、`ActionToolbar`、`StatusBar` | `ui.Sidebar`/`TreeBase`、`ui.Toolbar`、`c.TitleBar()`、`c.SetZoom`、`c.Vibrancy` | **第一波 (M19)** |
| **B. 路由流转与多 Tab** | 多页面历史保活、共享元素飞跃、多文档并发编辑 | `RouterView`、`HistoryButtons`、`Link`、`TabStrip`（新建/关闭/中键/脏点/Pinned/溢出下拉/右键/拖拽重排/`OnDetach` 拖出事务） | `ui.Router`、`BackButton`/`ForwardButton`、`ui.Link`、`ui.TabsBase`、`ui.Drag`/`DragMissed`、`MatchKey` | **第一波 (M19)** |
| **C. 命令中枢与辅助浮层** | 键盘优先全局跳转、非阻塞检查器、通用气泡、页内查找替换 | `CommandPalette`（`Cmd/Ctrl+K`）、`Kbd`、`SideSheet`（Standard 内联可调宽 + Modal 自动降级）、`Popover`、`FindBar`（`Cmd/Ctrl+F`） | `ui.PopoverBase`、`ui.FindBar`、`ui.Split`+`SplitSecond`/`SplitLimits`、`ui.DialogBase`、`AttachedOrigin`/`Flip` | **第二波 (M21)** *(关闭规则与 Kbd 契约在 M18/M19 前置复用)* |
| **D. 表单与高频输入** | 设置页、配置弹窗、过滤搜索、多标签与专业数值录入 | `SearchField`/`SearchBar`（编辑/清除共用内核）、`Select[T]`、`Combobox`、`Autocomplete`、`TokenField`、`Collapsible`/`Accordion`、`Form`/`FormField`/`SettingsGroup`；`NumberInput`/`Stepper`、`EditableText`、`ColorWell`/`ColorPicker` | `ui.SearchField`、`ui.SelectBase`/`SelectBaseOpen`、`ui.ComboboxBase`、`ui.Autocomplete`、`ui.TokenField`、`ui.CollapsibleBase`/`AccordionBase`、`ui.Form`/`Field`/`Fieldset`、`ui.NumberInput`/`EditableText`/`ColorPicker` | **第一波 (M20) + 第三波 (M22)** |
| **E. 并发通知与确认弹窗** | 多通知角落堆叠、Undo 撤销、二次确认/输入弹窗 | `ToastStack` + `PostSnackbar` 适配器（保留 `SnackbarHost` FIFO 兼容）、`ConfirmDialog`、`PromptDialog` | `ui.ToastViewportBase`/`ui.ToastBase`（并发最多 3 条）、`ui.DialogBase` | **第二波 (M21)** |
| **F. 集合视图与拖拽操纵** | 万级卡片网格、泛型树形大纲表、进程内与系统文件拖放 | `GridView`、`OutlineTable[K]`、`DropZone`（拆分为类型化 `ui.Drop[T]` 与系统 `Element.DroppedFiles()`） | `ui.GridView`、`ui.OutlineTable`、`ui.Drag`/`Drop`/`DroppedFiles`/`ListState.Reorder` | **第三波 (M22)** |

---

## 3. 并行交付拓扑（依赖 DAG）

```mermaid
flowchart LR
    B["M16 锁版、全仓 Bug 清零、画板与基准"] --> V["M17 表面色阶与密度"]
    B --> M["M18 动效所有权与浮层寿命"]
    B --> R["M19 文档模型、Router 与拖放事务"]
    B --> F["M20 表单状态与输入语义"]
    V --> S["M19 壳与导航视觉验收"]
    M --> S
    R --> S
    V --> A["M20 表单外观与无障碍验收"]
    M --> A
    F --> A
    S --> C["M21 命令、检查器与并发通知"]
    A --> C
    B --> G["M22 集合原语适配"]
    G --> W["M22 Workbench、Gallery 与发布"]
    C --> W
```

---

## 4. Phase 3 分阶段里程碑规划（M16 – M22）

遵循 [RULE.md](../RULE.md) 的**单主题小步提交（One Concern, One Commit）**与全套预提交门禁。

---

### P0：锁版排雷、美学重塑与动效重构（治本提质）

#### M16 — 上游 `mygo` 锁版同步、基线建立与桌面缺陷清零（已完成）
> **目标**：先锁定上游可重放提交、补齐画板/关键帧/性能基准，并一次性修复图 3 及审阅发现的全部 P1/P2 桌面缺陷（改视觉之前先让地基干净无毒）。

- [x] **M16.1 上游 `github.com/egoist/mygo` 可重放锁版（独立提交）**
  - 已将根 `go.mod` 与 `examples/m2-demo/go.mod` 升级锁定至已核验上游提交 `v0.10.1-0.20261126131133-611bbf74402f`（独立提交 `760cbe7`），并补齐外部消费者编译夹具（`compat_m16_test.go`，校验既有公开签名与 `SplitButton` 返回值契约）；
  - 已在 `compat_m16_test.go` 复测锁版新能力（`SplitSecond`/`SplitLimits`/`SplitGap`、`Truncated()`、`AccordionBase` 跳过禁用头、`Router` 保留 `%2F` 路径段）并同步记录到 `docs/architecture.md`；
  - 已建立可重跑的基准基线任务（记录 `61ea5567ab14` → `611bbf74402f` 升级前后 `BenchmarkDashboardSteady`、`BenchmarkDataTable100K/{Steady,Scroll}`、`TestRetainedHeap` 与 `TestButtonDeadCodeElimination` 实测数值，并在 `examples/workbench/monitor_slice_test.go` 建立可复用 Monitor 切片夹具与 `BenchmarkMonitorSliceSteady`）。
- [x] **M16.2 已知显性 Bug 与全仓 P1/P2 缺陷清零（先红后绿回归单测）**
  - **已知 P0/P1**：
    - [textfield.go](../textfield.go#L321)：`!floated` 时每帧显式调用 `input.Placeholder("")` 清空持久化 `editor.placeholder` + 浮动期按 `labelT` 渐隐；无 `Label` 的 `Outlined` 移除顶部 `10 DIP` 预留；单行 `Filled` 通过固定 keyed 输入父组保持父链稳定防切 `Label`/`LeadingIcon` 丢选区/焦点/撤销；
    - [treeview.go](../treeview.go#L486)：改用 `reflect.Value.Comparable()` 修复含切片接口字段结构体 key 运行时 panic；新增可选 `TreeNode.SelectionID` 明确跨分支同名叶独立选中契约；
    - [datatable.go](../datatable.go#L566) & [virtuallist.go](../virtuallist.go#L227) & [examples/workbench/monitor.go](../examples/workbench/monitor.go#L534)：为外部 `*ui.ListState` 建立按字段基底记录与覆盖撤回机制（菜单/ItemKey/选区/HeaderCell 与自动 `CellsStyle` 换肤刷新），并将 `CellMenu`/`OnRowSubmit`/`OnSortChanged` 改为捕获 `c.Services()`；
    - [dialog.go](../dialog.go#L366)：`FullScreenDialog` 接入 `inExitingOverlay` 守卫并引入 `overlayChildTracker` 与 opener `ui.Handle` 焦点归还，父关闭同帧（含 `ReduceMotion`）清理子模态；
    - [media/lightbox.go](../media/lightbox.go#L103)：修正入退场弹簧语义颠倒（入场 `DefaultSpatial`、退场临界阻尼单调 `FastEffects`），并在 `items` 清空时结束会话并复位 `shown`/`zoom`/`pan`。
  - **高价值 P2 同步修复**：
    - `splitbutton.go`（`Menu=nil` 时清空 `*open` 与 `Expanded`）、`textfield.go`（`Error=false` 时静态 `ErrorMessage` 不占空白行）、`adaptive.go` & `navrail.go`（`ContentWidth` 与 `NavigationRail` 瞬时弹簧宽同源防提前换档）、`slider.go` & `media/scrubber.go`（修复不整除步长漏末个停靠点、窄窗与高缩放气泡双侧钳位）、`sheet.go`（隐藏 Modal Sheet 跳过每帧切片排序分配并保留 `*Detent` 钳位）。
- [x] **M16.3 视觉画板导出与动效关键帧测试基础设施（前置到 M17 之前）**
  - 已在 `examples/workbench/visual_board_test.go` 新增按环境变量（`MD3E_EXPORT_BOARD=1` / `MD3E_EXPORT_BOARD_DIR`）触发的无头 `ui.Tester` 视觉状态画板导出工具（默认输出至临时目录，绝不污染仓库），覆盖 Compact (`520`) / Medium (`760`) / Expanded (`1280`) 三档宽度及 Dark / Light / HighContrast；
  - 已在 `keyframe_test.go` 实现 `§12.4` 关键帧测试辅助（采样 `t = 0, D/4, D/2, 3D/4, D` 校验 `±2` 码值合成 alpha、`±1px` 包围盒、`O`/`I`/`S` 四分点、弹簧过冲上界、纯 Hover 零树重建、`ReduceMotion` 零残留帧与 `Router` 中途取消边界）。

---

#### M17 — 桌面优先 MD3E 视觉语言重塑（无框 Tonal 美学升级，已完成）
> **目标**：按 `docs/md3e-spec.md §12.1–12.2` 精确数值配方完成去框与色阶重校准，通过全色板合成对比度矩阵门禁。

- [x] **M17.1 `tokens.SurfaceStyle` 与表面/反射基础能力（`tokens` + `theme.go` + `surface.go`，提交 `4252d75`）**
  - 已新增 `tokens.SurfaceStyle`（`SurfaceTonal=0` 零值兼容、`SurfaceNeutral` 在非 `Monochrome` 下将 `N` 压至 `min(Cn,2)`、`NV` 压至 `min(Cnv,3)`），贯通 `ThemeOptions`、`DynamicSchemeOptions`、provenance、`schemeCacheKey`、`WithPreferences` 高对比重建、`LerpTheme`、`AnimatedThemeScope` 与 Workbench `themeSignature`；
  - 已落地暗色 E2/E3 浮层顶部内侧 `2 DIP` 柔微反射 `α(y)=0.035·max(0,1−y/2)²` 及导出原语 `md3e.PaintTopSpecular`（亮色与高对比度严格置零、Ghost-Draw 安全），并建立 `tokens/contrast_matrix_test.go` 与 `contrast_matrix_test.go` 覆盖 7 组种子 × 7 变体 × 双 `SurfaceStyle` × 明暗 × 三档对比 × Hover/Press 态层叠加 × `LerpTheme` (`0/0.25/0.5/0.75/1`) 的不透明合成 sRGB 对比度发布测试矩阵与量化后求解闭环。
- [x] **M17.2 全库默认去框与控件色阶重校准（提交 `ab2ea8e` & `a83c871`）**
  - 已完成根包 `Card`（Elevated/Filled 默认 `Low/20`、Outlined `Surface/16`）、`charts.MetricCard`（`Low/20/E0`，`Hairline` nil 默认 `false`，内嵌 `AreaSparkline` 默认 `FillTopAlpha=0.10`）、`docview.CodeBlock` / `Markdown`（`Container/12/E0`，`Hairline` nil 默认 `false`）、`FAB`、`Dialog`、`Menu`、`Sheet`、`SplitButton`、`FloatingToolbar`（`ToolbarStandard` `Low/E1`）、`NavigationRail`、`NavigationDrawer`、`NavigationBar`、`RichTooltip`、`DatePicker`、`TimePicker`、`List`、`DataTable`（默认 `ShapeLarge 16`）、`Pagination`、`Button`/`Chip`/`AppBar`/`Carousel`/`Banner` 默认移除非必要 1px 隐式描边，严格保留显式 `Hairline`/`Outlined` 并在 `ContrastHigh` 下统一升级有效边界为 `1.5 DIP` `Outline`；
  - 已合并统一 `PillTabs` / `SegmentedTabs` 色槽解析（暗槽 `SurfaceContainerLowest`、亮槽 `SurfaceContainer`，移除槽与胶囊双描边与阴影，`PillTabsTonePrimary` 使用 `Primary`/`OnPrimary`，`PillTabsToneSurface` 暗 `High`/亮 `Lowest` 并在胶囊/槽对比度 `< 3:1` 时渲染紧凑勾选标识）；
  - 已修复 `Switch` 在 `Monochrome` 模式下选中勾撞色不可见缺陷（`< 3:1` 回退 `Primary`），并统一 `Tag`/`StatusPill` 复用主题语义色与暗色高对比 `ToneNeutral` `SurfaceContainerHigh` 全态层 `>= 7:1`。
- [x] **M17.3 Golden 基线与亮/暗/高对比画板验收**
  - 既有 6 组纯几何 `testdata/*.png` 零漂移全绿通过，`TestButtonDeadCodeElimination`（Linux/amd64 Go 1.27.4：Button 14,025,413 B，Gallery 18,554,134 B）与 `TestLegacyConsumerCompatibilityFixture` 全绿；
  - 已在 `examples/workbench/main.go` 贯通 `SurfaceStyle` 偏好切换并扩展 `visual_board_test.go` 覆盖 Compact(`520`)/Medium(`760`)/Expanded(`1280`) × Dark/Light/HighContrast/`SurfaceNeutral` 共 7 张无头画板，完成改前/改后人工逐张视觉对比验收与文档同步。

---

#### M18 — 全组件 Motion Choreography（动效编排）深度重构（已完成）
> **目标**：落地单一时钟所有权与私有助手（`paintRamp` / `presence` / `anchoredTransition` / `staggerDelay`），按 `§12.3` L1–L5 参数表补齐全库进退场并通过关键帧测试。

- [x] **M18.1 L1 状态层与私有助手底座（`choreography.go` + `ripple.go` + `surface.go`，提交 `59bb5f1`）**
  - 新增零 `init()`、零全局表的 [choreography.go](../choreography.go)，落地标准 `O`/`I`/`S` 三次贝塞尔曲线、`paintRamp`（`140ms O` 进入 / `180ms O` 离开，中途反转按剩余幅度比例 `[16ms, baseDur]` 缩放时长）、`presence`+`epoch`+`overlayHostKey`+触发器焦点立即归还、`anchoredTransition`/`anchoredAboveTransition`、`staggerDelay`（`min(20ms×ordinal, 120ms)`）与 `l3ExitAnimation`（`160ms I`）；
  - 全库态层与悬停微交互（`ripple.go`、`surface.go`、`virtuallist.go`、`card.go`、`checkbox.go`/`radio.go`/`switch.go`/`slider.go`/`textfield.go`/`tiles.go`/`appbar.go`/`adaptive.go`/`shell.go`/`datepicker.go`/`treeview.go`）迁离指数 `exp(-28t)` 改用 `paintRamp` + 自适应 `paintFrameStep`（120Hz 节拍、`Move` 零多余重建），Ripple 升级为 `220ms O` 扩散 + `120ms I` 释放，通过 L1 四分点、20 钮连扫 0 次 view build 与离屏零帧回归测试。
- [x] **M18.2 L2 锚定轻浮层与 L3 重模态完整 Enter + Exit 编排（提交 `cf5ecb1` & `39890e6`）**
  - **L2（`cf5ecb1`）**：`PlainTooltip`、`RichTooltip`、`Menu`（`DropdownMenu`/`MenuButton`/`ContextMenu`/多级子菜单与 `Breadcrumb` 溢出菜单）及 `SplitButton` 统一接入 `AttachedOrigin()` + `180ms O` / `130ms I`（`Flip` 边缘镜像），并在打开态注册 `registerChildOverlayOpen` 守住模态内首次 `Escape` 仅关子菜单的单一关闭裁判规则；
  - **L3（`39890e6`）**：`AlertDialog`、`FullScreenDialog`、`ModalBottomSheet`、`ModalNavigationDrawer`、`DatePickerModal`、`FABMenu` 统一迁入共享 `presence` 模态宿主（`DefaultSpatial` 入场 + `DefaultEffects` 遮罩 + **`160ms I` 单调退场**，彻底消除 `DialogBase` 父子同撤丢退场与退场过冲），逻辑关闭同帧撤 `Modal`、隔离 A11y、清理子浮层并立即归还触发器焦点，移除 `ReduceMotion` 多余 `c.Invalidate()`；`media.ImageLightbox` 同步升级 `DefaultSpatial`/`DefaultEffects` 分离入场 + `160ms I` 退场 + `epoch` 防重开错杀；内联 `NavigationDrawer` 接入 `160ms I` 收起与焦点撤离，受控 `Banner`（`Open != nil`）与 `StandardBottomSheet`（`Modal: false`）落地真实布局高度 `ClipY().Height(progress * H)` 平滑收拢。
- [x] **M18.3 L4 结构折叠、L5 页面过渡升级与关键帧全量验收（提交 `7932a1a`，基线补齐 `aa8eee6`）**
  - **L4**：`TreeView` 分支接入 `200ms S` / `180ms I`（`Collapse: true, Opacity: 1`）与槽位锁步平移、收起前将子树焦点安全归还父行并消除折叠分支多余行距；`NavigationRail` 对 `DefaultSpatial` 宽度施加 `[80, availW]` 钳位；非虚拟化 `List` 行挂载单一时钟 `Position+Height` 过渡（禁止 `Colors`/`Width` 双驱，虚拟表/列表保持零批量 Exit）；
  - **L5**：`PageTransition` 的 `TransitionFadeThrough` 升级为顺序两段式（`90ms I` 旧页退尽 → `180ms O` `Scale 0.98→1` 新页入场，`AfterExits: true` 彻底消除叠字），`SharedAxisX`/`Y` 调整为 `24 DIP` + `120ms I` 退场（`ExitDelay: -1`），并在过渡期内支持动态开启 `ReduceMotion` 当帧撤清幽灵；
  - **全量验证**：`keyframe_test.go` 与 `media/image_test.go` 补齐 L1–L5 四分点、半途反向、贴底上翻、重开 `epoch`、逻辑关闭即刻穿透与主题/系统/中途切换 `ReduceMotion` 三态回归；同步补齐 Windows 进度条默认 Golden 基线与含空格路径 DCE 测试（`aa8eee6`），全仓 13 包、6 组 Golden 零漂移、DCE（Windows Go 1.27.3 Button `14.62 MB`）、RetainedHeap（`505 KB`）、Compat 及四平台交叉编译全绿。

---

### P0：完整桌面应用交互骨架 — 第一波（主干框架 + 核心表单）

#### M19 — 一体化外壳、可收起侧栏、路由跳转与多 Tab 工作区（已完成）
> **目标**：以“A 文档输入草稿 + 滚至第 800 行 → 切 B → 关 B → 回 A 无损恢复”为核心验收用例，交付完整桌面导航与多文档主干。

- [x] **M19.1 一体化 `AppShell`、双态可收起侧栏、`ActionToolbar` 与 `StatusBar`（提交 `54a742b` & `5ce7a52`）**
  - 已在 [appshell.go](../appshell.go) 与 [adaptive.go](../adaptive.go) 抽取基于 `ui.Grid` 的共享私有布局内核 `buildShellLayoutCore`，支撑 `AppShell`（`TopBarAcross` / `SidebarToTop`、`Zoom` 单次安全写入 `c.SetZoom`、`c.Vibrancy()` 透明透出与不透明回退）与 `AdaptiveScaffold` 共享稳定 `Content` 父链；同步在 [shell.go](../shell.go) 感知 `SidebarToTop` 物理安全区扣减；
  - 已升级 [navrail.go](../navrail.go)（新增 `IconOnlyWidth` 56–64 DIP 极简纯图标态 + 自动 `PlainTooltip`、`ShowToggle` 内置折叠钮、`Footer` 槽位，保留 80 DIP 零值兼容）；
  - 已新增 [navsidebar.go](../navsidebar.go)（基于 `ui.TreeBase` 展开树支持 `IconDraw`、`NavGroup.Open` L4 折叠、首字母定位与 `ContextMenu`；收起复用 56–64 DIP 图标 Rail；`AppShell` `WindowCompact` 下投影为底部导航栏 + `More` 溢出菜单，单帧唯一可操作投影且按稳定 `NavItem.ID` 转移焦点）；
  - 已新增 [actiontoolbar.go](../actiontoolbar.go)（桥接 `ui.Toolbar` 具名按钮、roving focus 与自动溢出菜单）与 [statusbar.go](../statusbar.go)（`RoleRegion` 承载离散 `RoleStatus` 播报）。
- [x] **M19.2 路由桥接与历史导航（对齐上游 `ui.Router`，提交 `a751cce`）**
  - 已新增 [routerview.go](../routerview.go)：`RouterView` 直接桥接 `r.View`（绝不叠包 `PageTransition`，透传 `TransitionMatch` 与嵌套 `Route.View`，保存/还原临时 `Transition`/`Animation` 覆盖并在 `ReduceMotion` 下强制 `TransitionNone`，防同 `Router` 并发重入挂载）；`HistoryButtons` 桥接 `ui.BackButton`/`ForwardButton` 与 15 项右键历史菜单及 RTL 镜像；`Link` 桥接 `ui.Link` 并明确 wasm 首 `Router` 与每文档独立历史所有权。
- [x] **M19.3 桌面多文档标签页（`TabStrip`，提交 `b299603`）**
  - 已实现 [tabstrip.go](../tabstrip.go)（`DocumentTab{ID, Title, Icon, Dirty, Pinned}`）：稳定 string ID 双向映射 `ui.TabsBase` 索引、Pinned 前缀固定分区、独立关闭钮与 `Dirty` 标识、`HandleInput` `Button=2` 中键 4 DIP 阈值校验、右键快照批量关闭与固定菜单、超宽横向自动滚动 + 固定「全部文档」溢出菜单与新建钮、同分区 `ui.Drag`/`ui.Drop` 重排及 `DragMissed` 越窗 `OnDetach`（窗内空白与 `Escape` 取消安全无误触），并通过 [tabstrip_test.go](../tabstrip_test.go) 完成 A 文档草稿/选区/第 800 行滚动 → 切 B（超 10 页历史、脏取消、确认关闭）→ 回 A 无损恢复端到端验收；扩展 [dce_test.go](../dce_test.go) 禁表覆盖全部 M19 新组件，导出并核验 5 张 M19 无头亮/暗/高对比视觉画板。

---

#### M20 — 核心表单与上游高频输入控件对齐（已完成）
> **目标**：按严格文本所有权与事务草稿语义，对齐上游 `mygo/ui` 搜索、选择、补全、折叠与表单体系。

- [x] **M20.1 `SearchField` & `SearchBar`**（共用编辑与清除语义，导航外观沿用 `SearchAppBar`，提交 `47627e1`）
  - MD3 胶囊搜索栏：有建议时首次 Escape 收建议、二次清空；每帧全量写入占位符防残留；`OnSubmit` 与候选确认互斥派发。
- [x] **M20.2 严格分离的选择与补全族**（提交 `032f4b4` & `5195ae5`）
  - `Select[T comparable]`（基于 `SelectBase` / `SelectBaseOpen`，分组标题不占索引、焦点限定 Unicode 首字母循环高亮、`Enter`/`Space` 提交、禁用跳过、L2 弹窗）；
  - `Combobox`（严格受限选择：草稿 `query` 与已提交 `*string` 严格分离，0 匹配显示“No matches”并保留单条读屏播报，失焦回滚至合法值）；
  - `Autocomplete`（基于 `TextInputBase` + `PopoverBase`：自由文本回车保留/提交、与 `Down/Up`+`Enter` 选词明确解耦、IME 组合键透传）；
  - `TokenField`（基于 `ui.TokenField`：清零内建描边并重绘 MD3E 底框、`slices.Clone` 独立切片快照回调仅在 `*values` 变化时触发、可选 `Query` 绑定、回车/逗号生成 Chip、空查询 Backspace 删除与去重）。
- [x] **M20.3 折叠面板与结构化表单**（提交 `a155f84` & `167e443`）
  - `Collapsible` & `Accordion`（默认复用 `CollapsibleBase`/`AccordionBase` 单一 200ms `Progress()` 通道与键盘导航，主题级 `ReduceMotion` 自动切换静态 `RoleDisclosure` 零挂起帧分支；折叠焦点安全撤离、关闭期间 `AccessHidden(true)`/`IgnoreInput(true)`、`SingleOpen` 打开边沿排他与多 `true` 首项钳位、RTL 箭头镜像）；
  - `Form` / `FormField` / `SettingsGroup`（`>=600` DIP 使用 `ui.Form` 跨组右对齐标签列，`<600` DIP 同键切换单列堆叠并保持单编辑器聚焦与 IME/选区不丢失；`inFormFieldScope` 接入 `textfield.go`/`search.go`/`select.go`/`combobox.go`，A11y `Invalid`/描述/错误清除与 `ReadOnly`→可写恢复完整验证；支持 `Dirty`/`CanSubmit`/`OnSubmit`/`OnDiscard` 事务提交条）。

---

### P1：完整桌面应用交互骨架 — 第二波 & 第三波 + 旗舰标杆收官

#### M21 — 命令中枢、辅助浮层与并发通知闭环（已完成）
> **目标**：补齐键盘优先全局命令、可调宽自适应侧滑检查器、页内查找替换与多通知堆叠。

- [x] **M21.1 `Popover` 与 `SideSheet`**（提交 `f0e77ce` & `c0c2098`）
  - `Popover`（桥接 `ui.PopoverBase`，固定零尺寸宿主与每实例 `overlayHostKey`、可选 `Placement` 锚点连接、`AttachedOrigin`+`Flip` 与 L2 `180ms O / 130ms I` 进退场、全局所有权传播放大嵌套 `AlertDialog -> Popover -> Select` 的同帧/逐层 Escape 收起与焦点安全归还）；
  - `SideSheet`（`SideSheetStandard` 复用锁版上游 `ui.Split` + `SplitSecond()` + `SplitGap(4)` + `SplitReset(320)` + `SplitLimits()` 与统一 `drawSplitDragHandle(gap)` 占真实宽度，闭态绝不挂载 `ui.Split` 以防拦截光标与 Tab；空间不足 `ContentMin + 4 + MinWidth` 或 `600 DIP` 自动降级为 `SideSheetModal` 且保留用户 `*Width`、正文滚动/选择状态，并在关闭及切换时恢复 `DataTable` / `VirtualList` / `TextField` 焦点）。
- [x] **M21.2 `CommandPalette`、`Kbd` 与 `FindBar`**（提交 `1252d45` & `e630e06`）
  - `Kbd` / `FormatKeyChord`（按平台输出 Darwin `⌘`/`⌥`/`⇧`/`⌃`/`↩`/`⎋`/`⌫`/`⌦`/`⇥` 或通用 `Ctrl`/`Alt`/`Shift`/`Win`/`Super` 与完整读屏名，`MenuItem`/`SearchOptions`/`PlainTooltipOptions` 通过兼容字段 `ShortcutChord` 共用展示且绝不重复注册热键）；
  - `CommandPalette`（`Cmd/Ctrl+K`：每窗口 `ui.Local` 零全局状态、L3 模态、多级 `Children` 命令树深入/Escape 逐级退栈恢复上一级查询与选中项、Prefix > Contiguity > Recent > ID 四级稳定排序、`unicode.ToLower` 1:1 rune 级 `ui.RichText` 高亮、禁用与禁用父组拦截、先关层与 `Recent`/`OnRun` 记账后单次触发 `Run`）；
  - `FindBar`（孤立宿主桥接 `ui.FindBar`，闭态零挂载免争 `Cmd+G`/`F3`，打开自动聚焦全选与关闭即时还焦；外部 `CaseSensitive` (`Aa`)、`Regex` (`.*`) 与紧凑 `Replacement` 行，`regexp.Compile` 非法模式清零命中、`RoleAlert` 告警并禁用替换，`Enter`/`Cmd+Ctrl+Enter` 单发/全量替换支持单一原子撤销）。
- [x] **M21.3 并发通知堆叠与确认弹窗**（提交 `2fc4778`）
  - 新增 `ToastStack`（桥接 `ui.ToastViewportBase`/`ToastBase`，最多并发 3 条与溢出排队、逻辑 RTL 镜像 vs 显式物理 Corner 锁定、Hover/FocusWithin 暂停、隐藏/后台倒计时、同 ID 替换、空域点击穿透、与模态/编辑器不抢焦共存、180ms O / 130ms I 动效与语义高对比配色）与 `PostSnackbar` 适配器（完整保留既有 `SnackbarHost` FIFO 行为）；
  - 重构 `dialog.go` 共享 `buildAlertDialogOn` 引擎并新增 `ConfirmDialog`（默认 `"Confirm"`/`"Cancel"`、可选 `Destructive` 危险色主按钮）与 `PromptDialog`（`ui.Local` 隔离草稿、Validate 失败阻止关闭并高亮错误、Cancel/Escape/Scrim 不改写原 `*value`、Enter 与 Confirm 校验提交）。

---

#### M22 — 第三波集合与专业输入、旗舰 `workbench` 重塑与发布终验
> **目标**：补齐虚拟网格/树表/专业输入与双轨拖放，重构旗舰工作台正面超越参考质感，并达成性能、DCE 与四平台发布门禁。

- [x] **M22.1 第三波上游原语适配**
  - `GridView`（桥接 `ui.GridView`：`*ui.GridState` 万级虚拟化卡片网格、二维键盘导航与多选）；
  - `OutlineTable[K]`（直接桥接泛型 `ui.OutlineTable` + `*ui.OutlineState[K]` 多列树形大纲表）；
  - `NumberInput` / `Stepper`（`*float64` 范围步进与等宽数字）、`EditableText`（双击就地重命名）、`ColorWell` / `ColorPicker`（复用上游 HSVA/Hex `ui.ColorPicker` + 5 档 `tokens` 派生样块与 L2 `Popover`，自研 HCT 2D 编辑器延期）；
  - `DropZone`（显式区分进程内类型化 `ui.Drop[T]` 与操作系统 `Element.DroppedFiles()`，配统一拖拽态层与 `PaintDropInsertionLine` 插入线）。
- [x] **M22.2 旗舰 `examples/workbench` 彻底重塑 & `examples/gallery` 升级**
  - 按 `phase3-architecture-review.md §3.3` 样板重构 `examples/workbench`：默认 `Nebula + TonalSpot + SurfaceNeutral`、极简 40 DIP 顶栏（历史/Tab/Search/Cmd+K/Pin）、56 DIP 纯图标可收起侧栏、`StatusBar`、移除全部显式 `Hairline`、干净 Bento 网格（主卡聚焦单一主动作 + 控制行整合 + 清理重复徽章与截断副标），串联 `TabStrip` 多工作区、`RouterView` 页面/详情跳转、`SideSheet` 连接行检查器、`Cmd+K` `CommandPalette`、`FindBar`、`Select`/`Autocomplete`/`TokenField`/`Form` 设置页与 `ToastStack` 撤销闭环（8 张 M22 亮/暗/高对比视觉画板复核通过）；
  - 升级 `examples/gallery`：新增「Desktop Shell & Workspace」（`/workspace`）与「Motion Choreography Lab」（`/motion`，含 O/I/S 曲线与 L1–L5 实验台），通过 `1360x900` / `960x640` 真实视口滚动、RTL 与 `ReduceMotion` 验收。
- [x] **M22.3 性能攻坚、DCE 禁表扩展与全平台终验**
  - 完成稳态 build/draw 专项优化（`theme.go` 无锁 `weak.Pointer` 快缓存、`datatable.go`/`outlinetable.go` 表样式与表头闭包复用、`ripple.go`/`surface.go` 闭包与绘制状态压缩、`monitor_data.go` 过滤签名复用）：Linux/amd64 Go 1.27.4 5 轮中位数 `BenchmarkDashboardSteady` 降至 **`160.2 µs/op` · `2,264 B/op`（-71.6% vs M22 前）**（显著优于 `< 500 µs` 目标），`DataTable100K/Steady` 分配腰斩 `-52.1%` 至 `3,304 B/op`（`317.9 µs/op`，`OutlineTable` `306.3 µs/op`，`GridView100K` `312.3 µs/op`；剩余耗时集中于上游 `ui.table` 与 Pango 布局），并新增 `TestWarmedDrawZeroAllocations` 与 `GridView`/`OutlineTable` 基准；
  - 扩展 `dce_test.go` 最小 `Button` 的 `go tool nm` 禁表至全部 Phase 3（M19–M22）组件（Button `14.07 MB <= 14.1 MB`、Gallery `20.68 MB <= 21.0 MB`，零禁表符号；5 个子包 DCE 全绿）；
  - 根模块与 `examples/m2-demo` 全量通过 `CGO_ENABLED=0` 构建、`go vet`、`go tool mygo vet`、`go test -count=1 ./...`、Golden 与四平台（`linux/amd64`、`windows/amd64`、`darwin/arm64`、`js/wasm`）交叉编译（原生 GUI/浏览器桌面交互边界已在 `phase3-architecture-review.md §7` 明确登记）。

---

## 5. Phase 3 量化验收门禁、实测性能对比与明确不做

### 实测本机性能对照（Linux/amd64 · Go 1.27.4 · `CGO_ENABLED=0` · 5 轮中位数）

> 数据来源于 `phase3-architecture-review.md §7` 与 `bench_test.go`（`BenchmarkDashboardSteady`、`BenchmarkDataTable100K/{Steady,Scroll}`、`BenchmarkGridView100K/{Steady,Scroll}`、`BenchmarkOutlineTable/{Steady,Scroll}`、`BenchmarkMonitorSliceSteady` 及 640×420 预热 `TestRetainedHeap`）：

| 基准项 | M16 锁版 (`611bbf74402f`) | M22.3 优化后 | 验收结论 |
| :--- | :---: | :---: | :--- |
| `DashboardSteady` | `1.099 ms` · `8,352 B` · `101 allocs/op` | **`160.2 µs`** · `2,264 B` · `53 allocs/op` | **达标**（`< 500 µs`，分配 `-71.6%` vs `7,984 B`） |
| `DataTable100K/Steady` | `0.430 ms` · `8,008 B` · `184 allocs/op` | `317.9 µs` · `3,304 B` · `111 allocs/op` | **分配 `-52.1%`**（~90% 剩余成本在上游 `ui.table`/Pango） |
| `DataTable100K/Scroll` | `0.845 ms` · `11,176 B` · `259 allocs/op` | `863.7 µs` · `6,017 B` · `187 allocs/op` | **滚动分配 `-37%~-43%`**（专项连续滚动基线） |
| `GridView100K/Steady` & `OutlineTable/Steady` | —（M22 新增） | `312.3 µs` (`3,080 B`) / `306.3 µs` (`3,792 B`) | M22 万级集合稳态建档（`Scroll` 638.6 / 935.1 µs） |
| `MonitorSliceSteady` | — | `901.4 µs` · `7,480 B` · `245 allocs/op` | 分配 `-33.5%`（vs `11,240 B`） |
| `TestRetainedHeap` 增量 | `377,472 B` | `649,248 B`（弱引用回收 `0->0`） | **达标**（远低于 `< 5,000,000 B`） |
| `Button` / `Gallery` 体积 | `14.01 MB` / `18.49 MB` | `14.07 MB` / `20.68 MB` | **零禁表符号**（Gallery 含 `/workspace` + `/motion` 实验室） |

### 四条发布硬门禁
1. **视觉与对比度门禁**：M17 通过全种子/变体/明暗/对比度不透明合成 sRGB 对比度矩阵测试；M17、M19、M22 产出亮/暗/高对比无头视觉画板人工复核通过（零残留提交）。
2. **动效与关键帧门禁**：全库浮层与面板 100% 具备单时钟 Enter + Exit；关键帧测试校验曲线四分点、无退场过冲、纯 Hover 零树重建、逻辑关闭瞬间退出交互与 A11y 树、`ReduceMotion` 零残留帧。
3. **Zero-Bloat DCE 门禁**：最小 `Button` 二进制 `nm` 禁表覆盖全部 Phase 3 新组件与原有重型子包，严禁包级 `init()` 与全局注册表。
4. **跨平台与原生交互门禁**：四平台编译全绿；原生后端专项实跑验收系统标题栏按钮、IME 组合、中键关闭、剪贴板、跨窗文件拖入、分数缩放与浏览器后退。

### 明确不做（Non-Goals）
1. **不做通用 IDE 树状停靠分屏引擎（Docking Manager）与跨进程 Tab 转移**。
2. **不自研重型底层引擎与自研 HCT 2D 取色编辑面**：路由、虚拟网格/大纲表、取色面板、拖放传输与音视频/Markdown/代码编辑均薄封装上游 `github.com/egoist/mygo`。
3. **不对虚拟化万级列表行做批量离场 Exit 动画**（避免滚离视口与过滤 100K 行引发幽灵风暴）。
4. **不强绑单一主题色或产品形态、不引入 cgo 或第三方 Go 依赖**。

---

## 附录：Phase 2（M9 – M15）已完成归档

> 以下为 Phase 2（`v0.1.0` → M15.3）已全部完成交付的历史里程碑留档，供追溯参考：

- [x] **M9 — 桌面美学地基、密度系统与 Adaptive 布局外壳**：`tokens.Density`（Comfortable/Desktop/Compact）、`Theme.MonoFont`、`TabularNums`、`Surface`/`Card` 渐变与 `Backdrop`、`WindowTitleBar`、`WindowSizeClass`、`ContentSizeClassOf`、`AdaptiveScaffold`、`ListDetailPane`、`SupportingPane`、`BentoGrid`。
- [x] **M10 — Expressive 异形交互、高频微组件与零膨胀图标库**：`ShapeButton`、`MorphIconButton`、`IconBadge`、`PillTabs`、`SegmentedTabs`、`Tag`、`StatusPill`、`SwitchCard`、`ActionTile`、`Avatar`、`Skeleton`、`EmptyState`、`Banner`、`symbols/`（252 个单图标级 DCE 圆角矢量符号）。
- [x] **M11 — 大数据虚拟化与层级导航组件**：`VirtualList`、`DataTable`、`TreeView`、`Breadcrumb`、`Pagination`。
- [x] **M12 — 媒体、图片与动态取色子包**：`tokens/extract.go`（`QuantizerCelebi` + Material `Score`）、根包 `md3e.Image`、`media.NetImage`、`media.ImageLightbox`、`media.VideoPlayer`、`media.AudioPlayerCard`、`media.MiniPlayer` 及 DCE 测试。
- [x] **M13 — 文档、Markdown 与代码视图子包**：`docview.Markdown`/`MarkdownStream`、`docview.CodeBlock`、`docview.Callout`、`docview.State`/`Outline`、`codeview` 编辑器与 Diff 主题桥及 DCE 测试。
- [x] **M14 — 实时与统计图表子包（`charts/`）**：`RingBuffer`、`AreaSparkline`（0 allocs/op）、`StackedProgress`、`MetricCard`、`SeriesColor`/`SeriesPalette`、`LineChart`、`BarChart`、`DonutChart` 及 DCE 测试。
- [x] **M15 — 零分配性能治理、自动化基准与多场景旗舰 Demo**：`shape.RoundedPolygon.WriteTo`/`ClipShapeTo` 零分配复用、离屏 `p.Visible()` 零帧、`bench_test.go`（Linux/amd64 Go 1.27.4 实测常驻堆中位数 467,696 B，Button 最小体积 13.85 MB，Gallery 18.39 MB）、`examples/workbench`（M15.3.a Monitor + M15.3.b Media + M15.3.c Docs）。
