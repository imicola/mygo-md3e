package md3e

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

func TestM20VisualBoardsRenderAndExport(t *testing.T) {
	dir := os.Getenv("MD3E_EXPORT_BOARD_DIR")
	if dir == "" {
		dir = t.TempDir()
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir board dir: %v", err)
	}

	boards := []struct {
		name     string
		dark     bool
		contrast tokens.Contrast
		width    int
		height   int
		desktop  bool
	}{
		{name: "m20_light_desktop", dark: false, contrast: tokens.ContrastStandard, width: 860, height: 980, desktop: true},
		{name: "m20_dark_desktop", dark: true, contrast: tokens.ContrastStandard, width: 860, height: 980, desktop: true},
		{name: "m20_hc_desktop", dark: false, contrast: tokens.ContrastHigh, width: 860, height: 980, desktop: true},
		{name: "m20_light_narrow", dark: false, contrast: tokens.ContrastStandard, width: 460, height: 1160, desktop: false},
	}

	routeChoices := []SelectChoice[string]{
		{Value: "rule", Label: "Rule Routing", Group: "Mode"},
		{Value: "global", Label: "Global Proxy", Group: "Mode"},
		{Value: "direct", Label: "Direct Connection", Group: "Bypass", Disabled: true},
	}

	for _, b := range boards {
		t.Run(b.name, func(t *testing.T) {
			th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
				Dark:         b.dark,
				Contrast:     b.contrast,
				ReduceMotion: true,
			})
			searchQ := ""
			host := "bad host"
			route := "rule"
			city := "Tokyo"
			upstream := "edge-ap"
			tags := []string{"tls", "edge"}
			requireTLS := true
			dirty := true
			colOpen := false
			acc0, acc1, acc2 := true, false, false

			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					scroll := ui.Scroll(c).Size(float32(b.width), float32(b.height)).Background(th.Colors.Background)
					scroll.Children(func() {
						root := ui.Column(c).FillWidth().Padding(20).Gap(16)
						root.Children(func() {
							Title := ui.Text(c, "M20 Form & Input Board — "+b.name).SingleLine()
							applyTypeStyleWithTheme(th, Title, tokens.TitleMedium, true)
							Title.TextColor(th.Colors.OnBackground)

							if b.desktop {
								SearchBar(c.Key("sbar"), &searchQ, SearchOptions{
									Label:        "Quick Filter",
									Placeholder:  "Filter configuration keys",
									ShortcutHint: "Ctrl+K",
								}).FillWidth()
							} else {
								SearchField(c.Key("sfld"), &searchQ, SearchOptions{
									Label:       "Quick Filter",
									Placeholder: "Filter keys",
								}).FillWidth()
							}

							Form(c.Key("frm"), func() {
								SettingsGroup(c.Key("grp"), "Routing & Identity", func() {
									FormField(c.Key("ffHost"), "Endpoint Host", func() {
										TextField(c.Key("tfHost"), &host, TextFieldOptions{
											Placeholder: "api.example.com",
											LeadingIcon: mdicon.Search.Draw,
										}).FillWidth()
									}, FieldOptions{
										Description: "Primary gateway hostname",
										Error:       "Hostname cannot contain spaces",
									})

									FormField(c.Key("ffRoute"), "Routing Mode", func() {
										Select(c.Key("selRoute"), &route, routeChoices).FillWidth()
									}, FieldOptions{Description: "Traffic dispatch policy"})

									FormField(c.Key("ffCity"), "Exit Region", func() {
										Combobox(c.Key("cbCity"), &city, []string{"Tokyo", "Paris", "Lyon"}).FillWidth()
									})

									FormField(c.Key("ffUp"), "Upstream Peer", func() {
										Autocomplete(c.Key("acUp"), &upstream, []string{"edge-ap", "edge-eu", "core-us"}).FillWidth()
									})

									FormField(c.Key("ffTags"), "Policy Tags", func() {
										TokenField(c.Key("tfTags"), &tags, []string{"tls", "edge", "canary", "prod"}).FillWidth()
									})

									FormField(c.Key("ffTLS"), "Encryption", func() {
										Switch(c.Key("swTLS"), &requireTLS)
									})
								}, SettingsGroupOptions{Description: "Network control plane parameters"})
							}, FormOptions{
								Dirty:     &dirty,
								CanSubmit: func() bool { return host != "" },
								OnSubmit:  func() {},
								OnDiscard: func() {},
							})

							Collapsible(c.Key("col"), "Diagnostics Disclosure", &colOpen, func() {
								ui.Text(c, "Verbose telemetry output")
							})

							Accordion(c.Key("acc"), []AccordionSection{
								{ID: "adv", Title: "Advanced Timeouts", Open: &acc0, Body: func() {
									ui.Text(c, "Dial timeout: 3s / Keepalive: 30s")
								}},
								{ID: "locked", Title: "Hardware Offload (Locked)", Open: &acc1, Disabled: true, Body: func() {
									ui.Text(c, "Unsupported on current node")
								}},
								{ID: "lim", Title: "Rate Limits", Open: &acc2, Body: func() {
									ui.Text(c, "1000 req/s burst 200")
								}},
							}, AccordionOptions{Label: "Extra Sections", SingleOpen: true})
						})
					})
				})
			}, b.width, b.height)

			// Verify desktop side-by-side vs narrow stacked layout before saving screenshot.
			lblHost, okLbl := tt.Find("Endpoint Host")
			inHost := buttonInfo(t, tt, ui.RoleTextField, "Endpoint Host").Bounds
			if !okLbl {
				t.Fatal("missing Endpoint Host label")
			}
			if b.desktop {
				if lblHost.X+lblHost.W >= inHost.X {
					t.Fatalf("desktop board expected side-by-side label left of input: lbl=%+v in=%+v", lblHost, inHost)
				}
			} else {
				if lblHost.Y >= inHost.Y {
					t.Fatalf("narrow board expected stacked label above input: lbl=%+v in=%+v", lblHost, inHost)
				}
			}
			if !tt.HasText("Unsaved changes") || !tt.HasText("Hostname cannot contain spaces") {
				t.Fatalf("missing expected Dirty Bar or Error message in %s: texts=%v", b.name, tt.Texts())
			}

			img := tt.Image()
			outPath := filepath.Join(dir, b.name+".png")
			f, err := os.Create(outPath)
			if err != nil {
				t.Fatalf("create %s: %v", outPath, err)
			}
			if err := png.Encode(f, img); err != nil {
				_ = f.Close()
				t.Fatalf("encode %s: %v", outPath, err)
			}
			if err := f.Close(); err != nil {
				t.Fatalf("close %s: %v", outPath, err)
			}
		})
	}
}
