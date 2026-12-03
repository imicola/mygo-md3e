package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/charts"
	"github.com/imicola/mygo-md3e/docview"
	"github.com/imicola/mygo-md3e/media"
	"github.com/imicola/mygo-md3e/shape"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

//go:embed testdata/mygo_meisekiha.jpg
var mygoCoverJPEG []byte

func loadShowcaseCover(t *testing.T) image.Image {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(mygoCoverJPEG))
	if err != nil {
		t.Fatalf("decode mygo cover jpeg: %v", err)
	}
	return img
}

func showcaseCard(c *ui.Context, th *md3e.Theme, title, pkgTag string, body func()) ui.Element {
	cs := th.Colors
	el := md3e.Surface(c, md3e.SurfaceOptions{
		Color:      cs.SurfaceContainerLowest,
		ShapeScale: tokens.ShapeExtraLarge,
		Elevation:  tokens.Level1,
		Hairline:   true,
	}).FillWidth().Padding(14).Column().Gap(10)
	el.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			md3e.Text(c, title, tokens.TitleSmall, true).TextColor(cs.OnSurface)
			if pkgTag != "" {
				md3e.Tag(c, pkgTag, md3e.TagOptions{
					Tone:    md3e.TonePrimary,
					Variant: md3e.TagOutlined,
				})
			}
		})
		md3e.Divider(c)
		body()
	})
	return el
}

