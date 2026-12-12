# 架构设计规范（Architecture Guide）

本文档定义了 `mygo-md3e` 的包分层、模块依赖边界、统一组件 API 范式与内部复用基础设施。

---

## 1. 模块与目录布局

Go 模块路径：`github.com/imicola/mygo-md3e`（根模块与 `examples/m2-demo` 共同锁定上游 `github.com/egoist/mygo v0.10.1-0.20261126131133-611bbf74402f` 与 `tool github.com/egoist/mygo/cmd/mygo`；生命周期静态检查命令为不带路径参数的 `go tool mygo vet`）。

> **M16 已验证锁版能力（`v0.10.1-0.20261126131133-611bbf74402f`）**：由 [compat_m16_test.go](../compat_m16_test.go) 与 [keyframe_test.go](../keyframe_test.go) 持续回归守护，涵盖 `Element.SplitSecond()` / `SplitLimits` / `SplitGap`（支撑尾侧可调宽检查器）、`Element.Truncated()`（前一帧文本省略检测）、`AccordionBase` 方向键自动跳过禁用头、`Router` 保留路径段内 `%2F`（`/docs/a%2Fb` → `Param("id") == "a/b"`），以及可重跑的基准与无头视觉画板导出任务（`examples/workbench/monitor_slice_test.go`、`examples/workbench/visual_board_test.go`）。

