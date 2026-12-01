package md3e

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// RouterViewOptions configures RouterView. Nil fields preserve the Router's
// own Transition and Animation values.
type RouterViewOptions struct {
	// Transition temporarily overrides r.Transition while this RouterView builds
	// and is restored before RouterView returns. Under ReduceMotion,
	// ui.TransitionNone is always used. MyGo may still finish a transition
	// that began before ReduceMotion was enabled.
	Transition *ui.Transition
	// Animation temporarily overrides r.Animation while this RouterView builds
	// and is restored before RouterView returns.
	Animation *ui.Animation
}

// HistoryOptions configures HistoryButtons.
type HistoryOptions struct {
	// Label names the history button group for assistive technology; "History"
	// when empty.
	Label string
}

// LinkOptions configures Link.
type LinkOptions struct {
	// Label overrides the accessible name exposed to assistive technology.
	Label string
}

var (
	activeRoutersMu sync.Mutex
	activeRouters   = make(map[*ui.Router]bool)
)

func enterRouterMount(r *ui.Router) func() {
	activeRoutersMu.Lock()
	if activeRouters[r] {
		activeRoutersMu.Unlock()
		panic("md3e: RouterView cannot mount the same *ui.Router concurrently")
	}
	activeRouters[r] = true
	activeRoutersMu.Unlock()
	return func() {
		activeRoutersMu.Lock()
		delete(activeRouters, r)
		activeRoutersMu.Unlock()
	}
}

// RouterView mounts r directly onto upstream r.View(c, page) without wrapping
// a second PageTransition, preserving upstream page state caching,
// TransitionMatch hero flights, nested Route.View layouts, and focus/title
// announcements.
//
// In browser builds (js/wasm), the first mounted Router claims window URL
// fragment history; multi-document desktop apps typically create one *ui.Router
// per document tab while keeping drafts, ScrollStates, and selection snapshots
// in the document model so state survives beyond the 10-page upstream view
// cache.
//
//	md3e.RouterView(c.Key(doc.ID), doc.Router, func(r *ui.Route) {
//		r.Title(doc.Title)
//		doc.Build(c, r)
//	}).Fill()
func RouterView(c *ui.Context, r *ui.Router, page func(*ui.Route), opts ...RouterViewOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: RouterView takes at most one RouterViewOptions")
	}
	if r == nil {
		panic("md3e: RouterView requires a non-nil *ui.Router")
	}
	var o RouterViewOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	if c == nil {
		return ui.Element{}
	}

	leave := enterRouterMount(r)
	defer leave()

	th := CurrentTheme(c)
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion

	origTransition := r.Transition
	origAnimation := r.Animation
	defer func() {
		r.Transition = origTransition
		r.Animation = origAnimation
	}()

	if reduce {
		r.Transition = ui.TransitionNone
	} else if o.Transition != nil {
		r.Transition = *o.Transition
	}
	if !reduce && o.Animation != nil {
		r.Animation = o.Animation
	}

	return r.View(c, page)
}

type (
	historyBackKey    struct{}
	historyForwardKey struct{}
)

// HistoryButtons builds paired Back and Forward navigation buttons backed by
// upstream ui.BackButton and ui.ForwardButton, retaining disabled edge states,
// RTL arrow mirroring, and the built-in 15-item right-click history menu.
//
//	md3e.HistoryButtons(c.Key("history"), doc.Router)
func HistoryButtons(c *ui.Context, r *ui.Router, opts ...HistoryOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: HistoryButtons takes at most one HistoryOptions")
	}
	if r == nil {
		panic("md3e: HistoryButtons requires a non-nil *ui.Router")
	}
	var o HistoryOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	size := float32(32)
	switch th.Density.Normalize() {
	case tokens.DensityCompact:
		size = 28
	case tokens.DensityComfortable:
		size = 36
	}
	radius := min(th.Shapes.Radius(tokens.ShapeSmall), size*0.5)
	hcW, hcCol := highContrastBorder(th)

	group := ui.Row(c).
		Gap(4).
		AlignItems(ui.Center).
		Shrink(0).
		Role(ui.RoleGroup).
		Label(labelOr(o.Label, "History"))

	styleHistoryBtn := func(btn ui.Element, enabled bool) {
		ink := cs.OnSurface
		if !enabled {
			ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		}
		btn.DimDisabled(false).
			FocusRing(false).
			Size(size, size).
			Padding(0).
			Radius(radius).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Background(ui.Transparent).
			Border(hcW, hcCol)
		attachRippleWithContext(c, th, btn, StateLayerOptions{
			Color:    ink,
			Radius:   radius,
			Disabled: !enabled,
		})
	}

	group.Children(func() {
		back := ui.BackButton(c.Key(historyBackKey{}), r)
		styleHistoryBtn(back, r.CanGoBack())
		fwd := ui.ForwardButton(c.Key(historyForwardKey{}), r)
		styleHistoryBtn(fwd, r.CanGoForward())
	})
	return group
}

// Link builds an MD3E-styled hyperlink backed by ui.Link. Inside a RouterView,
// app-relative or rooted paths without a URL scheme push onto the enclosing
// Router; full URLs delegate to the host URL opener.
//
//	md3e.Link(c, "Open item", "/items/42")
func Link(c *ui.Context, text, target string, opts ...LinkOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Link takes at most one LinkOptions")
	}
	var o LinkOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	el := ui.Link(c, text, target).TextColor(th.Colors.Primary)
	applyTypeStyleWithTheme(th, el, tokens.BodyMedium)
	if th.Contrast >= tokens.ContrastHigh {
		el.Underline()
	}
	if o.Label != "" {
		el.Label(o.Label)
	}
	return el
}
