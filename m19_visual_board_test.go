package md3e

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

type m19BoardSpec struct {
	name     string
	width    int
	height   int
	layout   ShellLayout
	expanded bool
	dark     bool
	contrast tokens.Contrast
	style    tokens.SurfaceStyle
}

var m19VisualBoardSpecs = []m19BoardSpec{
	{name: "m19_dark_expanded_sidebar_top", width: 1280, height: 760, layout: SidebarToTop, expanded: true, dark: true, contrast: tokens.ContrastStandard, style: tokens.SurfaceNeutral},
	{name: "m19_light_expanded_topbar_across", width: 1280, height: 760, layout: TopBarAcross, expanded: true, dark: false, contrast: tokens.ContrastStandard, style: tokens.SurfaceNeutral},
	{name: "m19_dark_medium_icon_rail_760", width: 760, height: 760, layout: SidebarToTop, expanded: false, dark: true, contrast: tokens.ContrastStandard, style: tokens.SurfaceTonal},
	{name: "m19_hc_dark_1280", width: 1280, height: 760, layout: SidebarToTop, expanded: true, dark: true, contrast: tokens.ContrastHigh, style: tokens.SurfaceTonal},
	{name: "m19_dark_compact_520", width: 520, height: 760, layout: TopBarAcross, expanded: true, dark: true, contrast: tokens.ContrastStandard, style: tokens.SurfaceNeutral},
}

func resolveM19BoardOutputDir(t *testing.T) string {
	t.Helper()
	if explicit := strings.TrimSpace(os.Getenv("MD3E_EXPORT_BOARD_DIR")); explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			t.Fatalf("resolve MD3E_EXPORT_BOARD_DIR: %v", err)
		}
		if err := os.MkdirAll(abs, 0o755); err != nil {
			t.Fatalf("create MD3E_EXPORT_BOARD_DIR %q: %v", abs, err)
		}
		return abs
	}
	return t.TempDir()
}

// TestM19ShellVisualBoardExport renders the M19 desktop shell, sidebar,
// TabStrip, ActionToolbar, HistoryButtons, RouterView, and StatusBar across
// Compact (520), Medium (760), and Expanded (1280) widths in Dark, Light, and
// HighContrast themes into a temporary directory (or MD3E_EXPORT_BOARD_DIR).
func TestM19ShellVisualBoardExport(t *testing.T) {
	outDir := resolveM19BoardOutputDir(t)
	lumas := make(map[string]float64, len(m19VisualBoardSpecs))

	for _, spec := range m19VisualBoardSpecs {
		th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
			Dark:         spec.dark,
			Variant:      tokens.TonalSpot,
			Contrast:     spec.contrast,
			SurfaceStyle: spec.style,
			Density:      tokens.DensityDesktop,
			ReduceMotion: true,
		})
		expanded := spec.expanded
		navDest := "docs"
		activeTab := "doc-a"
		router := ui.NewRouter("/workspace/overview")
		router.Push("/workspace/details")
		tabs := []DocumentTab{
			{ID: "pin-home", Title: "Home", Icon: mdicon.Pin.Draw, Pinned: true},
			{ID: "doc-a", Title: "architecture.md", Icon: mdicon.Edit.Draw, Dirty: true},
			{ID: "doc-b", Title: "roadmap.md", Icon: mdicon.Search.Draw},
		}
		groups := []NavGroup{
			{
				ID:    "main",
				Label: "Workspace",
				Items: []NavItem{
					{ID: "docs", Label: "Documents", Badge: "3", Icon: mdicon.Edit.Draw},
					{ID: "search", Label: "Search", Icon: mdicon.Search.Draw},
					{ID: "activity", Label: "Activity", Icon: mdicon.Refresh.Draw},
				},
			},
			{
				ID:    "tools",
				Label: "Tools",
				Items: []NavItem{
					{ID: "pins", Label: "Pinned", Icon: mdicon.Pin.Draw},
					{ID: "favs", Label: "Favorites", Icon: mdicon.Star.Draw},
					{ID: "alerts", Label: "Alerts", Icon: mdicon.ErrorOutline.Draw},
				},
			},
		}

		tt := ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				AppShell(c.Key("m19-shell"), func() {
					ui.Column(c).Fill().Children(func() {
						TabStrip(c.Key("tabs"), &activeTab, tabs, TabStripOptions{
							Label: "Open documents",
							OnNew: func() {},
						})
						ui.Row(c).FillWidth().Padding(8, 12, 8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
							HistoryButtons(c.Key("hist"), router)
							ActionToolbar(c.Key("actions"), []ToolbarAction{
								{ID: "new", Label: "New", Icon: mdicon.Add.Draw},
								{ID: "edit", Label: "Edit", Icon: mdicon.Edit.Draw},
								{ID: "refresh", Label: "Refresh", Icon: mdicon.Refresh.Draw},
							})
						})
						RouterView(c.Key("rv"), router, func(rt *ui.Route) {
							rt.Title("Workspace Details")
							ui.Column(c).Fill().Padding(16, 20, 16, 20).Gap(12).Children(func() {
								Text(c, "Multi-Document Workspace", tokens.HeadlineMedium)
								Link(c, "Return to Overview", "/workspace/overview")
								Card(c.Key("hero"), func() {
									Text(c, "Session & History Isolation", tokens.TitleMedium)
									Text(c, "Drafts, text selections, scroll offsets, and independent per-tab routers survive across tab switches and layout changes.", tokens.BodyMedium)
								}, CardOptions{Variant: CardFilled})
							})
						}).Fill()
					})
				}, AppShellOptions{
					Layout: spec.layout,
					TitleBar: func() {
						WindowTitleBar(c, WindowTitleBarOptions{
							Title:              "MD3E Desktop Workspace",
							ShowWindowControls: true,
						})
					},
					Navigation: func() {
						NavigationSidebar(c.Key("nav"), &navDest, groups, SidebarOptions{
							Label:         "Primary",
							Expanded:      &expanded,
							IconOnlyWidth: 56,
						})
					},
					Status: func() {
						StatusBar(c.Key("status"), func() {
							Text(c, "Ready", tokens.BodySmall)
						}, StatusBarOptions{
							Trailing: func() {
								Text(c, "100% · UTF-8", tokens.BodySmall)
							},
						})
					},
				})
			}).Fill()
		}, spec.width, spec.height)
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("%s: ReduceMotion board has pending frames", spec.name)
		}

		img := tt.Image()
		dst := filepath.Join(outDir, spec.name+".png")
		f, err := os.Create(dst)
		if err != nil {
			t.Fatalf("%s: create %q: %v", spec.name, dst, err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			t.Fatalf("%s: encode PNG: %v", spec.name, err)
		}
		f.Close()

		var sum float64
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y += 2 {
			for x := b.Min.X; x < b.Max.X; x += 2 {
				px := img.RGBAAt(x, y)
				sum += 0.2126*float64(px.R) + 0.7152*float64(px.G) + 0.0722*float64(px.B)
			}
		}
		samples := float64(((b.Dx() + 1) / 2) * ((b.Dy() + 1) / 2))
		lumas[spec.name] = sum / samples
	}

	if lumas["m19_light_expanded_topbar_across"] <= lumas["m19_dark_expanded_sidebar_top"]+40 {
		t.Fatalf("light board luma (%.1f) not clearly brighter than dark board (%.1f)",
			lumas["m19_light_expanded_topbar_across"], lumas["m19_dark_expanded_sidebar_top"])
	}
}
