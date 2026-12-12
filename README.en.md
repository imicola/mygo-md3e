<div align="center">

<h1>mygo-md3e</h1>

<p><strong>Pure-Go · Zero HTML / Zero WebView / Zero cgo Material Design 3 Expressive Native GPU Component Library</strong></p>

<p>
  Built on top of <a href="https://github.com/egoist/mygo">MyGo</a>'s native <code>ui</code> toolkit · Single codebase across Windows / macOS / Linux desktops and WebAssembly browsers
</p>

<!-- Core Status & Version Capsules -->
<p>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?style=flat&logo=go&logoColor=white" alt="Go 1.27.3+" /></a>
  <a href="https://github.com/imicola/mygo-md3e/releases"><img src="https://img.shields.io/badge/Version-v0.2.1-4A5D7A?style=flat&logo=github&logoColor=white" alt="v0.2.1" /></a>
  <img src="https://img.shields.io/badge/Pure_Go-CGO__ENABLED%3D0-2E7358?style=flat" alt="Pure Go CGO_ENABLED=0" />
  <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20WASM-334155?style=flat" alt="Platform Support" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-3B82F6?style=flat" alt="MIT License" /></a>
</p>

<!-- Design System & Architecture Capsules -->
<p>
  <img src="https://img.shields.io/badge/Design_System-Material_3_Expressive-475569?style=flat" alt="Material 3 Expressive" />
  <img src="https://img.shields.io/badge/Color-HCT%20%2F%20CAM16%20%C2%B7%207%20Variants%20%C2%B7%20SurfaceNeutral-4A5D7A?style=flat" alt="HCT Color Engine" />
  <img src="https://img.shields.io/badge/Motion-12%20Physics%20Springs%20(%CE%B6%20%E2%86%92%20c)-374151?style=flat" alt="12 Physics Springs" />
  <img src="https://img.shields.io/badge/Shapes-35%20Polygons%20%26%20Morph-52525B?style=flat" alt="35 Shapes & Morph" />
  <img src="https://img.shields.io/badge/Symbols-252%20Zero--Bloat%20Icons-3F51B5?style=flat" alt="252 Symbols" />
  <img src="https://img.shields.io/badge/Linking-Zero--Bloat%20DCE-1E293B?style=flat" alt="Zero-Bloat DCE" />
</p>

<p>
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="#component-panorama">Panorama</a> ·
  <a href="#flagship-examples">Examples</a> ·
  <a href="#built-with-mygo-md3e">Showcase</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#component--api-catalog">Catalog</a> ·
  <a href="docs/architecture.md">Architecture</a> ·
  <a href="docs/md3e-spec.md">MD3E Spec</a>
</p>

</div>

---

