package md3e

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// NumberInputOptions configures a Material Design 3 Expressive NumberInput.
// The zero value creates an enabled, filled numeric input with tabular figures
// and integrated decrement/increment step buttons.
type NumberInputOptions struct {
	// Variant selects TextFieldFilled (default) or TextFieldOutlined.
	Variant TextFieldVariant
	// Label names the field and renders a compact caption above the number
	// inside the input. Leave empty inside FormField to inherit the field's
	// accessible label.
	Label string
	// Placeholder shows when the text buffer is temporarily cleared during editing.
	Placeholder string
	// Prefix renders an optional leading unit/currency text (e.g. "$").
	Prefix string
	// Suffix renders an optional trailing unit text before the step buttons
	// (e.g. "ms", "px", "%").
	Suffix string
	// SupportingText displays helper text below the field.
	SupportingText string
	// Error highlights the field using MD3E error tokens and marks aria-invalid.
	Error bool
	// ErrorMessage renders error text below the field when Error is true.
	ErrorMessage string
	// ReadOnly allows reading and focusing the number without modifying *value.
	ReadOnly bool
	// Disabled disables editing, keyboard stepping, and step buttons.
	Disabled bool
	// OnChanged runs once whenever *value changes via typing, arrow keys, or
	// step buttons.
	OnChanged func(float64)
}

// StepperOptions configures a Material Design 3 Expressive Stepper.
// The zero value produces a density-aware segmented pill stepper with "-" and
// "+" buttons and RoleStepper keyboard/assistive-technology semantics.
type StepperOptions struct {
	// Label names the stepper for assistive technology; falls back to FormField
	// label when empty inside FormField.
	Label string
	// ShowValue displays the formatted tabular readout between the decrement and
	// increment buttons.
	ShowValue bool
	// FormatValue customizes how the displayed value (and accessible Value) is
	// formatted when non-nil.
	FormatValue func(float64) string
	// Disabled disables interaction and applies MD3E disabled content opacity.
	Disabled bool
	// ReadOnly keeps the stepper focusable and readable while preventing changes.
	ReadOnly bool
	// OnChanged runs once whenever *value changes.
	OnChanged func(float64)
}

const (
	numericHoldDelay    = 400 * time.Millisecond
	numericHoldInterval = 80 * time.Millisecond
)

type (
	numberInputStateKey struct{}
	numberInputFieldKey struct{}
	numberInputDecKey   struct{}
	numberInputIncKey   struct{}
	stepperHoldKey      struct{}
	stepperDecKey       struct{}
	stepperIncKey       struct{}
)

type numericSpec struct {
	lo, hi, step float64
	bottom, top  float64
	scale        float64
	decimals     int
}

func sanitizeNumericSpec(value *float64, lo, hi, step float64) numericSpec {
	if math.IsNaN(lo) || math.IsInf(lo, 0) {
		lo = 0
	}
	if math.IsNaN(hi) || math.IsInf(hi, 0) {
		hi = lo + 100
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	if math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 {
		step = 1
	}

	decimals := 0
	text := strconv.FormatFloat(step, 'f', -1, 64)
	if dot := strings.IndexByte(text, '.'); dot >= 0 {
		decimals = len(text) - dot - 1
	}
	if step >= 1e-12 {
		decimals = min(decimals, 12)
	}
	p := math.Pow10(decimals)
	bottom := roundNumeric(lo, p, math.Round)
	if bottom < lo {
		bottom = max(lo, roundNumeric(lo, p, math.Ceil))
	}
	top := roundNumeric(hi, p, math.Round)
	if top > hi {
		top = min(hi, roundNumeric(hi, p, math.Floor))
	}
	if bottom > top {
		bottom, top = lo, hi
	}

	spec := numericSpec{
		lo:       lo,
		hi:       hi,
		step:     step,
		bottom:   bottom,
		top:      top,
		scale:    p,
		decimals: decimals,
	}
	if value != nil {
		if math.IsNaN(*value) || math.IsInf(*value, 0) {
			fallback := 0.0
			if fallback < spec.bottom {
				fallback = spec.bottom
			} else if fallback > spec.top {
				fallback = spec.top
			}
			*value = spec.clamp(fallback)
		} else if *value < spec.lo || *value > spec.hi {
			*value = spec.clamp(*value)
		}
	}
	return spec
}

func roundNumeric(value, scale float64, round func(float64) float64) float64 {
	scaled := value * scale
	if math.IsInf(scaled, 0) || math.IsNaN(scaled) {
		// Scaling may overflow even when the original value is finite. In
		// that case keep the representable value instead of quantizing it.
		return value
	}
	return round(scaled) / scale
}

func (s numericSpec) format(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		v = s.bottom
	}
	return strconv.FormatFloat(v, 'f', s.decimals, 64)
}

