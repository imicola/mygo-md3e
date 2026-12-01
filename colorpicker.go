package md3e

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// ColorPickerOptions configures a Material Design 3 Expressive ColorPicker.
// The zero value displays the HSVA square, hue/opacity sliders, hex input,
// standard swatches, and an HCT tonal ramp swatch strip derived from *color.
type ColorPickerOptions struct {
	// Label names the color picker region for assistive technology.
	Label string
	// ShowTonalSwatches controls whether the 5-stop HCT tonal ramp (Tones 20,
	// 40, 60, 80, 90 derived from *color's hue/chroma) is displayed below the
	// picker. Nil defaults to true.
	ShowTonalSwatches *bool
	// Disabled disables color picking, sliders, hex typing, and swatches.
	Disabled bool
	// OnChanged runs once whenever *color changes.
	OnChanged func(ui.Color)
}

// ColorWellOptions configures a Material Design 3 Expressive ColorWell.
// The zero value creates an interactive color swatch trigger that opens an L2
// Popover containing a ColorPicker.
type ColorWellOptions struct {
	// Label names the color well for assistive technology (inherits FormField
	// label when empty inside FormField).
	Label string
	// Open optionally binds the popover open state to a caller-owned *bool.
	// Nil manages local open state via ui.Local.
	Open *bool
	// ShowHex shows the formatted hex color string beside the swatch inside the
	// well trigger.
	ShowHex bool
	// Disabled disables the color well and closes any open picker popover.
	Disabled bool
	// OnChanged runs once whenever *color changes.
	OnChanged func(ui.Color)
}

type (
	colorPickerThemeKey struct{}
	colorPickerInnerKey struct{}
	colorPickerTonalKey struct{}
	colorWellOpenKey    struct{}
	colorWellBtnKey     struct{}
	colorWellPopoverKey struct{}
	colorWellPickerKey  struct{}
)

var tonalSwatchStops = [5]float64{20, 40, 60, 80, 90}

type tonalSwatchCache struct {
	hasBase bool
	baseR   uint8
	baseG   uint8
	baseB   uint8
	colors  [5]ui.Color
	hexes   [5]string
}

func (tc *tonalSwatchCache) update(c ui.Color) {
	if tc.hasBase && tc.baseR == c.R && tc.baseG == c.G && tc.baseB == c.B {
		return
	}
	tc.hasBase = true
	tc.baseR, tc.baseG, tc.baseB = c.R, c.G, c.B
	hct := tokens.HCTFromColor(ui.RGB(c.R, c.G, c.B))
	for i, tone := range tonalSwatchStops {
		col := tokens.HCT{Hue: hct.Hue, Chroma: hct.Chroma, Tone: tone}.ToColor()
		tc.colors[i] = col
		tc.hexes[i] = formatColorHex(col)
	}
}

func formatColorHex(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// ColorPicker builds a Material Design 3 Expressive color picker over
// ui.ColorPicker bound to *color, pairing HSVA 2D saturation/brightness picking,
// hue/opacity sliders, hex input, and preset swatches with a cached HCT tonal
// swatch strip derived via tokens.HCTFromColor.
//
//	md3e.ColorPicker(c.Key("accent-picker"), &app.accent, md3e.ColorPickerOptions{
//		Label:     "Accent color",
//		OnChanged: func(col ui.Color) { app.seed = col },
//	})
func ColorPicker(c *ui.Context, color *ui.Color, opts ...ColorPickerOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: ColorPicker takes at most one ColorPickerOptions")
	}
	if color == nil {
		panic("md3e: ColorPicker requires a non-nil *ui.Color")
	}
	var o ColorPickerOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	return buildColorPicker(c, color, o, false)
}

