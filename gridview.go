package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// GridViewOptions configures a Material Design 3 Expressive GridView.
// The zero value produces a density-aware virtualized responsive card grid
// backed by ui.GridView with MD3E selection surfaces, focus borders, hover
// state layers, and optional container framing.
type GridViewOptions struct {
	// State optionally provides a caller-owned ui.GridState for scroll control,
	// multi-selection, item keys, and drag reordering. When nil, an internal
	// ui.GridState is managed automatically with ui.Local.
	State *ui.GridState
	// ItemKey maps an item index to a stable comparable key for multi-selection
	// and for identifying cells within each virtualized row.
	ItemKey func(item int) any
	// Selected binds single-item selection (index or -1 for none). When
	// Selection, OnChanged, or OnSubmit is set without Selected, an internal
	// cursor is bound automatically so pointer and keyboard selection remain
	// active. The cursor is an index and is cleared if it goes out of range.
	Selected *int
	// Selection binds multi-item selection (*ui.Selection[K]).
	Selection ui.Selector
	// ItemLabel returns the accessible and type-select label for item.
	ItemLabel func(item int) string
	// Reorder enables drag-to-reorder of grid items. items lists the dragged
	// indices in ascending order and to is the target index before which they
	// should move (count for the end).
	Reorder func(items []int, to int)
	// OnChanged runs when the grid's selection changes (via pointer click or
	// keyboard navigation), receiving the current cursor index (or -1).
	OnChanged func(item int)
	// OnSubmit runs when an item is double-clicked or activated with Enter,
	// receiving the current cursor index (or -1).
	OnSubmit func(item int)
	// Container wraps the grid inside a SurfaceContainerLow rounded surface.
	Container bool
	// Hairline draws a subtle 1 DIP MD3E hairline border around the grid
	// container.
	Hairline bool
	// ShapeScale overrides the outer container corner token when Container or
	// Hairline is enabled. Zero defaults to tokens.ShapeLarge.
	ShapeScale tokens.ShapeScale
	// Padding adds inner inset padding around the grid in DIP (sanitized to
	// >= 0).
	Padding float32
	// Label names the grid for assistive technology.
	Label string
	// Disabled disables grid interaction, selection, keyboard navigation, and
	// drag reordering.
	Disabled bool
}

const (
	gridViewDefaultMinWidth float32 = 120
	gridViewDefaultHeight   float32 = 120
)

type (
	gridViewThemeKey    struct{}
	gridViewStateKey    struct{}
	gridViewLeadKey     struct{}
	gridViewOverrideKey struct{}
)

type gridViewStateOverrides struct {
	target *ui.GridState

	overrodeKey bool
	baseKey     func(int) any

	overrodeSelected bool
	baseSelected     *int

	overrodeSelection bool
	baseSelection     ui.Selector

	overrodeLabel bool
	baseLabel     func(int) string

	overrodeReorder bool
	baseReorder     func([]int, int)
}

func (ov *gridViewStateOverrides) restore() {
	s := ov.target
	if s == nil {
		return
	}
	if ov.overrodeKey {
		s.Key = ov.baseKey
	}
	if ov.overrodeSelected {
		s.Selected = ov.baseSelected
	}
	if ov.overrodeSelection {
		s.Selection = ov.baseSelection
	}
	if ov.overrodeLabel {
		s.Label = ov.baseLabel
	}
	if ov.overrodeReorder {
		s.Reorder = ov.baseReorder
	}
	*ov = gridViewStateOverrides{}
}

