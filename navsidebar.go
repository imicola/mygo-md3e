package md3e

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// NavItem describes one navigation destination shared across NavigationSidebar,
// collapsed icon-only Rail projection, and Compact bottom bar projection.
type NavItem struct {
	// ID uniquely identifies the destination across dynamic list changes,
	// collapses, and projection transitions.
	ID string
	// Label is the visible item label and accessible name.
	Label string
	// Badge renders an optional trailing count or short status badge.
	Badge string
	// Icon draws the item's 24 DIP vector icon.
	Icon IconDraw
	// Menu optionally attaches a right-click context menu to the item.
	Menu func(*ui.Menu)
}

// NavGroup groups related NavItems inside NavigationSidebar.
type NavGroup struct {
	// ID uniquely identifies this group across layout updates.
	ID string
	// Label is the optional section title.
	Label string
	// Open optionally controls whether the group is expanded in tree mode.
	// When nil, the group remains always open.
	Open *bool
	// Items lists the destinations in this group.
	Items []NavItem
}

// SidebarOptions configures NavigationSidebar.
type SidebarOptions struct {
	// Label names the navigation landmark for assistive technology; "Navigation"
	// when empty.
	Label string
	// Expanded controls whether the sidebar renders as a full labeled tree (true)
	// or collapses into an icon-only rail (false). When nil, local state
	// initialized to true is used.
	Expanded *bool
	// Header builds an optional top-pinned slot above the scrollable groups in
	// desktop/expanded Tree and icon-only Rail projections. It is intentionally
	// omitted in the Compact bottom-bar projection.
	Header func()
	// Footer builds an optional bottom-pinned slot below the groups in
	// desktop/expanded Tree and icon-only Rail projections. It is intentionally
	// omitted in the Compact bottom-bar projection.
	Footer func()
	// OnSelected runs after the user chooses a new destination ID.
	OnSelected func(id string)
	// IconOnlyWidth sets the collapsed icon-only rail width in DIP (clamped to
	// 56..64 DIP). Zero uses the Density default (56 Desktop/Compact, 64
	// Comfortable).
	IconOnlyWidth float32
	// IndicatorMotion optionally overrides the leading/trailing springs of the
	// elastic Primary accent bar. Zero value inherits Theme.IndicatorMotion
	// (default motion.DefaultSpatial leading + motion.SlowSpatial trailing).
	IndicatorMotion ElasticIndicatorMotion
}

type navSidebarProj uint8

const (
	navSidebarProjTree navSidebarProj = iota + 1
	navSidebarProjRail
	navSidebarProjBottom
)

type (
	navSidebarExpandedKey   struct{}
	navSidebarStateKey      struct{}
	navSidebarTreeKey       struct{}
	navSidebarScrollKey     struct{}
	navSidebarHeaderKey     struct{}
	navSidebarFooterKey     struct{}
	navSidebarGroupKey      struct{ id string }
	navSidebarGroupHeadKey  struct{ id string }
	navSidebarGroupStateKey struct{}
	navSidebarItemKey       struct{ id string }
	navSidebarRailListKey   struct{}
	navSidebarMoreOpenKey   struct{}
	navSidebarMoreMenuKey   struct{}
)

type sidebarIndicatorCarry struct {
	valid    bool
	proj     navSidebarProj
	hasSel   bool
	rootRelY float32
	h        float32
	alpha    float32
}

type navSidebarIndState struct {
	set              bool
	hasSel           bool
	needsInitialSnap bool
	pendingCarry     bool
	needsMeasureSync bool
	x, w             float32
	elastic          elasticIndicatorState
	alpha            float32
	builtRelX        float32
	builtRelY        float32
	builtItemW       float32
	builtItemH       float32
	paintedListX     float32
	paintedListY     float32
	paintedListValid bool
}

type navSidebarState struct {
	prevProj navSidebarProj
	handles  map[string]*ui.Handle
	carry    sidebarIndicatorCarry
}

type navSidebarGroupState struct {
	wasExpanded   bool
	hadChildFocus bool
	ghostCancel   ghostCancelBoolState
}

func (s *navSidebarState) handle(id string) *ui.Handle {
	if s.handles == nil {
		s.handles = make(map[string]*ui.Handle)
	}
	h := s.handles[id]
	if h == nil {
		h = &ui.Handle{}
		s.handles[id] = h
	}
	return h
}