func (s numericSpec) clamp(v float64) float64 {
	if math.IsNaN(v) {
		return s.bottom
	}
	clamped := roundNumeric(max(s.lo, min(s.hi, v)), s.scale, math.Round)
	if clamped > s.hi {
		clamped = s.top
	} else if clamped < s.lo {
		clamped = s.bottom
	}
	if clamped == 0 {
		clamped = 0 // avoid -0
	}
	return clamped
}

type numberInputState struct {
	text        string
	shown       float64
	initialized bool
	decHold     numericHoldState
	incHold     numericHoldState
}

type numericHoldState struct {
	holding bool
	start   time.Time
	steps   int
}

func (h *numericHoldState) reset() {
	h.holding = false
	h.start = time.Time{}
	h.steps = 0
}

func (h *numericHoldState) handle(c *ui.Context, clicked, pressed, canStep bool, onStep func()) {
	if !canStep {
		h.reset()
		return
	}
	if clicked {
		alreadyStepped := h.steps > 0
		h.reset()
		if !alreadyStepped {
			onStep()
		}
		return
	}
	if !pressed {
		h.reset()
		return
	}
	now := c.Now()
	if !h.holding || h.start.IsZero() {
		h.holding = true
		h.start = now
		h.steps = 0
	}
	held := now.Sub(h.start)
	due := 1
	if held > numericHoldDelay {
		due += int((held - numericHoldDelay) / numericHoldInterval)
	}
	for h.steps < due {
		h.steps++
		onStep()
	}
	c.After(numericHoldInterval)
}