// GridView builds a virtualized Material Design 3 Expressive responsive card
// grid over ui.GridView, instantiating only items near the viewport so
// collections of hundreds of thousands of items scroll smoothly.
//
// Columns automatically fill the available width with items at least minWidth
// wide and height tall. Built-in 2D arrow, Home/End, type-ahead navigation, RTL
// mirroring, multi-selection (Cmd/Ctrl+click, Shift+click, Cmd/Ctrl+A), and
// drag reordering follow upstream ui.GridView semantics inside MD3E theme and
// surface tokens.
//
//	md3e.GridView(c.Key("photos"), len(photos), 140, 120, func(i int) {
//		md3e.Text(c, photos[i].Title, tokens.TitleSmall)
//	}, md3e.GridViewOptions{
//		Selected:  &app.selected,
//		ItemLabel: func(i int) string { return photos[i].Title },
//		Label:     "Photos",
//	}).Fill()
func GridView(c *ui.Context, count int, minWidth, height float32, item func(i int), opts ...GridViewOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: GridView takes at most one GridViewOptions")
	}
	var o GridViewOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	count = max(count, 0)
	if !isPositiveFiniteF32(minWidth) {
		minWidth = gridViewDefaultMinWidth
	}
	if !isPositiveFiniteF32(height) {
		height = gridViewDefaultHeight
	}
	outerPad := sanitizeNonNegF32(o.Padding)

	th := CurrentTheme(c)
	origUI := c.Theme()
	if origUI == nil {
		origUI = th.ToUITheme()
	}

	root := buildGridViewRoot(c, th, o)
	if o.Disabled {
		root.Disabled(true)
	}
	disabled := o.Disabled || root.IsDisabled()

	containerBg := resolveSurfaceBackground(th, SurfaceOptions{
		TonalElevation: func() tokens.ElevationLevel {
			if o.Container {
				return tokens.Level1
			}
			return tokens.Level0
		}(),
	})
	if !o.Container && !o.Hairline {
		containerBg = th.Colors.Surface
	}
	gridTheme := buildGridViewUITheme(root, origUI, th, containerBg, disabled)
	registerThemeAlias(gridTheme, th)

	state := resolveGridViewState(root, o, disabled)
	if state.Selected != nil && (*state.Selected < -1 || *state.Selected >= count) {
		*state.Selected = -1
	}

	root.Children(func() {
		ui.Themed(c, gridTheme).
			Background(ui.Transparent).
			Grow(1).FillWidth().MinWidth(0).MinHeight(0).
			Children(func() {
				gridEl := ui.GridView(c, state, count, minWidth, height, func(i int) {
					ui.Themed(c, origUI).
						Grow(1).FillWidth().MinWidth(0).MinHeight(0).
						Children(func() {
							if item != nil {
								item(i)
							}
						})
				})
				if outerPad > 0 {
					gridEl.Padding(outerPad)
				}
				gridEl.Grow(1).FillWidth().MinWidth(0).MinHeight(0).Disabled(disabled)
				if o.Label != "" {
					gridEl.Label(o.Label)
				}
				if !disabled && gridEl.Focused() {
					recordFocusTrigger(c.Services(), &state.Handle)
				}

				selectedIdx := -1
				if state.Selected != nil {
					selectedIdx = *state.Selected
				}
				if !disabled && o.OnChanged != nil && gridEl.Changed() {
					o.OnChanged(selectedIdx)
				}
				if !disabled && o.OnSubmit != nil && gridEl.Submitted() {
					o.OnSubmit(selectedIdx)
				}
			})
	})

	return root
}

func buildGridViewRoot(c *ui.Context, th *Theme, o GridViewOptions) ui.Element {
	if o.Container || o.Hairline {
		scale := o.ShapeScale
		if scale == tokens.ShapeNone {
			scale = tokens.ShapeLarge
		}
		tonal := tokens.Level0
		if o.Container {
			tonal = tokens.Level1
		}
		surfOpt := SurfaceOptions{
			TonalElevation: tonal,
			DisableShadow:  true,
			Hairline:       o.Hairline,
			ShapeScale:     scale,
			Clip:           true,
		}
		if !o.Hairline {
			if hcW, hcCol := highContrastBorder(th); hcW > 0 {
				surfOpt.BorderWidth = hcW
				surfOpt.BorderColor = hcCol
			}
		}
		return Surface(c, surfOpt).DimDisabled(false).MinWidth(0).MinHeight(0)
	}
	return ui.Column(c).DimDisabled(false).MinWidth(0).MinHeight(0).Clip()
}

