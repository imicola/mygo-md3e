package md3e

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

// DisclosureOptions configures Collapsible.
type DisclosureOptions struct {
	Disabled  bool
	OnChanged func(bool)
}

// AccordionSection describes one collapsible section in Accordion.
type AccordionSection struct {
	ID       string
	Title    string
	Open     *bool
	Disabled bool
	Body     func()
}

// AccordionOptions configures Accordion.
type AccordionOptions struct {
	Label      string
	SingleOpen bool
}

type (
	disclosureStateKey        struct{}
	disclosureTriggerKey      struct{}
	disclosureChevronKey      struct{}
	accordionStateKey         struct{}
	accordionSectionKey       struct{ key string }
	accordionFallbackPanelKey struct{ key any }
)

type disclosureState struct {
	panelHandle ui.Handle
	initialized bool
	wasOpen     bool
}

type accordionState struct {
	initialized     bool
	prevOpen        []bool
	fallbackOpens   []bool
	sectionStates   []disclosureState
	handles         []ui.Handle
	disabled        []bool
	pendingFocusIdx int
}

// Collapsible builds a Material Design 3 Expressive disclosure section with an
// accessible trigger (RoleDisclosure) and collapsible body content bound to *open.
//
// In standard motion it wraps ui.CollapsibleBase so expand/collapse height and
// chevron rotation share a single 200ms Progress() channel. When theme-level
// ReduceMotion is enabled without system ReduceMotion, it switches cleanly to a
// static RoleDisclosure button and conditional panel so zero animation frames are
// queued. On collapse, keyboard focus inside the panel evacuates cleanly to the
// trigger, and collapsing panels are marked AccessHidden(true) and IgnoreInput(true).
//
//	md3e.Collapsible(c.Key("advanced"), "Advanced options", &app.advOpen, func() {
//		ui.Text(c, "Custom DNS and timeout settings")
//	})
func Collapsible(c *ui.Context, label string, open *bool, body func(), opts ...DisclosureOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Collapsible takes at most one DisclosureOptions")
	}
	if open == nil {
		panic("md3e: Collapsible requires a non-nil *bool")
	}
	var o DisclosureOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	rtl := c.Direction() == ui.RightToLeft
	themeOnlyReduce := th.ReduceMotion && !c.Preferences().ReduceMotion

	root := ui.Column(c).FillWidth()
	st := localPtr(root, disclosureStateKey{}, func() *disclosureState {
		return &disclosureState{}
	})
	if !st.initialized {
		st.initialized = true
		st.wasOpen = *open
	}

	var toggled bool
	root.Children(func() {
		if themeOnlyReduce {
			toggled, _ = renderStaticDisclosureItem(c, th, cs, rtl, disclosureTriggerKey{}, label, open, body, o.Disabled, st)
			return
		}

		beforeOpen := *open
		c.Key(disclosureTriggerKey{})
		cp := ui.CollapsibleBase(c, open)
		toggled = renderBaseDisclosureItem(c, th, cs, rtl, cp, label, open, beforeOpen, body, o.Disabled, st)
	})

	if !o.Disabled && toggled && o.OnChanged != nil {
		o.OnChanged(*open)
	}
	st.wasOpen = *open
	return root
}

