package md3e

import (
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// SideSheetMode selects whether SideSheet docks inline beside main content or
// floats over a modal scrim.
type SideSheetMode uint8

const (
	// SideSheetStandard lays out the detail sheet inline at the trailing edge
	// using ui.Split (with SplitSecond and SplitLimits) when enough horizontal
	// room is available, automatically downgrading to SideSheetModal when the
	// available width falls below ContentMin + seam + MinWidth.
	SideSheetStandard SideSheetMode = iota
	// SideSheetModal always presents the detail sheet in a modal ui.Overlay
	// sliding from the trailing edge over a scrim.
	SideSheetModal
)

// SideSheetOptions configures SideSheet. The zero value selects
// SideSheetStandard with a remembered 320 DIP local width and auto-downgrades
// to modal below 600 DIP (or below ContentMin + 4 + MinWidth when limits are
// specified).
type SideSheetOptions struct {
	// Mode chooses between inline resizable Standard docking and Modal overlay
	// presentation.
	Mode SideSheetMode
	// Label names the side sheet region or modal dialog for assistive
	// technology; "Details" when empty.
	Label string
	// Width optionally binds the sheet width in DIP. When nil, SideSheet keeps
	// a local width initialized to 320 DIP. When downgraded to SideSheetModal,
	// *Width is preserved untouched so widening the window restores it.
	Width *float32
	// ContentMin sets the minimum width in DIP for the main content pane when
	// docked inline in SideSheetStandard.
	ContentMin float32
	// MinWidth sets the minimum width in DIP for the side sheet pane.
	MinWidth float32
	// MaxWidth sets the maximum width in DIP for the side sheet pane.
	MaxWidth float32
	// Header builds an optional sticky header pinned at the top of the side
	// sheet above the detail body. Both SideSheetStandard and SideSheetModal
	// keep Header non-scrolling and full-width.
	Header func()
	// Footer builds an optional sticky footer pinned at the bottom of the side
	// sheet below the detail body. Both SideSheetStandard and SideSheetModal
	// keep Footer non-scrolling and full-width.
	Footer func()
	// DisableScroll omits the built-in ui.Scroll wrapper around detail and hosts
	// detail inside a flexible growing column (Grow(1).FillWidth().MinWidth(0).MinHeight(0))
	// so callers can mount their own VirtualList, DataTable, or independent scroller.
	DisableScroll bool
	// DisablePadding omits the default 16 DIP padding and 12 DIP gap around
	// detail so callers can build edge-to-edge scrolling panels or apply custom insets.
	DisablePadding bool
}

const (
	sideSheetDefaultWidth float32 = 320
	sideSheetSeamGap      float32 = 4
)

type (
	sideSheetWidthKey      struct{}
	sideSheetStateKey      struct{}
	sideSheetSplitKey      struct{}
	sideSheetMainSlotKey   struct{}
	sideSheetPanelSlotKey  struct{}
	sideSheetHeaderSlotKey struct{}
	sideSheetScrollSlotKey struct{}
	sideSheetBodySlotKey   struct{}
	sideSheetFooterSlotKey struct{}
)

type sideSheetState struct {
	pres           presence
	openEpoch      uint64
	wasOpen        bool
	wasStandard    bool
	wasModal       bool
	wasMainFocus   bool
	wasDetailFocus bool
	mainOpener     weak.Pointer[ui.Handle]
	lastOpener     weak.Pointer[ui.Handle]
	firstRect      ui.Rect
}

// SideSheet builds a Material Design 3 Expressive adaptive side sheet around
// main and detail while *open is true.
//
// In SideSheetStandard, when the container has at least
// ContentMin + 4 + MinWidth DIP (or 600 DIP when no limits are specified), it
// docks detail at the trailing edge via ui.Split with SplitSecond, SplitGap(4),
// SplitReset(320), SplitLimits, SurfaceContainer fill, E0 elevation, and an
// MD3E resize handle (RTL mirrored). When closed, ui.Split is not mounted so
// no hidden handle or splitter intercepts pointer cursors or Tab navigation.
//
// When space is narrower than the threshold (or Mode is SideSheetModal), it
// presents detail as an L3 modal sheet over a dimming scrim with
// SurfaceContainerHigh, Level3 elevation, 20 DIP inner corners and 0 outer
// corners (mirrored in RTL), DefaultSpatial slide-in, and 160ms Curve I
// monotonic exit, preserving the caller's *Width and restoring keyboard focus
// on close.
//
// For lossless state retention across Standard <-> Modal parent-chain switches,
// main should store long-lived document state in caller-owned models such as
// *ui.ScrollState, *ui.ListState, *string, or ui.FocusBind.
//
// By default detail sits inside a scrolling padded column (16 DIP padding, 12 DIP
// gap). Set Header and/or Footer to pin non-scrolling top/bottom chrome in both
// Standard and Modal modes, and set DisableScroll / DisablePadding when hosting
// a custom scroller such as a chat transcript, VirtualList, or DataTable.
//
//	md3e.SideSheet(c.Key("inspector"), &app.inspect, func() {
//		app.buildLedger(c)
//	}, func() {
//		app.buildInspector(c)
//	}, md3e.SideSheetOptions{
//		Label:      "Connection details",
//		Width:      &app.inspectorWidth,
//		ContentMin: 420,
//		MinWidth:   260,
//		MaxWidth:   480,
//	})
func SideSheet(c *ui.Context, open *bool, main, detail func(), opts ...SideSheetOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: SideSheet takes at most one SideSheetOptions")
	}
	var o SideSheetOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	rtl := c.Direction() == ui.RightToLeft
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	label := labelOr(o.Label, "Details")

	root := ui.Box(c).Fill().MinWidth(0).MinHeight(0)
	st := localPtr(root, sideSheetStateKey{}, func() *sideSheetState { return &sideSheetState{} })

	widthPtr := o.Width
	if widthPtr == nil {
		widthPtr = ui.Local(root, sideSheetWidthKey{}, func() float32 { return sideSheetDefaultWidth })
	} else if !isPositiveFiniteF32(*widthPtr) {
		*widthPtr = sideSheetDefaultWidth
	}

	contentMin := sanitizeNonNegF32(o.ContentMin)
	minW := sanitizeNonNegF32(o.MinWidth)
	maxW := sanitizeNonNegF32(o.MaxWidth)
	if maxW > 0 && minW > 0 && maxW < minW {
		maxW = minW
	}

	availW := root.LayoutBounds().W
	if !isPositiveFiniteF32(availW) {
		if cw, ok := scopedContentWidth(c); ok && isPositiveFiniteF32(cw) {
			availW = cw
		} else {
			availW, _ = c.Size()
		}
	}

	isOpen := open != nil && *open
	if o.Mode == SideSheetModal && open != nil {
		if inExitingOverlay(c) && *open {
			*open = false
			isOpen = false
		} else {
			registerChildOverlayOpen(c, open)
		}
	}

	useModal := o.Mode == SideSheetModal
	if !useModal && isPositiveFiniteF32(availW) {
		threshold := windowMediumBreakpoint
		if contentMin > 0 || minW > 0 {
			effContent := max(contentMin, 40)
			effSheet := max(minW, 40)
			threshold = effContent + sideSheetSeamGap + effSheet
		}
		if availW < threshold {
			useModal = true
		}
	}

	if open != nil && o.Mode == SideSheetStandard && useModal {
		if inExitingOverlay(c) && *open {
			*open = false
			isOpen = false
		} else {
			registerChildOverlayOpen(c, open)
		}
	}

	hasDetail := detail != nil || o.Header != nil || o.Footer != nil
	standardOpen := isOpen && !useModal && hasDetail
	modalOpen := isOpen && useModal && hasDetail

	if !st.wasOpen && isOpen {
		st.lastOpener = captureOverlayOpener(c)
		if st.lastOpener.Value() == nil {
			st.lastOpener = st.mainOpener
		}
	}

	var mainWrap ui.Element
	var detailPane ui.Element

	buildMain := func() {
		mainWrap = ui.Box(c.Key(sideSheetMainSlotKey{})).
			Fill().
			MinWidth(0).
			MinHeight(0)
		mainWrap.Children(func() {
			if main != nil {
				main()
			}
		})
	}

	hcW, hcCol := highContrastBorder(th)
	handleCol := paneHandleColor(th)

	buildStandardDetail := func() {
		bg := cs.SurfaceContainer
		if bg.A == 0 {
			bg = SurfaceColorForElevation(th, tokens.Level1)
		}
		detailPane = ui.Column(c.Key(sideSheetPanelSlotKey{})).
			Fill().
			MinWidth(0).
			MinHeight(0).
			Clip().
			Background(bg).
			TextColor(cs.OnSurface).
			Role(ui.RoleRegion).
			Label(label)
		if hcW > 0 && hcCol.A > 0 {
			if rtl {
				detailPane.Border(hcW, hcCol).BorderWidth(0, hcW, 0, 0)
			} else {
				detailPane.Border(hcW, hcCol).BorderWidth(0, 0, 0, hcW)
			}
		}
		detailPane.Children(func() {
			buildSideSheetContent(c, o, detail)
		})
		if open != nil && *open && detailPane.FocusWithin() && detailPane.Shortcut(0, ui.KeyEscape) {
			*open = false
		}
	}

	root.Children(func() {
		if standardOpen {
			firstPane := func() {
				ui.Box(c).Fill().MinWidth(0).MinHeight(0).
					DrawOver(func(_ *ui.Painter, r ui.Rect) {
						st.firstRect = r
					}).
					Children(buildMain)
			}
			sp := ui.Split(c.Key(sideSheetSplitKey{}), widthPtr, firstPane, buildStandardDetail).
				Fill().
				SplitSecond().
				SplitGap(sideSheetSeamGap).
				SplitReset(sideSheetDefaultWidth).
				SplitLimits(ui.SplitLimits{
					FirstMin:  contentMin,
					SecondMin: minW,
					SecondMax: maxW,
				})
			hoverSt := localHaloFade(sp, animChan0)
			dragSt := localHaloFade(sp, animChan1)
			sp.DrawOver(func(p *ui.Painter, r ui.Rect) {
				drawSplitDragHandle(p, sp, r, st.firstRect, sideSheetSeamGap, rtl, th, handleCol, hoverSt, dragSt)
			})
		} else {
			buildMain()
		}
	})

	// Update main focus tracker after mainWrap builds so active handles are fresh.
	mainHasFocus := mainWrap.Valid() && mainWrap.FocusWithin()
	if mainHasFocus {
		if h := focusedTriggerHandle(c); h != nil {
			st.mainOpener = weak.Make(h)
		}
	}

	// Preserve keyboard focus inside main across Standard <-> Modal/Closed parent-chain switches.
	if st.wasStandard != standardOpen && st.wasMainFocus && !modalOpen {
		restoreHandlePreserving(c, st.mainOpener)
	}

	// Closing Standard detail while focus lived inside detail (or was cleared by
	// clicking a button inside detail) returns focus to the opener / valid main
	// row immediately, as long as focus hasn't moved to another widget elsewhere.
	if st.wasStandard && !standardOpen && !modalOpen && !mainHasFocus {
		if st.wasDetailFocus || (focusedTriggerHandle(c) == nil && !c.FocusTakesText()) {
			if !restorePopoverFocusIfValid(c, st.lastOpener) {
				restoreHandlePreserving(c, st.mainOpener)
			}
			st.lastOpener = weak.Pointer[ui.Handle]{}
		}
	}

	// Manage L3 modal presence lifecycle. When switching directly from Modal to
	// Standard while still open, snap modal off so no duplicate exit ghost floats
	// over the inline Standard pane.
	snapModalForStandard := standardOpen
	modalReduce := reduce || snapModalForStandard
	effectiveModalOpen := modalOpen
	if snapModalForStandard {
		effectiveModalOpen = false
	}
	pf := st.pres.step(
		c, root, animChan1, animChan0,
		effectiveModalOpen, modalReduce,
		th.Animation(motion.DefaultSpatial),
		th.Animation(motion.DefaultEffects),
	)

	if pf.visible && hasDetail {
		exiting := pf.exiting
		if modalOpen && st.openEpoch != pf.epoch {
			st.openEpoch = pf.epoch
		}
		scrim := cs.Scrim
		if scrim.A == 0 {
			scrim = ui.RGB(0, 0, 0)
		}
		winW, _ := c.Size()
		if !isPositiveFiniteF32(winW) {
			winW = availW
		}
		modalW := *widthPtr
		if minW > 0 && modalW < minW {
			modalW = minW
		}
		if maxW > 0 && modalW > maxW {
			modalW = maxW
		}
		if winW > 0 {
			maxAllowed := winW * 0.92
			if winW <= 280 {
				maxAllowed = winW
			}
			if modalW > maxAllowed {
				modalW = maxAllowed
			}
		}
		if modalW < 160 && winW >= 160 {
			modalW = min(float32(320), winW*0.92)
		}

		innerR := th.Shapes.Radius(tokens.ShapeLargeIncreased)
		var panelRadii [4]float32
		if rtl {
			panelRadii = [4]float32{0, innerR, innerR, 0}
		} else {
			panelRadii = [4]float32{innerR, 0, 0, innerR}
		}

		ui.Overlay(c, func() {
			back := ui.Row(c.Key(st.pres.overlayKey())).Absolute().Left(0).Top(0).Right(0).Bottom(0).
				Justify(ui.End).
				Background(scrim.Alpha(0.32 * clampF32(pf.scrim, 0, 1)))
			if !exiting {
				back.Modal()
			}
			back.IgnoreInput(exiting).AccessHidden(exiting)

			back.Children(func() {
				panelBg := SurfaceColorForElevation(th, tokens.Level3)
				showClamped := clampF32(pf.show, 0, 1)
				sign := float32(1)
				if rtl {
					sign = -1
				}
				tx := sign * (1 - showClamped) * modalW
				panel := ui.Column(c).
					Width(modalW).
					FillHeight().
					MinHeight(0).
					Clip().
					Radius(panelRadii[0], panelRadii[1], panelRadii[2], panelRadii[3]).
					Background(panelBg).
					TextColor(cs.OnSurface).
					Role(ui.RoleDialog).
					Label(label).
					Translate(tx, 0)
				if hcW > 0 && hcCol.A > 0 {
					if rtl {
						panel.Border(hcW, hcCol).BorderWidth(hcW, hcW, hcW, 0)
					} else {
						panel.Border(hcW, hcCol).BorderWidth(hcW, 0, hcW, hcW)
					}
				}
				attachTopSpecular(panel, th, tokens.Level3, panelRadii)
				ApplyElevationShadows(th, panel, tokens.Level3)

				withOverlayOwner(c, &st.pres.children, exiting, func() {
					panel.Children(func() {
						buildSideSheetContent(c, o, detail)
					})
				})

				panel.Clicked()
				if !exiting && open != nil && (back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape)) {
					*open = false
				}
			})
		})
	}

	st.wasOpen = isOpen
	st.wasStandard = standardOpen
	st.wasModal = modalOpen
	st.wasMainFocus = mainHasFocus
	st.wasDetailFocus = standardOpen && detailPane.Valid() && detailPane.FocusWithin()

	return root
}

