<div align="center">

<h1>mygo-md3e</h1>

<p><strong>纯 Go · 零 HTML / 零 WebView / 零 CGO 的 Material Design 3 Expressive 原生 GPU 组件库</strong></p>

<p>
  基于 <a href="https://github.com/egoist/mygo">MyGo</a> 原生 <code>ui</code> 工具包构建 · 同一份 Go 代码直出 Windows / macOS / Linux 桌面端与浏览器 WebAssembly
</p>
<!-- 核心状态与版本胶囊 -->

<p>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?style=flat&logo=go&logoColor=white" alt="Go 1.27.3+" /></a>
  <a href="https://github.com/imicola/mygo-md3e/releases"><img src="https://img.shields.io/badge/Version-v0.2.1-4A5D7A?style=flat&logo=github&logoColor=white" alt="v0.2.1" /></a>
  <img src="https://img.shields.io/badge/Pure_Go-CGO__ENABLED%3D0-2E7358?style=flat" alt="Pure Go CGO_ENABLED=0" />
  <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20WASM-334155?style=flat" alt="Platform Support" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-3B82F6?style=flat" alt="MIT License" /></a>
</p>

<!-- 设计系统与架构能力胶囊 -->
<p>
  <img src="https://img.shields.io/badge/Design_System-Material_3_Expressive-475569?style=flat" alt="Material 3 Expressive" />
  <img src="https://img.shields.io/badge/Color-HCT%20%2F%20CAM16%20%C2%B7%207%20Variants%20%C2%B7%20SurfaceNeutral-4A5D7A?style=flat" alt="HCT Color Engine" />
  <img src="https://img.shields.io/badge/Motion-12%20Physics%20Springs%20(%CE%B6%20%E2%86%92%20c)-374151?style=flat" alt="12 Physics Springs" />
  <img src="https://img.shields.io/badge/Shapes-35%20Polygons%20%26%20Morph-52525B?style=flat" alt="35 Shapes & Morph" />
  <img src="https://img.shields.io/badge/Symbols-252%20Zero--Bloat%20Icons-3F51B5?style=flat" alt="252 Symbols" />
  <img src="https://img.shields.io/badge/Linking-Zero--Bloat%20DCE-1E293B?style=flat" alt="Zero-Bloat DCE" />
</p>

<p>
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="#组件全景">组件全景</a> ·
  <a href="#旗舰实景展示">实景示例</a> ·
  <a href="#基于-mygo-md3e-构建的开源项目">生态案例</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#完整组件与-api-目录">组件目录</a> ·
  <a href="docs/architecture.md">架构文档</a> ·
  <a href="docs/md3e-spec.md">设计规格</a>
</p>
</div>

---