```text
.
├── RULE.md                 # Agent 提交规范与门禁铁律
├── AGENTS.md               # MyGo 技术约束与避坑指南
├── doc.go                  # 根包概览与版本声明
├── docs/
│   ├── architecture.md     # 本文件：架构与 API 设计范式
│   ├── md3e-spec.md        # MD3E 精确设计令牌与组件行为规格
│   ├── ROADMAP.md          # Phase 3 演进路线图（M16–M22）与 Phase 2（M9–M15）已完成归档
│   └── phase3-architecture-review.md # Phase 3 深度架构审阅、ADR-01..10、数值精校与五大骨架 API 蓝图
├── go.mod / go.sum
├── tokens/                 # M1/M9/M12: 纯 Go MD3E 设计令牌、HCT 色彩与封面取色引擎（无 UI 状态依赖）
│   ├── hct.go              # sRGB/XYZ/Lab/CAM16/HCT 转换、对比度计算
│   ├── palette.go          # TonalPalette & CorePalette
│   ├── scheme.go           # DynamicScheme (TonalSpot/Expressive/Vibrant/...)、SurfaceStyle (Tonal/Neutral)、量化 sRGB 对比度闭环与 45+ ColorRoles
│   ├── contrast_matrix_test.go # M17.1: 7 种子×7 变体×2 表面风格×明暗×3 对比度×态层 sRGB 对比度发布矩阵
│   ├── extract.go          # M12: QuantizerCelebi（Wu+WSMeans）与 Material Score 动态封面取色（上限 16,384 样本）
│   ├── size.go             # XS..XL 尺寸档位（SizeTier / SizeSpec）
│   ├── density.go          # M9: Comfortable / Desktop / Compact 三档密度规格与 ButtonSpec
│   ├── shape.go            # CornerRadius / ShapeScale tokens
│   ├── type.go             # TypographyScale（含 Emphasized 强调样式）
│   └── elevation.go        # Elevation Level 0..5 阴影与表面色调混合参数
├── motion/                 # M2: MD3E Spring 物理动效系统（封装 ui.SpringOptions）
│   └── motion.go           # Expressive / Standard Scheme、Spatial / Effects 12 预设
├── shape/                  # M2: MD3E 35 种几何形状与双射 Cubic Bézier Morph 引擎
│   ├── polygon.go          # RoundedPolygon 构建、CornerRounding、Cubic 序列归一化
│   ├── catalog.go          # 35 种 MD3E 形状定义（Circle, Sunny, Cookie4..12, Heart...）
│   ├── morph.go            # Morph(from, to) 特征对齐插值与 *ui.Path 渲染输出
│   └── draw.go             # ui.Painter 辅助绘制/裁切与角落有机装饰底纹原语（DrawShape、DrawCornerDecoration）
├── symbols/                # M10: 零膨胀 252 个 24×24 圆角矢量符号子包（独立无环，单图标级 DCE）
│   ├── symbols.go          # Symbol、Custom、CustomEvenOdd、Path、Draw（兼容 md3e.IconDraw）、Stroke
│   ├── navigation.go       # 导航、方向与窗口/布局控制符号（38）
│   ├── actions.go          # 常用操作、CRUD 与筛选符号（44）
│   ├── media.go            # 音视频播放、相机与媒体控制符号（35）
│   ├── editor.go           # 文本编辑、Markdown、表格与排版符号（32）
│   ├── files.go            # 文件、目录、邮件与云存储符号（28）
│   ├── system.go           # 系统、网络、安全、硬件与时间符号（43）
│   └── status.go           # 状态、告警、人员、图表与徽章符号（32）
├── internal/
│   └── mdicon/             # M3: 内置无外部依赖矢量路径/图标（Check, Close, Chevron, Search...）
├── theme.go                # M3/M9/M17: md3e.Theme（含 Density/MonoFont/SurfaceStyle）、ThemeFromSeed/ThemeFromColorScheme、ThemeScope、AnimatedThemeScope、LerpTheme 与 ui.Theme 桥接
├── surface.go              # M3/M9/M17: 无框 Tonal Surface、Elevation 阴影、暗色 E2/E3 顶部反射 (PaintTopSpecular)、高对比 1.5 DIP 边界与 Backdrop
├── typography.go           # M3/M9: Text、TextWith、BodyText/LabelText/TitleText/HeadlineText/DisplayText、TabularNums、ApplyTypeStyle 与 TypeStyleOf 排版辅助
├── choreography.go         # M18: 零 init() 动效编排底座（O/I/S 曲线、paintRamp、presence+epoch 模态宿主、anchoredTransition、staggerDelay）
├── indicator.go            # Expressive 双向弹性蠕动指示器状态原语（ElasticIndicatorMotion 可调配置：默认 Leading DefaultSpatial / Trailing SlowSpatial ~200-350ms + RTL 对称互换 + Ghost Draw 安全）
├── window_scope.go         # 以 ui.Services 绑定同步构建作用域，供外壳、表单和浮层复用
├── ripple.go               # M3/M18: StateLayer 状态层（paintRamp 140ms/180ms O，零树重建）与 Expressive Ripple（220ms O / 120ms I）
├── button.go               # M4: Expressive Button (Filled/Tonal/Elevated/Outlined/Text × XS-XL)
├── iconbutton.go           # M4: IconButton & ToggleIconButton（Round/Square 变形）
├── buttongroup.go          # M4: ButtonGroup (Connected / Standard 邻居挤压与动态圆角)
├── splitbutton.go          # M4: SplitButton（主操作 + 变形下拉箭头）
├── fab.go                  # M4: FAB (Small/Medium/Large) & ExtendedFAB
├── fabmenu.go              # M4: FABMenu（2-6 项展开菜单）
├── toolbar.go              # M4: FloatingToolbar (水平/垂直 + 耦合 FAB)
├── appbar.go               # M4: TopAppBar (Small/Medium/Large/Centered) & SearchAppBar
├── switch.go               # M5: Expressive Switch
├── checkbox.go             # M5: Checkbox（三态支持）
├── radio.go                # M5: Radio & RadioGroup
├── slider.go               # M5: Slider & RangeSlider（停靠点、水滴气泡、Centered/Discrete）
├── chip.go                 # M5: Assist / Filter / Input / Suggestion Chip
├── textfield.go            # M5/M20: TextField & TextArea（Filled / Outlined、浮动标签与 FormField 错误/只读收敛）
├── search.go               # M20.1: SearchField & SearchBar（共用编辑/清除/两段 Escape 与 L2 建议气泡）
├── select.go               # M20.2a: Select[T comparable]（SelectBase/Open、分组标题、禁用跳过与焦点限定 Unicode type-ahead）
├── combobox.go             # M20.2b: Combobox（草稿隔离与失焦回滚）、Autocomplete（自由提交）与 TokenField（Query/切片快照）
├── disclosure.go           # M20.3a: Collapsible & Accordion（SingleOpen、焦点撤离、AccessHidden 与主题级静态 ReduceMotion 分支）
├── form.go                 # M20.3b: Form（>=600/<600 同键响应式重构与 Dirty 事务条）、FormField & SettingsGroup
├── numberinput.go          # M22.1: NumberInput 与 Stepper（*float64 [lo,hi] 步进、TabularNums、长按连续步进与前缀/后缀）
├── editabletext.go         # M22.1: EditableText（基于 ui.EditableText 的双击/F2 就地重命名与行焦点归还）
├── colorpicker.go          # M22.1: ColorPicker & ColorWell（复用 ui.ColorPicker HSVA/Hex + 5 档 HCT 色阶与 L2 Popover）
├── popover.go              # M21.1a: Popover（ui.PopoverBase 桥接、每实例宿主键、嵌套退出传播与 L2 Flip 动效）
├── sidesheet.go            # M21.1b: SideSheet（Standard 推挤弹簧开合与 SplitSecond 响应式降级 L3 Modal、粘性 Header/Footer、可控滚动/内边距、宽幅保留与焦点归还）
├── kbd.go                  # M21.2a: KeyChord、FormatKeyChord 与非交互 Kbd 键帽（不注册重复热键）
├── commandpalette.go       # M21.2a: CommandPalette（窗口隔离栈、四级排序、rune 级 RichText 高亮、叶子单次执行）
├── findbar.go              # M21.2b: FindBar（孤立 ui.FindBar 包装、Aa/.* 正则校验与 Replace 紧凑替换行）
├── toast.go                # M21.3: ToastStack（3 条并发上限、物理/RTL 锚点与语义高对比色）与 PostSnackbar 适配器
├── loading.go              # M6: LoadingIndicator（连续多边形 Morph 加载器）
├── progress.go             # M6: Linear/Circular & LinearWavy/CircularWavy ProgressIndicator
├── badge.go                # M6: Badge & BadgedBox
├── tooltip.go              # M6: PlainTooltip & RichTooltip
├── snackbar.go             # M6: Snackbar & SnackbarHost
├── card.go                 # M7: Elevated / Filled / Outlined Card
├── divider.go              # M7: Horizontal / Vertical Divider
├── list.go                 # M7: Expressive List & ListItem（分段圆角、前/尾槽位）
├── navbar.go               # M7: NavigationBar
├── navrail.go              # M7/M19: NavigationRail（支持折叠/展开、IconOnlyWidth 56-64 DIP + PlainTooltip、ShowToggle、Footer、Pill 弹性蠕动与 WithBar 弹性导引竖条+原地底色淡入）
├── navsidebar.go           # M19: NavigationSidebar（TreeBase 展开树 / 图标 Rail / Compact 底栏三态投影、Tree/Rail 粘性 Header/Footer、原地胶囊淡入与弹性 Primary 导引竖条跨投影继承、ID 焦点跟随）
├── transition.go           # M8/M18: 页面切换过渡容器（PageTransition / AnimatedContent：FadeThrough 90ms I + 180ms O 顺序两段 / SharedAxis 24 DIP + 120ms I / None）
├── routerview.go           # M19: RouterView、HistoryButtons 与 Link（对齐 ui.Router 历史、TransitionMatch 与嵌套 Route.View）
├── tabstrip.go             # M19: TabStrip（桌面多文档标签栏：Pinned 分区、中键关闭、批量快照、拖拽重排与越窗 OnDetach）
├── navdrawer.go            # M7: ModalNavigationDrawer & DismissibleNavigationDrawer
├── tabs.go                 # M7: PrimaryTabs & SecondaryTabs（Expressive 弹性蠕动底条指示器 + RTL 镜像）
├── carousel.go             # M7: Carousel（Hero / MultiBrowse / Uncontained）
├── dialog.go               # M7: AlertDialog & FullScreenDialog
├── sheet.go                # M7: ModalBottomSheet & StandardBottomSheet
├── menu.go                 # M7: Expressive Menu / DropdownMenu / ContextMenu 样式
├── datepicker.go           # M8: DatePicker (Docked / Modal) & DateRangePicker
├── timepicker.go           # M8: TimePicker (Dial / Input)
├── shell.go                # M9/M19: WindowTitleBar（SidebarToTop 安全区联动）与 WindowController
├── appshell.go             # M19: AppShell（与 AdaptiveScaffold 共享 ui.Grid 布局内核、SetZoom 与 Vibrancy 回退）
├── actiontoolbar.go        # M19: ActionToolbar（基于 ui.Toolbar 的具名按钮、roving focus 与溢出菜单）
├── statusbar.go            # M19: StatusBar（桌面紧凑状态栏与离散 RoleStatus 播报边界）
├── adaptive.go             # M9/M19: WindowSizeClass、ContentSizeClassOf、AdaptiveScaffold、ListDetailPane、SupportingPane、BentoGrid
├── shapebutton.go          # M10: ShapeButton、MorphIconButton（双向 Morph + 图标交叉过渡）与 IconBadge
├── pilltabs.go             # M10: PillTabs 与 SegmentedTabs（Expressive 弹性蠕动胶囊指示器 + 徽章）
├── status.go               # M10: SemanticTone、Tag、StatusPill（离屏零帧呼吸点）与 Avatar（异形/图片/状态点）
├── tiles.go                # M10: SwitchCard（Key 隔离防双切）与 ActionTile（RTL 自适应箭头）
├── feedback_extra.go       # M10: Skeleton（Tonal 柔和脉冲骨架屏）、EmptyState 与 Banner
├── virtuallist.go          # M11: VirtualList（基于 ui.List 的万级虚拟化列表与 DrawOver 态层/涟漪）
├── gridview.go             # M22.1: GridView（基于 ui.GridView 的万级虚拟化卡片网格、二维导航与拖拽重排）
├── datatable.go            # M11/M22: DataTable、DataTableCellText、ApplyDataTableMenuActions 与共享表缓存（基于 ui.Table）
├── outlinetable.go         # M22.1: OutlineTable[K]（基于泛型 ui.OutlineTable 与共享表核的层级大纲树表）
├── treeview.go             # M11: TreeView（基于 ui.TreeBase 的缩进引导线、弹簧旋转折叠箭头与本地展开态回退）
├── breadcrumb.go           # M11: Breadcrumb（响应式路径面包屑与 MoreHoriz 溢出下拉菜单）
├── pagination.go           # M11: Pagination（1-based 胶囊分页条、TabularNums 与 MaxButtons 槽位上限）
├── dropzone.go             # M22.1: DropZone[T]、FileDropZone 与 PaintDropInsertionLine（进程内拖放与 OS 文件拖入）
├── image.go                # M12: Image（根包局部/SVG 图像，形状裁切、Fade-In、Skeleton 与 Error/Retry）
├── media/                  # M12: 业务扩展子包（按需引入，零侵入根包）
│   ├── helpers.go          # media 包内动画、数值防御与文本回退辅助函数
│   ├── netimage.go         # NetImage 与缓存控制（封装 github.com/egoist/mygo/ui/netimage）
│   ├── lightbox.go         # ImageLightbox 全屏模态预览（缩放、平移、RTL 导航、Escape/Scrim）
│   ├── scrubber.go         # 内部共享 Expressive mediaScrubber（波浪/胶囊/缓冲段/时间气泡）
│   ├── player.go           # VideoPlayer（封装 ui.Video / ui/video）与 OpenVideo* 构造器
│   ├── audio.go            # AudioPlayerCard 与 MiniPlayer（memoized 动态取色 + AnimatedThemeScope）
│   ├── image_test.go       # NetImage & ImageLightbox 无头/Mock HTTP/RTL 测试
│   ├── player_test.go      # VideoPlayer（GIF 解码）/ AudioPlayerCard / MiniPlayer 测试
│   └── dce_test.go         # Zero-Bloat / 死代码消除链接边界测试
├── charts/                 # M14: 实时与统计图表扩展子包（按需引入，零侵入根包）
│   ├── doc.go              # charts 子包概览与零膨胀约束
│   ├── helpers.go          # 非有限值防护、视口相交、弹簧入场与零分配圆角路径构造
│   ├── palette.go          # SeriesColor / SeriesPalette（HCT 谐调多序列色板与对比度保障）
│   ├── ringbuffer.go       # RingBuffer（零分配定长实时采样环形缓冲区）
│   ├── sparkline.go        # AreaSparkline（Steffen 平滑曲线、三段渐变、柔光与零分配 Path 复用）
│   ├── stacked.go          # StackedProgress（多段占比条、RTL 镜像、悬停浮标与 TabularNums 图例）
│   ├── metriccard.go       # MetricCard（仪表盘指标卡片、径向氛围底光与圆角贴合 Sparkline/Progress）
│   ├── tooltip.go          # 共享 MD3E RichTooltip 浮动卡片、交互聚焦图例与坐标轴标签
│   ├── linechart.go        # LineChart（封装 ui/chart.Plot/NewLinear/Select，支持 EmptyText 空态与单点居中聚焦标记）
│   ├── barchart.go         # BarChart（封装 ui/chart.NewBand/Stack/Rect/Select，支持 EmptyText 空态）
│   ├── donutchart.go       # DonutChart（封装 ui/chart.Pie/Sector/SliceAt/Polar）
│   ├── sparkline_test.go   # RingBuffer / SeriesPalette / AreaSparkline 零分配与像素测试
│   ├── dashboard_test.go   # StackedProgress & MetricCard 测试
│   ├── charts_test.go      # LineChart / BarChart / DonutChart 交互、RTL 与弹簧收敛测试
│   └── dce_test.go         # Zero-Bloat / 死代码消除链接边界测试
├── codeview/               # M13.3: ui/editor 主题、字体与滚动条薄桥接（按需引入）
│   ├── doc.go              # codeview 子包概览
│   ├── theme.go            # ThemeFromMD3E / FontFromMD3E / ScrollbarFromMD3E / ApplyToEditor / ApplyToDiff / ConfigureEditor
│   ├── theme_test.go       # Light/Dark/HighContrast 对比度与渲染测试
│   └── dce_test.go         # Zero-Bloat / 死代码消除链接边界测试（仅 ThemeFromMD3E 不拉入 editor.View/DiffView）
├── docview/                # M13: 文档、Markdown、流式渲染与大纲目录子包（按需引入）
│   ├── doc.go              # docview 子包概览
│   ├── helpers.go          # 主题颜色选取与非有限浮点防护工具
│   ├── codeblock.go        # CodeBlock 代码卡片（复制 2s 反馈 / Snackbar / 语法高亮）
│   ├── callout.go          # Callout 五类 MD3E 语义提示块与 CalloutKindFromAlert
│   ├── markdown.go         # MarkdownTheme / MarkdownThemeFor / Markdown / MarkdownStream / Revealed
│   ├── state.go            # State / OutlineItem / ExtractOutline（标题测量与 Scroll/Anchor 跳转）
│   ├── outline.go          # Outline 文档大纲导航目录（配合 SupportingPane）
│   ├── blocks_test.go      # CodeBlock / Callout 交互、退场幽灵、RTL 与 Snackbar 测试
│   ├── markdown_test.go    # Markdown 排版密度、块集成、Stream、Copy as Markdown 与 ReduceMotion 测试
│   ├── outline_test.go     # Outline 滚动联动、Anchor 回退、键盘与 RTL 测试
│   └── dce_test.go         # Zero-Bloat / 死代码消除链接边界测试
├── compat_m16_test.go      # M16.1: 外部消费者 API 兼容夹具与锁版 611bbf74402f 上游新能力回归测试
├── contrast_matrix_test.go # M17: 根包组件与 LerpTheme sRGB 对比度矩阵、SurfaceStyle 透传、顶部反射与去框/高对比 1.5 DIP 像素回归测试
├── keyframe_test.go        # M16.3/M18: §12.3–12.4 L1–L5 全量动效关键帧回归矩阵（O/I/S 四分点、合成 alpha、过冲上界、纯 Hover 零重建、重开 epoch、三态 ReduceMotion）
├── shell_nav_test.go       # M19.1: NavigationRail 升级、ActionToolbar、StatusBar、AppShell 与 NavigationSidebar 回归测试
├── router_test.go          # M19.2: RouterView、HistoryButtons 与 Link 回归测试
├── tabstrip_test.go        # M19.3: TabStrip（分区/中键/快照关闭/拖拽/越窗）与 A→B→A 多文档集成验收测试
├── m19_visual_board_test.go # M19: 桌面骨架亮/暗/高对比三档宽度无头视觉画板导出（受环境变量门控）
├── search_test.go          # M20.1: SearchField / SearchBar 建议排序、两段 Escape、占位重置与 L2 关键帧回归测试
├── select_test.go          # M20.2a: Select[T] 双 Open 模式、分组索引、禁用跳过、Unicode type-ahead 与模态收起测试
├── combobox_test.go        # M20.2b: Combobox/Autocomplete/TokenField 草稿隔离、IME Compose、粘贴/Emoji 与快照测试
├── disclosure_test.go      # M20.3a: Collapsible/Accordion SingleOpen、焦点撤离、AccessHidden、ReduceMotion 零帧与 RTL 测试
├── form_test.go            # M20.3b: 9 类控件 FormField 继承/错误清零/ReadOnly 恢复、800->420->800 单编辑器留存与事务条测试
├── m20_visual_board_test.go # M20: 核心表单与高频输入亮/暗/高对比 × 桌面/窄屏视觉画板导出（受环境变量门控）
├── popover_test.go         # M21.1a: Popover 定位/Flip/RTL、嵌套 AlertDialog->Popover->Select 层级 Escape 与同帧关闭测试
├── sidesheet_test.go       # M21.1b: SideSheet Standard SplitSecond/拖拽限制、闭态不挡 Tab/光标、降级保态与焦点归还测试
├── commandpalette_test.go  # M21.2a: Kbd 跨平台格式/接入、CommandPalette 四级排序、CJK rune 高亮、退栈与多窗口隔离测试
├── findbar_test.go         # M21.2b: FindBar 多文档隔离、打开聚焦全选/关闭还焦、异步 revision 过期防护与单步 ReplaceAll 撤销测试
├── toast_test.go           # M21.3: ToastStack 3 条上限/溢出/Hover+Focus 暂停/后台到期/Undo/RTL 物理锚点与 PostSnackbar 测试
├── confirm_dialog_test.go  # M21.3: ConfirmDialog 危险态/回调隔离与 PromptDialog 草稿隔离/Validate/160ms Curve I 关键帧测试
├── m21_visual_board_test.go # M21: Workspace（SideSheet+FindBar+Kbd+ToastStack）、CommandPalette 与 PromptDialog 视觉画板导出
├── gridview_test.go        # M22.1: GridView 万级虚拟化、ItemKey 稳定选区、二维方向键与拖拽重排测试
├── outlinetable_test.go    # M22.1: OutlineTable[K] 树表虚拟化、展开折叠、缩进线、排序与 RTL 测试
├── numberinput_test.go     # M22.1: NumberInput / Stepper 越界钳位、长按步进与 FormField 集成测试
├── editabletext_test.go    # M22.1: EditableText 双击基名全选、Enter/Blur 提交、Escape 取消与行 F2 焦点归还测试
├── colorpicker_test.go     # M22.1: ColorPicker / ColorWell 5 档 HCT 样块、L2 Popover 开关与 Hex 校验测试
├── dropzone_test.go        # M22.1: DropZone[T] / FileDropZone 拖入扩展名过滤、Disabled 拦截与插入线像素测试
├── m22_visual_board_test.go # M22: M22.1 第三波原生组件亮/暗/高对比展示画板导出（受环境变量门控）
├── golden_test.go          # 纯几何 Golden 视觉基线测试（testdata/）
└── examples/
    ├── m2-demo/            # M2: 独立可运行的令牌/动效/形状预览模块
    ├── desktop-demo/       # M9–M10: PulseDesk 紧凑桌面工作站示例
    ├── workbench/          # M15.3/M22.2: 无框旗舰桌面工作台（Nebula SurfaceNeutral、TabStrip/RouterView/SideSheet/CommandPalette/FindBar/Form/ToastStack）
    └── gallery/            # M8/M22.2: 交互式 MD3E 全量演示（含 Desktop Shell & Workspace 与 Motion Choreography 实验室）
```

