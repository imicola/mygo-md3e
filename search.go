package md3e

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

// SearchOptions configures SearchField and SearchBar. The zero value creates an
// enabled search input with a magnifying glass icon and a "Search" placeholder.
type SearchOptions struct {
	// Label names the search input for assistive technology. When empty, Label
	// falls back to Placeholder or "Search" (unless named by an enclosing
	// FormField).
	Label string
	// Placeholder shows while the query is empty. Every build writes the
	// resolved placeholder unconditionally so dynamic clears never leave a stale
	// hint behind.
	Placeholder string
	// ShortcutHint renders an optional compact keyboard hint badge (such as
	// "⌘K" or "/") at the trailing edge while the query is empty.
	ShortcutHint string
	// ShortcutChord optionally renders a platform-aware non-interactive Kbd cap
	// at the trailing edge while the query is empty and ShortcutHint is empty.
	ShortcutChord KeyChord
	// Suggestions lists candidate queries ranked prefix-first as the user types
	// or presses Down.
	Suggestions []string
	// Disabled disables editing, suggestion popups, and the clear action using
	// MD3E's 38% disabled content opacity.
	Disabled bool
	// OnChanged runs once per user edit, clear, Escape clear, or suggestion pick
	// with the updated query string.
	OnChanged func(string)
	// OnSubmit runs once when Enter submits the current query without picking a
	// highlighted suggestion.
	OnSubmit func(string)
}

type (
	searchFieldInputKey    struct{}
	searchFieldClearKey    struct{}
	searchFieldHintKey     struct{}
	searchFieldScrollKey   struct{}
	searchFieldItemKey     struct{ idx int }
)

type searchFieldState struct {
	open            bool
	manualOpen      bool
	highlight       int
	suggestions     []string
	matches         []string
	disabled        bool
	hasSuggestions  bool
	pointerX        float32
	pointerY        float32
	hasPointer      bool
	shown           string
	pendingPick     string
	hasPendingPick  bool
	pendingCaretEnd bool
	clearedByEscape bool
	lastQuery       string
	hadFirstBuild   bool
}

type searchVisualKind uint8

const (
	searchVisualField searchVisualKind = iota
	searchVisualBar
)

type searchMetrics struct {
	height   float32
	padStart float32
	padEnd   float32
	gap      float32
	iconSize float32
	btnSize  float32
	typeRole tokens.TypeRole
}

func searchFieldMetricsFor(d tokens.Density, kind searchVisualKind) searchMetrics {
	if kind == searchVisualBar {
		switch d.Normalize() {
		case tokens.DensityCompact:
			return searchMetrics{
				height:   44,
				padStart: 8,
				padEnd:   8,
				gap:      6,
				iconSize: 20,
				btnSize:  36,
				typeRole: tokens.BodyMedium,
			}
		case tokens.DensityDesktop:
			return searchMetrics{
				height:   48,
				padStart: 8,
				padEnd:   8,
				gap:      6,
				iconSize: 22,
				btnSize:  40,
				typeRole: tokens.BodyLarge,
			}
		default:
			return searchMetrics{
				height:   56,
				padStart: 8,
				padEnd:   8,
				gap:      4,
				iconSize: 24,
				btnSize:  48,
				typeRole: tokens.BodyLarge,
			}
		}
	}
	switch d.Normalize() {
	case tokens.DensityCompact:
		return searchMetrics{
			height:   34,
			padStart: 10,
			padEnd:   6,
			gap:      6,
			iconSize: 16,
			btnSize:  26,
			typeRole: tokens.BodyMedium,
		}
	case tokens.DensityDesktop:
		return searchMetrics{
			height:   38,
			padStart: 12,
			padEnd:   6,
			gap:      6,
			iconSize: 18,
			btnSize:  28,
			typeRole: tokens.BodyMedium,
		}
	default:
		return searchMetrics{
			height:   44,
			padStart: 14,
			padEnd:   8,
			gap:      8,
			iconSize: 20,
			btnSize:  32,
			typeRole: tokens.BodyLarge,
		}
	}
}