// Accordion builds a vertical stack of collapsible sections with Up/Down/Home/End
// header navigation (skipping disabled sections) and optional SingleOpen exclusivity.
//
// With SingleOpen enabled, both initial/external multi-true conflicts (clamped
// first-wins) and opening a single new section cleanly collapse sibling sections.
//
//	md3e.Accordion(c.Key("prefs"), []md3e.AccordionSection{
//		{ID: "net", Title: "Network", Open: &app.netOpen, Body: renderNetwork},
//		{ID: "tls", Title: "TLS", Open: &app.tlsOpen, Body: renderTLS},
//	}, md3e.AccordionOptions{Label: "Preferences", SingleOpen: true})
func Accordion(c *ui.Context, sections []AccordionSection, opts ...AccordionOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Accordion takes at most one AccordionOptions")
	}
	var o AccordionOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	rtl := c.Direction() == ui.RightToLeft
	themeOnlyReduce := th.ReduceMotion && !c.Preferences().ReduceMotion
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion

	hcW, hcCol := highContrastBorder(th)
	borderCol := cs.OutlineVariant
	if borderCol.A == 0 {
		borderCol = cs.Outline
	}
	if hcW > 0 && hcCol.A > 0 {
		borderCol = hcCol
	}

	n := len(sections)
	openPtrs := make([]*bool, n)

	var (
		root ui.Element
		acc  ui.AccordionParts
		useBase = !themeOnlyReduce
	)
	if useBase {
		acc = ui.AccordionBase(c)
		root = acc.Root
	} else {
		root = ui.Column(c)
	}

	root.FillWidth().
		Radius(th.Shapes.Radius(tokens.ShapeMedium)).
		Background(SurfaceColorForElevation(th, tokens.Level1))
	if hcW > 0 {
		root.Border(hcW, borderCol)
	} else {
		root.Border(1, borderCol)
	}
	if o.Label != "" {
		root.Role(ui.RoleGroup).Label(o.Label)
	}

	st := localPtr(root, accordionStateKey{}, func() *accordionState {
		return &accordionState{pendingFocusIdx: -1}
	})
	if len(st.fallbackOpens) < n {
		st.fallbackOpens = append(st.fallbackOpens, make([]bool, n-len(st.fallbackOpens))...)
	}
	if len(st.sectionStates) < n {
		st.sectionStates = append(st.sectionStates, make([]disclosureState, n-len(st.sectionStates))...)
	}
	if len(st.handles) != n {
		st.handles = make([]ui.Handle, n)
	}
	if len(st.disabled) != n {
		st.disabled = make([]bool, n)
	}

	for i := range sections {
		if sections[i].Open != nil {
			openPtrs[i] = sections[i].Open
		} else {
			openPtrs[i] = &st.fallbackOpens[i]
		}
		if !st.sectionStates[i].initialized {
			st.sectionStates[i].initialized = true
			st.sectionStates[i].wasOpen = *openPtrs[i]
		}
		st.disabled[i] = sections[i].Disabled
	}

	// Pre-build SingleOpen reconciliation:
	// - Initial frame or multiple simultaneous external false->true flips: first-wins clamp.
	// - Single external opening edge while another was already open: newly opened wins.
	if o.SingleOpen && n > 1 {
		reconcileAccordionSingleOpen(openPtrs, st.prevOpen, st.initialized)
	}

	if useBase {
		root.Children(func() {
			openedIdx := -1
			for i := range sections {
				s := sections[i]
				op := openPtrs[i]
				was := *op
				if i > 0 {
					Divider(c, DividerOptions{})
				}
				beforeOpen := *op
				c.Key(accordionSectionKey{key: sectionStableKey(s, i)})
				item := acc.Item(op)
				toggled := renderBaseDisclosureItem(c, th, cs, rtl, item, s.Title, op, beforeOpen, s.Body, s.Disabled, &st.sectionStates[i])
				item.Trigger.Bind(&st.handles[i])
				if !s.Disabled && toggled && !was && *op {
					openedIdx = i
				}
			}
			if o.SingleOpen && openedIdx >= 0 {
				closedAny := false
				for j := range openPtrs {
					if j != openedIdx && *openPtrs[j] {
						*openPtrs[j] = false
						closedAny = true
					}
				}
				if closedAny {
					c.Services().Invalidate()
				}
			}
		})
	} else {
		_ = reduce
		svc := c.Services()
		root.Children(func() {
			openedIdx := -1
			for i := range sections {
				s := sections[i]
				op := openPtrs[i]
				was := *op
				if i > 0 {
					Divider(c, DividerOptions{})
				}
				toggled, trig := renderStaticDisclosureItem(c, th, cs, rtl, accordionSectionKey{key: sectionStableKey(s, i)}, s.Title, op, s.Body, s.Disabled, &st.sectionStates[i], &st.handles[i])
				idx := i
				trig.HandleInput(func(ev ui.InputEvent) bool {
					if ev.Kind != ui.InputKeyDown || len(st.disabled) == 0 {
						return false
					}
					next := -1
					switch ev.Key {
					case ui.KeyDown:
						next = nextEnabledAccordionIndex(st.disabled, idx, 1)
					case ui.KeyUp:
						next = nextEnabledAccordionIndex(st.disabled, idx, -1)
					case ui.KeyHome:
						next = firstEnabledAccordionIndex(st.disabled)
					case ui.KeyEnd:
						next = lastEnabledAccordionIndex(st.disabled)
					}
					if next >= 0 && next < len(st.disabled) {
						st.pendingFocusIdx = next
						svc.Invalidate()
						return true
					}
					return false
				})
				if !s.Disabled && toggled {
					trig.Focus(ui.FocusOptions{PreventScroll: true})
				}
				if !s.Disabled && st.pendingFocusIdx == i {
					trig.Focus(ui.FocusOptions{PreventScroll: true})
					st.pendingFocusIdx = -1
				}
				if !s.Disabled && toggled && !was && *op {
					openedIdx = i
				}
			}
			if o.SingleOpen && openedIdx >= 0 {
				for j := range openPtrs {
					if j != openedIdx {
						*openPtrs[j] = false
					}
				}
				c.Services().Invalidate()
			}
		})
	}

	nextPrev := make([]bool, n)
	for i := range sections {
		nextPrev[i] = *openPtrs[i]
		st.sectionStates[i].wasOpen = *openPtrs[i]
	}
	st.prevOpen = slices.Clone(nextPrev)
	st.initialized = true
	return root
}