---

## 2. 依赖方向与解耦规则

1. **严格单向依赖**：
   - `tokens` 仅依赖 Go 标准库 + `github.com/egoist/mygo/ui`（仅使用 `ui.Color` 类型或与 `ui.RGB`/`RGBA` 互转，不依赖布局/引擎）。
   - `motion` 仅依赖 Go 标准库与 `github.com/egoist/mygo/ui`（`Animation`、`SpringOptions`、`Preferences`）。
   - `shape` 仅依赖 `github.com/egoist/mygo/ui`（`Path`、`Painter`、`Rect`、`Point`）。
   - `symbols` 仅依赖 Go 标准库与 `github.com/egoist/mygo/ui`（`Path`、`Painter`、`Rect`、`Color`），不导入 `md3e`，其 `(*Symbol).Draw` 方法值签名与 `md3e.IconDraw` 完全一致。
   - `md3e`（根包）整合 `tokens`、`motion`、`shape`、`internal/mdicon` 与 `github.com/egoist/mygo/ui`；**严禁导入** `media`、`charts`、`codeview`、`docview`、`ui/netimage`、`ui/video`、`ui/chart`、`ui/markdown` 或 `ui/editor`。
   - `media`（扩展媒体子包）单向构建于 `md3e`、`tokens`、`motion`、`shape`、`symbols`、`github.com/egoist/mygo/ui`、`ui/netimage` 与 `ui/video` 之上，各功能块无包级 `init()`，确保仅使用 `NetImage` 时不链接 `ui/video`，仅使用根包 `md3e.Button`/`md3e.Image` 时零引入 `media/`。
   - `charts`（扩展图表子包）单向构建于 `md3e`、`tokens`、`motion`、`github.com/egoist/mygo/ui` 与 `github.com/egoist/mygo/ui/chart` 之上，不导入 `symbols/` 或 `media/`，零 `init()` 注册表，确保仅使用根包 `md3e.Button` 时零引入 `charts/` 与 `ui/chart`，且仅使用 `AreaSparkline`/`RingBuffer` 时不链接 `BarChart`/`DonutChart`。
   - `codeview`（代码编辑器主题桥接）单向构建于 `md3e`、`tokens`、`github.com/egoist/mygo/ui` 与 `github.com/egoist/mygo/ui/editor` 之上，零包级 `init()`；仅调用 `codeview.ThemeFromMD3E` 时不链接 `editor.View`/`editor.DiffView` 重渲染路径。
   - `docview`（文档与 Markdown 子包）单向依赖 `md3e`、`tokens`、`motion`、`codeview`、`symbols` 与上游 `ui`、`ui/editor`、`ui/markdown`。`Callout` 与 `CodeBlock` 按图标引用 `symbols`。DCE 测试验证单用 `Outline`/`State` 时裁掉 `symbols`、`editor.View`、`editor.DiffView`、`media` 与 `charts`，单用根包 `md3e.Button` 时裁掉 `docview`、`codeview` 与 `ui/markdown`。
   - **禁止循环依赖**：`tokens`、`motion`、`shape`、`symbols` 不得导入根包 `md3e`、`media`、`charts`、`codeview` 或 `docview`；`md3e` 不得导入任何业务扩展子包（如 `media`、`charts`、`codeview`、`docview`）。
