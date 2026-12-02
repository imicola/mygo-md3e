package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// NavigationRailIndicatorStyle selects the active destination indicator style
// rendered by NavigationRail.
type NavigationRailIndicatorStyle int

const (
	// NavigationRailIndicatorPill renders the default MD3E SecondaryContainer
	// capsule that slides vertically between destinations.
	NavigationRailIndicatorPill NavigationRailIndicatorStyle = iota
	// NavigationRailIndicatorPillWithBar pairs an in-place fading
	// SecondaryContainer capsule (FastEffects) with a desktop-style leading
	// Primary accent bar (on the left in LTR, right in RTL) whose vertical
	// span is driven directly by the Expressive elastic worm indicator.
	NavigationRailIndicatorPillWithBar
)

// NavigationRailOptions configures a NavigationRail. The zero value is an
// enabled, collapsed rail whose destinations align to the top.
type NavigationRailOptions struct {
	// Selected points to the selected destination, -1 for none. The rail
	// writes clicks and keyboard activation into it as it builds.
	Selected *int
	// Changed runs after a click or key chooses a destination.
	Changed func(i int)
	// Expanded lets the caller own the collapse state; nil keeps it in the
	// rail's own local state.
	Expanded *bool
	// ExpandedWidth overrides the expanded rail width in DIP. Values <= 0 or
	// non-finite fall back to the active theme Density default (256 Comfortable,
	// 192 Desktop, 180 Compact); positive values below the collapsed width (80)
	// are clamped to 80 so collapse/expand transitions stay aligned.
	ExpandedWidth float32
	// IndicatorStyle selects the active indicator appearance: the default MD3E
	// sliding capsule (NavigationRailIndicatorPill) or a desktop capsule paired
	// with a leading accent bar (NavigationRailIndicatorPillWithBar).
	IndicatorStyle NavigationRailIndicatorStyle
	// Header builds the optional block above the destinations, as a FAB.
	Header func() ui.Element
	// Align places the destinations at the Start, Center or End of the rail.
	Align ui.Align
	// Label names the rail for assistive technology; "Navigation" when empty.
	Label string
	// Disabled disables every destination.
	Disabled bool
	// IconOnlyWidth enables a compact icon-only collapsed rail when > 0
	// (clamped to 56..64 DIP), hiding short text labels and showing an
	// automatic PlainTooltip on collapsed destinations. Zero keeps the 80 DIP
	// collapsed rail with short labels below icons.
	IconOnlyWidth float32
	// Footer builds an optional bottom-pinned slot below the destinations.
	Footer func()
	// ShowToggle renders an accessible collapse/expand toggle button at the top
	// of the rail that updates Expanded (or local state when Expanded is nil).
	ShowToggle bool
	// IndicatorMotion optionally overrides the leading/trailing springs of the
	// elastic indicator. Zero value inherits Theme.IndicatorMotion (default
	// motion.DefaultSpatial leading + motion.SlowSpatial trailing).
	IndicatorMotion ElasticIndicatorMotion
}

// NavigationRail metrics in DIP.
const (
	navRailCollapsedWidth   = 80
	navRailIconOnlyMinWidth = 56
	navRailIconOnlyMaxWidth = 64
	navRailIconOnlyPadX     = 8
	navRailIconOnlyItemH    = 44
	navRailExpandedWidth    = 256
	navRailItemHeight       = 56
	navRailIndicatorHigh    = 32
	navRailIconSize         = 24
	navRailPaddingX         = 12
	navRailAccentBarWidth   = 3
	navRailAccentBarInset   = 4
	// navRailCollapsedItemW is a destination's width in the collapsed 80 DIP rail.
	navRailCollapsedItemW = navRailCollapsedWidth - 2*navRailPaddingX
	// navRailIconTop is the icon's leading slot offset in the collapsed 80 DIP rail;
	// the expanded pill centers it.
	navRailIconTop = 4
	// navRailLabelTop is the short label's top in the collapsed 80 DIP rail.
	navRailLabelTop = 38
)