func buildColorPicker(c *ui.Context, color *ui.Color, o ColorPickerOptions, embedded bool) ui.Element {
	th := CurrentTheme(c)
	cs := th.Colors
	origUI := c.Theme()
	if origUI == nil {
		origUI = th.ToUITheme()
	}

	var root ui.Element
	if embedded {
		root = ui.Column(c).Shrink(0).Gap(10).DimDisabled(false)
	} else {
		surfOpt := SurfaceOptions{
			TonalElevation: tokens.Level1,
			DisableShadow:  true,
			ShapeScale:     tokens.ShapeLarge,
		}
		if hcW, hcCol := highContrastBorder(th); hcW > 0 {
			surfOpt.BorderWidth = hcW
			surfOpt.BorderColor = hcCol
		}
		root = Surface(c, surfOpt).Padding(14).Column().Gap(10).DimDisabled(false)
	}
	if o.Disabled {
		root.Disabled(true)
	}
	disabled := o.Disabled || root.IsDisabled()
	if o.Label != "" {
		root.Role(ui.RoleRegion).Label(o.Label)
	}

	pickerTheme := ui.Local(root, colorPickerThemeKey{}, func() ui.Theme { return ui.Theme{} })
	next := *origUI
	next.Surface = cs.SurfaceContainerHighest
	next.Background = cs.Surface
	next.Text = cs.OnSurface
	next.TextMuted = cs.OnSurfaceVariant
	next.Accent = cs.Primary
	next.Border = cs.OutlineVariant
	if th.Contrast >= tokens.ContrastHigh && cs.Outline.A > 0 {
		next.Border = cs.Outline
	}
	next.Radius = th.Shapes.Radius(tokens.ShapeSmall)
	next.Spacing = float32(th.Density.SpacingUnit())
	if *pickerTheme != next {
		*pickerTheme = next
	}
	registerThemeAlias(pickerTheme, th)

	showTonal := o.ShowTonalSwatches == nil || *o.ShowTonalSwatches
	tonalCache := localPtr(root, colorPickerTonalKey{}, func() *tonalSwatchCache { return &tonalSwatchCache{} })
	if showTonal {
		tonalCache.update(*color)
	}

	var (
		upPicker    ui.Element
		tonalPicked bool
	)
	root.Children(func() {
		ui.Themed(c, pickerTheme).Shrink(0).Children(func() {
			upPicker = ui.ColorPicker(c.Key(colorPickerInnerKey{}), color).
				Disabled(disabled)
		})

		if showTonal {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				lblInk := cs.OnSurfaceVariant
				if disabled {
					lblInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
				}
				applyTypeStyleWithTheme(th, ui.Text(c, "HCT tonal ramp").NoWrap().TextColor(lblInk), tokens.LabelMedium)
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					for i, tone := range tonalSwatchStops {
						sw := tonalCache.colors[i]
						hex := tonalCache.hexes[i]
						isCur := color.R == sw.R && color.G == sw.G && color.B == sw.B && color.A == sw.A
						borderCol := cs.OutlineVariant
						borderW := float32(1)
						if isCur {
							borderCol = cs.OnSurface
							borderW = 2
						} else if th.Contrast >= tokens.ContrastHigh && cs.Outline.A > 0 {
							borderCol = cs.Outline
							borderW = 1.5
						}
						if disabled {
							borderCol = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
						}
						btn := ui.ButtonBase(c.Key(i)).
							DimDisabled(false).
							FocusRing(false).
							Size(28, 28).
							Radius(14).
							Background(sw).
							Border(borderW, borderCol).
							Disabled(disabled).
							Label(fmt.Sprintf("Tone %.0f %s", tone, hex))
						if isCur {
							btn.AccessSelected(true)
						}
						attachRippleWithContext(c, th, btn, StateLayerOptions{
							Color:       contrastInkForSwatch(sw),
							Radius:      14,
							BorderInset: borderW,
							Disabled:    disabled,
						})
						if !disabled && btn.Clicked() {
							*color = sw
							tonalPicked = true
						}
					}
				})
			})
		}
	})

	changed := tonalPicked || (upPicker.Valid() && upPicker.Changed())
	if changed && !disabled {
		root.SetChanged()
		if o.OnChanged != nil {
			o.OnChanged(*color)
		}
	}
	return root
}

func contrastInkForSwatch(sw ui.Color) ui.Color {
	if relativeLuminance(sw) > 0.35 {
		return ui.RGB(0, 0, 0)
	}
	return ui.RGB(255, 255, 255)
}

