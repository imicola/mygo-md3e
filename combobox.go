package md3e

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// CompletionOptions configures Combobox and Autocomplete.
type CompletionOptions struct {
	Label       string
	Placeholder string
	Disabled    bool
	OnChanged   func(string)
}

// TokenFieldOptions configures TokenField.
type TokenFieldOptions struct {
	Label     string
	Query     *string
	Disabled  bool
	OnChanged func([]string)
}

type (
	comboboxStateKey     struct{}
	comboboxInputKey     struct{}
	comboboxChevronKey   struct{}
	comboboxScrollKey    struct{}
	comboboxItemKey      struct{ idx int }
	autocompleteStateKey struct{}
	autocompleteInputKey struct{}
	autocompletePopupKey struct{}
	autocompleteScrollKey struct{}
	autocompleteItemKey  struct{ idx int }
	tokenFieldStateKey   struct{}
)

type comboboxState struct {
	query        string
	lastSelected string
	initialized  bool
	wasFocused   bool
	wasFiltering bool
}

type autocompleteState struct {
	open           bool
	suppressOpen   bool
	initialized    bool
	lastVal        string
	lastNotified   string
	highlight      int
	disabled       bool
	composing      bool
	matches        []string
	pendingEnter   bool
	enterPickedVal string
}

type tokenFieldState struct {
	initialized bool
	prevTokens  []string
}

