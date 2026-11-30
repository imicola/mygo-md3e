package md3e

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// SelectChoice describes one selectable option in Select.
type SelectChoice[T comparable] struct {
	// Value is the comparable option value written into *value when chosen.
	// Each choice in a Select must have a unique Value.
	Value T
	// Label is the visible option text, accessible name, and type-ahead target.
	Label string
	// Group optionally places a non-selectable section header above contiguous
	// choices sharing the same Group string. Group headers do not occupy option
	// indices.
	Group string
	// Icon draws an optional 18 DIP icon before the choice label.
	Icon IconDraw
	// Disabled excludes this option from pointer selection, arrow navigation,
	// and type-ahead matching while keeping it visible.
	Disabled bool
}

// SelectOptions configures Select. The zero value creates an enabled, filled
// select using local open state.
type SelectOptions[T comparable] struct {
	// Label names the select trigger and renders a compact caption inside it.
	// Leave empty when wrapped by FormField so FormField supplies the accessible
	// label.
	Label string
	// Variant selects TextFieldFilled (default) or TextFieldOutlined styling.
	Variant TextFieldVariant
	// Open optionally binds the popup open state to a caller-owned *bool via
	// ui.SelectBaseOpen; nil uses ui.SelectBase's local open state.
	Open *bool
	// Disabled disables the trigger, closes any open popup, and prevents both
	// pointer and keyboard changes.
	Disabled bool
	// OnChanged runs once when the user chooses a new value.
	OnChanged func(T)
}

type (
	selectTypeAheadKey struct{}
	selectScrollKey    struct{}
	selectGroupKey     struct{ idx int }
	selectItemKey      struct{ idx int }
)

type selectTypeAheadState struct {
	buf           string
	lastAt        time.Time
	pending       bool
	disabled      bool
	wasOpen       bool
	lastHighlight int
}