func buildSideSheetContent(c *ui.Context, o SideSheetOptions, detail func()) {
	if o.Header != nil {
		ui.Column(c.Key(sideSheetHeaderSlotKey{})).
			FillWidth().
			MinWidth(0).
			Shrink(0).
			Children(o.Header)
	}
	if o.DisableScroll {
		body := ui.Column(c.Key(sideSheetBodySlotKey{})).
			Grow(1).
			FillWidth().
			MinWidth(0).
			MinHeight(0)
		if !o.DisablePadding {
			body.Padding(16).Gap(12)
		}
		if detail != nil {
			body.Children(detail)
		}
	} else {
		scroll := ui.Scroll(c.Key(sideSheetScrollSlotKey{})).
			Grow(1).
			FillWidth().
			MinWidth(0).
			MinHeight(0).
			Scrollbars(false)
		scroll.Children(func() {
			inner := ui.Column(c).FillWidth().MinWidth(0)
			if !o.DisablePadding {
				inner.Padding(16).Gap(12)
			}
			if detail != nil {
				inner.Children(detail)
			}
		})
	}
	if o.Footer != nil {
		ui.Column(c.Key(sideSheetFooterSlotKey{})).
			FillWidth().
			MinWidth(0).
			Shrink(0).
			Children(o.Footer)
	}
}

func restoreHandlePreserving(c *ui.Context, wp weak.Pointer[ui.Handle]) bool {
	if c == nil {
		return false
	}
	h := wp.Value()
	if h == nil {
		return false
	}
	if el := c.Resolve(*h); el.Valid() && !el.IsDisabled() {
		h.Focus(c)
		return true
	}
	return false
}

func restorePopoverFocusIfValid(c *ui.Context, wp weak.Pointer[ui.Handle]) bool {
	return restoreHandlePreserving(c, wp)
}