// Combobox builds a Material Design 3 Expressive combo box bound to *selected
// among choices. It renders a filled text input paired with a toggle chevron
// and an L2 anchored suggestion popup (180ms O enter, 130ms I exit, Flip).
//
// Typed edits stay strictly isolated in an internal draft string until the
// user chooses a candidate with Enter or pointer click; Escape closes the popup
// while keeping focus, blur rolls any uncommitted draft back to *selected, and
// zero-match filters show "No matches" without modifying *selected.
//
//	md3e.Combobox(c.Key("city"), &app.city, []string{"Paris", "Lyon", "Tokyo"}, md3e.CompletionOptions{
//		Label:       "City",
//		Placeholder: "Choose a city",
//	})
func Combobox(c *ui.Context, selected *string, choices []string, opts ...CompletionOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Combobox takes at most one CompletionOptions")
	}
	if selected == nil {
		panic("md3e: Combobox requires a non-nil *string")
	}
	var o CompletionOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	dm := textFieldMetricsForDensity(th.Density)
	scaleUp := max(float32(1), th.EffectiveTextScale())
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft

	box := ui.Row(c).
		Height(dm.height*scaleUp).
		PaddingStart(dm.pad).
		PaddingEnd(max(dm.pad-6, 4)).
		Gap(textFieldGap).
		AlignItems(ui.Center).
		Radius(textFieldRadius, textFieldRadius, 0, 0)

	st := localPtr(box, comboboxStateKey{}, func() *comboboxState {
		return &comboboxState{}
	})

	if !st.initialized {
		st.initialized = true
		st.lastSelected = *selected
		st.query = *selected
	} else if *selected != st.lastSelected {
		// Sync external resets when blurred or focused without an active filter.
		if !st.wasFocused || !st.wasFiltering {
			st.query = *selected
		}
		st.lastSelected = *selected
	}

	inField, fieldErr := inFormFieldScope(c)
	disabled := o.Disabled

	var (
		cb  ui.ComboboxParts
		lbl ui.Element
	)

	box.Children(func() {
		col := ui.Column(c).Grow(1).MinWidth(0).Justify(ui.Center).Gap(1)
		col.Children(func() {
			if o.Label != "" {
				lbl = ui.Text(c, o.Label).SingleLine().MinWidth(0)
				applyTypeStyleWithTheme(th, lbl, tokens.BodySmall, false)
			}
			cb = ui.ComboboxBase(c.Key(comboboxInputKey{}), &st.query)
			cb.Input.DimDisabled(false).
				Disabled(disabled).
				FocusRing(false).
				Grow(1).
				MinWidth(0).
				AutoComplete(ui.AutoCompleteList).
				Placeholder(o.Placeholder)
			if o.Label != "" {
				cb.Input.Label(o.Label)
			} else if !inField && o.Placeholder != "" {
				cb.Input.Label(o.Placeholder)
			}
			applyTypeStyleWithTheme(th, cb.Input, dm.textRole, false)
		})

		chev := ui.Box(c.Key(comboboxChevronKey{})).
			Role(ui.RoleNone).
			Size(24, 24).
			Shrink(0).
			Center().
			KeepFocus()
		if chev.Clicked() && !disabled {
			if !cb.Input.Focused() {
				cb.Input.Focus()
			}
			cb.SetOpen(!cb.Open())
		}
		chev.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			chevronDeg := clampF32(animateEffect(c, box, th, animChan3, boolFloat(cb.Open() && !disabled && !inExitingOverlay(c)), motion.FastEffects), 0, 1) * 180
			deg := chevronDeg
			if rtl {
				deg = -deg
			}
			subInk := cs.OnSurfaceVariant
			if subInk.A == 0 {
				subInk = cs.OnSurface.Alpha(0.75)
			}
			if disabled {
				subInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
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

	input := cb.Input
	if disabled || inExitingOverlay(c) {
		cb.SetOpen(false)
	}

	// Handle candidate commit before building indicator/rollback state.
	if picked, ok := cb.Chosen(); ok && !disabled {
		changed := picked != *selected
		*selected = picked
		st.lastSelected = picked
		st.query = picked
		st.wasFiltering = false
		if changed && o.OnChanged != nil {
			o.OnChanged(picked)
		}
	}

	focused := input.Focused() && !disabled
	isOpen := cb.Open() && !disabled && !inExitingOverlay(c)

	if st.wasFocused && !focused && !disabled {
		if st.query != *selected {
			st.query = *selected
			c.Services().Invalidate()
		}
		st.wasFiltering = false
	}

	ink, _, bg, labelInk, restBorderInk, indRestingInk := fieldChromePalette(cs, th, disabled, focused || isOpen, fieldErr)
	if o.Label != "" {
		lbl.TextColor(labelInk)
	}
	input.TextColor(ink)

	indicatorT := clampF32(animateValue(box, animChan2, boolFloat(focused || isOpen), th.Animation(motion.FastEffects), th.ReduceMotion), 0, 1)
	_ = clampF32(animateEffect(c, box, th, animChan3, boolFloat(isOpen), motion.FastEffects), 0, 1)
	hoverSt := localHaloFade(box, animChan0)
	hcW, _ := highContrastBorder(th)
	thReduce := th.ReduceMotion
	focusInk := cs.Primary
	if fieldErr && !disabled {
		focusInk = cs.Error
	}

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		live := box.Valid()
		hovered := live && !disabled && !focused && box.Hovered()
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
		paintFilledFieldBox(p, r, bg, cs.OnSurface, hoverT, restBorderInk, hcW, indRestingInk, focusInk, indicatorT, disabled)
	})

	if !disabled && !inExitingOverlay(c) {
		filtering := cb.Filtering()
		visible := choices
		if filtering {
			visible = matchingChoices(choices, st.query)
		}
		panelBg := SurfaceColorForElevation(th, tokens.Level3)
		panelRadius := th.Shapes.Radius(tokens.ShapeMedium)
		itemRadius := th.Shapes.Radius(tokens.ShapeSmall)
		hiBg, hiInk := popupHighlightColors(cs)

		cb.Popup(func(panel ui.Element) {
			panel.KeepFocus().
				Padding(6).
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

			if len(visible) == 0 {
				row := ui.Row(c).FillWidth().Padding(8, 12).AlignItems(ui.Center)
				row.Children(func() {
					mt := ui.Text(c, "No matches").SingleLine()
					applyTypeStyleWithTheme(th, mt, tokens.BodyMedium, false)
					mt.TextColor(cs.OnSurfaceVariant)
				})
				return
			}

			scroll := ui.Scroll(c.Key(comboboxScrollKey{})).MaxHeight(280).FillWidth()
			scroll.Children(func() {
				col := ui.Column(c).FillWidth().Gap(2)
				col.Children(func() {
					for i, ch := range visible {
						c.Key(comboboxItemKey{idx: i})
						it := cb.Item(ch).
							DimDisabled(false).
							FocusRing(false).
							Height(38).
							PaddingX(12).
							Gap(10).
							AlignItems(ui.Center).
							Radius(itemRadius).
							Label(ch)

						highlighted := it.Highlighted()
						chosen := ch == *selected
						stylePopupOptionRow(c, th, it, highlighted, chosen, cs, hiBg, hiInk, itemRadius, ch, tokens.BodyMedium)
					}
				})
			})
		})
	}

	st.wasFocused = focused
	st.wasFiltering = cb.Filtering() && cb.Open()
	return box
}

