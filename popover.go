package md3e

import (
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// PopoverPlacement pairs an anchor point on the trigger element with the
// connecting point on the Popover panel itself.
type PopoverPlacement struct {
	// At is the anchor point on the trigger element (for example
	// ui.AnchorBottomStart or ui.AnchorEnd).
	At ui.Anchor
	// Self is the point on the popover panel aligned with At (for example
	// ui.AnchorTopStart or ui.AnchorStart).
	Self ui.Anchor
}

// PopoverOptions configures Popover. The zero value opens an anchored L2
// popover below the trigger's start edge (AnchorBottomStart -> AnchorTopStart),
// flipping automatically when constrained against the viewport edge.
type PopoverOptions struct {
	// Label names the popover panel for assistive technology.
	Label string
	// Placement overrides the default AnchorBottomStart -> AnchorTopStart
	// attachment; Flip remains active along both axes.
	Placement *PopoverPlacement
	// MinWidth sets the minimum panel width in DIP, clamped to the available
	// viewport width inside edge margins.
	MinWidth float32
}

type popoverHostStateKey struct{}

type popoverState struct {
	children overlayChildTracker
	wasOpen  bool
	hadFocus bool
	opener   weak.Pointer[ui.Handle]
}

// Popover builds a Material Design 3 Expressive lightweight anchored overlay
// panel attached to trigger while *open is true, returning a fixed zero-size
// host element that consumes the caller's c.Key(...) for stable identity across
// open and closed passes.
//
// Popover bridges ui.PopoverBase with SurfaceContainerHigh elevation styling,
// Level2 shadows, dark-mode top specular reflection, high-contrast 1.5 DIP
// outline support, and L2 anchored choreography (180ms Curve O enter, 130ms
// Curve I exit, AttachedOrigin + Flip, zero frames under ReduceMotion).
//
// Pressing outside the panel (and trigger) or pressing Escape dismisses the
// popover without blocking pointer delivery to underlying controls. Nested
// overlays built inside body (such as Select or DropdownMenu) inherit parent
// overlay teardown and Escape layering (innermost closes first), and focus
// returns to the opener only when it remains present, enabled, and uncovered
// by a newer modal.
//
//	btn := md3e.Button(c.Key("filters-btn"), "Filters")
//	if btn.Clicked() {
//		app.filtersOpen = !app.filtersOpen
//	}
//	md3e.Popover(c.Key("filters-pop"), btn, &app.filtersOpen, func() {
//		app.buildFilterControls(c)
//	}, md3e.PopoverOptions{Label: "Filters", MinWidth: 260})
func Popover(c *ui.Context, trigger ui.Element, open *bool, body func(), opts ...PopoverOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Popover takes at most one PopoverOptions")
	}
	var o PopoverOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	host := ui.Box(c).Size(0, 0)
	if open == nil {
		return host
	}
	st := localPtr(host, popoverHostStateKey{}, func() *popoverState { return &popoverState{} })

	triggerUnavailable := !trigger.Valid() || trigger.IsDisabled()
	if inExitingOverlay(c) || triggerUnavailable {
		if *open {
			*open = false
		}
		st.children.clearAll()
		if st.wasOpen && st.hadFocus {
			restorePopoverFocus(c, &st.opener)
		}
		st.wasOpen = false
		st.hadFocus = false
		return host
	}

	registerChildOverlayOpen(c, open)

	if !*open {
		st.children.clearAll()
		if st.wasOpen {
			if st.hadFocus {
				restorePopoverFocus(c, &st.opener)
			}
			st.opener = weak.Pointer[ui.Handle]{}
			st.hadFocus = false
		}
		st.wasOpen = false
		trigger.Expanded(false)
		return host
	}

	if !st.wasOpen {
		st.opener = captureOverlayOpener(c)
		st.hadFocus = false
	}
	st.wasOpen = true
	trigger.Expanded(true)

	th := CurrentTheme(c)
	cs := th.Colors
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	winW, _ := c.Size()
	const edgeMargin float32 = 8
	maxAvailW := winW - 2*edgeMargin

	panelBg := SurfaceColorForElevation(th, tokens.Level3)
	panelRadius := th.Shapes.Radius(tokens.ShapeLarge)
	hcW, hcCol := highContrastBorder(th)
	rtl := c.Direction() == ui.RightToLeft

	var panelHadFocus bool
	panel := ui.PopoverBase(c.Key(overlayHostKey{host: st}), trigger, open, func(panel ui.Element) {
		panel.Column().
			Padding(12).
			Gap(8).
			Radius(panelRadius).
			Background(panelBg).
			TextColor(cs.OnSurface).
			AttachedOrigin().
			AttachEdgeMargin(edgeMargin).
			Transition(popoverTransitionForPlacement(o.Placement, rtl, reduce))

		if o.Placement != nil {
			panel.AttachTo(trigger, o.Placement.At, o.Placement.Self)
		}
		if o.Placement == nil || popoverUsesVerticalGap(o.Placement) {
			panel.Margin(4, 0, 4, 0)
		} else {
			panel.Margin(0, 4, 0, 4)
		}

		if isPositiveFiniteF32(maxAvailW) {
			panel.MaxWidth(maxAvailW)
		}
		if isPositiveFiniteF32(o.MinWidth) {
			minW := o.MinWidth
			if isPositiveFiniteF32(maxAvailW) && minW > maxAvailW {
				minW = maxAvailW
			}
			if minW > 0 {
				panel.MinWidth(minW)
			}
		}
		if o.Label != "" {
			panel.Label(o.Label)
		}
		if hcW > 0 && hcCol.A > 0 {
			panel.Border(hcW, hcCol)
		}
		attachTopSpecular(panel, th, tokens.Level2, [4]float32{panelRadius, panelRadius, panelRadius, panelRadius})
		ApplyElevationShadows(th, panel, tokens.Level2)

		withOverlayOwner(c, &st.children, false, func() {
			if body != nil {
				body()
			}
		})
		panelHadFocus = panel.FocusWithin()
	})

	if !*open {
		st.children.clearAll()
		trigger.Expanded(false)
		if st.hadFocus {
			restorePopoverFocus(c, &st.opener)
		}
		st.opener = weak.Pointer[ui.Handle]{}
		st.wasOpen = false
		st.hadFocus = false
	} else if panel.Valid() {
		st.hadFocus = panelHadFocus
	}

	return host
}