// SearchField builds a Material Design 3 Expressive compact search field editing
// *query with an optional suggestion popover, shortcut hint badge, clear
// button, and Escape-to-dismiss/clear semantics:
//   - While an IME is composing, Escape and Enter remain with the input method.
//   - When suggestions are open, the first Escape closes suggestions without
//     clearing the query; the next Escape clears a non-empty query; an Escape on
//     an empty, closed field bubbles to any enclosing dialog or popover.
//   - Picking a suggestion dispatches OnChanged once without firing OnSubmit;
//     pressing Enter with no highlighted suggestion dispatches OnSubmit once.
//
//	md3e.SearchField(c.Key("filter"), &app.query, md3e.SearchOptions{
//		Placeholder:  "Filter connections",
//		ShortcutHint: "/",
//		OnChanged:    app.applyFilter,
//	})
func SearchField(c *ui.Context, query *string, opts ...SearchOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: SearchField takes at most one SearchOptions")
	}
	if query == nil {
		panic("md3e: SearchField requires a non-nil *string")
	}
	var o SearchOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	return buildSearchInput(c, query, o, searchVisualField)
}

// SearchBar builds a Material Design 3 Expressive elevated capsule search bar
// sharing the exact editing, clearing, IME, Escape, and suggestion semantics of
// SearchField with the prominent SurfaceContainerHigh / Level2 navigation bar
// appearance of SearchAppBar.
//
//	md3e.SearchBar(c.Key("global-search"), &app.query, md3e.SearchOptions{
//		Placeholder:  "Search workspace",
//		ShortcutHint: "⌘K",
//		Suggestions:  app.history,
//		OnSubmit:     app.runSearch,
//	})
func SearchBar(c *ui.Context, query *string, opts ...SearchOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: SearchBar takes at most one SearchOptions")
	}
	if query == nil {
		panic("md3e: SearchBar requires a non-nil *string")
	}
	var o SearchOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	return buildSearchInput(c, query, o, searchVisualBar)
}