// Autocomplete builds a Material Design 3 Expressive free-text input with ranked
// completion suggestions using ui.TextInputBase and ui.PopoverBase.
//
// Unlike Combobox, typing never auto-highlights item 0 so Enter with no highlighted
// suggestion keeps and submits the typed free text, while Down/Up + Enter or pointer
// click adopts a suggestion. Escape dismisses an open suggestion popup (or yields
// to an active IME composition without closing enclosing dialogs).
//
//	md3e.Autocomplete(c.Key("city"), &app.city, []string{"Paris", "Parma", "Lyon"}, md3e.CompletionOptions{
//		Label:       "Destination",
//		Placeholder: "Type a city",
//	})
func Autocomplete(c *ui.Context, value *string, suggestions []string, opts ...CompletionOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Autocomplete takes at most one CompletionOptions")
	}
	if value == nil {
		panic("md3e: Autocomplete requires a non-nil *string")
	}
	var o CompletionOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	dm := textFieldMetricsForDensity(th.Density)
	scaleUp := max(float32(1), th.EffectiveTextScale())
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion

	box := ui.Row(c).
		Height(dm.height*scaleUp).
		PaddingStart(dm.pad).
		PaddingEnd(dm.pad).
		Gap(textFieldGap).
		AlignItems(ui.Center).
		Radius(textFieldRadius, textFieldRadius, 0, 0)

	st := localPtr(box, autocompleteStateKey{}, func() *autocompleteState {
		return &autocompleteState{highlight: -1}
	})

	if !st.initialized {
		st.initialized = true
		st.lastVal = *value
		st.lastNotified = *value
	}

	inField, fieldErr := inFormFieldScope(c)
	disabled := o.Disabled

	var (
		input ui.Element
		lbl   ui.Element
	)
	box.Children(func() {
		col := ui.Column(c).Grow(1).MinWidth(0).Justify(ui.Center).Gap(1)
		col.Children(func() {
			if o.Label != "" {
				lbl = ui.Text(c, o.Label).SingleLine().MinWidth(0)
				applyTypeStyleWithTheme(th, lbl, tokens.BodySmall, false)
			}
			input = ui.TextInputBase(c.Key(autocompleteInputKey{}), value)
			input.Role(ui.RoleComboBox).
				DimDisabled(false).
				Disabled(disabled).
				FocusRing(false).
				Grow(1).
				MinWidth(0).
				AutoComplete(ui.AutoCompleteList).
				Placeholder(o.Placeholder)
			if o.Label != "" {
				input.Label(o.Label)
			} else if !inField && o.Placeholder != "" {
				input.Label(o.Placeholder)
			}
			applyTypeStyleWithTheme(th, input, dm.textRole, false)
		})
	})

	changed := input.Changed() && !disabled
	if changed {
		st.suppressOpen = false
		st.highlight = -1
		st.open = *value != ""
	} else if *value != st.lastVal {
		// External reset closes suggestions without triggering OnChanged.
		st.open = false
		st.highlight = -1
		if !input.Composing() {
			st.lastVal = *value
			st.lastNotified = *value
		}
	}

	if st.pendingEnter && !disabled {
		if *value != st.enterPickedVal {
			*value = st.enterPickedVal
			c.Services().Invalidate()
		}
		st.pendingEnter = false
	}

	matches := matchingChoices(suggestions, *value)
	st.matches = matches
	st.disabled = disabled
	st.composing = input.Composing()

	if disabled || inExitingOverlay(c) || len(matches) == 0 {
		st.open = false
		st.highlight = -1
	} else {
		registerChildOverlayOpen(c, &st.open)
	}

	if input.Dismissed() {
		st.open = false
		st.highlight = -1
	}

	input.OnTextKey(func(k ui.TextKey) bool {
		if st.disabled || st.composing {
			return false
		}
		switch k.Key {
		case ui.KeyDown:
			if len(st.matches) == 0 {
				return false
			}
			if !st.open {
				st.open = true
				st.suppressOpen = false
				st.highlight = 0
				return true
			}
			if st.highlight < 0 {
				st.highlight = 0
			} else {
				st.highlight = (st.highlight + 1) % len(st.matches)
			}
			return true
		case ui.KeyUp:
			if !st.open || len(st.matches) == 0 {
				return false
			}
			if st.highlight <= 0 {
				st.highlight = -1
			} else {
				st.highlight--
			}
			return true
		case ui.KeyEscape:
			if st.open {
				st.open = false
				st.suppressOpen = true
				st.highlight = -1
				return true
			}
			return false
		case ui.KeyEnter:
			if st.open && st.highlight >= 0 && st.highlight < len(st.matches) {
				picked := st.matches[st.highlight]
				k.SetText(picked)
				st.enterPickedVal = picked
				st.pendingEnter = true
				st.open = false
				st.suppressOpen = true
				st.highlight = -1
				return true
			}
			if st.open {
				st.open = false
				st.suppressOpen = true
				st.highlight = -1
			}
			return false
		}
		return false
	})

	focused := input.Focused() && !disabled
	if !focused {
		st.open = false
		st.highlight = -1
	}

	isOpen := st.open && focused && len(matches) > 0 && !st.suppressOpen
	input.Expanded(isOpen)

	ink, _, bg, labelInk, restBorderInk, indRestingInk := fieldChromePalette(cs, th, disabled, focused || isOpen, fieldErr)
	if o.Label != "" {
		lbl.TextColor(labelInk)
	}
	input.TextColor(ink)

	indicatorT := clampF32(animateValue(box, animChan2, boolFloat(focused || isOpen), th.Animation(motion.FastEffects), th.ReduceMotion), 0, 1)
	hoverSt := localHaloFade(box, animChan0)
	hcW, _ := highContrastBorder(th)
	thReduce := th.ReduceMotion
	focusInk := cs.Primary
	if fieldErr && !disabled {
		focusInk = cs.Error
	}

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		live := box.Valid()
		hovered := live && !disabled && !focused && box.Hovered()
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
		paintFilledFieldBox(p, r, bg, cs.OnSurface, hoverT, restBorderInk, hcW, indRestingInk, focusInk, indicatorT, disabled)
	})

	if !disabled && !inExitingOverlay(c) {
		panelBg := SurfaceColorForElevation(th, tokens.Level3)
		panelRadius := th.Shapes.Radius(tokens.ShapeMedium)
		itemRadius := th.Shapes.Radius(tokens.ShapeSmall)
		hiBg, hiInk := popupHighlightColors(cs)

		ui.PopoverBase(c.Key(autocompletePopupKey{}), box, &st.open, func(panel ui.Element) {
			if len(matches) == 0 {
				return
			}
			panel.Role(ui.RoleListBox).
				KeepFocus().
				Padding(6).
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

			scroll := ui.Scroll(c.Key(autocompleteScrollKey{})).MaxHeight(280).FillWidth()
			scroll.Children(func() {
				col := ui.Column(c).FillWidth().Gap(2)
				col.Children(func() {
					for i, suggestion := range matches {
						highlighted := i == st.highlight
						chosen := suggestion == *value
						it := ui.Row(c.Key(autocompleteItemKey{idx: i})).
							Role(ui.RoleOption).
							Checked(chosen).
							KeepFocus().
							DimDisabled(false).
							FocusRing(false).
							Height(38).
							PaddingX(12).
							Gap(10).
							AlignItems(ui.Center).
							Radius(itemRadius).
							Label(suggestion)

						if highlighted {
							input.ActiveDescendant(it)
							it.ScrollIntoView()
						}
						stylePopupOptionRow(c, th, it, highlighted, chosen, cs, hiBg, hiInk, itemRadius, suggestion, tokens.BodyMedium)
						if it.Clicked() {
							*value = suggestion
							st.open = false
							st.suppressOpen = true
							st.highlight = -1
							input.Focus()
							c.Services().Invalidate()
						}
					}
				})
			})
		})
	}

	if !disabled && *value != st.lastNotified {
		if changed || st.pendingEnter || input.Submitted() || *value != st.lastVal {
			st.lastNotified = *value
			st.lastVal = *value
			if o.OnChanged != nil {
				o.OnChanged(*value)
			}
		}
	}
	st.lastVal = *value
	return box
}