func buildGridViewUITheme(root ui.Element, origUI *ui.Theme, th *Theme, containerBg ui.Color, disabled bool) *ui.Theme {
	cs := th.Colors
	selectedBg := cs.SecondaryContainer
	if selectedBg.A == 0 {
		selectedBg = cs.PrimaryContainer
	}
	borderCol := cs.Outline
	if borderCol.A == 0 {
		borderCol = cs.OutlineVariant
	}
	focusCol := cs.Secondary
	if focusCol.A == 0 {
		focusCol = cs.Primary
	}

	t := *origUI
	t.Background = ui.Transparent
	t.Surface = containerBg
	t.SurfaceHover = cs.OnSurface.Alpha(float32(tokens.StateHoverOpacity)).Over(containerBg)
	t.SurfacePressed = selectedBg
	t.Border = borderCol
	t.Radius = th.Shapes.Radius(tokens.ShapeMedium)
	t.Spacing = float32(th.Density.SpacingUnit())
	if focusCol.A > 0 {
		t.Focus = focusCol
	}

	if disabled {
		disabledInk := cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		t.Text = disabledInk
		t.TextMuted = disabledInk
		t.Accent = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
		t.InactiveAccent = t.Accent
		t.AccentText = disabledInk
		t.SurfacePressed = t.Accent
		t.SurfaceHover = ui.Transparent
	} else {
		t.Text = cs.OnSurface
		t.TextMuted = cs.OnSurfaceVariant
		t.Accent = cs.Primary
		t.InactiveAccent = selectedBg
		t.AccentText = cs.OnPrimary
	}

	cached := ui.Local(root, gridViewThemeKey{}, func() ui.Theme { return ui.Theme{} })
	if *cached != t {
		*cached = t
	}
	return cached
}

func resolveGridViewState(root ui.Element, o GridViewOptions, disabled bool) *ui.GridState {
	ov := ui.Local(root, gridViewOverrideKey{}, func() gridViewStateOverrides { return gridViewStateOverrides{} })
	lead := ui.Local(root, gridViewLeadKey{}, func() int { return -1 })
	needCursor := o.Selected != nil || o.Selection != nil || o.OnChanged != nil || o.OnSubmit != nil

	if o.State != nil {
		s := o.State
		if ov.target != nil && ov.target != s {
			ov.restore()
		}
		ov.target = s

		if o.ItemKey != nil {
			if !ov.overrodeKey {
				ov.baseKey = s.Key
				ov.overrodeKey = true
			}
			s.Key = o.ItemKey
		} else if ov.overrodeKey {
			s.Key = ov.baseKey
			ov.baseKey = nil
			ov.overrodeKey = false
		}

		if o.Selection != nil {
			if !ov.overrodeSelection {
				ov.baseSelection = s.Selection
				ov.overrodeSelection = true
			}
			s.Selection = o.Selection
		} else if ov.overrodeSelection {
			s.Selection = ov.baseSelection
			ov.baseSelection = nil
			ov.overrodeSelection = false
		}

		callerCursor := s.Selected
		if ov.overrodeSelected {
			callerCursor = ov.baseSelected
		}
		cursor := o.Selected
		if cursor == nil && callerCursor == nil && (needCursor || s.Selection != nil) {
			cursor = lead
		}
		ov.baseSelected = nil
		ov.overrodeSelected = cursor != nil
		if ov.overrodeSelected {
			ov.baseSelected = callerCursor
			s.Selected = cursor
		} else {
			s.Selected = callerCursor
		}

		if o.ItemLabel != nil {
			if !ov.overrodeLabel {
				ov.baseLabel = s.Label
				ov.overrodeLabel = true
			}
			s.Label = o.ItemLabel
		} else if ov.overrodeLabel {
			s.Label = ov.baseLabel
			ov.baseLabel = nil
			ov.overrodeLabel = false
		}

		switch {
		case disabled:
			if !ov.overrodeReorder {
				ov.baseReorder = s.Reorder
				ov.overrodeReorder = true
			}
			s.Reorder = nil
		case o.Reorder != nil:
			if !ov.overrodeReorder {
				ov.baseReorder = s.Reorder
				ov.overrodeReorder = true
			}
			s.Reorder = o.Reorder
		case ov.overrodeReorder:
			s.Reorder = ov.baseReorder
			ov.baseReorder = nil
			ov.overrodeReorder = false
		}
		return s
	}

	if ov.target != nil {
		ov.restore()
	}
	s := ui.Local(root, gridViewStateKey{}, func() ui.GridState { return ui.GridState{} })
	s.Key = o.ItemKey
	s.Selection = o.Selection
	s.Label = o.ItemLabel
	if disabled {
		s.Reorder = nil
	} else {
		s.Reorder = o.Reorder
	}
	switch {
	case o.Selected != nil:
		s.Selected = o.Selected
	case needCursor:
		s.Selected = lead
	default:
		s.Selected = nil
	}
	return s
}