func buildSearchInput(c *ui.Context, query *string, o SearchOptions, kind searchVisualKind) ui.Element {
	th := CurrentTheme(c)
	cs := th.Colors
	m := searchFieldMetricsFor(th.Density, kind)
	scaleUp := max(float32(1), th.EffectiveTextScale())
	barH := m.height * scaleUp
	rad := barH * 0.5
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion

	placeholder := labelOr(o.Placeholder, "Search")
	fieldLabel := o.Label
	if fieldLabel == "" {
		fieldLabel = labelOr(o.Placeholder, "Search")
	}

	bg := cs.SurfaceContainerHighest
	if bg.A == 0 {
		bg = SurfaceColorForElevation(th, tokens.Level3)
	}
	if kind == searchVisualBar {
		bg = cs.SurfaceContainerHigh
		if bg.A == 0 {
			bg = SurfaceColorForElevation(th, tokens.Level2)
		}
	}

	bar := ui.Row(c).
		Height(barH).
		PaddingStart(m.padStart).
		PaddingEnd(m.padEnd).
		Gap(m.gap).
		AlignItems(ui.Center).
		Clip().
		Radius(rad).
		DimDisabled(false).
		Role(ui.RoleSearch).
		Label(fieldLabel)

	disabled := o.Disabled || bar.IsDisabled()
	if o.Disabled {
		bar.Disabled(true)
	}

	ink := cs.OnSurface
	placeholderInk := cs.OnSurfaceVariant
	if placeholderInk.A == 0 {
		placeholderInk = ink.Alpha(0.7)
	}
	iconInk := cs.OnSurfaceVariant
	if iconInk.A == 0 {
		iconInk = ink
	}
	if disabled {
		bg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
		if kind == searchVisualBar {
			bg = cs.SurfaceContainerHigh
			if bg.A == 0 {
				bg = SurfaceColorForElevation(th, tokens.Level2)
			}
		}
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		placeholderInk = ink
		iconInk = ink
	}
	bar.Background(bg).TextColor(ink)
	if kind == searchVisualBar && !disabled {
		ApplyElevationShadows(th, bar, tokens.Level2)
	}

	st := localPtr(bar, animChan0, func() *searchFieldState {
		return &searchFieldState{highlight: -1}
	})
	st.disabled = disabled
	st.hasSuggestions = len(o.Suggestions) > 0
	st.suggestions = append(st.suggestions[:0], o.Suggestions...)

	inField, fieldErr := inFormFieldScope(c)
	hoverSt := localHaloFade(bar, animChan1)
	thReduce := th.ReduceMotion
	hcW, hcCol := highContrastBorder(th)
	focusCol := cs.Primary
	caretCol := cs.Primary
	if fieldErr && !disabled {
		focusCol = cs.Error
		caretCol = cs.Error
	}

	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !isPositiveFiniteF32(r.W) || !isPositiveFiniteF32(r.H) {
			return
		}
		curRad := r.H * 0.5
		if !bar.Valid() {
			if fieldErr && !disabled {
				p.Stroke(r, cs.Error, curRad, max(hcW, 1.25))
			} else if !disabled && hcW > 0 && hcCol.A > 0 {
				p.Stroke(r, hcCol, curRad, hcW)
			}
			return
		}
		focused := !disabled && bar.FocusWithin()
		hovered := !disabled && !focused && bar.Hovered()
		target := float32(0)
		if hovered {
			target = float32(tokens.StateHoverOpacity)
		}
		alpha, rem := hoverSt.step(target, p.Now(), thReduce || p.Preferences().ReduceMotion)
		if rem > 0 && rectIntersects(r, p.Visible()) {
			requestPaintStep(p, rem)
		}
		if alpha > 0.002 {
			p.Fill(r, cs.OnSurface.Alpha(alpha), curRad)
		}
		if focused && focusCol.A > 0 {
			p.Stroke(r, focusCol, curRad, 1.75)
		} else if fieldErr && !disabled {
			p.Stroke(r, cs.Error, curRad, max(hcW, 1.25))
		} else if !disabled && hcW > 0 && hcCol.A > 0 {
			p.Stroke(r, hcCol, curRad, hcW)
		}
	})

	var (
		input       ui.Element
		clearBtn    ui.Element
		hasClearBtn bool
		changed     bool
		submitted   bool
	)

	bar.Children(func() {
		if kind == searchVisualBar {
			ui.Box(c).Size(m.btnSize, m.btnSize).Shrink(0).Center().Children(func() {
				drawIconBox(c, mdicon.Search.Draw, m.iconSize, iconInk)
			})
		} else {
			drawIconBox(c, mdicon.Search.Draw, m.iconSize, iconInk)
		}

		input = ui.TextInputBase(c.Key(searchFieldInputKey{}), query).
			Search().
			DimDisabled(false).
			FocusRing(false).
			Grow(1).
			MinWidth(0).
			Placeholder(placeholder).
			PlaceholderColor(placeholderInk).
			TextColor(ink).
			CaretColor(caretCol).
			Disabled(disabled)
		if o.Label != "" {
			input.Label(o.Label)
		} else if !inField {
			input.Label(fieldLabel)
		}
		applyTypeStyleWithTheme(th, input, m.typeRole, false)
		if st.hasSuggestions {
			input.Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList)
		} else {
			input.Role(ui.RoleTextField).AutoComplete(ui.AutoCompleteNone)
		}
		changed = input.Changed()
		submitted = input.Submitted()

		if *query != "" {
			hasClearBtn = true
			clearBtn = ui.ButtonBase(c.Key(searchFieldClearKey{})).
				DimDisabled(false).
				FocusRing(false).
				KeepFocus().
				Size(m.btnSize, m.btnSize).
				Radius(m.btnSize * 0.5).
				Shrink(0).
				Disabled(disabled).
				Label("Clear search").
				TextColor(iconInk)
			attachRippleWithContext(c, th, clearBtn, StateLayerOptions{
				Color:    iconInk,
				Radius:   m.btnSize * 0.5,
				Disabled: disabled,
			})
			clearBtn.Children(func() {
				drawIconBox(c, mdicon.Close.Draw, min(20, m.iconSize), iconInk)
			})
		} else if o.ShortcutHint != "" || o.ShortcutChord.Key != ui.KeyUnknown {
			if o.ShortcutHint != "" {
				hintBg := cs.SurfaceContainer
				if kind == searchVisualBar {
					hintBg = cs.SurfaceContainerHighest
				}
				if hintBg.A == 0 {
					hintBg = cs.SurfaceVariant
				}
				hintInk := iconInk
				if disabled {
					hintBg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
				}
				hint := ui.Row(c.Key(searchFieldHintKey{})).
					Height(max(20, m.iconSize+2)).
					PaddingX(7).
					Radius(6).
					AlignItems(ui.Center).
					Shrink(0).
					Background(hintBg).
					AccessHidden(true)
				if hcW > 0 && !disabled {
					hint.Border(1, hcCol)
				}
				hint.Children(func() {
					ht := ui.Text(c, o.ShortcutHint).NoWrap()
					applyTypeStyleWithTheme(th, ht, tokens.LabelSmall, true)
					ht.TextColor(hintInk)
				})
			} else {
				ui.Box(c.Key(searchFieldHintKey{})).Shrink(0).AccessHidden(true).Children(func() {
					Kbd(c, o.ShortcutChord)
				})
			}
		}
	})

	input.OnTextKey(func(k ui.TextKey) bool {
		if st.disabled {
			return false
		}
		switch k.Key {
		case ui.KeyDown:
			if !st.hasSuggestions {
				return false
			}
			curText := k.Text()
			var cand []string
			if strings.TrimSpace(curText) == "" {
				cand = append(cand, st.suggestions...)
			} else {
				cand = matchingChoices(st.suggestions, curText)
			}
			if len(cand) == 0 {
				return false
			}
			st.matches = cand
			if !st.open {
				st.open = true
				st.manualOpen = strings.TrimSpace(curText) == ""
				st.highlight = 0
			} else {
				st.highlight = min(st.highlight+1, len(cand)-1)
			}
			st.shown = ""
			return true

		case ui.KeyUp:
			if !st.open || len(st.matches) == 0 {
				return false
			}
			st.highlight = max(st.highlight-1, 0)
			st.shown = ""
			return true

		case ui.KeyEscape:
			if st.open && len(st.matches) > 0 {
				st.open = false
				st.manualOpen = false
				st.highlight = -1
				return true
			}
			if k.Text() != "" {
				k.SetText("")
				st.open = false
				st.manualOpen = false
				st.highlight = -1
				st.clearedByEscape = true
				return true
			}
			return false

		case ui.KeyEnter:
			if st.open && st.highlight >= 0 && st.highlight < len(st.matches) {
				chosen := st.matches[st.highlight]
				k.SetText(chosen)
				st.open = false
				st.manualOpen = false
				st.highlight = -1
				st.pendingPick = chosen
				st.hasPendingPick = true
				return true
			}
			st.open = false
			st.manualOpen = false
			st.highlight = -1
			return false
		}
		return false
	})

	if bar.Clicked() && !disabled && (!hasClearBtn || !clearBtn.Clicked()) {
		input.Focus()
	}

	var firedChange bool
	if st.clearedByEscape {
		st.clearedByEscape = false
		st.open = false
		st.manualOpen = false
		st.highlight = -1
		if st.lastQuery != "" {
			firedChange = true
		}
	}
	if st.hasPendingPick {
		picked := st.pendingPick
		st.hasPendingPick = false
		st.pendingPick = ""
		n := utf8.RuneCountInString(picked)
		input.SetTextSelection(n, n)
		if st.lastQuery != picked {
			firedChange = true
		}
	}
	if st.pendingCaretEnd {
		st.pendingCaretEnd = false
		n := utf8.RuneCountInString(*query)
		input.SetTextSelection(n, n)
	}
	if hasClearBtn && clearBtn.Clicked() && !disabled {
		prev := *query
		*query = ""
		st.open = false
		st.manualOpen = false
		st.highlight = -1
		st.matches = st.matches[:0]
		input.Focus()
		c.Invalidate()
		if prev != "" {
			firedChange = true
		}
	}

	if changed && !disabled {
		firedChange = true
		if st.hasSuggestions {
			if strings.TrimSpace(*query) != "" {
				st.open = true
				st.manualOpen = false
				st.highlight = -1
			} else {
				st.open = false
				st.manualOpen = false
				st.highlight = -1
			}
		}
	}

	focused := input.Focused()
	if !focused && !bar.FocusWithin() {
		st.open = false
		st.manualOpen = false
		st.highlight = -1
	}

	var matches []string
	if st.hasSuggestions && !disabled && !inExitingOverlay(c) {
		q := strings.TrimSpace(*query)
		if q != "" {
			matches = matchingChoices(o.Suggestions, q)
		} else if st.open && st.manualOpen {
			matches = slices.Clone(o.Suggestions)
		}
	}
	st.matches = matches

	if len(matches) == 0 || disabled || inExitingOverlay(c) || !focused {
		if len(matches) == 0 && !st.manualOpen {
			st.open = false
			st.highlight = -1
		} else if disabled || inExitingOverlay(c) || !focused {
			st.open = false
			st.manualOpen = false
			st.highlight = -1
		}
	}

	popupOpen := st.open && len(matches) > 0 && !disabled && !inExitingOverlay(c) && focused
	if st.highlight >= len(matches) {
		st.highlight = len(matches) - 1
	}
	if popupOpen {
		registerChildOverlayOpen(c, &st.open)
	}
	input.Expanded(popupOpen)

	var (
		pickedFromClick string
		clickedPick     bool
	)
	if st.hasSuggestions {
		barW := bar.Bounds().W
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

		var itemEls []ui.Element
		popupOpenFlag := popupOpen
		ui.PopoverBase(c, bar, &popupOpenFlag, func(panel ui.Element) {
			if barW > 0 {
				panel.MinWidth(barW)
			}
			panel.Role(ui.RoleList).
				KeepFocus().
				Padding(6).
				Radius(panelRadius).
				Background(panelBg).
				TextColor(cs.OnSurface).
				AttachedOrigin().
				Margin(4, 0, 4, 0).
				AttachEdgeMargin(8).
				Transition(anchoredTransition(anchoredEnterDur, anchoredExitDur, reduce))
			if hcW > 0 && hcCol.A > 0 {
				panel.Border(hcW, hcCol)
			}
			attachTopSpecular(panel, th, tokens.Level2, [4]float32{panelRadius, panelRadius, panelRadius, panelRadius})
			ApplyElevationShadows(th, panel, tokens.Level2)

			scroll := ui.Scroll(c.Key(searchFieldScrollKey{})).
				MaxHeight(260).
				FillWidth()
			scroll.Children(func() {
				col := ui.Column(c).FillWidth().Gap(2)
				col.Children(func() {
					itemEls = make([]ui.Element, 0, len(matches))
					for i, opt := range matches {
						item := ui.ButtonBase(c.Key(searchFieldItemKey{idx: i})).
							DimDisabled(false).
							FocusRing(false).
							KeepFocus().
							Role(ui.RoleListItem).
							PositionInSet(i+1, len(matches)).
							FillWidth().
							Height(36).
							PaddingX(12).
							Gap(10).
							AlignItems(ui.Center).
							Radius(itemRadius)

						if px, py, ok := item.PointerPosition(); ok && (!st.hasPointer || px != st.pointerX || py != st.pointerY) {
							st.pointerX, st.pointerY, st.hasPointer = px, py, true
							if st.highlight != i {
								st.highlight = i
								c.Invalidate()
							}
						}
						highlighted := st.highlight == i
						item.Checked(highlighted)
						if highlighted && st.shown != opt {
							st.shown = opt
							item.ScrollIntoView()
						}

						rowBg := ui.Transparent
						rowInk := cs.OnSurface
						if highlighted {
							rowBg = hiBg
							rowInk = hiInk
						}
						item.Background(rowBg).TextColor(rowInk)
						attachRippleWithContext(c, th, item, StateLayerOptions{
							Color:     rowInk,
							Radius:    itemRadius,
							FocusRing: FocusRingNone,
						})
						item.Children(func() {
							drawIconBox(c, mdicon.Search.Draw, 18, rowInk.Alpha(0.75))
							txt := ui.Text(c, opt).SingleLine().Grow(1).MinWidth(0)
							applyTypeStyleWithTheme(th, txt, tokens.BodyMedium, highlighted)
							txt.TextColor(rowInk)
						})
						if item.Clicked() {
							pickedFromClick = opt
							clickedPick = true
						}
						itemEls = append(itemEls, item)
					}
				})
			})
		})
		if popupOpen && !popupOpenFlag {
			st.open = false
			st.manualOpen = false
			st.highlight = -1
			input.Expanded(false)
		} else if popupOpen && st.highlight >= 0 && st.highlight < len(itemEls) {
			input.ActiveDescendant(itemEls[st.highlight])
		}
	}

	if clickedPick && !disabled {
		prev := *query
		*query = pickedFromClick
		st.open = false
		st.manualOpen = false
		st.highlight = -1
		st.pendingCaretEnd = true
		input.Focus()
		c.Invalidate()
		if prev != pickedFromClick {
			firedChange = true
		}
	}

	if !st.hadFirstBuild {
		st.hadFirstBuild = true
		st.lastQuery = *query
	} else {
		if firedChange && o.OnChanged != nil {
			o.OnChanged(*query)
		}
		st.lastQuery = *query
	}

	if submitted && !clickedPick && !disabled && o.OnSubmit != nil {
		o.OnSubmit(*query)
	}

	return bar
}

// matchingChoices ranks options matching query case-insensitively: prefix
// matches come first, followed by substring matches, preserving original order
// within each bucket. A blank query returns nil.
func matchingChoices(options []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" || len(options) == 0 {
		return nil
	}
	var starts, contains []string
	for _, opt := range options {
		lower := strings.ToLower(opt)
		switch {
		case strings.HasPrefix(lower, q):
			starts = append(starts, opt)
		case strings.Contains(lower, q):
			contains = append(contains, opt)
		}
	}
	return append(starts, contains...)
}