2. **零 `init()` 注册表**：任何包不得在 `init()` 中构造大对象或注册全量组件表，确保用户应用只链接实际调用的组件（遵循 MyGo“按需付费”原则）。

---

## 3. 主题与上下文传递机制（Theme Scope）

MyGo 的 `ui.Context` 本身携带有 `*ui.Theme`（通过 `c.Theme()` 读取、`ui.Themed(c, t)` 局部切换）。`md3e` 在此之上提供更丰富的 `md3e.Theme`（包含完整 MD3E `ColorScheme`、`Typography`、`Shape`、`MotionScheme`），桥接原则如下：

1. **默认回退**：若外层未显式设置 `md3e.Theme`，组件内部调用 `md3e.CurrentTheme(c)` 时，应基于 `c.Theme()` 与 `c.Preferences()`（暗色模式 `Dark`、系统强调色 `Accent`、高对比度 `HighContrast`、减少动效 `ReduceMotion`）自动派生默认 MD3E 主题（带轻量化缓存，避免每帧重复计算整套 HCT 色板）。
2. **局部与全局主题作用域**：
   - `md3e.ThemeFromSeed(seed, opts...)` 从种子色动态派生 HCT 色板；`md3e.ThemeFromColorScheme(cs, opts...)` 则一等公民式接纳显式构建的精确 `tokens.ColorScheme`（`hasSeed = false`），配合 `ThemeOptions` 中的可选 `Warning`/`Success` 语义色覆盖，确保在 `ThemeScope`、`AnimatedThemeScope`、`LerpTheme`、`CurrentTheme` 与 `WithPreferences`（`HighContrast` 仅增强未预设高对比的轮廓线，不覆写自定义主色板或自定义语义色）下均无状态串扰。
   - `md3e.ThemeScope(c *ui.Context, theme *md3e.Theme, fn func()) ui.Element`：内部同时调用 `ui.Themed(c, theme.UITheme())` 并通过元素/上下文作用域传递 `*md3e.Theme`，使得根窗口、`ui.Overlay` 弹出层及嵌套预览区都能正确获取局部主题。
   - 当存在嵌套 `ui.Themed` 且与外层 `md3e.Theme` 不一致时，主题解析应能正确感知暗色/强调色变化，不出现“外层切暗色、内层控件颜色错乱”的问题。