// Select builds a Material Design 3 Expressive generic dropdown selector over
// *value using ui.SelectBase (when Open is nil) or ui.SelectBaseOpen (when Open
// is provided). The caller's c.Key lands directly on the returned trigger
// element.
//
// Group headers render visibly without occupying option indices, disabled items
// are skipped by pointer and keyboard navigation, focus-scoped type-ahead jumps
// the cursor via SelectParts.Highlight using committed Unicode text (Enter or
// Space commits), and the option popup uses L2 anchored choreography (180ms O
// enter, 130ms I exit, Flip).
//
//	md3e.Select(c.Key("route"), &app.route, []md3e.SelectChoice[string]{
//		{Value: "rule", Label: "Rule", Group: "Routing"},
//		{Value: "global", Label: "Global", Group: "Routing"},
//		{Value: "direct", Label: "Direct", Group: "Bypass"},
//	}, md3e.SelectOptions[string]{Label: "Routing mode"})
func Select[T comparable](c *ui.Context, value *T, choices []SelectChoice[T], opts ...SelectOptions[T]) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Select takes at most one SelectOptions")
	}
	if value == nil {
		panic("md3e: Select requires a non-nil *T")
	}
	var o SelectOptions[T]
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	dm := textFieldMetricsForDensity(th.Density)
	scaleUp := max(float32(1), th.EffectiveTextScale())
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft

	// Deduplicate Values defensively so SelectBase option indices remain 1:1.
	unique := make([]SelectChoice[T], 0, len(choices))
	seen := make(map[T]struct{}, len(choices))
	selectedIdx := -1
	for _, ch := range choices {
		if _, dup := seen[ch.Value]; dup {
			continue
		}
		seen[ch.Value] = struct{}{}
		if ch.Value == *value {
			selectedIdx = len(unique)
		}
		unique = append(unique, ch)
	}

	prevVal := *value
	var sel ui.SelectParts[T]
	if o.Open != nil {
		sel = ui.SelectBaseOpen(c, value, o.Open)
	} else {
		sel = ui.SelectBase(c, value)
	}
	trigger := sel.Trigger
	trigger.DimDisabled(false).
		FocusRing(false).
		Height(dm.height * scaleUp).
		PaddingStart(dm.pad).
		PaddingEnd(max(dm.pad-4, 6)).
		Gap(textFieldGap).
		AlignItems(ui.Center)

	outlined := o.Variant == TextFieldOutlined
	if outlined {
		trigger.Radius(textFieldRadius)
	} else {
		trigger.Radius(textFieldRadius, textFieldRadius, 0, 0)
	}

	disabled := o.Disabled || trigger.IsDisabled()
	trigger.Disabled(o.Disabled)

	selectedLabel := ""
	var selectedIcon IconDraw
	if selectedIdx >= 0 {
		selectedLabel = unique[selectedIdx].Label
		selectedIcon = unique[selectedIdx].Icon
	}

	// Always overwrite persistent accessibility properties every frame.
	if o.Label != "" {
		trigger.Label(o.Label)
	}
	trigger.Value(selectedLabel).
		HasPopup(ui.PopupListBox)

	ta := localPtr(trigger, selectTypeAheadKey{}, func() *selectTypeAheadState {
		return &selectTypeAheadState{lastHighlight: -1}
	})
	ta.disabled = disabled

	trigger.HandleInput(func(ev ui.InputEvent) bool {
		if ta.disabled || ev.Kind != ui.InputText || ev.Text == "" {
			return false
		}
		r, _ := utf8.DecodeRuneInString(ev.Text)
		if r == utf8.RuneError || unicode.IsControl(r) {
			return false
		}
		if !ta.lastAt.IsZero() && ev.Time.Sub(ta.lastAt) >= time.Second {
			ta.buf = ""
		}
		if ta.buf == "" && strings.TrimSpace(ev.Text) == "" {
			return false
		}
		ta.buf += ev.Text
		ta.lastAt = ev.Time
		ta.pending = true
		return true
	})

	if disabled || inExitingOverlay(c) {
		sel.SetOpen(false)
		ta.pending = false
		ta.buf = ""
	} else if o.Open != nil {
		registerChildOverlayOpen(c, o.Open)
	}

	if ta.pending && !disabled && !inExitingOverlay(c) {
		ta.pending = false
		if matchIdx := matchSelectTypeAhead(unique, ta.buf, ta.lastHighlight, selectedIdx, sel.Open()); matchIdx >= 0 {
			if !sel.Open() {
				sel.SetOpen(true)
			}
			sel.Highlight(unique[matchIdx].Value)
			ta.lastHighlight = matchIdx
		}
	}

	isOpen := sel.Open() && !disabled && !inExitingOverlay(c)
	trigger.Expanded(isOpen)
	focused := trigger.Focused() && !disabled
	active := focused || isOpen
	indicatorT := clampF32(animateValue(trigger, animChan2, boolFloat(active), th.Animation(motion.FastEffects), th.ReduceMotion), 0, 1)
	chevronDeg := clampF32(animateEffect(c, trigger, th, animChan3, boolFloat(isOpen), motion.FastEffects), 0, 1) * 180

	ink := cs.OnSurface
	subInk := cs.OnSurfaceVariant
	if subInk.A == 0 {
		subInk = ink.Alpha(0.75)
	}
	bg := cs.SurfaceContainerHighest
	if bg.A == 0 {
		bg = SurfaceColorForElevation(th, tokens.Level3)
	}
	if outlined {
		bg = ui.Transparent
	}
	if disabled {
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		subInk = ink
		if !outlined {
			bg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
		}
	}
	_, fieldErr := inFormFieldScope(c)
	isErr := fieldErr && !disabled

	labelInk := subInk
	if active && !disabled {
		labelInk = cs.Primary
	}
	if isErr {
		labelInk = cs.Error
	}
	restBorderInk := cs.Outline
	if hcW, hcCol := highContrastBorder(th); hcW > 0 && hcCol.A > 0 {
		restBorderInk = hcCol
	}
	if isErr {
		restBorderInk = cs.Error
	}
	if disabled {
		restBorderInk = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
	}

	hoverSt := localHaloFade(trigger, animChan0)
	thReduce := th.ReduceMotion
	hcW, _ := highContrastBorder(th)
	primaryInk := cs.Primary
	if isErr {
		primaryInk = cs.Error
	}

	trigger.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		live := trigger.Valid()
		hovered := live && !disabled && !focused && trigger.Hovered()
		target := float32(0)
		if hovered {
			target = 1
		}
		var hoverT float32
		var rem time.Duration
		if live {
			hoverT, rem = hoverSt.stepUnit(target, p.Now(), thReduce || p.Preferences().ReduceMotion)
		} else {
			hoverT = hoverSt.alpha
		}
		if live && rem > 0 && rectIntersects(r, p.Visible()) {
			requestPaintStep(p, rem)
		}

		if outlined {
			borderCol := restBorderInk
			if hoverT > 0.001 && !disabled {
				borderCol = borderCol.MixOklab(cs.OnSurface, hoverT)
			}
			if indicatorT > 0.001 && !disabled {
				borderCol = borderCol.MixOklab(primaryInk, indicatorT)
			}
			baseW := float32(1)
			if hcW > 0 && !disabled {
				baseW = hcW
			}
			strokeW := baseW + (2-baseW)*indicatorT
			p.Stroke(r, borderCol, textFieldRadius, strokeW)
		} else {
			radii := [4]float32{textFieldRadius, textFieldRadius, 0, 0}
			p.FillRadii(r, radii, bg)
			if hoverT > 0.001 && !disabled {
				p.FillRadii(r, radii, cs.OnSurface.Alpha(float32(tokens.StateHoverOpacity)*hoverT))
			}
			if hcW > 0 && !disabled {
				p.Stroke(r, restBorderInk, 0, hcW)
			}
			indCol := cs.OnSurfaceVariant
			if isErr {
				indCol = cs.Error
			} else if hoverT > 0.001 && !disabled {
				indCol = indCol.MixOklab(cs.OnSurface, hoverT)
			}
			if disabled {
				indCol = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, indCol, 0)
			if indicatorT > 0.001 && !disabled {
				activeW := r.W * indicatorT
				p.Fill(ui.Rect{
					X: r.X + (r.W-activeW)/2,
					Y: r.Y + r.H - 2,
					W: activeW,
					H: 2,
				}, primaryInk, 0)
			}
		}
	})

	attachRippleWithContext(c, th, trigger, StateLayerOptions{
		Color:     ink,
		Radius:    textFieldRadius,
		Disabled:  disabled,
		FocusRing: FocusRingAuto,
	})

	trigger.Children(func() {
		if selectedIcon != nil {
			drawIconBox(c, selectedIcon, dm.iconSize, subInk)
		}
		textCol := ui.Column(c).Grow(1).MinWidth(0).Justify(ui.Center).Gap(1)
		textCol.Children(func() {
			if o.Label != "" {
				lbl := ui.Text(c, o.Label).SingleLine().MinWidth(0)
				applyTypeStyleWithTheme(th, lbl, tokens.BodySmall, false)
				lbl.TextColor(labelInk)
			}
			valText := selectedLabel
			valInk := ink
			if valText == "" {
				valText = "Select"
				valInk = subInk
			}
			vt := ui.Text(c, valText).SingleLine().MinWidth(0)
			applyTypeStyleWithTheme(th, vt, dm.textRole, false)
			vt.TextColor(valInk)
		})
		ui.Box(c).Size(20, 20).Shrink(0).Center().Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			deg := chevronDeg
			if rtl {
				deg = -deg
			}
			if absF32(deg) < 0.05 {
				mdicon.ChevronDown.Draw(p, r, subInk)
				return
			}
			p.Transform(ui.Rotation(deg), r.X+r.W/2, r.Y+r.H/2, func() {
				mdicon.ChevronDown.Draw(p, r, subInk)
			})
		})
	})

	if !disabled && !inExitingOverlay(c) {
		panelBg := SurfaceColorForElevation(th, tokens.Level3)
		panelRadius := th.Shapes.Radius(tokens.ShapeMedium)
		itemRadius := th.Shapes.Radius(tokens.ShapeSmall)
		hiBg := cs.SecondaryContainer
		if hiBg.A == 0 {
			hiBg = cs.PrimaryContainer
		}
		hiInk := cs.OnSecondaryContainer
		if hiInk.A == 0 {
			hiInk = cs.OnPrimaryContainer
		}

		sel.Popup(func(panel ui.Element) {
			panel.Padding(6).
				KeepFocus().
				Radius(panelRadius).
				Background(panelBg).
				TextColor(cs.OnSurface).
				AttachedOrigin().
				Margin(4, 0, 4, 0).
				AttachEdgeMargin(8).
				Transition(anchoredTransition(anchoredEnterDur, anchoredExitDur, reduce))
			if hcW > 0 {
				panel.Border(hcW, cs.Outline)
			}
			attachTopSpecular(panel, th, tokens.Level2, [4]float32{panelRadius, panelRadius, panelRadius, panelRadius})
			ApplyElevationShadows(th, panel, tokens.Level2)

			ta.lastHighlight = -1
			scroll := ui.Scroll(c.Key(selectScrollKey{})).MaxHeight(300).FillWidth()
			scroll.Children(func() {
				col := ui.Column(c).FillWidth().Gap(2)
				col.Children(func() {
					prevGroup := ""
					for i, ch := range unique {
						if ch.Group != "" && ch.Group != prevGroup {
							if prevGroup != "" {
								Divider(c, DividerOptions{Inset: 8}).MarginY(2)
							}
							prevGroup = ch.Group
							hdr := ui.Row(c.Key(selectGroupKey{idx: i})).
								FillWidth().
								Padding(6, 12, 2, 12)
							hdr.Children(func() {
								gt := ui.Text(c, ch.Group).SingleLine()
								applyTypeStyleWithTheme(th, gt, tokens.LabelSmall, true)
								gt.TextColor(cs.OnSurfaceVariant)
							})
						}

						c.Key(selectItemKey{idx: i})
						it := sel.Item(ch.Value).
							DimDisabled(false).
							FocusRing(false).
							Disabled(ch.Disabled).
							Height(38).
							PaddingX(12).
							Gap(10).
							AlignItems(ui.Center).
							Radius(itemRadius).
							Label(ch.Label)

						highlighted := it.Highlighted() && !ch.Disabled
						if highlighted {
							ta.lastHighlight = i
						}
						selected := ch.Value == *value

						rowBg := ui.Transparent
						rowInk := cs.OnSurface
						if highlighted {
							rowBg = hiBg
							rowInk = hiInk
						} else if selected {
							rowBg = cs.SurfaceContainerHigh
							if rowBg.A == 0 {
								rowBg = cs.SurfaceVariant
							}
						}
						if ch.Disabled {
							rowBg = ui.Transparent
							rowInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
						}
						it.Background(rowBg).TextColor(rowInk)
						attachRippleWithContext(c, th, it, StateLayerOptions{
							Color:     rowInk,
							Radius:    itemRadius,
							FocusRing: FocusRingNone,
							Disabled:  ch.Disabled,
						})
						it.Children(func() {
							if ch.Icon != nil {
								drawIconBox(c, ch.Icon, 18, rowInk)
							}
							txt := ui.Text(c, ch.Label).SingleLine().Grow(1).MinWidth(0)
							applyTypeStyleWithTheme(th, txt, tokens.BodyMedium, selected)
							txt.TextColor(rowInk)
							if selected {
								drawIconBox(c, mdicon.Check.Draw, 18, rowInk)
							}
						})
					}
				})
			})
		})
	} else {
		ta.lastHighlight = -1
	}

	changed := trigger.Changed()
	if changed || (ta.wasOpen && !isOpen) || (!focused && !isOpen) {
		ta.buf = ""
		if !isOpen {
			ta.lastHighlight = -1
		}
	}
	ta.wasOpen = isOpen
	if disabled {
		if *value != prevVal {
			*value = prevVal
		}
		return trigger
	}
	if changed && o.OnChanged != nil {
		o.OnChanged(*value)
	}
	return trigger
}