// NavigationSidebar builds an adaptive desktop navigation sidebar that projects
// a single NavGroup/NavItem model into:
//   - Expanded tree navigation (ui.TreeBase with Arrow/Home/End/Left/Right and
//     first-letter type-select, external IconDraw, Badges, ContextMenu, in-place
//     FastEffects row capsules, and a parent-tracked elastic Primary leading
//     accent bar),
//   - Collapsed icon-only rail (56..64 DIP with PlainTooltips, in-place
//     FastEffects icon capsules, elastic Primary accent bar inheriting its
//     vertical span across Tree <-> Rail switches, and smooth DefaultSpatial
//     width spring), or
//   - Compact bottom bar + overflow menu when placed inside AppShell at
//     WindowCompact (omitting desktop Header and Footer slots).
//
// Only one interactive projection is built per frame, and keyboard focus is
// transferred across projection changes by stable NavItem.ID when focus was
// inside a destination item.
//
//	md3e.NavigationSidebar(c, &app.dest, app.groups, md3e.SidebarOptions{
//		Expanded:   &app.sidebarExpanded,
//		OnSelected: app.navigate,
//	})
func NavigationSidebar(c *ui.Context, selected *string, groups []NavGroup, opts ...SidebarOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: NavigationSidebar takes at most one SidebarOptions")
	}
	if selected == nil {
		panic("md3e: NavigationSidebar requires a non-nil *string")
	}
	var o SidebarOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	label := labelOr(o.Label, "Navigation")
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	compact := inAppShellCompact(c)
	vibrant := inShellVibrancy(c)
	rtl := c.Direction() == ui.RightToLeft

	root := ui.Column(c).
		DimDisabled(false).
		Role(ui.RoleNavigation).
		Label(label)

	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.Local(root, navSidebarExpandedKey{}, func() bool { return true })
	}

	proj := navSidebarProjTree
	if compact {
		proj = navSidebarProjBottom
	} else if !*expanded {
		proj = navSidebarProjRail
	}

	st := localPtr(root, navSidebarStateKey{}, func() *navSidebarState {
		return &navSidebarState{}
	})
	pendingFocusID := ""
	if st.prevProj != 0 && st.prevProj != proj {
		for id, h := range st.handles {
			if h != nil && h.Focused(c) {
				pendingFocusID = id
				break
			}
		}
	}
	st.prevProj = proj

	bg := SurfaceColorForElevation(th, tokens.Level1)
	if bg.A == 0 {
		bg = cs.SurfaceContainerLow
	}
	if vibrant {
		bg = ui.Transparent
	}

	var pendingSelectID string
	hasPendingSelect := false
	commitSelect := func(id string) {
		if id == *selected {
			return
		}
		*selected = id
		if o.OnSelected != nil {
			pendingSelectID = id
			hasPendingSelect = true
		}
	}

	if compact {
		reportShellNavWidth(c, 0)
		bottomBg := cs.SurfaceContainer
		if bottomBg.A == 0 {
			bottomBg = SurfaceColorForElevation(th, tokens.Level2)
		}
		root.FillWidth().Shrink(0).Background(bottomBg)
		if hcW, hcCol := highContrastBorder(th); hcW > 0 {
			root.Border(hcW, hcCol).BorderWidth(hcW, 0, 0, 0)
		}
		root.Children(func() {
			buildSidebarBottomProjection(c, th, cs, st, selected, groups, pendingFocusID, commitSelect)
		})
		if hasPendingSelect && o.OnSelected != nil {
			o.OnSelected(pendingSelectID)
		}
		return root
	}

	iconOnlyW := float32(56)
	if th.Density.Normalize() == tokens.DensityComfortable {
		iconOnlyW = 64
	}
	if isPositiveFiniteF32(o.IconOnlyWidth) {
		iconOnlyW = clampF32(o.IconOnlyWidth, navRailIconOnlyMinWidth, navRailIconOnlyMaxWidth)
	}
	expandedW := max(iconOnlyW, float32(th.Density.NavRailExpandedWidth()))
	availW, _ := c.Size()
	maxW := expandedW
	if availW > 0 {
		maxW = min(maxW, max(availW, iconOnlyW))
	}

	expand := animateValue(root, animChan0, boolFloat(*expanded), th.Animation(motion.DefaultSpatial), reduce)
	rawW := iconOnlyW + (maxW-iconOnlyW)*expand
	upper := maxW * 1.02
	if availW > 0 {
		upper = min(upper, availW)
	}
	sidebarW := clampF32(rawW, iconOnlyW, max(upper, iconOnlyW))
	reportShellNavWidth(c, sidebarW)

	root.FillHeight().Clip().Width(sidebarW).Background(bg)
	if hcW, hcCol := highContrastBorder(th); hcW > 0 {
		if rtl {
			root.Border(hcW, hcCol).BorderWidth(0, 0, 0, hcW)
		} else {
			root.Border(hcW, hcCol).BorderWidth(0, hcW, 0, 0)
		}
	}

	root.Children(func() {
		slotPadX := float32(10)
		if proj == navSidebarProjRail {
			slotPadX = navRailIconOnlyPadX
		}
		if o.Header != nil {
			ui.Column(c.Key(navSidebarHeaderKey{})).
				FillWidth().
				Shrink(0).
				Padding(10, slotPadX, 10, slotPadX).
				Children(o.Header)
		}
		if proj == navSidebarProjTree {
			buildSidebarTreeProjection(c, th, cs, st, root, label, selected, groups, sidebarW, pendingFocusID, o.IndicatorMotion, reduce, rtl, commitSelect)
		} else {
			buildSidebarRailProjection(c, th, cs, st, root, selected, groups, sidebarW, iconOnlyW, pendingFocusID, o.IndicatorMotion, reduce, rtl, commitSelect)
		}
		if o.Footer != nil {
			ui.Column(c.Key(navSidebarFooterKey{})).
				FillWidth().
				Shrink(0).
				Padding(10, slotPadX, 10, slotPadX).
				Children(o.Footer)
		}
	})

	if hasPendingSelect && o.OnSelected != nil {
		o.OnSelected(pendingSelectID)
	}
	return root
}