---

## 4. 统一组件 API 设计范式

参照 `mygo/ui` 与 `mygo/ui/mobile` 的 Go-first 惯例：

1. **函数签名规范**：
   - 首参数恒为 `c *ui.Context`。
   - 数据绑定采用指针传递（如 `checked *bool`、`selected *int`、`value *float64`、`text *string`、`open *bool`、`value *time.Time`），遵循 MyGo“构造即写入输入、立即读出变更或通过 `.Changed()` / `OnChanged` 回调观测”的契约。
   - 绝大多数组件返回 root `ui.Element`（`SplitButton` 返回 `(group, action, arrow ui.Element, open *bool)`），以便调用方继续链式调用 `.Width(...)`、`.Disabled(...)`、`.Label(...)`、`.Bind(&handle)` 等。
2. **可变配置（Options Pattern）**：
   - 高频简洁组件提供清晰参数或可选尾参 `opts ...ButtonOptions`（多于 1 个 Options 时显式 `panic`，如 `mygo/plugins/loading` 规范），零值结构体即规范默认。
   - **禁止使用布尔参数堆砌**：用枚举类型（如 `ButtonVariant`、`SizeTier`、`ButtonShape`、`TextFieldVariant`）替代多个 `bool` 标志。
3. **Key 处理警示**：
   - 组合组件内部创建子元素或使用 `ui.Local` / `ui.*Base` 时，不得覆盖外层传入的 `c.Key(...)` 语义！
   - 正确做法：外层通过 `c.Key(k)` 传递给组合组件最外层根元素；内部每个固定子槽位使用自身稳定位置或子级明确 key（如 `c.Key("arrow")`），绝不在外层未消费 key 时抢先创建辅助兄弟节点偷走 `c.Key(...)`。
   - 外壳尺寸、表单校验和浮层退出作用域通过 `ui.Services` 绑定到当前窗口，在槽位回调返回时撤回。不同窗口的同步构建可以交错，每个窗口独立按嵌套顺序查找和撤回。