**mygo-md3e** 是构建在 [MyGo](https://github.com/egoist/mygo) 原生 GPU UI 工具包（`github.com/egoist/mygo/ui`）之上的 **Material Design 3 Expressive (MD3E)** 原生组件库。所有组件均由 Go 直接绘制，**不依赖 HTML、不嵌套 WebView、无需 CGO（`CGO_ENABLED=0`）**，从色彩科学、物理弹簧、有机几何到桌面级数据表格与文档扩展，提供全套原生体验。

---

## 组件全景

<div align="center">
  <img src="docs/assets/components-showcase.png" width="100%" alt="mygo-md3e Material Design 3 Expressive 组件全景展示图" />
  <p><sub>由 <code>mygo-md3e</code> + <code>ui.NewTester</code> 无头 GPU 管线原生渲染导出（<code>tokens.TonalSpot</code> + <code>tokens.SurfaceNeutral</code> 中性色阶桌面主题）· 涵盖 <code>tokens</code>、<code>motion</code>、<code>shape</code>、<code>symbols</code>、核心 <code>md3e</code> 组件以及 <code>charts</code> / <code>media</code> / <code>docview</code> 扩展子包</sub></p>
</div>

---

运行 `CGO_ENABLED=0 go run -tags md3e_charts ./examples/gallery`，在 Gallery 的 **Charts** 页面切换主题、对比度和 RTL，体验折线聚焦、分组柱图、环图与指标卡。微图和折线默认关闭发光，传入 `Glow` 可开启。参阅[扩展视觉指南](docs/extension-design.md)与[校准记录](docs/visual-audit.md)。

## 核心特性

| 维度 | 工程特性与亮点 |
| --- | --- |
| **纯 Go 原生交付** | 全量代码在 `CGO_ENABLED=0` 下通过编译与测试，零 HTML / WebView 依赖，支持交叉编译至 `windows`、`linux/amd64`、`darwin/arm64` 与浏览器 `js/wasm`。 |
| **科学色彩与中性桌面表面** | 完整实现 HCT / CAM16 色彩空间、`TonalPalette`、7 种 `DynamicScheme` Variant、3 档 Contrast 量化 sRGB 对比度闭环与 45+ 语义色；提供 **`tokens.SurfaceNeutral`**（低色度中性表面 `N <= 2`、`NV <= 3`）与 `ThemeFromColorScheme` 精确色板透传。 |
| **物理弹簧与分层编排** | 内置 12 组 Expressive / Standard 弹簧预设（Spatial & Effects），精确完成无量纲阻尼比 $\zeta$ 到 MyGo 物理阻尼系数 $c = 2\zeta\sqrt{k}$（$m = 1$）的换算；Effects 启用 Oklab 插值，配合 L1–L5 分层编排与 `ReduceMotion` 零多余帧收敛。 |
| **35 种表现力形状与变形** | 内置 `Circle` 至 `Heart` 共 35 种 `RoundedPolygon` 几何基元与双向 Cubic Bézier Morph，绘制、裁切、StateLayer 与指针起点 Ripple 共享同一轮廓路径。 |
| **单图标级零膨胀裁剪** | 全部包零 `init()` 全局注册表，内置 252 个 24×24 圆角矢量符号（`symbols`）支持单图标级死代码消除（DCE）；媒体、图表、文档、编辑器主题桥接隔离于独立子包，按需引入零负担。 |
| **无障碍、RTL 与无头可测** | 构建在 `ui.*Base` 原语之上，开箱即支持键盘焦点与快捷键、`ReduceMotion`、`ui.RightToLeft` 镜像，以及基于 `ui.NewTester` 虚拟时钟和 `ui/golden` 的确定性自动化测试。 |

---

## 旗舰实景展示

仓库内置 4 个可立即运行的桌面与组件展示示例。其中 `examples/workbench` 集成了无框 `WindowTitleBar`、`AppShell`、`NavigationSidebar`、`TabStrip`、`SideSheet`、`CommandPalette`、`FindBar`、`ToastStack`、`charts`、`media`、`docview` 与 10K–100K 行虚拟化 `DataTable`：

<div align="center">
  <table>
    <tr>
      <td align="center" width="50%">
        <img src="docs/assets/workbench-light.png" alt="Workbench 浅色 SurfaceNeutral 展示" />
        <br />
        <sub><strong>Light · SurfaceNeutral</strong> — 净白中性表面与实时监控仪表盘</sub>
      </td>
      <td align="center" width="50%">
        <img src="docs/assets/workbench-dark.png" alt="Workbench 深色 Nebula SurfaceNeutral 展示" />
        <br />
        <sub><strong>Dark · Nebula SurfaceNeutral</strong> — 低色度深色工作台与多维图表</sub>
      </td>
    </tr>
  </table>
</div>

| 示例程序 | 定位与覆盖内容 | 运行命令 |
| --- | --- | --- |
| [`examples/workbench`](examples/workbench) | **旗舰无框多工作区工作台**：`Monitor`（实时吞吐曲线、Go 堆内存自检、100K 虚拟表）、`Media`（封面取色、灯箱、音视频播放器）、`Docs`（树形目录、流式 Markdown、大纲联动）与 `Settings` | `CGO_ENABLED=0 go run ./examples/workbench` |
| [`examples/gallery`](examples/gallery) | **全量交互式组件画廊**：基于 `ui.Router` 的 9 页展示，支持实时切换 Seed、Variant、Contrast、Light/Dark、MotionScheme、`ReduceMotion` 与 RTL | `CGO_ENABLED=0 go run ./examples/gallery` |
| [`examples/desktop-demo`](examples/desktop-demo) | **PulseDesk 紧凑桌面控制中心**：展示 `WindowTitleBar`、三档密度、`ListDetailPane`、`SupportingPane`、`BentoGrid` 与 `ShapeButton` / `PillTabs` / `StatusPill` | `CGO_ENABLED=0 go run ./examples/desktop-demo` |
| [`examples/m2-demo`](examples/m2-demo) | **M1–M2 核心基元实验室**：针对 `tokens`、`motion` 与 `shape` 的独立模块化预览 | `cd examples/m2-demo && CGO_ENABLED=0 go run .` |

---

## 基于 mygo-md3e 构建的开源项目

### [Glassous/BetterHRBUST](https://github.com/Glassous/BetterHRBUST) — 自制的哈尔滨理工大学教务在线网页客户端

<p>
  <a href="https://github.com/Glassous/BetterHRBUST"><img src="https://img.shields.io/badge/GitHub-Glassous%2FBetterHRBUST-181717?style=flat&logo=github&logoColor=white" alt="Glassous/BetterHRBUST" /></a>
  <a href="https://github.com/Glassous/BetterHRBUST/tree/main/desktop"><img src="https://img.shields.io/badge/Desktop-Pure_Go_%2B_mygo--md3e_v0.2.0-4355B9?style=flat&logo=go&logoColor=white" alt="Desktop mygo-md3e" /></a>
  <a href="https://github.com/Glassous/BetterHRBUST/releases"><img src="https://img.shields.io/badge/Release-Windows%20%7C%20macOS%20%7C%20Linux-334155?style=flat" alt="Cross Platform Releases" /></a>
  <a href="https://github.com/Glassous/BetterHRBUST/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-MIT-2E7358?style=flat" alt="MIT License" /></a>
</p>

**[BetterHRBUST](https://github.com/Glassous/BetterHRBUST)** 是为哈尔滨理工大学教务在线（URP）打造的现代跨平台工作台（覆盖 Web / 油猴 / 桌面端 / Android / TUI 五端同源）。其原生桌面客户端（[`desktop/`](https://github.com/Glassous/BetterHRBUST/tree/main/desktop)）基于 **纯 Go + [MyGo](https://github.com/egoist/mygo) + `mygo-md3e v0.2.0`** 构建，实现了零 CGO、无 Node / Rust 运行时的跨平台原生桌面交付：

- **桌面骨架与抽屉编排**：使用 `md3e.AppShell`（`SidebarToTop`）搭配自适应 `md3e.WindowSizeClassOf` 响应式布局，并以 `md3e.SideSheet` 承载可调节宽度的「AI 学业助手」侧栏抽屉。
- **动态主题与像素级对齐**：结合 `md3e.AnimatedThemeScope`、`md3e.ThemeFromSeed` 与 `md3e.ThemeFromColorScheme`，支持 `#4355B9` 品牌靛蓝、莫奈图片取色及 `#F5F6FA` 冷白 / `#0E1117` 深空暗色方案与 Android Jetpack Compose 端保持视觉对齐。
- **真实教务能力与全平台分发**：直连教务在线解析课表、五分制 GPA 与学位绩点、培养方案、考试倒计时与空教室，并与终端界面 / `BetterHRBUSTCLI` 共用 `storage.json`，通过 CI 分发 Windows 安装包/便携包、macOS `dmg`/`pkg` 与 Linux `deb`/`rpm`。

> 如果你也在使用 `mygo-md3e` 构建开源应用或桌面工具，欢迎提交 Issue 或 PR 将项目展示在这里。

---

## 快速开始

### 环境要求与安装

- **Go 1.27.3+**（与上游 `github.com/egoist/mygo` 对齐）。
- 直接依赖上游 `github.com/egoist/mygo`（`v0.10.1-0.20261126131133-611bbf74402f`），克隆或引入模块后无需任何本地 `replace` 配置。

```sh
go get github.com/imicola/mygo-md3e@latest
```

### 最小 Hello MD3E 示例

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

type app struct {
	theme  *md3e.Theme
	name   string
	notify bool
}

func (a *app) view(c *ui.Context) {
	if a.theme == nil {
		a.theme = md3e.ThemeFromSeed(ui.Hex("#4A5D7A"), md3e.ThemeOptions{
			Variant:      tokens.TonalSpot,
			SurfaceStyle: tokens.SurfaceNeutral,
			Density:      tokens.DensityDesktop,
		})
	}
	md3e.ThemeScope(c, a.theme, func() {
		cs := a.theme.Colors
		ui.Column(c).Fill().Background(cs.Surface).Padding(32).Gap(16).Children(func() {
			md3e.Text(c, "Hello MD3E", tokens.HeadlineMedium, true)
			md3e.TextField(c.Key("name"), &a.name, md3e.TextFieldOptions{
				Variant: md3e.TextFieldOutlined,
				Label:   "Name",
			})
			md3e.Switch(c.Key("notify"), &a.notify, md3e.SwitchOptions{Label: "Notifications"})
			if md3e.Button(c.Key("greet"), "Greet", md3e.ButtonOptions{
				Variant:     md3e.ButtonFilled,
				LeadingIcon: symbols.Check.Draw,
			}).Clicked() {
				log.Println("Hello,", a.name)
			}
		})
	}).Fill()
}

func main() {
	a := &app{}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Hello MD3E",
			Width:   560,
			Height:  480,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

### 关键开发约定

1. **单帧即时构建与指针绑定**：所有组件首参数均为 `c *ui.Context`，业务状态通过指针传入（`*bool`、`*float64`、`*int`、`*string`、`*time.Time`），禁止持久化保存 `ui.Element` 或 `*ui.Context`。
2. **Key 顺序要求**：有状态控件必须在构造前调用 `c.Key(...)` 指定唯一 Key；容器在读取状态或调用 `ui.Local` 前调用 `e.Key(...)`。
3. **主题桥接与整窗填充**：`md3e.ThemeScope` 会同步桥接 `ui.Themed`，内部通过 `ui.Overlay` 弹出的 Dialog / Sheet / Menu / Picker / Snackbar 自动继承同一主题；作为整窗根容器包装 `.Fill()` / `.Grow(1)` 内容时请在其后链式调用 `.Fill()`。
4. **中性桌面表面与精准色板**：传入 `SurfaceStyle: tokens.SurfaceNeutral` 可启用低色度中性桌面表面并保留原强调色；若需与既有设计系统 1:1 对齐固定色值，请使用 `md3e.ThemeFromColorScheme(cs, opts...)`。
5. **物理弹簧换算**：请始终通过 `motion` 包构造弹簧动画（`motion.SpecOf` / `motion.Resolve`），勿手写裸 `ui.SpringOptions{Damping: ζ}`（MyGo 的 `Damping` 为物理阻尼系数 $c = 2\zeta\sqrt{k}$）。

---

## 架构分层与包结构

```text
.
├── tokens/            # HCT/CAM16 色彩引擎、TonalPalette、DynamicScheme、封面取色与形状/排版/密度令牌
├── motion/            # Expressive / Standard 物理弹簧系统（ζ -> c 换算与 12 档令牌）
├── shape/             # RoundedPolygon 基元、35 种内置 MD3E 形状与双向 Cubic Bézier Morph
├── symbols/           # 252 个零膨胀 24×24 圆角矢量符号子包（单图标级 DCE，Draw 兼容 IconDraw）
├── internal/mdicon/   # 内部零全局注册表 24×24 矢量图标
├── *.go               # 根包 md3e：Theme/Surface/Typography/Ripple/Choreography 与全套核心原生组件
├── media/             # 按需媒体扩展：NetImage、ImageLightbox、VideoPlayer、AudioPlayerCard、MiniPlayer
├── charts/            # 按需图表扩展：RingBuffer、AreaSparkline、StackedProgress、MetricCard、Line/Bar/DonutChart
├── docview/           # 按需文档扩展：Markdown、MarkdownStream、CodeBlock、Callout、State、Outline
├── codeview/          # 按需编辑器桥接：ThemeFromMD3E、FontFromMD3E、ScrollbarFromMD3E、ApplyToEditor/Diff
├── docs/              # 架构设计规范、MD3E 规格基线与 README 视觉资源（docs/assets/）
└── examples/          # workbench、gallery、desktop-demo 与 m2-demo 四大示例工程
```

> 根包 `md3e` 仅依赖 `tokens`、`motion`、`shape`、`internal/mdicon` 与 `github.com/egoist/mygo/ui`，**与扩展子包（`media`、`charts`、`docview`、`codeview`）及 `symbols` 保持严格单向解耦**，确保最小二进制体积与零全局 `init()` 开销。详细模块图与 ADR 决策见 [docs/architecture.md](docs/architecture.md)。

---

## 完整组件与 API 目录

### 核心基础包

| 子包 / 模块 | 核心能力与入口 |
| --- | --- |
| **设计令牌 (`tokens`)** | `HCT` / `HCTFromColor` / `CAM16` / `ContrastRatio`、`TonalPalette`、`NewDynamicScheme`（7 种 Variant × 2 种 `SurfaceStyle` × 3 档 `Contrast`）、`SeedFromImage` / `PaletteFromImage`、`ShapeScale` / `SizeTier` / `Density` / `TypographyScale` / `ElevationLevel` |
| **动效与形状 (`motion` / `shape`)** | `motion.Expressive` / `motion.Standard`、`FastSpatial`..`SlowEffects`、`SpecOf` / `Spring` / `Resolve` / `Snap`；`shape.All()`（35 种形状）、`shape.NewMorph`、`DrawShape` / `DrawMorph` / `ClipShape` / `DrawCornerDecoration` |
| **主题与基础设施 (`md3e`)** | `ThemeFromSeed`、`ThemeFromColorScheme`、`ThemeScope`、`AnimatedThemeScope`、`LerpTheme`、`CurrentTheme`、`Surface`、`Text` / `TextWith` / `BodyText`..`DisplayText`、`TabularNums`、`AttachStateLayer`、`AttachRipple`、`ElasticIndicatorMotion` |
| **矢量图标 (`symbols`)** | 7 个功能域共 252 个 24×24 圆角图标（`symbols.Home`、`symbols.PlayArrow`、`symbols.Dashboard`、`symbols.Terminal` 等），`symbols.Custom` / `CustomEvenOdd` |

<details>
<summary><strong>点击展开全部 60+ 组件与扩展子包 API 总表</strong></summary>

#### 操作与栏
- **按钮体系**：`Button`（5 变体 × 5 尺寸 × Round/Square）、`IconButton`、`ToggleIconButton`、`ShapeButton`、`MorphIconButton`、`IconBadge`
- **分组与浮动操作**：`ButtonGroup`、`ButtonGroupMulti`、`ButtonGroupActions`、`SplitButton`、`FAB`、`ExtendedFAB`、`FABMenu`
- **应用栏与工具栏**：`TopAppBar`、`SearchAppBar`、`FloatingToolbar`、`ActionToolbar`

#### 选择、输入与表单
- **基础选择**：`Switch`、`Checkbox`、`CheckboxState`、`Radio`、`RadioGroup`、`Slider`、`RangeSlider`
- **标签与文本输入**：`AssistChip`、`SuggestionChip`、`FilterChip`、`InputChip`、`ChipGroup`、`TextField`、`TextArea`、`SearchField`、`SearchBar`
- **结构化与高级输入**：`Select[T]`、`Combobox`、`Autocomplete`、`TokenField`、`NumberInput`、`Stepper`、`EditableText`、`ColorPicker`、`ColorWell`
- **折叠与响应式表单**：`Collapsible`、`Accordion`、`Form`、`FormField`、`SettingsGroup`

#### 进度、反馈与状态
- **动效加载与进度**：`LoadingIndicator`（Standard / Contained）、`LinearProgress`、`LinearWavyProgress`、`CircularProgress`、`CircularWavyProgress`
- **状态与通知**：`Badge`、`SmallBadge`、`BadgedBox`、`Tag`、`StatusPill`、`Avatar`、`SemanticTone`、`Skeleton`、`EmptyState`、`Banner`、`PlainTooltip`、`RichTooltip`、`SnackbarHost`、`ToastStack`、`PostSnackbar`

#### 容器、导航、桌面外壳与选择器
- **卡片与数据视图**：`Card` / `ElevatedCard` / `FilledCard` / `OutlinedCard`、`Divider`、`SwitchCard`、`ActionTile`、`List`、`VirtualList`、`GridView`、`DataTable`、`OutlineTable[K]`、`DropZone[T]`、`FileDropZone`
- **导航与页签**：`NavigationBar`、`NavigationRail`、`NavigationSidebar`、`NavigationDrawer`、`PrimaryTabs`、`SecondaryTabs`、`PillTabs`、`SegmentedTabs`、`TabStrip`、`TreeView`、`Breadcrumb`、`Pagination`、`Carousel`
- **浮层、命令中枢与选择器**：`AlertDialog`、`ConfirmDialog`、`PromptDialog`、`FullScreenDialog`、`Popover`、`BottomSheet`、`SideSheet`、`DropdownMenu`、`MenuButton`、`ContextMenu`、`Kbd`、`CommandPalette`、`FindBar`、`DatePicker`、`DateRangePicker`、`TimePicker`
- **桌面壳、路由与自适应**：`AppShell`、`WindowTitleBar`、`WindowController`、`StatusBar`、`RouterView`、`HistoryButtons`、`Link`、`PageTransition`、`AnimatedContent`、`AdaptiveScaffold`、`ListDetailPane`、`SupportingPane`、`BentoGrid`、`Image`

#### 按需扩展子包
- **`charts`**：`RingBuffer`、`AreaSparkline`、`StackedProgress`、`MetricCard`、`LineChart`、`BarChart`、`DonutChart`、`SeriesColor` / `SeriesPalette`
- **`media`**：`NetImage`、`ImageLightbox`、`VideoPlayer`（`OpenVideo` / `OpenVideoURL` / `OpenVideoData`）、`AudioPlayerCard`、`MiniPlayer`
- **`docview`**：`Markdown`、`MarkdownStream`、`CodeBlock`、`Callout`、`State`、`Outline` / `ExtractOutline`
- **`codeview`**：`ThemeFromMD3E`、`FontFromMD3E`、`ScrollbarFromMD3E`、`ApplyToEditor`、`ApplyToDiff`、`ConfigureEditor`

</details>

---

## 测试验证与跨平台构建

所有 UI 测试均通过 `ui.NewTester` 与确定性虚拟时钟运行，无需启动真实窗口，也绝不依赖 `time.Sleep`；纯几何渲染基线由 `golden_test.go`（`github.com/egoist/mygo/ui/golden`）锁定保护。

```sh
# 1. 零 CGO 编译、静态分析、MyGo 生命周期检查（不带 ./... 参数）与全量无缓存测试
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
go tool mygo vet
CGO_ENABLED=0 go test -count=1 ./...

# 2. 验证独立示例与旗舰工作台
CGO_ENABLED=0 go build -o NUL ./examples/gallery
cd examples/m2-demo && CGO_ENABLED=0 go vet ./... && go tool mygo vet && CGO_ENABLED=0 go test -count=1 ./... && cd ../..

# 3. 跨平台交叉编译验证
GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=js      GOARCH=wasm  go build ./...
```

---

## 致谢与开源协议

- 基于 [MyGo](https://github.com/egoist/mygo) 构建（MIT 许可证）。
- `internal/mdicon` 与 `symbols` 中的 24×24 圆角矢量符号几何定义参考标准 Material Design Icons（Apache-2.0）。
- 本项目遵循 [MIT License](LICENSE) 开源。