func sidebarGroupKey(g *NavGroup, gi int) string {
	if g.ID != "" {
		return g.ID
	}
	return fmt.Sprintf("__group_%d", gi)
}

func sidebarItemKey(it *NavItem, gi, ii int) string {
	if it.ID != "" {
		return it.ID
	}
	return fmt.Sprintf("__item_%d_%d", gi, ii)
}

func (ind *navSidebarIndState) syncBounds(srv ui.Services, el ui.Element, tr ui.Rect) {
	if !el.Valid() || !ind.paintedListValid || tr.W <= 0 || tr.H <= 0 {
		return
	}
	if ind.needsInitialSnap || ind.pendingCarry || ind.needsMeasureSync ||
		absF32((tr.Y-ind.paintedListY)-ind.builtRelY) > 0.5 ||
		absF32((tr.X-ind.paintedListX)-ind.builtRelX) > 0.5 ||
		absF32(tr.H-ind.builtItemH) > 0.5 ||
		absF32(tr.W-ind.builtItemW) > 0.5 {
		srv.Invalidate()
	}
}

func stepSidebarIndicator(
	c *ui.Context,
	th *Theme,
	indMotion ElasticIndicatorMotion,
	st *navSidebarState,
	root ui.Element,
	proj navSidebarProj,
	host ui.Element,
	selEl ui.Element,
	hasSel bool,
	fallback ui.Rect,
	railCfg *navRailLayoutCfg,
	rtl bool,
	reduce bool,
	attachSelDraw bool,
) (*navSidebarIndState, float32, bool) {
	if !host.Valid() {
		return nil, 0, false
	}
	ind := localPtr(host, navRailIndStateKey{}, func() *navSidebarIndState {
		return &navSidebarIndState{}
	})
	ind.paintedListValid = false
	ind.needsMeasureSync = false

	hostBox := host.LayoutBounds()
	rootBox := root.LayoutBounds()
	var selBox ui.Rect
	if hasSel && selEl.Valid() {
		selBox = selEl.LayoutBounds()
	}
	hasHostLayout := hostBox.W > 0 && hostBox.H > 0
	hasMeasured := hasHostLayout && (!hasSel || (selBox.W > 0 && selBox.H > 0))

	target := fallback
	if hasSel && hasMeasured {
		target = ui.Rect{
			X: selBox.X - hostBox.X,
			Y: selBox.Y - hostBox.Y,
			W: selBox.W,
			H: selBox.H,
		}
	}
	pillTop, pillBottom := target.Y, target.Y+target.H
	if railCfg != nil {
		pillBox, _ := navRailPillRect(target, 0, 0, rtl, *railCfg)
		pillTop, pillBottom = pillBox.Y, pillBox.Y+pillBox.H
	}
	targetTop, targetBottom := accentBarTargetSpan(pillTop, pillBottom)

	hasCarry := st != nil && st.carry.valid && st.carry.proj != proj &&
		(st.carry.proj == navSidebarProjTree || st.carry.proj == navSidebarProjRail)

	applyCarry := func() {
		ind.pendingCarry = false
		startTop := targetTop
		if rootBox.H > 0 && hasHostLayout {
			startTop = st.carry.rootRelY - (hostBox.Y - rootBox.Y)
		}
		startH := st.carry.h
		if startH <= 0 {
			startH = targetBottom - targetTop
		}
		startBottom := startTop + startH
		startAlpha := clampF32(st.carry.alpha, 0, 1)

		ind.x = target.X
		ind.w = target.W
		if reduce {
			ind.elastic.jump(host, animChan0, animChan1, targetTop, targetBottom)
			ind.alpha = host.Jump(animChan2, boolFloat(hasSel))
		} else {
			ind.elastic.jump(host, animChan0, animChan1, startTop, startBottom)
			host.Jump(animChan2, startAlpha)
			if hasSel {
				ind.elastic.step(host, th, indMotion, animChan0, animChan1, targetTop, targetBottom, false)
				ind.alpha = animateValue(host, animChan2, 1, th.Animation(motion.FastEffects), false)
			} else {
				ind.elastic.hasTarget = false
				ind.alpha = animateValue(host, animChan2, 0, th.Animation(motion.FastEffects), false)
			}
		}
		ind.hasSel = hasSel
		st.carry.proj = proj
	}

	switch {
	case !ind.set:
		ind.set = true
		ind.x = target.X
		ind.w = target.W
		if !hasMeasured {
			if hasCarry && st.carry.hasSel {
				ind.pendingCarry = true
			} else {
				ind.needsInitialSnap = true
			}
			ind.elastic.jump(host, animChan0, animChan1, targetTop, targetBottom)
			ind.alpha = host.Jump(animChan2, 0)
			ind.hasSel = hasSel
		} else if hasCarry && st.carry.hasSel {
			applyCarry()
		} else {
			ind.elastic.jump(host, animChan0, animChan1, targetTop, targetBottom)
			ind.alpha = host.Jump(animChan2, boolFloat(hasSel))
			ind.hasSel = hasSel
		}

	case ind.needsInitialSnap:
		ind.x = target.X
		ind.w = target.W
		if hasMeasured {
			ind.needsInitialSnap = false
			ind.elastic.jump(host, animChan0, animChan1, targetTop, targetBottom)
			ind.alpha = host.Jump(animChan2, boolFloat(hasSel))
			ind.hasSel = hasSel
		} else {
			ind.alpha = 0
		}

	case ind.pendingCarry:
		ind.x = target.X
		ind.w = target.W
		if hasMeasured {
			applyCarry()
		} else {
			ind.alpha = 0
		}

	default:
		if hasSel {
			if !hasMeasured {
				ind.needsMeasureSync = true
				ind.alpha = clampF32(ind.alpha, 0, 1)
			} else if !ind.hasSel {
				ind.x = target.X
				ind.w = target.W
				ind.elastic.jump(host, animChan0, animChan1, targetTop, targetBottom)
				ind.alpha = animateValue(host, animChan2, 1, th.Animation(motion.FastEffects), reduce)
				ind.hasSel = true
			} else {
				ind.x = target.X
				ind.w = target.W
				ind.elastic.step(host, th, indMotion, animChan0, animChan1, targetTop, targetBottom, reduce)
				ind.alpha = animateValue(host, animChan2, 1, th.Animation(motion.FastEffects), reduce)
			}
		} else {
			ind.hasSel = false
			ind.elastic.hasTarget = false
			ind.alpha = animateValue(host, animChan2, 0, th.Animation(motion.FastEffects), reduce)
		}
	}

	ind.builtRelX = target.X
	ind.builtRelY = target.Y
	ind.builtItemW = target.W
	ind.builtItemH = target.H

	indLo, indHi := ind.elastic.span()
	indAlpha := clampF32(ind.alpha, 0, 1)
	if st != nil && !ind.needsInitialSnap && !ind.pendingCarry && !ind.needsMeasureSync && hasHostLayout && rootBox.H > 0 {
		st.carry = sidebarIndicatorCarry{
			valid:    true,
			proj:     proj,
			hasSel:   ind.hasSel,
			rootRelY: (hostBox.Y - rootBox.Y) + indLo,
			h:        indHi - indLo,
			alpha:    indAlpha,
		}
	}

	if attachSelDraw && hasSel && selEl.Valid() {
		srv := c.Services()
		selEl.Draw(func(_ *ui.Painter, tr ui.Rect) {
			ind.syncBounds(srv, selEl, tr)
		})
	}

	indReady := ind.set && !ind.needsInitialSnap && !ind.pendingCarry && indAlpha > 0.001 && indHi > indLo
	return ind, indAlpha, indReady
}