type (
	navRailScrollKey   struct{}
	navRailListKey     struct{}
	navRailIndStateKey struct{}
	navRailToggleKey   struct{}
	navRailFooterKey   struct{}
	navRailItemKey     struct{ i int }
)

type navRailIndicatorState struct {
	set              bool
	hasSel           bool
	lastShowBar      bool
	elastic          elasticIndicatorState
	alpha            float32
	builtRelY        float32
	builtItemH       float32
	paintedListY     float32
	paintedListValid bool
}

// NavigationRail builds a Material Design 3 Expressive navigation rail: a
// vertical strip of destinations along the start edge of a window. Collapsed,
// it is 80 DIP wide and stacks each icon over its short label; expanded, it
// grows to the Density default (256/192/180 DIP) or ExpandedWidth with the icon
// and label in a row on a SecondaryContainer pill. In the default
// NavigationRailIndicatorPill style, the pill's leading edge advances with
// DefaultSpatial while the trailing edge follows with SlowSpatial (configurable
// via IndicatorMotion or Theme.IndicatorMotion) for an Expressive elastic worm
// transition; in NavigationRailIndicatorPillWithBar, each destination capsule
// cross-fades in place (FastEffects) while the leading Primary accent bar
// stretches elastically across destinations. The rail width springs between
// collapsed and expanded with the Default Spatial spring, and reduced motion
// settles both at once with zero pending frames.
//
// An optional Header slot holds a FAB, and the arrows move the focus among the
// destinations, Enter or Space choosing:
//
//	md3e.NavigationRail(c, []md3e.NavigationDestination{
//		{Label: "Home", Icon: homeIcon},
//		{Label: "Mail", Icon: mailIcon, Badge: "3"},
//	}, md3e.NavigationRailOptions{Selected: &app.tab, Expanded: &app.railExpanded})
func NavigationRail(c *ui.Context, destinations []NavigationDestination, opts ...NavigationRailOptions) ui.Element {
	root, _ := buildNavigationRail(c, destinations, opts...)
	return root
}