// TokenField builds a Material Design 3 Expressive chip/token input wrapping
// ui.TokenField for *values with optional suggestion matching and external Query
// binding.
//
// Clicking a suggestion or typing Enter/comma adds a unique token, Backspace on
// an empty input removes the trailing token, and OnChanged receives an independent
// slice snapshot only when *values itself changes (never merely on Query typing).
//
//	md3e.TokenField(c.Key("tags"), &app.tags, []string{"Go", "UI", "MD3E"}, md3e.TokenFieldOptions{
//		Label: "Tags",
//		Query: &app.tagQuery,
//	})
func TokenField(c *ui.Context, values *[]string, suggestions []string, opts ...TokenFieldOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: TokenField takes at most one TokenFieldOptions")
	}
	if values == nil {
		panic("md3e: TokenField requires a non-nil *[]string")
	}
	var o TokenFieldOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	dm := textFieldMetricsForDensity(th.Density)
	inField, fieldErr := inFormFieldScope(c)
	disabled := o.Disabled

	// Consume caller's c.Key directly on ui.TokenField, clearing upstream
	// inputBorder's paint callback via Border(0, ui.Transparent).
	tf := ui.TokenField(c, values, suggestions).
		Border(0, ui.Transparent).
		Background(ui.Transparent).
		DimDisabled(false).
		Disabled(disabled).
		FocusRing(false).
		MinHeight(dm.height).
		PaddingStart(dm.pad).
		PaddingEnd(dm.pad).
		PaddingY(6).
		Radius(textFieldRadius, textFieldRadius, 0, 0)

	if o.Label != "" {
		tf.Label(o.Label)
	} else if !inField {
		tf.Label("Tokens")
	}
	if o.Query != nil {
		tf.Query(o.Query)
	}

	st := localPtr(tf, tokenFieldStateKey{}, func() *tokenFieldState {
		return &tokenFieldState{}
	})
	if !st.initialized {
		st.initialized = true
		st.prevTokens = slices.Clone(*values)
	}

	changed := tf.Changed() && !disabled
	if changed && !slices.Equal(*values, st.prevTokens) {
		st.prevTokens = slices.Clone(*values)
		if o.OnChanged != nil {
			o.OnChanged(slices.Clone(*values))
		}
	} else if !slices.Equal(*values, st.prevTokens) {
		st.prevTokens = slices.Clone(*values)
	}

	focused := tf.Focused() && !disabled
	_, _, bg, _, restBorderInk, indRestingInk := fieldChromePalette(cs, th, disabled, focused, fieldErr)
	indicatorT := clampF32(animateValue(tf, animChan2, boolFloat(focused), th.Animation(motion.FastEffects), th.ReduceMotion), 0, 1)
	hoverSt := localHaloFade(tf, animChan0)
	hcW, _ := highContrastBorder(th)
	thReduce := th.ReduceMotion
	focusInk := cs.Primary
	if fieldErr && !disabled {
		focusInk = cs.Error
	}

	tf.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		live := tf.Valid()
		hovered := live && !disabled && !focused && tf.Hovered()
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
		radii := [4]float32{textFieldRadius, textFieldRadius, 0, 0}
		p.FillRadii(r, radii, bg)
		if hoverT > 0.001 && !disabled {
			p.FillRadii(r, radii, cs.OnSurface.Alpha(float32(tokens.StateHoverOpacity)*hoverT))
		}
	})

	tf.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		if hcW > 0 && !disabled {
			p.Stroke(r, restBorderInk, 0, hcW)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, indRestingInk, 0)
		if indicatorT > 0.001 && !disabled {
			activeW := r.W * indicatorT
			p.Fill(ui.Rect{
				X: r.X + (r.W-activeW)/2,
				Y: r.Y + r.H - 2,
				W: activeW,
				H: 2,
			}, focusInk, 0)
		}
	})

	return tf
}