func buildSidebarTreeProjection(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	st *navSidebarState,
	root ui.Element,
	label string,
	selected *string,
	groups []NavGroup,
	sidebarW float32,
	pendingFocusID string,
	indMotion ElasticIndicatorMotion,
	reduce bool,
	rtl bool,
	commitSelect func(string),
) {
	itemH := float32(36)
	typeRole := tokens.LabelLarge
	switch th.Density.Normalize() {
	case tokens.DensityCompact:
		itemH = 30
		typeRole = tokens.LabelMedium
	case tokens.DensityComfortable:
		itemH = 42
	}
	itemRadius := min(th.Shapes.Radius(tokens.ShapeLarge), itemH*0.5)

	var tree ui.TreeParts
	var rowIDs []string
	var rowEls []ui.Element

	ui.Column(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Scroll(c.Key(navSidebarScrollKey{})).Fill().Children(func() {
			tree = ui.TreeBase(c.Key(navSidebarTreeKey{}))
			tree.Root.FillWidth().Padding(8, 8, 8, 8).Gap(4).Label(label)
			tree.Root.Children(func() {
				siblingDir := 0
				for gi := range groups {
					g := &groups[gi]
					gKey := sidebarGroupKey(g, gi)
					slot := ui.Column(c.Key(navSidebarGroupKey{id: gKey})).FillWidth()
					if reduce {
						slot.Transition(instantElementTransition())
					} else if siblingDir < 0 {
						slot.Transition(ui.ElementTransition{
							Position: true,
							Duration: structuralCollapseDur,
							Ease:     easeCurveI,
						})
					} else {
						slot.Transition(ui.ElementTransition{
							Position: true,
							Duration: structuralExpandDur,
							Ease:     easeCurveS,
						})
					}

					slot.Children(func() {
						if g.Open == nil {
							if g.Label != "" {
								ui.Row(c.Key(navSidebarGroupHeadKey{id: gKey})).
									FillWidth().
									Padding(8, 10, 4, 10).
									Children(func() {
										hdrTxt := ui.Text(c, g.Label).SingleLine()
										applyTypeStyleWithTheme(th, hdrTxt, tokens.LabelSmall, true)
										hdrTxt.TextColor(cs.OnSurfaceVariant)
									})
							}
							for ii := range g.Items {
								row := buildSidebarTreeItem(c, th, cs, st, tree, &g.Items[ii], gi, ii, itemH, itemRadius, typeRole, selected, pendingFocusID, 0, rtl, commitSelect)
								rowIDs = append(rowIDs, g.Items[ii].ID)
								rowEls = append(rowEls, row)
							}
							return
						}

						gs := localPtr(slot, navSidebarGroupStateKey{}, func() *navSidebarGroupState {
							return &navSidebarGroupState{}
						})
						c.Key(navSidebarGroupHeadKey{id: gKey})
						hdr := tree.Item(g.Open)
						openNow := *g.Open
						hdr.Row.DimDisabled(false).
							FocusRing(false).
							FillWidth().
							Height(28).
							Padding(0, 8, 0, 8).
							Gap(6).
							AlignItems(ui.Center).
							Radius(8).
							Label(g.Label)

						attachRippleWithContext(c, th, hdr.Row, StateLayerOptions{
							Color:  cs.OnSurfaceVariant,
							Radius: 8,
						})

						deg := clampF32(animateEffect(c, hdr.Row, th, animChan0, boolFloat(openNow), motion.FastEffects), 0, 1) * 90
						if rtl {
							deg = -deg
						}
						hdr.Row.Children(func() {
							ui.Box(c).Size(14, 14).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
								if r.W <= 0 || r.H <= 0 {
									return
								}
								chevron := mdicon.ChevronRight.Draw
								if rtl {
									chevron = mdicon.ChevronLeft.Draw
								}
								if absF32(deg) < 0.05 {
									chevron(p, r, cs.OnSurfaceVariant)
									return
								}
								p.Transform(ui.Rotation(deg), r.X+r.W/2, r.Y+r.H/2, func() {
									chevron(p, r, cs.OnSurfaceVariant)
								})
							})
							if g.Label != "" {
								hdrTxt := ui.Text(c, g.Label).SingleLine().Grow(1)
								applyTypeStyleWithTheme(th, hdrTxt, tokens.LabelSmall, true)
								hdrTxt.TextColor(cs.OnSurfaceVariant)
							}
						})
						if hdr.Row.Clicked() {
							*g.Open = !*g.Open
							openNow = *g.Open
							c.Invalidate()
						}

						if gs.wasExpanded && !openNow {
							siblingDir = -1
							if gs.hadChildFocus || (slot.FocusWithin() && !hdr.Row.Focused()) {
								hdr.Row.Focus()
							}
						} else if !gs.wasExpanded && openNow {
							siblingDir = 1
						}
						gs.wasExpanded = openNow
						if openNow {
							gs.hadChildFocus = slot.FocusWithin() && !hdr.Row.Focused()
						} else {
							gs.hadChildFocus = false
						}

						gen := gs.ghostCancel.step(c.Now(), openNow, reduce, structuralCollapseDur+50*time.Millisecond)
						stage := ui.Column(c.Key(stageGenKey{gen: gen})).Role(ui.RoleNone).FillWidth()
						stage.Children(func() {
							groupCol := hdr.Group(func() {
								for ii := range g.Items {
									row := buildSidebarTreeItem(c, th, cs, st, tree, &g.Items[ii], gi, ii, itemH, itemRadius, typeRole, selected, pendingFocusID, 12, rtl, commitSelect)
									rowIDs = append(rowIDs, g.Items[ii].ID)
									rowEls = append(rowEls, row)
								}
							})
							if groupCol.Valid() {
								groupCol.FillWidth().Gap(2)
								if reduce {
									groupCol.Transition(instantElementTransition())
								} else {
									groupCol.Transition(ui.ElementTransition{
										Duration:     structuralExpandDur,
										Ease:         easeCurveS,
										ExitDuration: structuralCollapseDur,
										ExitEase:     easeCurveI,
										Enter:        &ui.Motion{Collapse: true, Opacity: 1},
										Exit:         &ui.Motion{Collapse: true, Opacity: 1},
									})
								}
							}
						})
					})
				}
			})
		})
	})

	if !tree.Root.Valid() {
		return
	}
	var selRow ui.Element
	hasSel := false
	for i, id := range rowIDs {
		if id == *selected && rowEls[i].Valid() {
			selRow = rowEls[i]
			hasSel = true
			break
		}
	}
	fallback := ui.Rect{
		X: 8,
		Y: 8,
		W: max(0, sidebarW-16),
		H: itemH,
	}
	ind, indAlpha, indReady := stepSidebarIndicator(c, th, indMotion, st, root, navSidebarProjTree, tree.Root, selRow, hasSel, fallback, nil, rtl, reduce, true)
	if ind == nil {
		return
	}
	barColor := cs.Primary.Alpha(indAlpha)
	indLo, indHi := ind.elastic.span()
	indX := ind.x
	srv := c.Services()
	tree.Root.Draw(func(_ *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if tree.Root.Valid() {
			ind.paintedListX = r.X
			ind.paintedListY = r.Y
			ind.paintedListValid = true
			if ind.needsInitialSnap || ind.pendingCarry || ind.needsMeasureSync {
				srv.Invalidate()
			}
		}
	})
	// Paint the elastic Primary accent bar in DrawOver so it renders cleanly
	// over each row's in-place SecondaryContainer background capsule (inside the
	// 10 DIP start padding, clear of icons and labels) and stays Ghost-safe.
	tree.Root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !indReady || r.W <= 0 || r.H <= 0 {
			return
		}
		barX := r.X + indX + 2
		if rtl {
			barX = r.X + r.W - indX - 2 - float32(navRailAccentBarWidth)
		}
		paintVerticalAccentBar(p, barX, r.Y, indLo, indHi, r.H, barColor)
	})
}