func matchSelectTypeAhead[T comparable](choices []SelectChoice[T], rawQuery string, curHighlight, selectedIdx int, wasOpen bool) int {
	n := len(choices)
	if n == 0 || rawQuery == "" {
		return -1
	}
	q := strings.ToLower(rawQuery)
	runes := []rune(q)
	if len(runes) == 0 {
		return -1
	}

	base := curHighlight
	if !wasOpen || base < 0 || base >= n {
		base = selectedIdx
	}

	// Single rune or repeated identical runes (e.g. "b", "bb"): cycle strictly
	// after the current item so repeated keystrokes step through matching options.
	allSame := true
	for i := 1; i < len(runes); i++ {
		if runes[i] != runes[0] {
			allSame = false
			break
		}
	}
	if allSame {
		single := string(runes[0])
		start := 0
		if base >= 0 {
			start = (base + 1) % n
		}
		for k := range n {
			idx := (start + k) % n
			if choices[idx].Disabled {
				continue
			}
			if strings.HasPrefix(strings.ToLower(choices[idx].Label), single) {
				return idx
			}
		}
		return -1
	}

	// Multi-rune prefix: keep the current highlighted item if it still matches;
	// otherwise advance forward from after the current item.
	if base >= 0 && !choices[base].Disabled && strings.HasPrefix(strings.ToLower(choices[base].Label), q) {
		return base
	}
	start := 0
	if base >= 0 {
		start = (base + 1) % n
	}
	for k := range n {
		idx := (start + k) % n
		if choices[idx].Disabled {
			continue
		}
		if strings.HasPrefix(strings.ToLower(choices[idx].Label), q) {
			return idx
		}
	}
	return -1
}