func fieldChromePalette(cs tokens.ColorScheme, th *Theme, disabled, active, isErr bool) (ink, subInk, bg, labelInk, restBorderInk, indRestingInk ui.Color) {
	ink = cs.OnSurface
	subInk = cs.OnSurfaceVariant
	if subInk.A == 0 {
		subInk = ink.Alpha(0.75)
	}
	bg = cs.SurfaceContainerHighest
	if bg.A == 0 {
		bg = SurfaceColorForElevation(th, tokens.Level3)
	}
	if disabled {
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		subInk = ink
		bg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
	}
	labelInk = subInk
	if active && !disabled {
		labelInk = cs.Primary
	}
	if isErr && !disabled {
		labelInk = cs.Error
	}
	restBorderInk = cs.Outline
	if hcW, hcCol := highContrastBorder(th); hcW > 0 && hcCol.A > 0 {
		restBorderInk = hcCol
	}
	if isErr && !disabled {
		restBorderInk = cs.Error
	}
	if disabled {
		restBorderInk = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
	}
	indRestingInk = cs.OnSurfaceVariant
	if isErr && !disabled {
		indRestingInk = cs.Error
	}
	if disabled {
		indRestingInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
	}
	return ink, subInk, bg, labelInk, restBorderInk, indRestingInk
}

