package md3e

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestM22VisualBoardsRenderAndExport(t *testing.T) {
	outDir := os.Getenv("MD3E_EXPORT_BOARD_DIR")
	if outDir == "" {
		t.Skip("MD3E_EXPORT_BOARD_DIR not set; set it to export headless M22 visual boards")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	variants := []struct {
		name string
		opts ThemeOptions
	}{
		{name: "light", opts: ThemeOptions{ReduceMotion: true}},
		{name: "dark", opts: ThemeOptions{Dark: true, ReduceMotion: true}},
		{name: "hc", opts: ThemeOptions{Contrast: tokens.ContrastHigh, ReduceMotion: true}},
	}

	cols := []DataTableColumn{
		{Title: "Module", Width: 170},
		{Title: "Status", Width: 110},
		{Title: "Latency", Width: 90, Numeric: true, Align: ui.End},
	}
	roots := []string{"core", "surfaces"}
	treeChildren := map[string][]string{
		"core":     {"tokens", "motion", "shape"},
		"surfaces": {"gridview", "outlinetable"},
	}
	rowStatus := map[string]string{
		"core":         "Ready",
		"tokens":       "PASS",
		"motion":       "PASS",
		"shape":        "PASS",
		"surfaces":     "Active",
		"gridview":     "100K OK",
		"outlinetable": "129 alloc",
	}
	rowLatency := map[string]string{
		"core":         "0.1 ms",
		"tokens":       "0.08 ms",
		"motion":       "0.04 ms",
		"shape":        "0.06 ms",
		"surfaces":     "0.3 ms",
		"gridview":     "312 us",
		"outlinetable": "306 us",
	}

	for _, v := range variants {
		th := ThemeFromSeed(DefaultSeedColor, v.opts)
		bg := th.Colors.Background
		if bg.A == 0 {
			bg = ui.RGB(255, 255, 255)
		}

		title := "Workspace Release v22"
		port := 8443.0
		workers := 8.0
		accent := ui.Hex("#6750A4")
		selectedGrid := 1
		outlineSel := 2
		var outState ui.OutlineState[string]
		outState.Open.Add("core")
		outState.Open.Add("surfaces")

		tt := ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				ui.Column(c).Fill().Padding(20).Gap(16).Background(bg).Children(func() {
					// Top wave-3 inline editor & numeric / color controls bar.
					Surface(c, SurfaceOptions{
						TonalElevation: tokens.Level1,
						ShapeScale:     tokens.ShapeLarge,
						Hairline:       true,
					}).Padding(14).Children(func() {
						ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
							EditableText(c.Key("m22-title"), &title, EditableTextOptions{
								Role:       tokens.TitleMedium,
								Emphasized: true,
								Label:      "Release title",
							})
							ui.Box(c).Grow(1)
							ui.Box(c).Width(210).Children(func() {
								NumberInput(c.Key("m22-port"), &port, 1, 65535, 1, NumberInputOptions{
									Variant: TextFieldOutlined,
									Label:   "Port",
									Suffix:  "tcp",
								})
							})
							Stepper(c.Key("m22-workers"), &workers, 1, 32, 1, StepperOptions{
								Label:     "Workers",
								ShowValue: true,
								FormatValue: func(val float64) string {
									return fmt.Sprintf("%.0f thr", val)
								},
							})
							ColorWell(c.Key("m22-well"), &accent, ColorWellOptions{
								Label:   "Accent color",
								ShowHex: true,
							})
						})
					})

					// Main split showcase: OutlineTable + FileDropZone + InsertionLine on left, GridView + ColorPicker on right.
					ui.Row(c).Fill().Grow(1).Gap(16).Children(func() {
						ui.Column(c).Fill().Grow(1).Gap(12).Children(func() {
							OutlineTable(
								c.Key("m22-outline"),
								&outState,
								cols,
								roots,
								func(k string) []string { return treeChildren[k] },
								func(item string, col int) {
									switch col {
									case 0:
										DataTableCellText(c, item)
									case 1:
										DataTableCellText(c, rowStatus[item])
									case 2:
										DataTableCellText(c, rowLatency[item], DataTableCellOptions{Numeric: true})
									}
								},
								OutlineTableOptions[string]{
									Selected:         &outlineSel,
									Hairline:         true,
									ShowIndentGuides: true,
									RoundRows:        true,
									RowLabel:         func(k string) string { return k },
								},
							).Grow(1)

							ui.Box(c.Key("m22-ins")).Height(12).FillWidth().Draw(func(p *ui.Painter, r ui.Rect) {
								PaintDropInsertionLine(p, ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: 2}, th, false)
							})

							FileDropZone(c.Key("m22-drop"), nil, FileDropZoneOptions{
								Label:      "Asset drop zone",
								Hint:       "Drop release artifacts (.wasm, .tar.gz)",
								Extensions: []string{".wasm", ".gz"},
							})
						})

						ui.Column(c).Fill().Grow(1).Gap(12).Children(func() {
							GridView(c.Key("m22-grid"), 6, 130, 74, func(i int) {
								Surface(c, SurfaceOptions{
									TonalElevation: tokens.Level2,
									ShapeScale:     tokens.ShapeMedium,
									Hairline:       true,
								}).Padding(10).Children(func() {
									ui.Column(c).Gap(4).Children(func() {
										Text(c, fmt.Sprintf("Node %02d", i+1), tokens.LabelLarge)
										TextWith(c, fmt.Sprintf("%d ops/s", 1200+i*180), TextOptions{
											Role:        tokens.BodySmall,
											Color:       th.Colors.OnSurfaceVariant,
											TabularNums: true,
										})
									})
								})
							}, GridViewOptions{
								Selected:  &selectedGrid,
								Container: true,
								Hairline:  true,
								Padding:   8,
								Label:     "Cluster grid",
							}).Grow(1)

							ColorPicker(c.Key("m22-picker"), &accent, ColorPickerOptions{
								Label: "Seed color picker",
							})
						})
					})
				})
			}).Fill()
		}, 1180, 780)
		tt.Advance(200 * time.Millisecond)

		var buf bytes.Buffer
		if err := png.Encode(&buf, tt.Image()); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(outDir, "m22_showcase_"+v.name+".png"), buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