func buildSidebarTreeItem(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	st *navSidebarState,
	tree ui.TreeParts,
	it *NavItem,
	gi, ii int,
	itemH, itemRadius float32,
	typeRole tokens.TypeRole,
	selected *string,
	pendingFocusID string,
	extraIndent float32,
	rtl bool,
	commitSelect func(string),
) ui.Element {
	key := sidebarItemKey(it, gi, ii)
	c.Key(navSidebarItemKey{id: key})
	item := tree.Item(nil)
	if item.Row.Clicked() {
		commitSelect(it.ID)
	}
	isSel := *selected == it.ID

	selT := clampF32(animateEffect(c, item.Row, th, animChan0, boolFloat(isSel), motion.FastEffects), 0, 1)
	selBg := cs.SecondaryContainer
	selInk := cs.OnSecondaryContainer
	if selBg.A == 0 {
		selInk = cs.OnPrimaryContainer
	}
	ink := cs.OnSurface.MixOklab(selInk, selT)
	iconInk := cs.OnSurfaceVariant.MixOklab(selInk, selT)

	item.Row.
		DimDisabled(false).
		FocusRing(false).
		FillWidth().
		Height(itemH).
		PaddingY(0).
		PaddingStart(10 + extraIndent).
		PaddingEnd(10).
		Gap(10).
		AlignItems(ui.Center).
		Radius(itemRadius).
		TextColor(ink).
		Label(it.Label).
		AccessSelected(isSel)
	if pillCol := navRailItemPillColor(cs, selT, false); pillCol.A > 0 {
		item.Row.Background(pillCol)
	}
	if it.Badge != "" {
		item.Row.Description(it.Badge)
	}
	item.Row.Bind(st.handle(key))
	if it.ID != "" && pendingFocusID == it.ID {
		item.Row.Focus()
	}

	attachRippleWithContext(c, th, item.Row, StateLayerOptions{
		Color:  ink,
		Radius: itemRadius,
	})
	if it.Menu != nil {
		menuFn := it.Menu
		item.Row.ContextMenu(func(m *ui.Menu) {
			menuFn(m)
		})
	}
	item.Row.Children(func() {
		if it.Icon != nil {
			drawIconBox(c, it.Icon, 20, iconInk)
		}
		txt := ui.Text(c, it.Label).SingleLine().Grow(1)
		applyTypeStyleWithTheme(th, txt, typeRole, isSel)
		txt.TextColor(ink)
		if it.Badge != "" {
			badgeBg := cs.SurfaceContainerHighest
			badgeInk := cs.OnSurfaceVariant
			if isSel && cs.Surface.A > 0 {
				badgeBg = cs.Surface.Alpha(0.75)
				badgeInk = cs.OnSurface
			}
			ui.Row(c).Height(18).PaddingX(6).Radius(9).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
				Background(badgeBg).Children(func() {
				bt := TabularNums(ui.Text(c, it.Badge).SingleLine())
				applyTypeStyleWithTheme(th, bt, tokens.LabelSmall)
				bt.TextColor(badgeInk)
			})
		}
	})
	return item.Row
}