func paintFilledFieldBox(p *ui.Painter, r ui.Rect, bg, hoverTint ui.Color, hoverT float32, restBorderInk ui.Color, hcW float32, indRestingInk, focusInk ui.Color, indicatorT float32, disabled bool) {
	radii := [4]float32{textFieldRadius, textFieldRadius, 0, 0}
	p.FillRadii(r, radii, bg)
	if hoverT > 0.001 && !disabled {
		p.FillRadii(r, radii, hoverTint.Alpha(float32(tokens.StateHoverOpacity)*hoverT))
	}
	if hcW > 0 && !disabled {
		p.Stroke(r, restBorderInk, 0, hcW)
	}
	p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, indRestingInk, 0)
	if indicatorT > 0.001 && !disabled {
		activeW := r.W * indicatorT
		p.Fill(ui.Rect{
			X: r.X + (r.W-activeW)/2,
			Y: r.Y + r.H - 2,
			W: activeW,
			H: 2,
		}, focusInk, 0)
	}
}

func popupHighlightColors(cs tokens.ColorScheme) (hiBg, hiInk ui.Color) {
	hiBg = cs.SecondaryContainer
	if hiBg.A == 0 {
		hiBg = cs.PrimaryContainer
	}
	hiInk = cs.OnSecondaryContainer
	if hiInk.A == 0 {
		hiInk = cs.OnPrimaryContainer
	}
	return hiBg, hiInk
}

func stylePopupOptionRow(c *ui.Context, th *Theme, it ui.Element, highlighted, chosen bool, cs tokens.ColorScheme, hiBg, hiInk ui.Color, itemRadius float32, text string, textRole tokens.TypeRole) {
	rowBg := ui.Transparent
	rowInk := cs.OnSurface
	if highlighted {
		rowBg = hiBg
		rowInk = hiInk
	} else if chosen {
		rowBg = cs.SurfaceContainerHigh
		if rowBg.A == 0 {
			rowBg = cs.SurfaceVariant
		}
	}
	it.Background(rowBg).TextColor(rowInk)
	attachRippleWithContext(c, th, it, StateLayerOptions{
		Color:     rowInk,
		Radius:    itemRadius,
		FocusRing: FocusRingNone,
	})
	it.Children(func() {
		txt := ui.Text(c, text).SingleLine().Grow(1).MinWidth(0)
		applyTypeStyleWithTheme(th, txt, textRole, chosen)
		txt.TextColor(rowInk)
		if chosen {
			drawIconBox(c, mdicon.Check.Draw, 18, rowInk)
		}
	})
}