func buildNavigationRail(c *ui.Context, destinations []NavigationDestination, opts ...NavigationRailOptions) (ui.Element, float32) {
	if len(opts) > 1 {
		panic("md3e: NavigationRail takes at most one NavigationRailOptions")
	}
	var o NavigationRailOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	th := CurrentTheme(c)
	cs := th.Colors
	label := o.Label
	if label == "" {
		label = "Navigation"
	}

	railBg := SurfaceColorForElevation(th, tokens.Level1)
	if inShellVibrancy(c) {
		railBg = ui.Transparent
	}
	root := ui.Column(c).
		DimDisabled(false).
		FillHeight().
		Clip().
		Background(railBg).
		Role(ui.RoleNavigation).
		FocusGroup(ui.Vertical).
		Label(label)
	if hcW, hcCol := highContrastBorder(th); hcW > 0 {
		if c.Direction() == ui.RightToLeft {
			root.Border(hcW, hcCol).BorderWidth(0, 0, 0, hcW)
		} else {
			root.Border(hcW, hcCol).BorderWidth(0, hcW, 0, 0)
		}
	}
	root.Disabled(o.Disabled)
	expanded := o.Expanded
	if expanded == nil {
		expanded = localBool(root, animChan1)
	}
	expandTarget := float32(0)
	if *expanded {
		expandTarget = 1
	}
	// One spring drives both the rail's width and every destination's pill,
	// icon and label, so the mid-transition frames stay aligned rather than
	// switching layouts on the boolean.
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft
	iconOnly := isPositiveFiniteF32(o.IconOnlyWidth)
	collapsedW := float32(navRailCollapsedWidth)
	padX := float32(navRailPaddingX)
	collapsedItemW := float32(navRailCollapsedItemW)
	collapsedPillH := float32(navRailIndicatorHigh)
	collapsedIconTop := float32(navRailIconTop)
	baseItemH := float32(navRailItemHeight)
	if iconOnly {
		collapsedW = clampF32(o.IconOnlyWidth, navRailIconOnlyMinWidth, navRailIconOnlyMaxWidth)
		padX = navRailIconOnlyPadX
		collapsedItemW = collapsedW - 2*padX
		collapsedPillH = 36
		baseItemH = navRailIconOnlyItemH
		collapsedIconTop = (baseItemH - float32(navRailIndicatorHigh)) * 0.5
	}
	expandedW := resolveNavRailExpandedWidthFor(o.ExpandedWidth, th.Density, collapsedW)
	availW, _ := c.Size()
	maxRailW := expandedW
	if availW > 0 {
		maxRailW = min(maxRailW, max(availW, collapsedW))
	}
	expand := animateValue(root, animChan0, expandTarget, th.Animation(motion.DefaultSpatial), reduce)
	rawW := collapsedW + (maxRailW-collapsedW)*expand
	upperBound := maxRailW * 1.02
	if availW > 0 {
		upperBound = min(upperBound, availW)
	}
	railW := clampF32(rawW, collapsedW, max(upperBound, collapsedW))
	root.Width(railW)
	reportShellNavWidth(c, railW)
	itemW := max(0, railW-2*padX)
	itemH := baseItemH + (float32(navRailItemHeight)-baseItemH)*clampF32(expand, 0, 1)
	itemGap := navRailItemGap(th.Density)
	cfg := navRailLayoutCfg{
		iconOnly:         iconOnly,
		collapsedItemW:   collapsedItemW,
		collapsedPillH:   collapsedPillH,
		collapsedIconTop: collapsedIconTop,
		itemH:            itemH,
	}

	showBar := o.IndicatorStyle == NavigationRailIndicatorPillWithBar
	var listCol ui.Element
	var stackItemEls [12]ui.Element
	var stackPillCols [12]ui.Color
	var itemEls []ui.Element
	var itemPillCols []ui.Color
	if len(destinations) <= len(stackItemEls) {
		itemEls = stackItemEls[:len(destinations)]
		itemPillCols = stackPillCols[:len(destinations)]
	} else {
		itemEls = make([]ui.Element, len(destinations))
		itemPillCols = make([]ui.Color, len(destinations))
	}

	root.Children(func() {
		if o.ShowToggle {
			navRailToggleButton(c, th, cs, expanded, padX, collapsedItemW, o.Disabled || root.IsDisabled())
		}
		if o.Header != nil {
			ui.Box(c).FillWidth().Padding(12).Children(func() {
				o.Header()
			})
		}
		// The destinations scroll when the rail is shorter than its list, as
		// in a short window or a phone's landscape rail; at full height the
		// scroll takes the list's own height and Align still places it.
		ui.Column(c).Grow(1).FillWidth().Justify(o.Align).Children(func() {
			ui.Scroll(c.Key(navRailScrollKey{})).FillWidth().Children(func() {
				listCol = ui.Column(c.Key(navRailListKey{})).FillWidth().PaddingX(padX).Gap(itemGap)
				listCol.Children(func() {
					for i := range destinations {
						itemEls[i], itemPillCols[i] = navRailDestination(c, th, cs, &destinations[i], i, o, expand, itemW, cfg, showBar)
					}
				})
			})
		})
		if o.Footer != nil {
			ui.Column(c.Key(navRailFooterKey{})).
				FillWidth().
				Shrink(0).
				PaddingX(padX).
				PaddingY(10).
				Children(o.Footer)
		}
	})

	if !listCol.Valid() {
		return root, railW
	}

	selIdx := -1
	if o.Selected != nil && *o.Selected >= 0 && *o.Selected < len(destinations) {
		selIdx = *o.Selected
	}
	ind := localPtr(listCol, navRailIndStateKey{}, func() *navRailIndicatorState {
		return &navRailIndicatorState{}
	})
	ind.paintedListValid = false

	expandT := clampF32(expand, 0, 1)
	srv := c.Services()
	if selIdx >= 0 {
		selEl := itemEls[selIdx]
		listBox := listCol.LayoutBounds()
		itemBox := selEl.LayoutBounds()
		targetY := float32(selIdx) * (itemH + itemGap)
		targetH := itemH
		if listBox.H > 0 && itemBox.H > 0 {
			targetY = itemBox.Y - listBox.Y
			targetH = itemBox.H
		}
		ind.builtRelY = targetY
		ind.builtItemH = targetH

		listW := railW
		if listBox.W > 0 {
			listW = listBox.W
		}
		targetCell := ui.Rect{
			X: padX,
			Y: targetY,
			W: max(0, listW-2*padX),
			H: targetH,
		}
		targetPill, _ := navRailPillRect(targetCell, expandT, 0, rtl, cfg)
		indLoTarget, indHiTarget := targetPill.Y, targetPill.Y+targetPill.H
		if showBar {
			indLoTarget, indHiTarget = accentBarTargetSpan(indLoTarget, indHiTarget)
		}

		if !ind.set || !ind.hasSel {
			// First frame or appearing from deselected (-1): snap coordinates
			// immediately so the indicator never flies in from y = 0.
			ind.elastic.jump(listCol, animChan0, animChan1, indLoTarget, indHiTarget)
			if !ind.set {
				ind.alpha = listCol.Jump(animChan2, 1)
			} else {
				ind.alpha = animateValue(listCol, animChan2, 1, th.Animation(motion.FastEffects), reduce)
			}
			ind.set = true
			ind.hasSel = true
		} else if ind.lastShowBar != showBar {
			ind.elastic.jump(listCol, animChan0, animChan1, indLoTarget, indHiTarget)
			ind.alpha = animateValue(listCol, animChan2, 1, th.Animation(motion.FastEffects), reduce)
		} else {
			ind.elastic.step(listCol, th, o.IndicatorMotion, animChan0, animChan1, indLoTarget, indHiTarget, reduce)
			ind.alpha = animateValue(listCol, animChan2, 1, th.Animation(motion.FastEffects), reduce)
		}
	} else {
		if !ind.set {
			ind.alpha = listCol.Jump(animChan2, 0)
			ind.set = true
			ind.hasSel = false
		} else {
			ind.hasSel = false
			ind.elastic.hasTarget = false
			ind.alpha = animateValue(listCol, animChan2, 0, th.Animation(motion.FastEffects), reduce)
		}
	}
	ind.lastShowBar = showBar

	// Attach per-item Draw callbacks in one pass so with-bar mode fades each
	// destination's SecondaryContainer capsule in place without clobbering the
	// layout-sync check on the selected item.
	for i, el := range itemEls {
		if !el.Valid() {
			continue
		}
		isSel := i == selIdx
		pillCol := itemPillCols[i]
		if !isSel && pillCol.A == 0 {
			continue
		}
		el.Draw(func(p *ui.Painter, tr ui.Rect) {
			if pillCol.A > 0 && tr.W > 0 && tr.H > 0 {
				box, radius := navRailPillRect(tr, expandT, 0, rtl, cfg)
				if box.W > 0 && box.H > 0 {
					p.FillRadii(box, [4]float32{radius, radius, radius, radius}, pillCol)
				}
			}
			if isSel && el.Valid() && ind.paintedListValid && tr.W > 0 && tr.H > 0 {
				if absF32((tr.Y-ind.paintedListY)-ind.builtRelY) > 0.5 ||
					absF32(tr.H-ind.builtItemH) > 0.5 {
					srv.Invalidate()
				}
			}
		})
	}

	indTop, indBottom := ind.elastic.span()
	indAlpha := clampF32(ind.alpha, 0, 1)
	indReady := ind.set && indAlpha > 0.001 && indBottom > indTop

	selDisabled := o.Disabled || root.IsDisabled()
	if selIdx >= 0 {
		selDisabled = selDisabled || destinations[selIdx].Disabled || itemEls[selIdx].IsDisabled()
	}
	pillColor := cs.SecondaryContainer.Alpha(indAlpha)
	barColor := cs.Primary.Alpha(indAlpha)
	if selDisabled {
		pillColor = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity) * indAlpha)
		barColor = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity) * indAlpha)
	}

	// Paint the shared elastic indicator inside listCol.Draw (whole capsule in
	// NavigationRailIndicatorPill mode, or leading Primary accent bar in
	// NavigationRailIndicatorPillWithBar mode) so it tracks scroll offsets,
	// clips to the scroll viewport, and stays safe on ElementTransition ghosts.
	listCol.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if listCol.Valid() {
			ind.paintedListY = r.Y
			ind.paintedListValid = true
		}
		if !indReady {
			return
		}
		if showBar {
			barX := r.X + navRailAccentBarInset
			if rtl {
				barX = r.X + r.W - navRailAccentBarInset - float32(navRailAccentBarWidth)
			}
			paintVerticalAccentBar(p, barX, r.Y, indTop, indBottom, r.H, barColor)
			return
		}
		refCell := ui.Rect{
			X: r.X + padX,
			Y: r.Y,
			W: max(0, r.W-2*padX),
			H: itemH,
		}
		if refCell.W <= 0 {
			return
		}
		refBox, restRadius := navRailPillRect(refCell, expandT, 0, rtl, cfg)
		top := max(indTop, 0)
		bottom := min(indBottom, r.H)
		if bottom <= top {
			return
		}
		box := ui.Rect{
			X: refBox.X,
			Y: r.Y + top,
			W: refBox.W,
			H: bottom - top,
		}
		radius := min(restRadius, box.H*0.5)
		if box.W > 0 && box.H > 0 {
			p.FillRadii(box, [4]float32{radius, radius, radius, radius}, pillColor)
		}
	})

	return root, railW
}