func restorePopoverFocus(c *ui.Context, opener *weak.Pointer[ui.Handle]) {
	if opener == nil {
		return
	}
	h := opener.Value()
	*opener = weak.Pointer[ui.Handle]{}
	if h == nil || c == nil {
		return
	}
	if el := c.Resolve(*h); el.Valid() && !el.IsDisabled() {
		h.Focus(c)
	}
}

func popoverUsesVerticalGap(pl *PopoverPlacement) bool {
	if pl == nil {
		return true
	}
	at := pl.At
	self := pl.Self
	isTop := func(a ui.Anchor) bool {
		return a == ui.AnchorTopLeft || a == ui.AnchorTop || a == ui.AnchorTopRight || a == ui.AnchorTopStart || a == ui.AnchorTopEnd
	}
	isBottom := func(a ui.Anchor) bool {
		return a == ui.AnchorBottomLeft || a == ui.AnchorBottom || a == ui.AnchorBottomRight || a == ui.AnchorBottomStart || a == ui.AnchorBottomEnd
	}
	return (isBottom(at) && isTop(self)) || (isTop(at) && isBottom(self))
}

func popoverTransitionForPlacement(pl *PopoverPlacement, rtl, reduce bool) ui.ElementTransition {
	if reduce {
		return instantElementTransition()
	}
	if pl == nil {
		return anchoredTransition(anchoredEnterDur, anchoredExitDur, false)
	}
	isTop := func(a ui.Anchor) bool {
		return a == ui.AnchorTopLeft || a == ui.AnchorTop || a == ui.AnchorTopRight || a == ui.AnchorTopStart || a == ui.AnchorTopEnd
	}
	isBottom := func(a ui.Anchor) bool {
		return a == ui.AnchorBottomLeft || a == ui.AnchorBottom || a == ui.AnchorBottomRight || a == ui.AnchorBottomStart || a == ui.AnchorBottomEnd
	}
	if isTop(pl.At) && isBottom(pl.Self) {
		return anchoredAboveTransition(anchoredEnterDur, anchoredExitDur, false)
	}
	if isBottom(pl.At) && isTop(pl.Self) {
		return anchoredTransition(anchoredEnterDur, anchoredExitDur, false)
	}

	isStart := func(a ui.Anchor) bool {
		return a == ui.AnchorTopStart || a == ui.AnchorStart || a == ui.AnchorBottomStart
	}
	isEnd := func(a ui.Anchor) bool {
		return a == ui.AnchorTopEnd || a == ui.AnchorEnd || a == ui.AnchorBottomEnd
	}
	isLeft := func(a ui.Anchor) bool {
		return a == ui.AnchorTopLeft || a == ui.AnchorLeft || a == ui.AnchorBottomLeft
	}
	isRight := func(a ui.Anchor) bool {
		return a == ui.AnchorTopRight || a == ui.AnchorRight || a == ui.AnchorBottomRight
	}

	var enterX, exitX float32
	switch {
	case (isEnd(pl.At) && isStart(pl.Self)) || (isRight(pl.At) && isLeft(pl.Self)):
		enterX, exitX = -6, -3
		if rtl && isEnd(pl.At) {
			enterX, exitX = 6, 3
		}
	case (isStart(pl.At) && isEnd(pl.Self)) || (isLeft(pl.At) && isRight(pl.Self)):
		enterX, exitX = 6, 3
		if rtl && isStart(pl.At) {
			enterX, exitX = -6, -3
		}
	default:
		return anchoredTransition(anchoredEnterDur, anchoredExitDur, false)
	}

	return ui.ElementTransition{
		Duration:     anchoredEnterDur,
		Ease:         easeCurveO,
		ExitDuration: anchoredExitDur,
		ExitEase:     easeCurveI,
		Enter:        &ui.Motion{Opacity: 0, Scale: 0.95, X: enterX, Flip: true},
		Exit:         &ui.Motion{Opacity: 0, Scale: 0.97, X: exitX, Flip: true},
	}
}