type sidebarFlatEntry struct {
	groupLabel string
	item       *NavItem
	key        string
}

func flattenVisibleSidebarItems(groups []NavGroup, includeClosed bool) []sidebarFlatEntry {
	var out []sidebarFlatEntry
	for gi := range groups {
		g := &groups[gi]
		if !includeClosed && g.Open != nil && !*g.Open {
			continue
		}
		for ii := range g.Items {
			it := &g.Items[ii]
			out = append(out, sidebarFlatEntry{
				groupLabel: g.Label,
				item:       it,
				key:        sidebarItemKey(it, gi, ii),
			})
		}
	}
	return out
}

func buildSidebarRailProjection(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	st *navSidebarState,
	root ui.Element,
	selected *string,
	groups []NavGroup,
	sidebarW, iconOnlyW float32,
	pendingFocusID string,
	indMotion ElasticIndicatorMotion,
	reduce bool,
	rtl bool,
	commitSelect func(string),
) {
	entries := flattenVisibleSidebarItems(groups, false)
	padX := float32(navRailIconOnlyPadX)
	itemGap := navRailItemGap(th.Density)
	itemH := float32(navRailIconOnlyItemH)
	collapsedItemW := max(24, iconOnlyW-2*padX)
	cfg := navRailLayoutCfg{
		iconOnly:         true,
		collapsedItemW:   collapsedItemW,
		collapsedPillH:   36,
		collapsedIconTop: (itemH - float32(navRailIndicatorHigh)) * 0.5,
		itemH:            itemH,
	}

	var listCol ui.Element
	itemEls := make([]ui.Element, len(entries))
	itemPillCols := make([]ui.Color, len(entries))

	ui.Column(c).Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Scroll(c.Key(navSidebarScrollKey{})).Fill().Children(func() {
			listCol = ui.Column(c.Key(navSidebarRailListKey{})).
				FillWidth().
				Padding(10, padX, 10, padX).
				Gap(itemGap).
				FocusGroup(ui.Vertical)
			listCol.Children(func() {
				for i, ent := range entries {
					it := ent.item
					c.Key(navSidebarItemKey{id: ent.key})
					el := ui.ButtonBase(c).
						DimDisabled(false).
						FocusRing(false).
						FillWidth().
						Height(itemH).
						AlignItems(ui.Center).
						Justify(ui.Center).
						Radius(itemH / 2).
						Label(it.Label).
						Role(ui.RoleTab)
					if el.Clicked() {
						commitSelect(it.ID)
					}
					isSel := *selected == it.ID
					el.AccessSelected(isSel)
					el.Bind(st.handle(ent.key))
					if it.ID != "" && pendingFocusID == it.ID {
						el.Focus()
					}
					selT := clampF32(animateEffect(c, el, th, animChan0, boolFloat(isSel), motion.FastEffects), 0, 1)
					itemPillCols[i] = navRailItemPillColor(cs, selT, el.IsDisabled())
					iconInk := cs.OnSurfaceVariant.MixOklab(cs.OnSecondaryContainer, selT)
					el.Children(func() {
						dest := NavigationDestination{
							Label: it.Label,
							Icon:  it.Icon,
							Badge: it.Badge,
						}
						ui.Box(c).Size(collapsedItemW, navRailIndicatorHigh).Center().Children(func() {
							badgedIcon(c, &dest, navRailIconSize, iconInk)
						})
					})
					if it.Label != "" {
						PlainTooltip(c, el, it.Label)
					}
					if it.Menu != nil {
						menuFn := it.Menu
						el.ContextMenu(func(m *ui.Menu) {
							menuFn(m)
						})
					}
					attachRippleWithContext(c, th, el, StateLayerOptions{
						Color: iconInk,
						Clip: func(r ui.Rect) (ui.Rect, [4]float32) {
							box, radius := navRailPillRect(r, 0, 0, rtl, cfg)
							return box, [4]float32{radius, radius, radius, radius}
						},
					})
					itemEls[i] = el
				}
			})
		})
	})

	if !listCol.Valid() {
		return
	}
	selIdx := -1
	for i, ent := range entries {
		if ent.item.ID == *selected {
			selIdx = i
			break
		}
	}
	var selEl ui.Element
	hasSel := selIdx >= 0
	fallbackY := float32(10)
	if hasSel {
		selEl = itemEls[selIdx]
		fallbackY = 10 + float32(selIdx)*(itemH+itemGap)
	}
	fallback := ui.Rect{
		X: padX,
		Y: fallbackY,
		W: max(0, sidebarW-2*padX),
		H: itemH,
	}
	ind, indAlpha, indReady := stepSidebarIndicator(c, th, indMotion, st, root, navSidebarProjRail, listCol, selEl, hasSel, fallback, &cfg, rtl, reduce, false)
	if ind == nil {
		return
	}
	barColor := cs.Primary.Alpha(indAlpha)
	indLo, indHi := ind.elastic.span()
	srv := c.Services()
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
				box, radius := navRailPillRect(tr, 0, 0, rtl, cfg)
				if box.W > 0 && box.H > 0 {
					p.FillRadii(box, [4]float32{radius, radius, radius, radius}, pillCol)
				}
			}
			if isSel {
				ind.syncBounds(srv, el, tr)
			}
		})
	}
	listCol.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if listCol.Valid() {
			ind.paintedListX = r.X
			ind.paintedListY = r.Y
			ind.paintedListValid = true
			if ind.needsInitialSnap || ind.pendingCarry || ind.needsMeasureSync {
				srv.Invalidate()
			}
		}
		if !indReady {
			return
		}
		barX := r.X + navRailAccentBarInset
		if rtl {
			barX = r.X + r.W - navRailAccentBarInset - float32(navRailAccentBarWidth)
		}
		paintVerticalAccentBar(p, barX, r.Y, indLo, indHi, r.H, barColor)
	})
}