// NumberInput builds a Material Design 3 Expressive numeric input bound to
// *value within [lo, hi] with step precision and tabular lining figures.
//
// Typed numbers apply immediately once valid and within [lo, hi]; Up/Down
// arrow keys and the trailing "-" / "+" buttons (supporting hold-to-repeat)
// step by step; losing focus formats the displayed text to match step's
// decimal places. NaN, ±Inf, and out-of-range inputs are sanitized safely.
//
//	md3e.NumberInput(c.Key("interval"), &app.intervalMs, 100, 5000, 50, md3e.NumberInputOptions{
//		Variant: md3e.TextFieldOutlined,
//		Label:   "Sampling interval",
//		Suffix:  "ms",
//	})
func NumberInput(c *ui.Context, value *float64, lo, hi, step float64, opts ...NumberInputOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: NumberInput takes at most one NumberInputOptions")
	}
	if value == nil {
		panic("md3e: NumberInput requires a non-nil *float64")
	}
	var o NumberInputOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	spec := sanitizeNumericSpec(value, lo, hi, step)
	th := CurrentTheme(c)
	cs := th.Colors
	dm := textFieldMetricsForDensity(th.Density)
	scaleUp := max(float32(1), th.EffectiveTextScale())
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	outlined := o.Variant == TextFieldOutlined

	outer := ui.Column(c).Shrink(0).DimDisabled(false)
	disabled := o.Disabled || outer.IsDisabled()
	inField, fieldErr := inFormFieldScope(c)
	effErr := o.Error || fieldErr

	st := localPtr(outer, numberInputStateKey{}, func() *numberInputState {
		return &numberInputState{}
	})
	if !st.initialized {
		st.initialized = true
		st.shown = *value
		st.text = spec.format(*value)
	} else if *value != st.shown {
		st.shown = *value
		st.text = spec.format(*value)
	}

	var (
		field  ui.Element
		input  ui.Element
		decBtn ui.Element
		incBtn ui.Element
	)
	changed := false
	setVal := func(v float64, syncText bool) {
		next := spec.clamp(v)
		if next != *value {
			*value = next
			st.shown = next
			changed = true
		}
		if syncText {
			st.text = spec.format(*value)
		}
	}

	fieldH := dm.height * scaleUp
	btnSize := max(float32(28), min(dm.trailingBtn, fieldH-10))
	padEnd := max(dm.pad-8, 6)

	contentInk := cs.OnSurface
	subInk := cs.OnSurfaceVariant
	if disabled {
		contentInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		subInk = contentInk
	}
	caretInk := cs.Primary
	if effErr && !disabled {
		caretInk = cs.Error
	}

	outer.Children(func() {
		field = ui.Row(c).
			Height(fieldH).
			PaddingStart(dm.pad).
			PaddingEnd(padEnd).
			Gap(textFieldGap).
			AlignItems(ui.Center).
			DimDisabled(false)
		if outlined {
			field.Radius(textFieldRadius)
		} else {
			field.Radius(textFieldRadius, textFieldRadius, 0, 0)
		}

		field.Children(func() {
			inputCol := ui.Column(c).Grow(1).MinWidth(0).Justify(ui.Center).Gap(1)
			inputCol.Children(func() {
				if o.Label != "" {
					lbl := ui.Text(c, o.Label).SingleLine().MinWidth(0)
					applyTypeStyleWithTheme(th, lbl, tokens.BodySmall, false)
					if disabled {
						lbl.TextColor(subInk)
					} else if effErr {
						lbl.TextColor(cs.Error)
					} else {
						lbl.TextColor(subInk)
					}
				}
				inputRow := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(4)
				inputRow.Children(func() {
					if o.Prefix != "" {
						applyTypeStyleWithTheme(th, ui.Text(c, o.Prefix).NoWrap().Shrink(0).TextColor(subInk), dm.textRole)
					}
					input = ui.TextInputBase(c.Key(numberInputFieldKey{}), &st.text).
						DimDisabled(false).
						FocusRing(false).
						Disabled(disabled).
						ReadOnly(o.ReadOnly).
						TextColor(contentInk).
						CaretColor(caretInk).
						PlaceholderColor(subInk).
						Placeholder(o.Placeholder).
						Grow(1).
						MinWidth(0).
						Range(spec.lo, spec.hi, *value).
						Step(spec.step)
					TabularNums(input)
					applyTypeStyleWithTheme(th, input, dm.textRole)

					name := o.Label
					if name == "" && !inField {
						name = o.Placeholder
						if name == "" {
							name = "Number"
						}
					}
					if name != "" {
						input.Label(name)
					}
					if effErr {
						input.Invalid(true)
						if o.ErrorMessage != "" {
							input.Error(o.ErrorMessage)
						} else if o.SupportingText != "" {
							input.Description(o.SupportingText)
						}
					} else {
						input.Invalid(false)
						if !inField {
							input.Error("")
							input.Description(o.SupportingText)
						}
					}
					if o.Suffix != "" {
						applyTypeStyleWithTheme(th, ui.Text(c, o.Suffix).NoWrap().Shrink(0).TextColor(subInk), dm.textRole)
					}
				})
			})

			canDec := !disabled && !o.ReadOnly && *value > spec.bottom
			canInc := !disabled && !o.ReadOnly && *value < spec.top

			buildStepBtn := func(key any, icon IconDraw, label string, canStep bool) ui.Element {
				btnInk := subInk
				if !canStep {
					btnInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
				}
				b := ui.ButtonBase(c.Key(key)).
					DimDisabled(false).
					FocusRing(false).
					Size(btnSize, btnSize).
					Radius(btnSize / 2).
					Shrink(0).
					Disabled(!canStep).
					Label(label).
					TextColor(btnInk)
				attachRippleWithContext(c, th, b, StateLayerOptions{
					Color:    cs.OnSurface,
					Radius:   btnSize / 2,
					Disabled: !canStep,
				})
				b.Children(func() {
					drawIconBox(c, icon, min(18, btnSize-8), btnInk)
				})
				return b
			}

			stepGroup := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(2)
			stepGroup.Children(func() {
				decBtn = buildStepBtn(numberInputDecKey{}, mdicon.Minus.Draw, "Decrease", canDec)
				incBtn = buildStepBtn(numberInputIncKey{}, mdicon.Add.Draw, "Increase", canInc)
			})
		})
	})

	if !disabled && !o.ReadOnly {
		if input.Changed() {
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(st.text), 64); err == nil && parsed >= spec.lo && parsed <= spec.hi {
				setVal(parsed, false)
			}
		}
		if input.Shortcut(0, ui.KeyUp) {
			setVal(*value+spec.step, true)
		}
		if input.Shortcut(0, ui.KeyDown) {
			setVal(*value-spec.step, true)
		}
		canDec := *value > spec.bottom
		canInc := *value < spec.top
		st.decHold.handle(c, decBtn.Clicked(), decBtn.Pressed(), canDec, func() {
			setVal(*value-spec.step, true)
		})
		st.incHold.handle(c, incBtn.Clicked(), incBtn.Pressed(), canInc, func() {
			setVal(*value+spec.step, true)
		})
	} else {
		st.decHold.reset()
		st.incHold.reset()
	}

	if !input.Focused() {
		if formatted := spec.format(*value); st.text != formatted {
			st.text = formatted
			c.Invalidate()
		}
	}
	if changed {
		input.Range(spec.lo, spec.hi, *value)
		outer.SetChanged()
		if o.OnChanged != nil {
			o.OnChanged(*value)
		}
	}

	focused := field.FocusWithin()
	if !disabled {
		trackFocusHandle(c, input, input.Focused())
	}
	paintNumberFieldChrome(field, th, cs, outlined, focused, effErr, disabled, reduce)

	supportText := o.SupportingText
	supportInk := subInk
	if o.Error && o.ErrorMessage != "" {
		supportText = o.ErrorMessage
		if !disabled {
			supportInk = cs.Error
		}
	}
	if supportText != "" {
		outer.Children(func() {
			row := ui.Row(c).
				Height(textFieldSupportH*scaleUp).
				PaddingX(dm.pad).
				Margin(textFieldSupportGap, 0, 0, 0).
				AlignItems(ui.Center)
			row.Children(func() {
				applyTypeStyleWithTheme(th, ui.Text(c, supportText).NoWrap().Grow(1).TextColor(supportInk).AccessHidden(true), tokens.BodySmall)
			})
		})
	}

	return outer
}