4. **通用视觉基础设施复用**：
   - 所有容器背景、圆角、阴影及 tonal elevation 通过 `surface.go` 的统一原语绘制，禁止在各组件中硬编码阴影参数或散落写死色值。
   - 所有交互组件的 Hover / Focus / Pressed 状态层叠加及 Ripple 波纹通过 `ripple.go` 与 `choreography.go` 的统一原语（`AttachStateLayer` / `AttachRipple`、`paintRamp` 140ms/180ms `O` 曲线与自收敛节拍）在 `DrawOver` 局部驱动，纯 Hover 零树重建。
   - L2 锚定浮层（`anchoredTransition` / `anchoredAboveTransition` `180ms O` / `130ms I` + `AttachedOrigin` + `Flip`）、L3 重模态（共享 `presence` + `epoch` + `overlayHostKey` + `160ms I` 单调退场 + 触发器焦点立即归还）及错峰延迟（`staggerDelay`）统一收口在零 `init()` 的 `choreography.go`，遵循“每个自由度仅受一个时钟控制”原则。
   - 所有内置小图标从 `internal/mdicon` 统一提取，避免多个组件各自复制同一 SVG 路径字符串。
   - `RoundedPolygon.WriteTo(dst, rect)` 将单位方形内的轮廓写入调用方持有的 `ui.Path`。用 `shape.ClipShapeTo` 可以复用同一个缓冲完成裁切。控件将跨帧使用的绘制缓冲放在 `ui.Local` 中。MyGo 在 `FillPath`、`StrokePath` 和 `ClipPath` 调用期间展开路径，回调可以依次复用缓冲。退场元素仍使用其保存的几何和视觉参数绘制。

## 5. 视觉校准与示例边界

[扩展视觉指南](extension-design.md)定义桌面适配和绘图约定。[视觉审计](visual-audit.md)记录各组件族的验证范围。图表颜色与标记由 charts 内部解析，编辑器前景由 codeview 校验，docview 负责语义块合成。Gallery 使用 `-tags md3e_charts` 启用 Charts 路由并显式引入 charts，根包保持单向依赖。Workbench 只在视图层选择可见列，通过原列索引读取记录，不改变数据模型。视觉导出使用 MD3E_EXPORT_BOARD_DIR，带字体的截图仅用于复核。