type navRailLayoutCfg struct {
	iconOnly         bool
	collapsedItemW   float32
	collapsedPillH   float32
	collapsedIconTop float32
	itemH            float32
}

func navRailToggleButton(c *ui.Context, th *Theme, cs tokens.ColorScheme, expanded *bool, padX, collapsedItemW float32, disabled bool) {
	isExpanded := expanded != nil && *expanded
	label := "Expand navigation"
	if isExpanded {
		label = "Collapse navigation"
	}
	ink := cs.OnSurfaceVariant
	if disabled {
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
	}
	btnW := min(collapsedItemW, float32(40))
	ui.Row(c).FillWidth().Shrink(0).Padding(10, padX, 4, padX).Children(func() {
		btn := ui.ButtonBase(c.Key(navRailToggleKey{})).
			DimDisabled(false).
			FocusRing(false).
			Size(btnW, 36).
			Radius(10).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Label(label).
			Expanded(isExpanded).
			Disabled(disabled)
		attachRippleWithContext(c, th, btn, StateLayerOptions{
			Color:    ink,
			Radius:   10,
			Disabled: disabled,
		})
		btn.Children(func() {
			drawIconBox(c, mdicon.Sidebar.Draw, 20, ink)
		})
		PlainTooltip(c, btn, label)
		if btn.Clicked() && !disabled && expanded != nil {
			*expanded = !*expanded
			c.Invalidate()
		}
	})
}