func paintNumberFieldChrome(
	field ui.Element,
	th *Theme,
	cs tokens.ColorScheme,
	outlined, focused, isErr, disabled, reduce bool,
) {
	containerBg := cs.SurfaceContainerHighest
	if outlined {
		containerBg = ui.Transparent
	}
	if disabled && !outlined {
		containerBg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
	}
	field.Background(containerBg)

	hoverFade := localHaloFade(field, animChan5)
	indicatorT := animateWithTheme(field, th, animChan2, boolFloat(focused && !disabled), motion.FastEffects)
	thReduce := th.ReduceMotion

	field.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		var hoverT float32
		var hoverRem time.Duration
		if field.Valid() && !disabled {
			effReduce := reduce || thReduce || p.Preferences().ReduceMotion
			targetHover := float32(0)
			if field.Hovered() && !focused {
				targetHover = 1
			}
			if hoverFade != nil {
				hoverT, hoverRem = hoverFade.stepUnit(targetHover, p.Now(), effReduce)
			}
			if hoverT > 0.001 && !outlined {
				p.FillRadii(r, [4]float32{textFieldRadius, textFieldRadius, 0, 0},
					cs.OnSurface.Alpha(float32(tokens.StateHoverOpacity)*hoverT))
			}
		}

		if outlined {
			borderCol := cs.Outline
			if th.Contrast >= tokens.ContrastHigh && cs.Outline.A > 0 {
				borderCol = cs.Outline
			}
			if hoverT > 0.001 && !disabled && !isErr {
				borderCol = borderCol.MixOklab(cs.OnSurface, hoverT)
			}
			if indicatorT > 0.001 && !disabled && !isErr {
				borderCol = borderCol.MixOklab(cs.Primary, indicatorT)
			}
			if isErr {
				borderCol = disabledContent(disabled, cs.Error)
			}
			if disabled {
				borderCol = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
			}
			strokeW := float32(1)
			if isErr && !disabled {
				strokeW = 2
			}
			if th.Contrast >= tokens.ContrastHigh {
				strokeW = max(strokeW, 1.5)
			}
			strokeW += (2 - strokeW) * indicatorT
			p.Stroke(r, borderCol, textFieldRadius, strokeW)
		} else {
			indCol := cs.OnSurfaceVariant
			if hoverT > 0.001 && !disabled {
				indCol = indCol.MixOklab(cs.OnSurface, hoverT)
			}
			if disabled {
				indCol = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
			}
			activeCol := cs.Primary
			if isErr {
				indCol = disabledContent(disabled, cs.Error)
				activeCol = indCol
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, indCol, 0)
			if indicatorT > 0.001 {
				activeW := r.W * indicatorT
				p.Fill(ui.Rect{
					X: r.X + (r.W-activeW)/2,
					Y: r.Y + r.H - 2,
					W: activeW,
					H: 2,
				}, disabledContent(disabled, activeCol), 0)
			}
		}
		if hoverRem > 0 && rectIntersects(r, p.Visible()) {
			requestPaintStep(p, hoverRem)
		}
	})
}