func renderBaseDisclosureItem(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	rtl bool,
	cp ui.CollapsibleParts,
	label string,
	open *bool,
	beforeOpen bool,
	body func(),
	disabled bool,
	st *disclosureState,
) bool {
	progress := clampF32(cp.Progress(), 0, 1)
	trig := cp.Trigger
	if disabled && *open != beforeOpen {
		*open = beforeOpen
	}
	styleDisclosureTrigger(c, th, cs, rtl, trig, label, *open, progress, disabled)

	toggled := !disabled && trig.Changed()

	closing := !*open
	panel := cp.Panel(func() {
		if body == nil {
			return
		}
		wrap := ui.Column(c).FillWidth().Padding(4, 16, 12, 16)
		wrap.Children(body)
	})
	if panel.Valid() {
		panel.Label(label).Bind(&st.panelHandle)
		trig.Controls(panel)
		if closing {
			panel.AccessHidden(true).IgnoreInput(true)
		}
	}

	if st.wasOpen && !*open && !disabled && st.panelHandle.FocusWithin(c) {
		trig.Focus(ui.FocusOptions{PreventScroll: true})
	}
	return toggled
}

func renderStaticDisclosureItem(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	rtl bool,
	key any,
	label string,
	open *bool,
	body func(),
	disabled bool,
	st *disclosureState,
	bindHandle ...*ui.Handle,
) (bool, ui.Element) {
	var toggled bool
	trig := ui.ButtonBase(c.Key(key)).Role(ui.RoleDisclosure)
	if len(bindHandle) > 0 && bindHandle[0] != nil {
		trig.Bind(bindHandle[0])
	}
	if trig.Clicked() && !disabled {
		*open = !*open
		toggled = true
	}

	progress := float32(0)
	if *open {
		progress = 1
	}
	styleDisclosureTrigger(c, th, cs, rtl, trig, label, *open, progress, disabled)

	if st.wasOpen && !*open && !disabled && st.panelHandle.FocusWithin(c) {
		trig.Focus(ui.FocusOptions{PreventScroll: true})
	}

	if *open {
		panel := ui.Column(c.Key(accordionFallbackPanelKey{key: key})).
			Label(label).
			FillWidth().
			Padding(4, 16, 12, 16)
		panel.Bind(&st.panelHandle)
		if body != nil {
			panel.Children(body)
		}
		if !*open {
			// Body collapsed itself during build: evacuate focus and hide immediately.
			if !disabled && st.panelHandle.FocusWithin(c) {
				trig.Focus(ui.FocusOptions{PreventScroll: true})
			}
			panel.Hidden(true).AccessHidden(true).IgnoreInput(true)
			c.Services().Invalidate()
		} else {
			trig.Controls(panel)
		}
	}
	return toggled, trig
}