// TestReadmeComponentShowcaseExport renders a comprehensive Material Design 3
// Expressive component panorama image for README.md via headless ui.Tester.
// When MD3E_EXPORT_BOARD_DIR is set, writes components-showcase.png there;
// otherwise verifies rendering into t.TempDir().
func TestReadmeComponentShowcaseExport(t *testing.T) {
	outDir := strings.TrimSpace(os.Getenv("MD3E_EXPORT_BOARD_DIR"))
	if outDir == "" {
		outDir = t.TempDir()
	} else if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %q: %v", outDir, err)
	}

	appData := newApp()
	appData.mon.running = false
	t.Cleanup(appData.media.close)

	coverImg := loadShowcaseCover(t)
	coverBmp := ui.NewBitmap(coverImg)

	th := md3e.ThemeFromSeed(ui.Hex("#4A5D7A"), md3e.ThemeOptions{
		Variant:      tokens.Neutral,
		SurfaceStyle: tokens.SurfaceNeutral,
		Density:      tokens.DensityDesktop,
		ReduceMotion: false,
	})

	const boardW, boardH = 1560, 1856

	// Interactive widget states for realistic visual rendering.
	morphOn := true
	btnGroupSel := 1
	tfText := "api.mygo.dev"
	searchText := ""
	swOn := true
	swOff := false
	chkOn := true
	chkMixed := ui.CheckMixed
	radioSel := 1
	sliderVal := 0.60
	rangeLo, rangeHi := 0.25, 0.75
	filterA := true
	filterB := false
	stepperVal := 8.0
	portVal := 8443.0
	accentCol := ui.Hex("#4A5D7A")
	selectVal := "neutral"
	tokenList := []string{"Go", "MD3E", "WASM"}
	tokenQuery := ""
	releaseTitle := "MyGo MD3E Desktop Studio"
	collOpen := true
	navSel := 1
	pillTabSel := 0
	segTabSel := 1
	primTabSel := 0
	pageVal := 3
	activeDocTab := "spec"
	switchCardOn := true
	listSel := 0
	var treeSel any = "docs/guide.md"
	treeOpen := true
	tableSel := 0
	showTooltip := false
	playing := true
	dateVal := time.Date(2026, time.December, 3, 0, 0, 0, 0, time.Local)
	clockVal := time.Date(2026, time.December, 3, 14, 35, 0, 0, time.Local)

	morphSample := shape.NewMorph(shape.Square(), shape.SoftBurst())
	noGlow := false
	sparkRing := charts.NewRingBuffer(16)
	for _, v := range []float64{24, 78, 38, 102, 46, 126, 34, 114, 52, 138, 44, 118, 66, 134, 82, 128} {
		sparkRing.Push(v)
	}

	tt := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, th, func() {
			cs := th.Colors
			heroGrad := ui.LinearGradient{
				From:  cs.SurfaceContainerHigh.MixOklab(cs.SurfaceContainerLowest, 0.35),
				To:    cs.SurfaceContainerLow,
				Angle: 10,
				Oklab: true,
			}

			ui.Column(c).Size(boardW, boardH).Background(cs.SurfaceContainerLow).Padding(24).Gap(16).Children(func() {
				// ── Hero Banner ───────────────────────────────────────────────────────────────
				md3e.Surface(c, md3e.SurfaceOptions{
					LinearGradient: &heroGrad,
					ShapeScale:     tokens.ShapeExtraLarge,
					Elevation:      tokens.Level1,
					Hairline:       true,
				}).FillWidth().Padding(14, 20, 14, 20).Row().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(16).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
						md3e.IconBadge(c, symbols.AutoAwesome.Draw, md3e.IconBadgeOptions{
							Variant:       md3e.IconBadgeFilled,
							ContainerSize: 44,
							IconSize:      22,
							Shape:         shape.SoftBurst(),
							Label:         "Brand emblem",
						})
						ui.Column(c).Gap(2).Children(func() {
							md3e.Text(c, "mygo-md3e · Material Design 3 Expressive 组件全景", tokens.HeadlineSmall, true)
							md3e.Text(c, "Pure Go GPU UI · Tokens · Spring Motion · 35 Shapes · 252 Symbols · Desktop & WebAssembly", tokens.BodySmall).
								TextColor(cs.OnSurfaceVariant)
						})
					})
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						md3e.StatusPill(c, "v0.2.0", md3e.StatusPillOptions{Tone: md3e.TonePrimary})
						md3e.StatusPill(c, "CGO_ENABLED=0", md3e.StatusPillOptions{Tone: md3e.ToneSuccess})
						md3e.Tag(c, "Zero-Bloat DCE", md3e.TagOptions{Tone: md3e.ToneTertiary})
						md3e.Kbd(c, md3e.KeyChord{Mods: ui.Ctrl, Key: ui.KeyK})
					})
				})

				// ── Band 1: Balanced 3-Column Bento Grid ─────────────────────────────────────
				ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Stretch).Children(func() {
					// ── Column 1: Tokens, Shapes, Actions, Selection & Form Inputs ───────────
					ui.Column(c).Width(493).Gap(14).Children(func() {
						// 1A: Tokens & Shapes
						showcaseCard(c, th, "设计令牌与 35 种几何形状", "tokens · shape", func() {
							swatches := []struct {
								name string
								bg   ui.Color
								fg   ui.Color
							}{
								{"Primary", cs.Primary, cs.OnPrimary},
								{"PrimaryC", cs.PrimaryContainer, cs.OnPrimaryContainer},
								{"Secondary", cs.Secondary, cs.OnSecondary},
								{"Tertiary", cs.Tertiary, cs.OnTertiary},
								{"Error", cs.Error, cs.OnError},
								{"Surface", cs.SurfaceContainerHigh, cs.OnSurface},
							}
							ui.Row(c).FillWidth().Gap(6).Children(func() {
								for _, sw := range swatches {
									ui.Box(c).Grow(1).Height(32).Radius(10).Background(sw.bg).
										Border(1, cs.OutlineVariant.Alpha(0.45)).Center().Children(func() {
										md3e.Text(c, sw.name, tokens.LabelSmall, true).TextColor(sw.fg)
									})
								}
							})
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
								polys := []*shape.RoundedPolygon{
									shape.Circle(), shape.Cookie9Sided(), shape.Sunny(),
									shape.SoftBurst(), shape.Clover4Leaf(), shape.Gem(), shape.Heart(),
								}
								for idx, poly := range polys {
									pPoly := poly
									box := ui.Box(c).Size(34, 34)
									tint := cs.Primary
									if idx%3 == 1 {
										tint = cs.Secondary
									} else if idx%3 == 2 {
										tint = cs.OnSurfaceVariant
									}
									box.Draw(func(p *ui.Painter, r ui.Rect) {
										shape.DrawShape(p, pPoly, r, tint)
									})
								}
								ui.Box(c).Width(1).Height(26).Background(cs.OutlineVariant.Alpha(0.6))
								for _, tFrac := range []float32{0.0, 0.5, 1.0} {
									frac := tFrac
									mBox := ui.Box(c).Size(34, 34)
									mBox.Draw(func(p *ui.Painter, r ui.Rect) {
										shape.DrawMorph(p, morphSample, frac, r, cs.Primary)
									})
								}
							})
						})

						// 1B: Actions & Bars
						showcaseCard(c, th, "动作按钮、异形形变与浮动工具栏", "md3e · actions", func() {
							ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
								md3e.Button(c.Key("sc-btn-filled"), "Filled", md3e.ButtonOptions{Variant: md3e.ButtonFilled, Size: tokens.SizeXS})
								md3e.Button(c.Key("sc-btn-tonal"), "Tonal", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeXS})
								md3e.Button(c.Key("sc-btn-elev"), "Elevated", md3e.ButtonOptions{Variant: md3e.ButtonElevated, Size: tokens.SizeXS})
								md3e.Button(c.Key("sc-btn-out"), "Outlined", md3e.ButtonOptions{Variant: md3e.ButtonOutlined, Size: tokens.SizeXS})
								md3e.Button(c.Key("sc-btn-txt"), "Text", md3e.ButtonOptions{Variant: md3e.ButtonText, Size: tokens.SizeXS})
							})
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
								md3e.ShapeButton(c.Key("sc-sb-cookie"), "Cookie", symbols.Star.Draw, md3e.ShapeButtonOptions{
									Variant: md3e.ShapeButtonTonal, Size: tokens.SizeS, Shape: shape.Cookie9Sided(),
								})
								md3e.ShapeButton(c.Key("sc-sb-sunny"), "Sunny", symbols.Bolt.Draw, md3e.ShapeButtonOptions{
									Variant: md3e.ShapeButtonOutlined, Size: tokens.SizeS, Shape: shape.Sunny(),
								})
								md3e.ShapeButton(c.Key("sc-sb-heart"), "Heart", symbols.Favorite.Draw, md3e.ShapeButtonOptions{
									Variant: md3e.ShapeButtonFilled, Size: tokens.SizeS, Shape: shape.Heart(),
								})
								md3e.MorphIconButton(c.Key("sc-morph"), &morphOn, "Play toggle", symbols.PlayArrow.Draw, md3e.MorphIconButtonOptions{
									Variant: md3e.ShapeButtonFilled, Size: tokens.SizeS,
									Shape: shape.Cookie9Sided(), SelectedShape: shape.Circle(), SelectedIcon: symbols.Pause.Draw,
								})
								md3e.FAB(c.Key("sc-fab"), "Add", symbols.Add.Draw, md3e.FABOptions{Size: md3e.FABSizeSmall, Color: md3e.FABTertiary})
								md3e.ExtendedFAB(c.Key("sc-efab"), "Compose", symbols.Edit.Draw, md3e.ExtendedFABOptions{Color: md3e.FABPrimary})
							})
							ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Wrap().Children(func() {
								md3e.ButtonGroup(c.Key("sc-bg"), &btnGroupSel, []md3e.ButtonGroupItem{
									{Label: "Day"}, {Label: "Week"}, {Label: "Month"},
								}, md3e.ButtonGroupOptions{
									Kind: md3e.ButtonGroupConnected, Variant: md3e.ButtonFilled, Size: tokens.SizeXS, Label: "Range",
								})
								_, _, _, _ = md3e.SplitButton(c.Key("sc-split"), "Deploy", md3e.SplitButtonOptions{
									Variant: md3e.ButtonTonal, Size: tokens.SizeXS, LeadingIcon: symbols.Check.Draw,
								})
							})
							md3e.FloatingToolbar(c.Key("sc-toolbar"), []md3e.FloatingToolbarItem{
								{Label: "Edit", Icon: symbols.Edit.Draw},
								{Label: "Copy", Icon: symbols.ContentCopy.Draw},
								{Label: "Share", Icon: symbols.Share.Draw},
								{Label: "Bookmark", Icon: symbols.Bookmark.Draw},
							}, md3e.FloatingToolbarOptions{
								Tone: md3e.ToolbarVibrant,
								Fab: &md3e.FloatingToolbarFab{
									Label: "Create", Icon: symbols.Add.Draw, Color: md3e.FABPrimary,
								},
							})
						})

						// 1C: Selection & Inputs
						showcaseCard(c, th, "选择控件、滑块与表单输入", "md3e · inputs", func() {
							ui.Row(c).FillWidth().Gap(10).Children(func() {
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									md3e.TextField(c.Key("sc-tf"), &tfText, md3e.TextFieldOptions{
										Variant:     md3e.TextFieldOutlined,
										Label:       "Endpoint",
										LeadingIcon: symbols.Public.Draw,
									}).FillWidth()
								})
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									md3e.SearchBar(c.Key("sc-sb"), &searchText, md3e.SearchOptions{
										Label:        "Search",
										Placeholder:  "Search...",
										ShortcutHint: "Ctrl+K",
									}).FillWidth()
								})
							})
							ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
								ui.Column(c).Gap(6).Children(func() {
									md3e.Switch(c.Key("sc-sw1"), &swOn, md3e.SwitchOptions{
										Label: "Synced", OnIcon: symbols.Check.Draw, OffIcon: symbols.Close.Draw,
									})
									md3e.Switch(c.Key("sc-sw2"), &swOff, md3e.SwitchOptions{Label: "Offline"})
								})
								ui.Column(c).Gap(4).Children(func() {
									md3e.Checkbox(c.Key("sc-chk1"), &chkOn, md3e.CheckboxOptions{Label: "Checked"})
									md3e.CheckboxState(c.Key("sc-chk2"), &chkMixed, md3e.CheckboxOptions{Label: "Mixed"})
								})
								md3e.RadioGroup(c, func() {
									md3e.Radio(c.Key("sc-r0"), &radioSel, 0, "Standard")
									md3e.Radio(c.Key("sc-r1"), &radioSel, 1, "Expressive")
								}, md3e.RadioGroupOptions{Label: "Scheme"})
							})
							ui.Row(c).FillWidth().Gap(14).Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
									md3e.Text(c, "Discrete Slider", tokens.LabelSmall).TextColor(cs.OnSurfaceVariant)
									md3e.Slider(c.Key("sc-sl"), &sliderVal, 0, 1, md3e.SliderOptions{
										Label: "Intensity", Step: 0.2,
									}).FillWidth()
								})
								ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
									md3e.Text(c, "Range Slider", tokens.LabelSmall).TextColor(cs.OnSurfaceVariant)
									md3e.RangeSlider(c.Key("sc-rsl"), &rangeLo, &rangeHi, 0, 1, md3e.RangeSliderOptions{
										Label: "Window", Step: 0.05,
									}).FillWidth()
								})
							})
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
								md3e.FilterChip(c.Key("sc-fc1"), &filterA, "MD3E", md3e.FilterChipOptions{LeadingIcon: symbols.Check.Draw})
								md3e.FilterChip(c.Key("sc-fc2"), &filterB, "RTL", md3e.FilterChipOptions{})
								md3e.InputChip(c.Key("sc-ic"), "Pure Go", md3e.InputChipOptions{OnRemove: func() {}})
								md3e.Stepper(c.Key("sc-stp"), &stepperVal, 1, 16, 1, md3e.StepperOptions{
									Label: "Threads", ShowValue: true,
								})
								md3e.ColorWell(c.Key("sc-cw"), &accentCol, md3e.ColorWellOptions{
									Label: "Seed", ShowHex: true,
								})
							})
						})

						// 1D: Select, NumberInput, TokenField, EditableText & Collapsible
						showcaseCard(c, th, "下拉选择、步进器、可编辑标题与折叠面板", "md3e · structured", func() {
							ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									md3e.Select(c.Key("sc-sel"), &selectVal, []md3e.SelectChoice[string]{
										{Value: "neutral", Label: "Neutral"},
										{Value: "tonal", Label: "TonalSpot"},
										{Value: "fidelity", Label: "Fidelity"},
									}, md3e.SelectOptions[string]{
										Label: "Dynamic Variant", Variant: md3e.TextFieldOutlined,
									}).FillWidth()
								})
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									md3e.NumberInput(c.Key("sc-num"), &portVal, 1, 65535, 1, md3e.NumberInputOptions{
										Variant: md3e.TextFieldOutlined, Label: "Port", Suffix: "tcp",
									}).FillWidth()
								})
							})
							md3e.TokenField(c.Key("sc-tok"), &tokenList, []string{"Go", "MD3E", "WASM", "Linux"}, md3e.TokenFieldOptions{
								Label: "Build Targets", Query: &tokenQuery,
							}).FillWidth()
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
								md3e.Text(c, "Inline Rename:", tokens.LabelMedium).TextColor(cs.OnSurfaceVariant)
								md3e.EditableText(c.Key("sc-edit"), &releaseTitle, md3e.EditableTextOptions{
									Role: tokens.TitleSmall, Emphasized: true, Label: "Workspace title",
								})
							})
							md3e.Collapsible(c.Key("sc-coll"), "L4 Collapsible · Spring Height Transition", &collOpen, func() {
								md3e.Text(c, "Supports SingleOpen Accordions, focus evacuation, and ReduceMotion instant snap.", tokens.BodySmall).
									TextColor(cs.OnSurfaceVariant)
							})
						}).Grow(1)
					})

					// ── Column 2: Progress, Feedback, Navigation & Containers ────────────────
					ui.Column(c).Width(493).Gap(14).Children(func() {
						// 2A: Progress, Loading & Status
						showcaseCard(c, th, "加载变形器、波浪进度条与语义状态", "md3e · feedback", func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
								md3e.LoadingIndicator(c, md3e.LoadingOptions{Style: md3e.LoadingStandard, Size: 42, Label: "Loading"})
								md3e.LoadingIndicator(c, md3e.LoadingOptions{Style: md3e.LoadingContained, Size: 42, Label: "Contained loading"})
								md3e.CircularProgress(c, 0.68, md3e.ProgressOptions{Size: 40, Label: "Circular progress"})
								md3e.CircularWavyProgress(c, 0.72, md3e.ProgressOptions{Size: 44, Thickness: 4.2, Label: "Wavy circular progress"})
								md3e.BadgedBox(c, func() {
									md3e.IconButton(c, "Inbox", symbols.Inbox.Draw, md3e.IconButtonOptions{Variant: md3e.IconButtonTonal, Size: tokens.SizeS})
								}, func() ui.Element {
									return md3e.Badge(c, "12", md3e.BadgeOptions{})
								}, md3e.BadgedBoxOptions{Label: "12 unread"})
								md3e.BadgedBox(c, func() {
									md3e.IconButton(c, "Alerts", symbols.Star.Draw, md3e.IconButtonOptions{Variant: md3e.IconButtonOutlined, Size: tokens.SizeS})
								}, func() ui.Element {
									return md3e.SmallBadge(c, md3e.BadgeOptions{})
								}, md3e.BadgedBoxOptions{Label: "Alert dot"})
							})
							ui.Column(c).FillWidth().Gap(8).Children(func() {
								md3e.LinearProgress(c, 0.62, md3e.ProgressOptions{Buffer: 0.84, Label: "Buffered linear"})
								md3e.LinearWavyProgress(c, 0.56, md3e.ProgressOptions{Thickness: 4.5, Label: "Wavy linear"})
							})
							ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
								md3e.StatusPill(c, "Running", md3e.StatusPillOptions{Tone: md3e.ToneSuccess})
								md3e.StatusPill(c, "Synced", md3e.StatusPillOptions{Tone: md3e.TonePrimary})
								md3e.StatusPill(c, "Degraded", md3e.StatusPillOptions{Tone: md3e.ToneWarning, Outlined: true})
								md3e.Tag(c, "Secondary", md3e.TagOptions{Tone: md3e.ToneSecondary})
								md3e.Tag(c, "Tertiary", md3e.TagOptions{Tone: md3e.ToneTertiary})
								md3e.Tag(c, "Error", md3e.TagOptions{Tone: md3e.ToneError})
							})
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
									md3e.Avatar(c, md3e.AvatarOptions{Text: "Aurora", Size: 38, Shape: shape.Cookie9Sided(), Status: md3e.AvatarStatusOnline, Label: "Aurora"})
									md3e.Avatar(c, md3e.AvatarOptions{Text: "MyGo", Size: 38, Tone: md3e.ToneTertiary, HasTone: true, Status: md3e.AvatarStatusBusy, Label: "MyGo"})
									md3e.Avatar(c, md3e.AvatarOptions{Text: "UI", Size: 38, Shape: shape.Sunny(), Status: md3e.AvatarStatusAway, Label: "UI"})
								})
								ui.Column(c).Grow(1).Gap(5).Children(func() {
									md3e.Skeleton(c, md3e.SkeletonOptions{Height: 10, Static: true, Label: "Loading line 1"})
									md3e.Skeleton(c, md3e.SkeletonOptions{Width: 140, Height: 10, Shape: md3e.SkeletonPill, Static: true, Label: "Loading line 2"})
								})
							})
						})

						// 2B: Navigation & Tabs
						showcaseCard(c, th, "导航栏、胶囊标签、多文档页签与分页", "md3e · navigation", func() {
							md3e.NavigationBar(c, []md3e.NavigationDestination{
								{Label: "Home", Icon: symbols.Home.Draw},
								{Label: "Inbox", Icon: symbols.Inbox.Draw, Badge: "3"},
								{Label: "Apps", Icon: symbols.Apps.Draw},
								{Label: "Settings", Icon: symbols.Settings.Draw, SmallBadge: true},
							}, md3e.NavigationBarOptions{
								Selected: &navSel, Labels: md3e.NavigationLabelsAlways, Label: "Demo nav bar",
							})
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
								md3e.PillTabs(c.Key("sc-ptabs"), []md3e.TabItem{
									{Label: "Overview", Icon: symbols.Dashboard.Draw},
									{Label: "Tokens", Badge: "45"},
									{Label: "Specs"},
								}, md3e.PillTabsOptions{Selected: &pillTabSel, Label: "Pill tabs"})
								md3e.SegmentedTabs(c.Key("sc-stabs"), []md3e.TabItem{
									{Label: "1D"}, {Label: "1W"}, {Label: "1M"},
								}, md3e.PillTabsOptions{Selected: &segTabSel, Label: "Time range"})
							})
							md3e.PrimaryTabs(c.Key("sc-primtabs"), []md3e.TabItem{
								{Label: "Components", Icon: symbols.Apps.Draw},
								{Label: "Motion", Icon: symbols.Bolt.Draw},
								{Label: "Symbols", Icon: symbols.Star.Draw},
							}, md3e.TabsOptions{Selected: &primTabSel, Label: "Primary tabs"})
							md3e.TabStrip(c.Key("sc-tabstrip"), &activeDocTab, []md3e.DocumentTab{
								{ID: "home", Title: "Home", Icon: symbols.Home.Draw, Pinned: true},
								{ID: "spec", Title: "theme.go", Icon: symbols.Article.Draw, Dirty: true},
								{ID: "readme", Title: "README.md", Icon: symbols.Description.Draw},
							}, md3e.TabStripOptions{Label: "Docs", OnNew: func() {}})
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Wrap().Children(func() {
								md3e.Breadcrumb(c.Key("sc-bc"), []md3e.BreadcrumbItem{
									{Label: "Root", Icon: symbols.Home.Draw, OnClick: func() {}},
									{Label: "Core", OnClick: func() {}},
									{Label: "Nav"},
								}, md3e.BreadcrumbOptions{Label: "Path"})
								md3e.Pagination(c.Key("sc-pg"), &pageVal, 12, md3e.PaginationOptions{
									MaxButtons: 5, Label: "Pager",
								})
							})
						})

						// 2C: Containers, SwitchCard, List, TreeView & Banner
						showcaseCard(c, th, "快捷开关卡、分段列表、层级树与横幅", "md3e · containers", func() {
							md3e.SwitchCard(c.Key("sc-scard"), "Dynamic HCT Palette", &switchCardOn, md3e.SwitchCardOptions{
								Subtitle:    "CAM16 perceptual contrast closure",
								LeadingIcon: symbols.Palette.Draw,
								Hairline:    true,
							})
							ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									md3e.List(c.Key("sc-list"), []md3e.ListItem{
										{Key: "inbox", Headline: "Inbox", SupportingText: "3 unread", Icon: symbols.Inbox.Draw, Meta: "3"},
										{Key: "star", Headline: "Starred", SupportingText: "Pinned", Icon: symbols.Star.Draw},
										{Key: "arch", Headline: "Archive", SupportingText: "Synced", Icon: symbols.Archive.Draw},
									}, md3e.ListOptions{Segmented: true, Selected: &listSel, Label: "Folders"})
								})
								ui.Column(c).Width(206).Gap(8).Children(func() {
									md3e.Surface(c, md3e.SurfaceOptions{
										Color:      cs.SurfaceContainerLow,
										ShapeScale: tokens.ShapeMedium,
										Hairline:   true,
									}).FillWidth().Padding(8).Children(func() {
										md3e.TreeView(c.Key("sc-tree"), []md3e.TreeNode{
											{
												Key: "docs", Label: "docs", Icon: symbols.FolderOpen.Draw, Open: &treeOpen,
												Children: []md3e.TreeNode{
													{Key: "docs/guide.md", Label: "guide.md", Icon: symbols.Description.Draw},
													{Key: "docs/spec.md", Label: "spec.md", Icon: symbols.Article.Draw},
												},
											},
										}, md3e.TreeViewOptions{Selected: &treeSel, ShowIndentGuides: true, Label: "Files"})
									})
									md3e.Banner(c, "180+ headless tests passed", md3e.BannerOptions{
										Tone: md3e.TonePrimary, Icon: symbols.CheckCircle.Draw, Label: "Status banner",
									})
								})
							})
							md3e.ActionTile(c.Key("sc-tile"), "Interactive Gallery", md3e.ActionTileOptions{
								Subtitle:    "9 routes · Live Seed, Contrast & RTL",
								LeadingIcon: symbols.Dashboard.Draw,
								Meta:        "./examples/gallery",
								Hairline:    true,
								OnClick:     func() {},
							})
						}).Grow(1)
					})

					// ── Column 3: Charts, Media, DocView & DataTable ──────────────────────────
					ui.Column(c).Width(494).Gap(14).Children(func() {
						// 3A: Charts
						showcaseCard(c, th, "实时仪表盘指标与统计图表", "charts", func() {
							ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Stretch).Children(func() {
								ui.Box(c).Grow(1).MinWidth(0).Children(func() {
									col0 := charts.SeriesColor(th, 0)
									charts.MetricCard(c.Key("sc-mcard"), charts.MetricCardOptions{
										Title:      "Throughput",
										Icon:       symbols.TrendingUp.Draw,
										Badge:      "Live",
										BadgeTone:  md3e.TonePrimary,
										AccentGlow: &noGlow,
										Value:      "128.4",
										Unit:       "MB/s",
										Secondary:  "Peak 138.0 MB/s",
										ValueColor: col0,
										Sparkline: &charts.AreaSparklineOptions{
											Ring:         sparkRing,
											Color:        col0,
											Height:       60,
											StrokeWidth:  2.4,
											Glow:         &noGlow,
											ShowEndDot:   true,
											BaselineZero: false,
											Label:        "Throughput trend",
										},
									})
								})
								md3e.Surface(c, md3e.SurfaceOptions{
									Color:      cs.SurfaceContainerLow,
									ShapeScale: tokens.ShapeLarge,
									Hairline:   true,
								}).Width(220).Padding(10).Center().Children(func() {
									charts.DonutChart(c.Key("sc-donut"), []charts.DonutSlice{
										{Label: "Core", Value: 46},
										{Label: "UI", Value: 34},
										{Label: "Charts", Value: 20},
									}, charts.DonutChartOptions{
										Size:           104,
										CenterTitle:    "100%",
										CenterSubtitle: "Pure Go",
										LegendBelow:    true,
										ShowTooltip:    &showTooltip,
										Label:          "Bundle split",
									})
								})
							})
							charts.StackedProgress(c.Key("sc-stack"), []charts.StackedSegment{
								{Label: "Heap", Value: 48, ValueLabel: "1.2 MiB"},
								{Label: "Cache", Value: 32, ValueLabel: "680 KiB"},
								{Label: "Stack", Value: 20, ValueLabel: "210 KiB"},
							}, charts.StackedProgressOptions{
								Total:      100,
								ShowLegend: true,
								Label:      "Memory footprint",
							})
							charts.BarChart(c.Key("sc-bar"), []charts.BarSeries{
								{Name: "Desktop", Values: []float64{64, 78, 86, 95}},
								{Name: "WASM", Values: []float64{48, 62, 74, 88}},
							}, charts.BarChartOptions{
								Categories: []string{"Q1", "Q2", "Q3", "Q4"},
								Height:     130,
								Label:      "Platform throughput",
							})
						})

						// 3B: Media & DocView
						showcaseCard(c, th, "音视频媒体扩展与流式 Markdown 文档", "media · docview", func() {
							track := media.TrackInfo{
								Title:        "春日影 (MyGO!!!!! ver.)",
								Artist:       "MyGO!!!!! · 迷跡波",
								Artwork:      coverBmp,
								ArtworkImage: coverImg,
								Position:     78 * time.Second,
								Duration:     252 * time.Second,
								Buffered:     0.85,
							}
							media.MiniPlayer(c.Key("sc-mini"), track, media.MiniPlayerOptions{
								Playing:      &playing,
								DynamicColor: false,
								Label:        "Mini player",
							})
							docview.Callout(c, docview.CalloutNote, nil, docview.CalloutOptions{
								Title: "Zero-Bloat Per-Icon DCE",
								Text:  "No init() registries: binaries link only the widgets and symbols they call.",
							})
							docview.CodeBlock(c.Key("sc-code"), `md3e.ThemeScope(c, th, func() {
    md3e.Button(c.Key("go"), "Launch",
        md3e.ButtonOptions{LeadingIcon: symbols.Bolt.Draw})
})`, docview.CodeBlockOptions{
								Language:        "go",
								Title:           "hello.go",
								ShowLineNumbers: true,
								Wrap:            true,
							})
						})

						// 3C: Virtualized DataTable
						showcaseCard(c, th, "虚拟化数据表与单行数据高亮", "md3e · datatable", func() {
							cols := []md3e.DataTableColumn{
								{Title: "Package", Width: 135, Mono: true},
								{Title: "Status", Width: 115},
								{Title: "Alloc", Width: 0, MinWidth: 90, Numeric: true},
							}
							rows := [][3]string{
								{"tokens", "Verified", "0 B"},
								{"motion", "Verified", "0 B"},
								{"shape", "Verified", "0 B"},
								{"charts", "Verified", "128 B"},
								{"docview", "Verified", "96 B"},
							}
							ui.Box(c).FillWidth().Grow(1).MinHeight(180).Children(func() {
								md3e.DataTable(c.Key("sc-table"), cols, len(rows), func(row, col int) {
									if col == 2 {
										md3e.DataTableCellText(c, rows[row][col], md3e.DataTableCellOptions{Numeric: true})
									} else {
										md3e.DataTableCellText(c, rows[row][col])
									}
								}, md3e.DataTableOptions{
									Selected:  &tableSel,
									Hairline:  true,
									RoundRows: true,
									RowHeight: 34,
									Label:     "Module verification",
								}).Fill()
							})
						}).Grow(1)
					})
				})

				// ── Band 2: Full-Width Pickers, Cards & Dialog Strip ─────────────────────────
				ui.Row(c).FillWidth().Grow(1).Gap(16).AlignItems(ui.Stretch).Children(func() {
					// DatePicker
					md3e.Surface(c, md3e.SurfaceOptions{
						Color:      cs.SurfaceContainerLowest,
						ShapeScale: tokens.ShapeExtraLarge,
						Elevation:  tokens.Level1,
						Hairline:   true,
					}).Padding(14).Column().Gap(10).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							md3e.Text(c, "日期选择器", tokens.TitleSmall, true)
							md3e.Tag(c, "DatePicker", md3e.TagOptions{Tone: md3e.ToneSecondary, Variant: md3e.TagOutlined})
						})
						md3e.DatePicker(c.Key("sc-date"), &dateVal, md3e.DatePickerOptions{Label: "Release date"})
					})

					// TimePicker
					md3e.Surface(c, md3e.SurfaceOptions{
						Color:      cs.SurfaceContainerLowest,
						ShapeScale: tokens.ShapeExtraLarge,
						Elevation:  tokens.Level1,
						Hairline:   true,
					}).Padding(14).Column().Gap(10).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							md3e.Text(c, "时钟表盘选择器", tokens.TitleSmall, true)
							md3e.Tag(c, "TimePicker", md3e.TagOptions{Tone: md3e.ToneSecondary, Variant: md3e.TagOutlined})
						})
						md3e.TimePicker(c.Key("sc-time"), &clockVal, md3e.TimePickerOptions{
							HourCycle: 24, Label: "Schedule time",
						})
					})

					// Right Panel: 3 Cards, Dialog, Snackbar & Shortcut Caps
					md3e.Surface(c, md3e.SurfaceOptions{
						Color:      cs.SurfaceContainerLowest,
						ShapeScale: tokens.ShapeExtraLarge,
						Elevation:  tokens.Level1,
						Hairline:   true,
					}).Grow(1).MinWidth(0).Padding(14).Column().Gap(12).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							md3e.Text(c, "表面层级卡片、对话框与桌面通知栈", tokens.TitleSmall, true)
							md3e.Tag(c, "Cards · Dialog · Toast · Kbd", md3e.TagOptions{Tone: md3e.TonePrimary, Variant: md3e.TagOutlined})
						})
						md3e.Divider(c)
						// 3 Card Variants
						ui.Row(c).FillWidth().Gap(10).Children(func() {
							md3e.ElevatedCard(c, func() {
								ui.Column(c).Gap(4).Children(func() {
									md3e.Text(c, "ElevatedCard", tokens.TitleSmall, true)
									md3e.Text(c, "Level 1 shadow + SurfaceContainerLow", tokens.BodySmall).TextColor(cs.OnSurfaceVariant)
								})
							}, md3e.CardOptions{Label: "ElevatedCard"}).Grow(1)
							md3e.FilledCard(c, func() {
								ui.Column(c).Gap(4).Children(func() {
									md3e.Text(c, "FilledCard", tokens.TitleSmall, true)
									md3e.Text(c, "Tonal SurfaceContainerHighest fill", tokens.BodySmall).TextColor(cs.OnSurfaceVariant)
								})
							}, md3e.CardOptions{Label: "FilledCard"}).Grow(1)
							md3e.OutlinedCard(c, func() {
								ui.Column(c).Gap(4).Children(func() {
									md3e.Text(c, "OutlinedCard", tokens.TitleSmall, true)
									md3e.Text(c, "Crisp OutlineVariant border", tokens.BodySmall).TextColor(cs.OnSurfaceVariant)
								})
							}, md3e.CardOptions{Label: "OutlinedCard"}).Grow(1)
						})

						// Dialog + Toast/Snackbar + 252 Symbols sample
						ui.Row(c).FillWidth().Grow(1).Gap(12).AlignItems(ui.Stretch).Children(func() {
							// Stylized AlertDialog visual card
							md3e.Surface(c, md3e.SurfaceOptions{
								Color:      cs.SurfaceContainerHigh,
								ShapeScale: tokens.ShapeExtraLarge,
								Elevation:  tokens.Level3,
								Hairline:   true,
							}).Grow(1).Padding(16).Column().Gap(8).Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
									md3e.IconBadge(c, symbols.Verified.Draw, md3e.IconBadgeOptions{
										Variant: md3e.IconBadgePrimaryTonal, Size: tokens.SizeXS, Shape: shape.Cookie6Sided(), Label: "Verified",
									})
									md3e.Text(c, "Deploy Native Release v0.2.0?", tokens.TitleMedium, true)
								})
								md3e.Text(c, "All cross-platform targets (Windows, macOS, Linux, js/wasm) built cleanly with CGO_ENABLED=0 and zero dead-code bloat.", tokens.BodySmall).
									TextColor(cs.OnSurfaceVariant)
								ui.Box(c).Grow(1)
								ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
									md3e.Button(c.Key("sc-dlg-cancel"), "Cancel", md3e.ButtonOptions{Variant: md3e.ButtonText, Size: tokens.SizeS})
									md3e.Button(c.Key("sc-dlg-ok"), "Confirm", md3e.ButtonOptions{Variant: md3e.ButtonFilled, Size: tokens.SizeS})
								})
							})

							// Right mini-column: 252 Symbols preview + Snackbar + Kbd
							ui.Column(c).Width(272).Gap(10).Children(func() {
								md3e.Surface(c, md3e.SurfaceOptions{
									Color:      cs.SurfaceContainerLow,
									ShapeScale: tokens.ShapeLarge,
									Hairline:   true,
								}).FillWidth().Padding(10).Column().Gap(8).Children(func() {
									md3e.Text(c, "252 Zero-Bloat Vector Symbols", tokens.LabelMedium, true).TextColor(cs.OnSurface)
									ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
										for i, sym := range []md3e.IconDraw{
											symbols.Dashboard.Draw, symbols.Terminal.Draw, symbols.Shield.Draw,
											symbols.Wifi.Draw, symbols.Memory.Draw, symbols.Palette.Draw,
										} {
											variant := md3e.IconBadgeTonal
											if i%2 == 1 {
												variant = md3e.IconBadgePrimaryTonal
											}
											md3e.IconBadge(c, sym, md3e.IconBadgeOptions{
												Variant: variant, Size: tokens.SizeXS, Shape: shape.Cookie4Sided(),
											})
										}
									})
								})
								md3e.Surface(c, md3e.SurfaceOptions{
									Color:      cs.InverseSurface,
									ShapeScale: tokens.ShapeSmall,
									Elevation:  tokens.Level3,
								}).FillWidth().Padding(10, 14, 10, 14).Row().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
									md3e.Text(c, "Theme synced to overlay", tokens.BodySmall).TextColor(cs.InverseOnSurface)
									md3e.Text(c, "Undo", tokens.LabelMedium, true).TextColor(cs.InversePrimary)
								})
								ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
									md3e.Kbd(c, md3e.KeyChord{Mods: ui.Cmd, Key: ui.KeyK})
									md3e.Kbd(c, md3e.KeyChord{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyP})
									md3e.Kbd(c, md3e.KeyChord{Key: ui.KeyEscape})
								})
							})
						})
					})
				})
			})
		}).Fill()
	}, boardW, boardH)

	tt.Advance(320 * time.Millisecond)

	var buf bytes.Buffer
	if err := png.Encode(&buf, tt.Image()); err != nil {
		t.Fatalf("encode showcase PNG: %v", err)
	}
	dst := filepath.Join(outDir, "components-showcase.png")
	if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write %q: %v", dst, err)
	}
	if got := tt.Image().Bounds(); got.Dx() != boardW || got.Dy() != boardH {
		t.Fatalf("showcase size = %dx%d, want %dx%d", got.Dx(), got.Dy(), boardW, boardH)
	}
}