func buildSidebarBottomProjection(
	c *ui.Context,
	th *Theme,
	cs tokens.ColorScheme,
	st *navSidebarState,
	selected *string,
	groups []NavGroup,
	pendingFocusID string,
	commitSelect func(string),
) {
	entries := flattenVisibleSidebarItems(groups, true)
	if len(entries) == 0 {
		return
	}
	primary := entries
	var overflow []sidebarFlatEntry
	if len(entries) > 5 {
		primary = entries[:4]
		overflow = entries[4:]
	}

	bar := ui.Row(c).
		FillWidth().
		Height(navBarHeight).
		Padding(8, 8, 8, 8).
		Gap(4).
		AlignItems(ui.Center).
		Justify(ui.SpaceEvenly).
		FocusGroup(ui.Horizontal)

	bar.Children(func() {
		for _, ent := range primary {
			it := ent.item
			isSel := *selected == it.ID
			c.Key(navSidebarItemKey{id: ent.key})
			tab := ui.ButtonBase(c).
				DimDisabled(false).
				FocusRing(false).
				Grow(1).
				FillHeight().
				Column().
				AlignItems(ui.Center).
				Justify(ui.Center).
				Gap(4).
				Radius(12).
				Label(it.Label).
				Role(ui.RoleTab).
				AccessSelected(isSel)
			tab.Bind(st.handle(ent.key))
			if it.ID != "" && pendingFocusID == it.ID {
				tab.Focus()
			}

			selT := clampF32(animateEffect(c, tab, th, animChan0, boolFloat(isSel), motion.FastEffects), 0, 1)
			iconInk := cs.OnSurfaceVariant.MixOklab(cs.OnSecondaryContainer, selT)
			textInk := cs.OnSurfaceVariant.MixOklab(cs.OnSurface, selT)
			attachRippleWithContext(c, th, tab, StateLayerOptions{
				Color:  iconInk,
				Radius: 12,
			})
			tab.Children(func() {
				pill := ui.Box(c).Size(navBarIndicatorWide, navBarIndicatorHigh).Radius(navBarIndicatorHigh / 2).Center()
				if selT > 0.005 {
					pill.Background(cs.SecondaryContainer.Alpha(selT))
				}
				pill.Children(func() {
					dest := NavigationDestination{Label: it.Label, Icon: it.Icon, Badge: it.Badge}
					badgedIcon(c, &dest, navBarIconSize, iconInk)
				})
				txt := ui.Text(c, it.Label).SingleLine().MaxWidthPercent(100)
				applyTypeStyleWithTheme(th, txt, tokens.LabelMedium, isSel)
				txt.TextColor(textInk)
			})
			if tab.Clicked() {
				commitSelect(it.ID)
			}
		}

		if len(overflow) > 0 {
			moreSelected := false
			for _, ent := range overflow {
				if ent.item.ID == *selected {
					moreSelected = true
					break
				}
			}
			moreOpen := localBool(bar, navSidebarMoreOpenKey{})
			m := ui.MenuBase(c.Key(navSidebarMoreMenuKey{}), moreOpen)
			moreBtn := m.Trigger.
				DimDisabled(false).
				FocusRing(false).
				Grow(1).
				FillHeight().
				Column().
				AlignItems(ui.Center).
				Justify(ui.Center).
				Gap(4).
				Radius(12).
				Label("More")
			iconInk := cs.OnSurfaceVariant
			if moreSelected {
				iconInk = cs.OnSecondaryContainer
			}
			attachRippleWithContext(c, th, moreBtn, StateLayerOptions{
				Color:  iconInk,
				Radius: 12,
			})
			moreBtn.Children(func() {
				pill := ui.Box(c).Size(navBarIndicatorWide, navBarIndicatorHigh).Radius(navBarIndicatorHigh / 2).Center()
				if moreSelected {
					pill.Background(cs.SecondaryContainer)
				}
				pill.Children(func() {
					drawIconBox(c, mdicon.MoreHoriz.Draw, navBarIconSize, iconInk)
				})
				txt := ui.Text(c, "More").SingleLine().MaxWidthPercent(100)
				applyTypeStyleWithTheme(th, txt, tokens.LabelMedium, moreSelected)
				txt.TextColor(cs.OnSurface)
			})
			m.Popup(func(panel ui.Element) {
				styleMenuPanel(c, th, panel, MenuOptions{Label: "More navigation"})
				var items []MenuItem
				lastGroup := ""
				for _, ent := range overflow {
					if ent.groupLabel != "" && ent.groupLabel != lastGroup && len(items) > 0 {
						items = append(items, MenuItem{Separator: true})
					}
					lastGroup = ent.groupLabel
					id := ent.item.ID
					items = append(items, MenuItem{
						Label:     ent.item.Label,
						Icon:      ent.item.Icon,
						Checkable: true,
						Checked:   *selected == id,
						OnClick:   func() { commitSelect(id) },
					})
				}
				buildMenuItems(c, th, m, items, 0)
			})
		}
	})
}