// Stepper builds a Material Design 3 Expressive segmented pill stepper bound to
// *value within [lo, hi], supporting pointer clicks, hold-to-repeat, keyboard
// arrows/Home/End (mirrored in RTL), and RoleStepper assistive-technology
// increment/decrement semantics.
//
//	md3e.Stepper(c.Key("copies"), &app.copies, 1, 99, 1, md3e.StepperOptions{
//		Label:     "Copies",
//		ShowValue: true,
//	})
func Stepper(c *ui.Context, value *float64, lo, hi, step float64, opts ...StepperOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Stepper takes at most one StepperOptions")
	}
	if value == nil {
		panic("md3e: Stepper requires a non-nil *float64")
	}
	var o StepperOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	spec := sanitizeNumericSpec(value, lo, hi, step)
	th := CurrentTheme(c)
	cs := th.Colors
	rtl := c.Direction() == ui.RightToLeft
	inField, fieldErr := inFormFieldScope(c)

	height := float32(40)
	btnW := float32(38)
	iconSz := float32(18)
	textRole := tokens.LabelLarge
	switch th.Density.Normalize() {
	case tokens.DensityDesktop:
		height = 34
		btnW = 34
		iconSz = 16
		textRole = tokens.LabelMedium
	case tokens.DensityCompact:
		height = 30
		btnW = 30
		iconSz = 15
		textRole = tokens.LabelMedium
	}
	scaleUp := max(float32(1), th.EffectiveTextScale())
	height *= scaleUp
	radius := height / 2

	formatted := spec.format(*value)
	if o.FormatValue != nil {
		formatted = o.FormatValue(*value)
	}

	root := ui.Row(c).
		DimDisabled(false).
		Focusable().
		FocusRing(false).
		Shrink(0).
		Height(height).
		Radius(radius).
		Clip().
		AlignItems(ui.Center).
		Role(ui.RoleStepper).
		Range(spec.lo, spec.hi, *value).
		Step(spec.step).
		Value(formatted)

	if o.Disabled {
		root.Disabled(true)
	}
	if o.ReadOnly {
		root.ReadOnly(true)
	}
	disabled := o.Disabled || root.IsDisabled()
	if o.Label != "" {
		root.Label(o.Label)
	} else if !inField {
		root.Label("Stepper")
	}

	bg := cs.SurfaceContainerLow
	borderW := float32(1)
	borderCol := cs.OutlineVariant
	if th.Contrast >= tokens.ContrastHigh && cs.Outline.A > 0 {
		borderW = 1.5
		borderCol = cs.Outline
	}
	if fieldErr && !disabled {
		borderCol = cs.Error
		if borderW < 1.5 {
			borderW = 1.5
		}
	}
	if disabled {
		bg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
		borderCol = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
	}
	root.Background(bg).Border(borderW, borderCol)

	holds := localPtr(root, stepperHoldKey{}, func() *[2]numericHoldState {
		return &[2]numericHoldState{}
	})
	var decBtn, incBtn ui.Element
	canDec := !disabled && !o.ReadOnly && *value > spec.bottom
	canInc := !disabled && !o.ReadOnly && *value < spec.top

	buildSeg := func(key any, icon IconDraw, label string, canStep bool, radii [4]float32) ui.Element {
		ink := cs.OnSurface
		if !canStep {
			ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		}
		btn := ui.ButtonBase(c.Key(key)).
			DimDisabled(false).
			FocusRing(false).
			Role(ui.RoleNone).
			Width(btnW).
			FillHeight().
			Radius(radii[0], radii[1], radii[2], radii[3]).
			Disabled(!canStep).
			Label(label).
			TextColor(ink)
		attachRippleWithContext(c, th, btn, StateLayerOptions{
			Color:    ink,
			Radii:    radii,
			HasRadii: true,
			Disabled: !canStep,
		})
		btn.Children(func() {
			ui.Box(c).Fill().Center().Children(func() {
				drawIconBox(c, icon, iconSz, ink)
			})
		})
		return btn
	}

	startRadii := [4]float32{radius, 0, 0, radius}
	endRadii := [4]float32{0, radius, radius, 0}
	if rtl {
		startRadii, endRadii = endRadii, startRadii
	}

	divCol := cs.OutlineVariant.Alpha(0.6)
	if disabled {
		divCol = cs.OnSurface.Alpha(0.18)
	}

	root.Children(func() {
		decBtn = buildSeg(stepperDecKey{}, mdicon.Minus.Draw, "Decrease", canDec, startRadii)
		ui.Box(c).Width(1).FillHeight().Background(divCol)
		if o.ShowValue {
			valInk := cs.OnSurface
			if disabled {
				valInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
			}
			valBox := ui.Box(c).PaddingX(10).FillHeight().Center()
			valBox.Children(func() {
				tEl := ui.Text(c, formatted).NoWrap().TextColor(valInk)
				TabularNums(tEl)
				applyTypeStyleWithTheme(th, tEl, textRole, true)
			})
			ui.Box(c).Width(1).FillHeight().Background(divCol)
		}
		incBtn = buildSeg(stepperIncKey{}, mdicon.Add.Draw, "Increase", canInc, endRadii)
	})

	changed := false
	setVal := func(v float64) {
		next := spec.clamp(v)
		if next != *value {
			*value = next
			changed = true
		}
	}

	if !disabled && !o.ReadOnly {
		holds[0].handle(c, decBtn.Clicked(), decBtn.Pressed(), canDec, func() {
			setVal(*value - spec.step)
		})
		holds[1].handle(c, incBtn.Clicked(), incBtn.Pressed(), canInc, func() {
			setVal(*value + spec.step)
		})

		backKey, forthKey := ui.KeyLeft, ui.KeyRight
		if rtl {
			backKey, forthKey = forthKey, backKey
		}
		switch {
		case root.Shortcut(0, ui.KeyUp), root.Shortcut(0, forthKey):
			setVal(*value + spec.step)
		case root.Shortcut(0, ui.KeyDown), root.Shortcut(0, backKey):
			setVal(*value - spec.step)
		case root.Shortcut(0, ui.KeyHome):
			setVal(spec.lo)
		case root.Shortcut(0, ui.KeyEnd):
			setVal(spec.hi)
		}
	} else {
		holds[0].reset()
		holds[1].reset()
	}

	if changed {
		formatted = spec.format(*value)
		if o.FormatValue != nil {
			formatted = o.FormatValue(*value)
		}
		root.Range(spec.lo, spec.hi, *value).Value(formatted).SetChanged()
		if o.OnChanged != nil {
			o.OnChanged(*value)
		}
	}

	focusCol := cs.Secondary
	if focusCol.A == 0 {
		focusCol = cs.Primary
	}
	focusW := float32(2)
	if th.Contrast >= tokens.ContrastHigh {
		focusW = 3
	}
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !root.Valid() || disabled || !root.FocusVisible() {
			return
		}
		p.Stroke(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, focusCol, radius+2, focusW)
	})

	return root
}