// navRailDestination builds one destination of a NavigationRail. expand is the
// spring's 0 (collapsed) to 1 (expanded) progress, shared by every destination
// and the rail's width. When showBar is true, it also returns the item's
// in-place fading pill fill color.
func navRailDestination(c *ui.Context, th *Theme, cs tokens.ColorScheme, dest *NavigationDestination, i int, o NavigationRailOptions, expand, itemW float32, cfg navRailLayoutCfg, showBar bool) (ui.Element, ui.Color) {
	c.Key(navRailItemKey{i: i})
	el := ui.ButtonBase(c).
		DimDisabled(false).
		FocusRing(false).
		FillWidth().
		Height(cfg.itemH).
		Label(dest.Label).
		Role(ui.RoleTab)
	disabled := o.Disabled || dest.Disabled || el.IsDisabled()
	selected := o.Selected != nil && *o.Selected == i

	selT := clampF32(animateEffect(c, el, th, animChan0, boolFloat(selected), motion.FastEffects), 0, 1)
	iconInk := cs.OnSurfaceVariant.MixOklab(cs.OnSecondaryContainer, selT)
	// Collapsed short labels rest below the pill on the rail surface (OnSurface);
	// expanded long labels sit inside the SecondaryContainer pill (OnSecondaryContainer).
	shortInk := cs.OnSurfaceVariant.MixOklab(cs.OnSurface, selT)
	longInk := cs.OnSurfaceVariant.MixOklab(cs.OnSecondaryContainer, selT)
	if disabled {
		iconInk = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		shortInk = iconInk
		longInk = iconInk
	}
	el.Disabled(dest.Disabled).AccessSelected(selected)

	t := clampF32(expand, 0, 1)
	// Smooth crossfade that fades the short label cleanly after mid-expansion
	// while bringing the long label in so endpoints never ghost each other.
	shortAlpha := clampF32(1-(t-0.12)/0.56, 0, 1)
	longAlpha := clampF32((t-0.30)/0.55, 0, 1)
	rtl := c.Direction() == ui.RightToLeft
	el.Row().AlignItems(ui.Center).Radius(cfg.itemH / 2)

	el.Children(func() {
		// The icon rides a fixed leading slot, so its horizontal center stays put
		// while the item grows; it glides to the middle of the expanded pill.
		iconTop := cfg.collapsedIconTop + (float32(navRailItemHeight-navRailIndicatorHigh)/2-cfg.collapsedIconTop)*t
		ui.Box(c).Size(cfg.collapsedItemW, navRailIndicatorHigh).Center().
			Attach(ui.AnchorTopStart, ui.AnchorTopStart).Start(0).Top(iconTop).
			Children(func() {
				badgedIcon(c, dest, navRailIconSize, iconInk)
			})
		if !cfg.iconOnly && shortAlpha > 0.001 {
			// Keep the short label centered directly inside the 56 DIP leading
			// slot so it stays beneath the icon as the item grows.
			shortWrap := ui.Row(c).Width(cfg.collapsedItemW).Justify(ui.Center).
				Attach(ui.AnchorTopStart, ui.AnchorTopStart).Start(0).Top(navRailLabelTop).
				Clip().Opacity(shortAlpha)
			shortWrap.Children(func() {
				short := ui.Text(c, dest.Label).SingleLine().MaxWidthPercent(100)
				applyTypeStyleWithTheme(th, short, tokens.LabelSmall, selected && !disabled)
				short.TextColor(shortInk)
			})
		}
		if longAlpha > 0.001 {
			longStart := float32(52)
			if cfg.iconOnly {
				longStart = cfg.collapsedItemW + 4
			}
			// Constrain the expanded label within [Start(longStart), itemW-12] so long
			// titles ellipsize cleanly inside their cell.
			longW := max(0, itemW-longStart-12)
			longWrap := ui.Row(c).Width(longW).Clip().
				Attach(ui.AnchorStart, ui.AnchorStart).Start(longStart).
				Opacity(longAlpha)
			longWrap.Children(func() {
				long := ui.Text(c, dest.Label).SingleLine().MaxWidthPercent(100)
				applyTypeStyleWithTheme(th, long, tokens.LabelLarge, selected && !disabled)
				long.TextColor(longInk)
			})
		}
	})
	if cfg.iconOnly && t < 0.5 && dest.Label != "" {
		PlainTooltip(c, el, dest.Label)
	}
	if el.Clicked() && !disabled {
		if o.Selected != nil {
			*o.Selected = i
		}
		if o.Changed != nil {
			o.Changed(i)
		}
	}
	// The button keeps the whole cell's hit area, focus and accessibility;
	// hover, focus and ripple feedback paint only inside the pill.
	attachRippleWithContext(c, th, el, StateLayerOptions{
		Color:    iconInk,
		Disabled: disabled,
		Clip: func(r ui.Rect) (ui.Rect, [4]float32) {
			box, radius := navRailPillRect(r, t, 0, rtl, cfg)
			return box, [4]float32{radius, radius, radius, radius}
		},
	})
	var pillCol ui.Color
	if showBar {
		pillCol = navRailItemPillColor(cs, selT, disabled)
	}
	return el, pillCol
}