**mygo-md3e** is a pure-Go **Material Design 3 Expressive (MD3E)** native component library built on top of [MyGo](https://github.com/egoist/mygo)'s GPU-rendered `ui` toolkit (`github.com/egoist/mygo/ui`). Every widget is drawn directly in Go with **zero HTML, zero WebView, and zero cgo (`CGO_ENABLED=0`)**, delivering color science, spring physics, expressive shapes, desktop data surfaces, and modular extensions from a single codebase.

---

## Component Panorama

<div align="center">
  <img src="docs/assets/components-showcase.png" width="100%" alt="mygo-md3e Material Design 3 Expressive Component Panorama" />
  <p><sub>Rendered headlessly by <code>mygo-md3e</code> + <code>ui.NewTester</code> (<code>tokens.TonalSpot</code> + <code>tokens.SurfaceNeutral</code> desktop theme) · Covering <code>tokens</code>, <code>motion</code>, <code>shape</code>, <code>symbols</code>, core <code>md3e</code> widgets, and <code>charts</code> / <code>media</code> / <code>docview</code> extensions</sub></p>
</div>

---

Run `CGO_ENABLED=0 go run -tags md3e_charts ./examples/gallery` and open **Charts** in the gallery to compare line, bar, donut and metric views across themes, contrast levels and RTL. Line and sparkline glow is opt-in via `Glow`. See the [extension guide](docs/extension-design.md) and [visual audit](docs/visual-audit.md) in Chinese.

## Highlights

| Area | Engineering Capabilities |
| --- | --- |
| **Pure Go (`CGO_ENABLED=0`)** | Compiles and passes tests with zero cgo, zero HTML, and zero WebView, with verified cross-compilation for `windows`, `linux/amd64`, `darwin/arm64`, and `js/wasm`. |
| **HCT Color & Neutral Surfaces (`tokens`)** | Full HCT / CAM16 color space, `TonalPalette`, 7 `DynamicScheme` variants, 3 contrast levels with quantized sRGB contrast closure, 45+ semantic roles, **`tokens.SurfaceNeutral`** (`N <= 2`, `NV <= 3` clean desktop surfaces), and verbatim `ThemeFromColorScheme` pass-through. |
| **Physics Springs & Choreography (`motion`)** | 12 Expressive and Standard spring presets (Spatial & Effects) converting MD3E damping ratio $\zeta$ and stiffness $k$ to MyGo's viscous damping coefficient $c = 2\zeta\sqrt{k}$ (`Mass = 1`), with Oklab effect interpolation, L1–L5 choreography, and `ReduceMotion` frame settling. |
| **35 Shapes & Bidirectional Morphing (`shape`)** | Built-in `Circle` through `Heart` `RoundedPolygon` primitives with bijective cubic Bézier morphing rendered and clipped via `ui.Path`. |
| **Per-Icon Dead-Code Elimination (`symbols`)** | Zero `init()` registries across all packages; 252 rounded 24×24 vector symbols (`symbols.<Name>.Draw`) with verified per-icon DCE, plus isolated extension packages (`charts`, `media`, `docview`, `codeview`). |
| **Accessible, RTL & Headless-Testable** | Built over `ui.*Base` primitives with full keyboard navigation, screen reader semantics, `ui.RightToLeft` mirroring, and deterministic `ui.NewTester` + `ui/golden` verification. |

---

## Flagship Examples

The repository ships 4 runnable demos. `examples/workbench` combines a borderless `WindowTitleBar`, `AppShell`, `NavigationSidebar`, `TabStrip`, `SideSheet`, `CommandPalette`, `FindBar`, `ToastStack`, `charts`, `media`, `docview`, and virtualized 10K–100K row `DataTable`:

<div align="center">
  <table>
    <tr>
      <td align="center" width="50%">
        <img src="docs/assets/workbench-light.png" alt="Workbench Light SurfaceNeutral Preview" />
        <br />
        <sub><strong>Light · SurfaceNeutral</strong> — Crisp neutral desktop surface & live monitor</sub>
      </td>
      <td align="center" width="50%">
        <img src="docs/assets/workbench-dark.png" alt="Workbench Dark Nebula SurfaceNeutral Preview" />
        <br />
        <sub><strong>Dark · Nebula SurfaceNeutral</strong> — Low-chroma dark workbench & telemetry charts</sub>
      </td>
    </tr>
  </table>
</div>

| Example | Scope | Run Command |
| --- | --- | --- |
| [`examples/workbench`](examples/workbench) | **Flagship borderless multi-workspace app**: Monitor (live sparklines, Go runtime memory breakdown, 100K table), Media Studio (`SeedFromImage`, lightbox, players), Docs Workbench (`TreeView`, streaming Markdown, outline), and Settings | `CGO_ENABLED=0 go run ./examples/workbench` |
| [`examples/gallery`](examples/gallery) | **Full interactive 9-route gallery**: live controls for Seed Color, Variant, Contrast, Light/Dark, Motion Scheme, `ReduceMotion`, and RTL | `CGO_ENABLED=0 go run ./examples/gallery` |
| [`examples/desktop-demo`](examples/desktop-demo) | **PulseDesk compact desktop workstation**: `WindowTitleBar`, 3 density profiles, `ListDetailPane`, `SupportingPane`, `BentoGrid`, `ShapeButton`, `PillTabs`, `StatusPill` | `CGO_ENABLED=0 go run ./examples/desktop-demo` |
| [`examples/m2-demo`](examples/m2-demo) | **Standalone M1–M2 lab**: focused `tokens`, `motion`, and `shape` preview module | `cd examples/m2-demo && CGO_ENABLED=0 go run .` |

---

## Built with mygo-md3e

### [Glassous/BetterHRBUST](https://github.com/Glassous/BetterHRBUST) — Modern Academic Portal Client for Harbin University of Science and Technology

<p>
  <a href="https://github.com/Glassous/BetterHRBUST"><img src="https://img.shields.io/badge/GitHub-Glassous%2FBetterHRBUST-181717?style=flat&logo=github&logoColor=white" alt="Glassous/BetterHRBUST" /></a>
  <a href="https://github.com/Glassous/BetterHRBUST/tree/main/desktop"><img src="https://img.shields.io/badge/Desktop-Pure_Go_%2B_mygo--md3e_v0.2.0-4355B9?style=flat&logo=go&logoColor=white" alt="Desktop mygo-md3e" /></a>
  <a href="https://github.com/Glassous/BetterHRBUST/releases"><img src="https://img.shields.io/badge/Release-Windows%20%7C%20macOS%20%7C%20Linux-334155?style=flat" alt="Cross Platform Releases" /></a>
  <a href="https://github.com/Glassous/BetterHRBUST/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-MIT-2E7358?style=flat" alt="MIT License" /></a>
</p>

**[BetterHRBUST](https://github.com/Glassous/BetterHRBUST)** is a modern multi-platform academic administration client for Harbin University of Science and Technology (spanning Web, Userscript, Desktop, Android, and TUI). Its native desktop application ([`desktop/`](https://github.com/Glassous/BetterHRBUST/tree/main/desktop)) is built with **pure Go + [MyGo](https://github.com/egoist/mygo) + `mygo-md3e v0.2.0`**—delivering native Windows, macOS, and Linux binaries with zero cgo and no Node/Rust runtime:

- **Adaptive Shell & SideSheet**: Uses `md3e.AppShell` (`SidebarToTop`) with `md3e.WindowSizeClassOf` responsive breakpoints and a resizable `md3e.SideSheet` hosting an interactive AI Academic Assistant drawer.
- **Dynamic & Pixel-Matched Theming**: Combines `md3e.AnimatedThemeScope`, `md3e.ThemeFromSeed`, and `md3e.ThemeFromColorScheme` to support `#4355B9` brand indigo, Monet cover-color extraction, and `#F5F6FA` / `#0E1117` light/dark schemes aligned 1:1 with the Android Jetpack Compose client.
- **Full Academic Suite**: Direct institutional sync for timetables, 5-point GPA analytics, curriculum progress, exam countdowns, empty classroom lookup, and shared `storage.json` persistence with the TUI/CLI tools.

> Building an open-source app with `mygo-md3e`? Feel free to open an issue or PR to feature it here.

---

## Quick Start

### Requirements & Installation

- **Go 1.27.3+** (aligned with `github.com/egoist/mygo`).
- Depends directly on upstream `github.com/egoist/mygo` (`v0.10.1-0.20261126131133-611bbf74402f`) with no local checkout or `replace` directive needed.

```sh
go get github.com/imicola/mygo-md3e@latest
```

### Minimal Hello MD3E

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

### Key Conventions

1. **Single-pass construction & pointer state**: Every component takes `c *ui.Context` first and binds state via pointers (`*bool`, `*float64`, `*int`, `*string`, `*time.Time`). Never persist `ui.Element` or `*ui.Context`.
2. **Strict `c.Key(...)` ordering**: Call `c.Key(...)` before constructing stateful controls; call `e.Key(...)` on containers before reading element state or calling `ui.Local`.
3. **Theme propagation**: `md3e.ThemeScope` bridges `ui.Themed` so `ui.Overlay` popups automatically inherit the active theme. Chain `.Fill()` when wrapping full-window `.Fill()` / `.Grow(1)` containers.
4. **Neutral surfaces & custom schemes**: Pass `SurfaceStyle: tokens.SurfaceNeutral` for clean low-chroma desktop surfaces, or `md3e.ThemeFromColorScheme(cs, opts...)` for verbatim fixed color schemes.
5. **Spring physics**: Always build springs through `motion` (`motion.SpecOf` / `motion.Resolve`) rather than raw `ui.SpringOptions{Damping: ζ}` (`Damping` is physical $c = 2\zeta\sqrt{k}$).

---

## Architecture & Package Layout

```text
.
├── tokens/            # HCT/CAM16 color science, TonalPalette, DynamicScheme, cover extraction, shape/type/density tokens
├── motion/            # Expressive & Standard spring physics (ζ -> c conversion, 12 motion tokens)
├── shape/             # RoundedPolygon primitives, 35 built-in MD3E shapes, bijective cubic Bézier Morph
├── symbols/           # 252 zero-bloat rounded 24×24 vector symbols (per-icon DCE, Draw matches IconDraw)
├── internal/mdicon/   # Zero-registry 24×24 vector icons for library chrome
├── *.go               # Root md3e package: Theme/Surface/Typography/Ripple/Choreography & all core widgets
├── media/             # Opt-in extension: NetImage, ImageLightbox, VideoPlayer, AudioPlayerCard, MiniPlayer
├── charts/            # Opt-in extension: RingBuffer, AreaSparkline, StackedProgress, MetricCard, Line/Bar/DonutChart
├── docview/           # Opt-in extension: Markdown, MarkdownStream, CodeBlock, Callout, State, Outline
├── codeview/          # Opt-in extension: ThemeFromMD3E, FontFromMD3E, ScrollbarFromMD3E, ApplyToEditor, ApplyToDiff
├── docs/              # Architecture guide, MD3E spec, and README visual assets (docs/assets/)
└── examples/          # workbench, gallery, desktop-demo, and m2-demo
```

---

## Component & API Catalog

### Core Foundations

| Package / Area | Entry Points |
| --- | --- |
| **Design Tokens (`tokens`)** | `HCT`, `HCTFromColor`, `CAM16`, `ContrastRatio`, `TonalPalette`, `NewDynamicScheme` (7 Variants × 2 `SurfaceStyle` × 3 `Contrast`), `SeedFromImage` / `PaletteFromImage`, `ShapeScale`, `SizeTier`, `Density`, `TypographyScale`, `ElevationLevel` |
| **Motion & Shapes (`motion`, `shape`)** | `motion.Expressive`, `motion.Standard`, `FastSpatial`..`SlowEffects`, `SpecOf` / `Spring` / `Resolve` / `Snap`; `shape.All()` (35 shapes), `shape.NewMorph`, `DrawShape`, `DrawMorph`, `ClipShape`, `DrawCornerDecoration` |
| **Theme & Core (`md3e`)** | `ThemeFromSeed`, `ThemeFromColorScheme`, `ThemeScope`, `AnimatedThemeScope`, `LerpTheme`, `CurrentTheme`, `Surface`, `Text` / `TextWith` / `BodyText`..`DisplayText`, `TabularNums`, `AttachStateLayer`, `AttachRipple`, `ElasticIndicatorMotion` |
| **Vector Symbols (`symbols`)** | 252 rounded 24×24 icons across 7 domains (`symbols.Home`, `symbols.PlayArrow`, `symbols.Dashboard`, `symbols.Terminal`, etc.), `symbols.Custom` / `CustomEvenOdd` |

<details>
<summary><strong>Expand full catalog of 60+ widgets & extension subpackages</strong></summary>

- **Actions & Bars**: `Button`, `IconButton`, `ToggleIconButton`, `ShapeButton`, `MorphIconButton`, `IconBadge`, `ButtonGroup`, `ButtonGroupMulti`, `ButtonGroupActions`, `SplitButton`, `FAB`, `ExtendedFAB`, `FABMenu`, `FloatingToolbar`, `TopAppBar`, `SearchAppBar`, `ActionToolbar`
- **Selection & Inputs**: `Switch`, `Checkbox`, `CheckboxState`, `Radio`, `RadioGroup`, `Slider`, `RangeSlider`, `AssistChip`, `SuggestionChip`, `FilterChip`, `InputChip`, `ChipGroup`, `TextField`, `TextArea`, `SearchField`, `SearchBar`, `Select`, `Combobox`, `Autocomplete`, `TokenField`, `NumberInput`, `Stepper`, `EditableText`, `ColorPicker`, `ColorWell`, `Collapsible`, `Accordion`, `Form`, `FormField`, `SettingsGroup`
- **Progress & Feedback**: `LoadingIndicator`, `LinearProgress`, `LinearWavyProgress`, `CircularProgress`, `CircularWavyProgress`, `Badge`, `SmallBadge`, `BadgedBox`, `Tag`, `StatusPill`, `Avatar`, `SemanticTone`, `Skeleton`, `EmptyState`, `Banner`, `PlainTooltip`, `RichTooltip`, `SnackbarHost`, `ToastStack`, `PostSnackbar`
- **Containers, Navigation & Desktop Shell**: `Card`, `ElevatedCard`, `FilledCard`, `OutlinedCard`, `Divider`, `SwitchCard`, `ActionTile`, `List`, `VirtualList`, `GridView`, `DataTable`, `OutlineTable`, `DropZone`, `FileDropZone`, `NavigationBar`, `NavigationRail`, `NavigationSidebar`, `NavigationDrawer`, `PrimaryTabs`, `SecondaryTabs`, `PillTabs`, `SegmentedTabs`, `TabStrip`, `TreeView`, `Breadcrumb`, `Pagination`, `Carousel`, `AlertDialog`, `ConfirmDialog`, `PromptDialog`, `FullScreenDialog`, `Popover`, `BottomSheet`, `SideSheet`, `DropdownMenu`, `MenuButton`, `ContextMenu`, `Kbd`, `CommandPalette`, `FindBar`, `DatePicker`, `DateRangePicker`, `TimePicker`, `AppShell`, `WindowTitleBar`, `WindowController`, `StatusBar`, `RouterView`, `HistoryButtons`, `Link`, `PageTransition`, `AnimatedContent`, `AdaptiveScaffold`, `ListDetailPane`, `SupportingPane`, `BentoGrid`, `Image`
- **Opt-in Extensions**: `charts` (`RingBuffer`, `AreaSparkline`, `StackedProgress`, `MetricCard`, `LineChart`, `BarChart`, `DonutChart`), `media` (`NetImage`, `ImageLightbox`, `VideoPlayer`, `AudioPlayerCard`, `MiniPlayer`), `docview` (`Markdown`, `MarkdownStream`, `CodeBlock`, `Callout`, `State`, `Outline`), `codeview` (`ThemeFromMD3E`, `FontFromMD3E`, `ScrollbarFromMD3E`, `ApplyToEditor`, `ApplyToDiff`)

</details>

---

## Testing & Cross-Compilation

All UI tests run deterministically on `ui.NewTester` with a virtual clock (no `time.Sleep`, no OS window required), and `golden_test.go` verifies text-free geometry via `github.com/egoist/mygo/ui/golden`:

```sh
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go vet ./...
go tool mygo vet
CGO_ENABLED=0 go test -count=1 ./...

CGO_ENABLED=0 go build -o NUL ./examples/gallery
cd examples/m2-demo && CGO_ENABLED=0 go vet ./... && go tool mygo vet && CGO_ENABLED=0 go test -count=1 ./... && cd ../..

GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=js      GOARCH=wasm  go build ./...
```

---

## Acknowledgments & License

- Built on [MyGo](https://github.com/egoist/mygo) (MIT License).
- Built-in 24×24 icon geometry in `internal/mdicon` and `symbols` follows standard Material Icons (Apache-2.0).
- Released under the [MIT License](LICENSE).
