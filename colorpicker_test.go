package md3e

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestColorPickerHSVATonalSwatchesAndDisabled(t *testing.T) {
	col := ui.Hex("#6750a4")
	changes := 0
	var lastCol ui.Color
	disabled := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(16).Children(func() {
			ColorPicker(c.Key("cp"), &col, ColorPickerOptions{
				Label:    "Accent picker",
				Disabled: disabled,
				OnChanged: func(next ui.Color) {
					changes++
					lastCol = next
				},
			})
		})
	}, 420, 520)
	tt.SetLocale("en")
	tt.Frame()

	// Verify HCT tonal ramp swatches exist and clicking one updates *color.
	hct := tokens.HCTFromColor(col)
	wantTone40 := tokens.HCT{Hue: hct.Hue, Chroma: hct.Chroma, Tone: 40}.ToColor()
	wantLabel := "Tone 40 " + formatColorHex(wantTone40)
	if err := tt.Click(wantLabel); err != nil {
		t.Fatalf("click HCT tonal swatch %q: %v", wantLabel, err)
	}
	tt.Frame()
	if col != wantTone40 || changes != 1 || lastCol != wantTone40 {
		t.Fatalf("tonal swatch pick: col=%v changes=%d lastCol=%v, want %v", col, changes, lastCol, wantTone40)
	}

	// Verify preset swatch click from embedded ui.ColorPicker updates *color.
	if err := tt.Click("Teal"); err != nil {
		if err2 := tt.Click("teal"); err2 != nil {
			t.Fatalf("click preset swatch Teal: %v / %v", err, err2)
		}
	}
	tt.Frame()
	if changes != 2 || col == wantTone40 {
		t.Fatalf("preset swatch click did not trigger OnChanged: changes=%d col=%v", changes, col)
	}

	// Keyboard saturation slider step.
	sat, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
	if !ok {
		t.Fatal("Saturation and brightness slider missing from ColorPicker")
	}
	tt.ClickAt(sat.Bounds.X+sat.Bounds.W/2, sat.Bounds.Y+sat.Bounds.H/2)
	beforeKey := col
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if col == beforeKey {
		t.Fatal("KeyLeft on Saturation square did not change color")
	}

	// Disabled blocks swatch clicks.
	disabled = true
	tt.Frame()
	prev := col
	prevChanges := changes
	_ = tt.Click(wantLabel)
	tt.Frame()
	if col != prev || changes != prevChanges {
		t.Fatalf("disabled ColorPicker mutated col %v->%v (changes %d->%d)", prev, col, prevChanges, changes)
	}
}

func TestColorWellPopoverEscapeFocusReturnAndReduceMotion(t *testing.T) {
	col := ui.Hex("#0061a4")
	open := false
	changes := 0

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(24).Children(func() {
				ColorWell(c.Key("well"), &col, ColorWellOptions{
					Label:     "Primary seed",
					Open:      &open,
					ShowHex:   true,
					OnChanged: func(ui.Color) { changes++ },
				})
			})
		}).Fill()
	}, 520, 520)
	tt.Frame()

	wellInfo, ok := tt.AccessByRole(ui.RoleColorWell, "Primary seed")
	if !ok {
		t.Fatal("RoleColorWell 'Primary seed' missing")
	}
	if wellInfo.Value != "#0061a4" {
		t.Fatalf("well Value = %q, want #0061a4", wellInfo.Value)
	}

	// Focus via Tab, open via Space/Click, pick a tonal swatch, and verify Escape returns focus.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Primary seed") {
		t.Fatal("Tab did not focus ColorWell")
	}
	if err := tt.Click("Primary seed"); err != nil {
		t.Fatalf("click ColorWell: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !open {
		t.Fatal("ColorWell popover did not open")
	}

	hct := tokens.HCTFromColor(col)
	wantTone80 := tokens.HCT{Hue: hct.Hue, Chroma: hct.Chroma, Tone: 80}.ToColor()
	wantToneLabel := "Tone 80 " + formatColorHex(wantTone80)
	if err := tt.Click(wantToneLabel); err != nil {
		t.Fatalf("click tonal swatch inside ColorWell popover: %v", err)
	}
	tt.Frame()
	if col != wantTone80 || changes != 1 {
		t.Fatalf("ColorWell popover pick: col=%v changes=%d, want %v", col, changes, wantTone80)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	if open {
		t.Fatal("Escape did not close ColorWell popover")
	}
	if !tt.Focused("Primary seed") {
		t.Fatal("Escape did not return focus to ColorWell trigger")
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion ColorWell left pending frames after close")
	}
}