// accentBarTargetSpan returns the resting vertical [top, bottom] interval for a
// leading Primary accent bar centered on the visual pill span [pillTop, pillBottom].
func accentBarTargetSpan(pillTop, pillBottom float32) (float32, float32) {
	if !isFiniteF32(pillTop) {
		pillTop = 0
	}
	if !isFiniteF32(pillBottom) || pillBottom < pillTop {
		pillBottom = pillTop
	}
	h := pillBottom - pillTop
	if h <= 0 {
		return pillTop, pillTop
	}
	barH := min(h, clampF32(h*0.5, 16, 20))
	center := (pillTop + pillBottom) * 0.5
	half := barH * 0.5
	return center - half, center + half
}

// paintVerticalAccentBar paints a rounded Primary accent bar over [indTop, indBottom]
// clipped strictly to [0, listH] so elastic worm stretches across multiple rows
// are never capped to a fixed resting height.
func paintVerticalAccentBar(p *ui.Painter, barX, listY, indTop, indBottom, listH float32, barColor ui.Color) {
	if barColor.A == 0 || listH <= 0 || !isFiniteF32(indTop) || !isFiniteF32(indBottom) {
		return
	}
	if indBottom < indTop {
		indTop, indBottom = indBottom, indTop
	}
	top := max(indTop, 0)
	bottom := min(indBottom, listH)
	if bottom <= top {
		return
	}
	barW := float32(navRailAccentBarWidth)
	p.Fill(ui.Rect{X: barX, Y: listY + top, W: barW, H: bottom - top}, barColor, barW/2)
}