// ColorWell builds a Material Design 3 Expressive color swatch trigger bound
// to *color that opens an anchored L2 Popover containing a ColorPicker.
//
// Clicking or pressing Enter/Space toggles the picker popover, Escape or
// outside clicks dismiss it and return focus cleanly to the well button, and
// assistive technology sees RoleColorWell with the color's hex value.
//
//	md3e.ColorWell(c.Key("seed-well"), &app.seed, md3e.ColorWellOptions{
//		Label:   "Seed color",
//		ShowHex: true,
//	})
func ColorWell(c *ui.Context, color *ui.Color, opts ...ColorWellOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: ColorWell takes at most one ColorWellOptions")
	}
	if color == nil {
		panic("md3e: ColorWell requires a non-nil *ui.Color")
	}
	var o ColorWellOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	inField, fieldErr := inFormFieldScope(c)

	height := float32(40)
	swatchW := float32(30)
	swatchH := float32(22)
	padX := float32(8)
	switch th.Density.Normalize() {
	case tokens.DensityDesktop:
		height = 34
		swatchW = 26
		swatchH = 18
		padX = 7
	case tokens.DensityCompact:
		height = 30
		swatchW = 22
		swatchH = 16
		padX = 6
	}
	scaleUp := max(float32(1), th.EffectiveTextScale())
	height *= scaleUp
	radius := th.Shapes.Radius(tokens.ShapeSmall)

	root := ui.Row(c).AlignItems(ui.Center).Shrink(0).DimDisabled(false)
	if o.Disabled {
		root.Disabled(true)
	}
	disabled := o.Disabled || root.IsDisabled()

	openPtr := o.Open
	if openPtr == nil {
		openPtr = ui.Local(root, colorWellOpenKey{}, func() bool { return false })
	}
	if disabled {
		*openPtr = false
	}

	hex := formatColorHex(*color)
	bg := cs.SurfaceContainerLow
	borderW := float32(1)
	borderCol := cs.OutlineVariant
	if th.Contrast >= tokens.ContrastHigh && cs.Outline.A > 0 {
		borderW = 1.5
		borderCol = cs.Outline
	}
	if fieldErr && !disabled {
		borderCol = cs.Error
		borderW = max(borderW, 1.5)
	}
	ink := cs.OnSurface
	if disabled {
		bg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
		borderCol = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
	}

	var btn ui.Element
	pickerChanged := false
	root.Children(func() {
		btn = ui.ButtonBase(c.Key(colorWellBtnKey{})).
			DimDisabled(false).
			FocusRing(false).
			Height(height).
			PaddingX(padX).
			Gap(8).
			Row().
			AlignItems(ui.Center).
			Radius(radius).
			Background(bg).
			Border(borderW, borderCol).
			Disabled(disabled).
			Role(ui.RoleColorWell).
			Value(hex).
			Description(hex)
		if o.Label != "" {
			btn.Label(o.Label)
		} else if !inField {
			btn.Label("Color well")
		}
		if *openPtr {
			btn.Expanded(true)
		}
		attachRippleWithContext(c, th, btn, StateLayerOptions{
			Color:       ink,
			Radius:      radius,
			BorderInset: borderW,
			Disabled:    disabled,
		})

		cur := *color
		btn.Children(func() {
			swatch := ui.Box(c).
				Size(swatchW, swatchH).
				Radius(max(4, radius/2)).
				Border(1, cs.Outline.Alpha(0.45)).
				Clip().
				Shrink(0).
				Role(ui.RoleNone)
			swatch.Draw(func(p *ui.Painter, r ui.Rect) {
				if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
					return
				}
				paintCheckerboard(p, r, 5)
				p.Fill(r, cur, 0)
			})
			if o.ShowHex {
				txt := ui.Text(c, hex).NoWrap().TextColor(ink)
				TabularNums(txt)
				applyTypeStyleWithTheme(th, txt, tokens.LabelMedium)
				if th.MonoFont != "" {
					txt.Font(th.MonoFont)
				} else {
					txt.Font("monospace")
				}
			}
		})

		if !disabled && btn.Clicked() {
			*openPtr = !*openPtr
		}
		if !disabled {
			trackFocusHandle(c, btn, btn.Focused())
		}

		popLabel := labelOr(o.Label, "Color picker")
		Popover(c.Key(colorWellPopoverKey{}), btn, openPtr, func() {
			picker := buildColorPicker(c.Key(colorWellPickerKey{}), color, ColorPickerOptions{
				Disabled: disabled,
			}, true)
			if picker.Valid() && picker.Changed() {
				pickerChanged = true
			}
		}, PopoverOptions{
			Label: popLabel,
		})
	})

	if pickerChanged && !disabled {
		hex = formatColorHex(*color)
		if btn.Valid() {
			btn.Value(hex).Description(hex).SetChanged()
		}
		root.SetChanged()
		if o.OnChanged != nil {
			o.OnChanged(*color)
		}
	}
	return root
}

func paintCheckerboard(p *ui.Painter, r ui.Rect, cell float32) {
	p.Fill(r, ui.RGB(255, 255, 255), 0)
	if cell <= 0 {
		return
	}
	for y, row := r.Y, 0; y < r.Y+r.H; y, row = y+cell, row+1 {
		h := min(cell, r.Y+r.H-y)
		for x, col := r.X, 0; x < r.X+r.W; x, col = x+cell, col+1 {
			if (row+col)%2 == 0 {
				p.Fill(ui.Rect{X: x, Y: y, W: min(cell, r.X+r.W-x), H: h}, ui.RGB(204, 204, 204), 0)
			}
		}
	}
}