func styleDisclosureTrigger(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	rtl bool,
	trig ui.Element,
	label string,
	expanded bool,
	progress float32,
	disabled bool,
) {
	dm := textFieldMetricsForDensity(th.Density)
	scaleUp := max(float32(1), th.EffectiveTextScale())
	headerH := float32(48) * scaleUp
	if dm.height < 40 {
		headerH = dm.height * scaleUp
	}

	ink := cs.OnSurface
	subInk := cs.OnSurfaceVariant
	if subInk.A == 0 {
		subInk = ink.Alpha(0.75)
	}
	if expanded && !disabled {
		subInk = cs.Primary
	}
	if disabled {
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		subInk = ink
	}

	itemRadius := th.Shapes.Radius(tokens.ShapeSmall)
	trig.DimDisabled(false).
		Disabled(disabled).
		FocusRing(false).
		Expanded(expanded).
		Label(label).
		FillWidth().
		MinHeight(headerH).
		PaddingStart(12).
		PaddingEnd(16).
		Gap(10).
		AlignItems(ui.Center).
		Radius(itemRadius)

	attachRippleWithContext(c, th, trig, StateLayerOptions{
		Color:     ink,
		Radius:    itemRadius,
		Disabled:  disabled,
		FocusRing: FocusRingAuto,
	})

	trig.Children(func() {
		ui.Box(c.Key(disclosureChevronKey{})).Size(18, 18).Shrink(0).Center().Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			// Point right (-90 deg) in LTR or left (+90 deg) in RTL when collapsed;
			// smoothly rotate into downward chevron (0 deg) as single Progress reaches 1.
			deg := -90 * (1 - progress)
			if rtl {
				deg = 90 * (1 - progress)
			}
			if absF32(deg) < 0.05 {
				mdicon.ChevronDown.Draw(p, r, subInk)
				return
			}
			p.Transform(ui.Rotation(deg), r.X+r.W/2, r.Y+r.H/2, func() {
				mdicon.ChevronDown.Draw(p, r, subInk)
			})
		})

		txt := ui.Text(c, label).Grow(1).MinWidth(0)
		applyTypeStyleWithTheme(th, txt, tokens.TitleSmall, expanded)
		txt.TextColor(ink)
	})
}

func sectionStableKey(s AccordionSection, idx int) string {
	if s.ID != "" {
		return s.ID
	}
	return s.Title + "#" + itoaSmall(idx)
}

func itoaSmall(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func reconcileAccordionSingleOpen(openPtrs []*bool, prevOpen []bool, initialized bool) {
	openCount := 0
	firstOpen := -1
	edgeCount := 0
	openedEdge := -1
	for i := range openPtrs {
		if !*openPtrs[i] {
			continue
		}
		openCount++
		if firstOpen < 0 {
			firstOpen = i
		}
		if initialized && i < len(prevOpen) && !prevOpen[i] {
			edgeCount++
			if openedEdge < 0 {
				openedEdge = i
			}
		}
	}
	if openCount <= 1 {
		return
	}
	winner := firstOpen
	if edgeCount == 1 && openedEdge >= 0 {
		winner = openedEdge
	}
	for i := range openPtrs {
		if i != winner {
			*openPtrs[i] = false
		}
	}
}

func nextEnabledAccordionIndex(disabled []bool, cur, delta int) int {
	n := len(disabled)
	if n == 0 {
		return -1
	}
	for step := 1; step <= n; step++ {
		idx := ((cur+delta*step)%n + n) % n
		if !disabled[idx] {
			return idx
		}
	}
	return -1
}

func firstEnabledAccordionIndex(disabled []bool) int {
	for i, d := range disabled {
		if !d {
			return i
		}
	}
	return -1
}

func lastEnabledAccordionIndex(disabled []bool) int {
	for i := len(disabled) - 1; i >= 0; i-- {
		if !disabled[i] {
			return i
		}
	}
	return -1
}