func navRailItemPillColor(cs tokens.ColorScheme, selT float32, disabled bool) ui.Color {
	t := clampF32(selT, 0, 1)
	if t <= 0.001 {
		return ui.Transparent
	}
	if disabled {
		return cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity) * t)
	}
	bg := cs.SecondaryContainer
	if bg.A == 0 {
		bg = cs.PrimaryContainer
	}
	return bg.Alpha(t)
}

// navRailPillRect returns the destination's pill within its full-cell box at
// expand progress t, growing elastically with a selected indicator above zero.
func navRailPillRect(r ui.Rect, t, indicator float32, rtl bool, cfg navRailLayoutCfg) (ui.Rect, float32) {
	baseW := min(r.W, cfg.collapsedItemW)
	slotW := min(r.W, baseW+(r.W-baseW)*t)
	w := slotW
	h := cfg.collapsedPillH + (float32(navRailItemHeight)-cfg.collapsedPillH)*t
	if indicator > 0 {
		grow := 0.9 + 0.1*min(indicator, 1.1)
		w, h = w*grow, h*grow
	}
	x := r.X + (slotW-w)/2
	if rtl {
		x = r.X + r.W - slotW + (slotW-w)/2
	}
	collapsedY := (r.H - cfg.collapsedPillH) * 0.5
	if !cfg.iconOnly {
		collapsedY = cfg.collapsedIconTop
	}
	y := collapsedY*(1-t) + (r.H-h)/2*t
	return ui.Rect{X: x, Y: r.Y + y, W: w, H: h}, h / 2
}

func resolveNavRailExpandedWidthFor(w float32, d tokens.Density, minW float32) float32 {
	if !isPositiveFiniteF32(w) {
		w = float32(d.NavRailExpandedWidth())
	}
	if w < minW {
		return minW
	}
	return w
}

func navRailItemGap(d tokens.Density) float32 {
	switch d.Normalize() {
	case tokens.DensityDesktop:
		return 4
	case tokens.DensityCompact:
		return 2
	default:
		return 8
	}
}
