package md3e

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// DocumentTab describes one document tab in a TabStrip.
type DocumentTab struct {
	// ID uniquely identifies the document tab across reorders, pinning, and
	// closures.
	ID string
	// Title is the visible tab title and accessible base name.
	Title string
	// Icon draws an optional leading 16 DIP icon.
	Icon IconDraw
	// Dirty displays a dirty indicator dot and appends dirty context to the
	// accessible description.
	Dirty bool
	// Pinned places the tab in the leading pinned prefix partition with compact
	// width and no inline close button.
	Pinned bool
}

// TabStripOptions configures TabStrip.
type TabStripOptions struct {
	// Label names the tab strip for assistive technology; "Open documents" when
	// empty.
	Label string
	// OnSelect runs after the user selects a different tab ID.
	OnSelect func(id string)
	// OnRequestClose runs when the user requests closing a tab (inline close
	// button, middle click, or context menu). The application owns tabs and
	// handles dirty confirmation before removing the tab.
	OnRequestClose func(id string)
	// OnNew runs when the user clicks the fixed trailing New Tab button. When nil,
	// no New Tab button is shown.
	OnNew func()
	// OnPin runs when the user toggles Pin/Unpin in a tab's context menu.
	OnPin func(id string, pinned bool)
	// OnMove runs when a tab is dragged and dropped onto another tab or the
	// partition end. beforeID == "" denotes the end of that partition (pinned or
	// unpinned). Non-pinned tabs cannot be moved into the pinned partition.
	OnMove func(id, beforeID string)
	// OnDetach runs when a dragged tab is released outside the window bounds,
	// passing the release point in content DIP coordinates.
	OnDetach func(id string, at ui.Point)
}

type (
	tabStripIDKey       struct{}
	tabStripScrollKey   struct{}
	tabStripLastActKey  struct{}
	tabStripLastRTLKey  struct{}
	tabStripMidClickKey struct{}
	tabStripTabsKey     struct{}
	tabStripItemKey     struct{ id string }
	tabStripTabRectKey  struct{}
	tabStripCloseKey    struct{}
	tabStripAllMenuKey  struct{}
	tabStripAllOpenKey  struct{}
	tabStripNewBtnKey   struct{}
)

type tabStripMidState struct {
	activeID       string
	startX, startY float32
	moved          bool
	pendingCloseID string
}

type tabDragPayload struct {
	stripToken *int
	id         string
	pinned     bool
}

type tabStripEntry struct {
	tab DocumentTab
	key string
}

type tabStripPinOp struct {
	id     string
	pinned bool
}

type tabStripMoveOp struct {
	id       string
	beforeID string
}

type tabStripDetachOp struct {
	id string
	at ui.Point
}

type tabStripMetrics struct {
	barH     float32
	tabH     float32
	padX     float32
	gap      float32
	iconSize float32
	btnSize  float32
	typeRole tokens.TypeRole
}

func tabStripMetricsFor(d tokens.Density) tabStripMetrics {
	switch d.Normalize() {
	case tokens.DensityCompact:
		return tabStripMetrics{
			barH:     34,
			tabH:     30,
			padX:     8,
			gap:      6,
			iconSize: 15,
			btnSize:  26,
			typeRole: tokens.LabelMedium,
		}
	case tokens.DensityDesktop:
		return tabStripMetrics{
			barH:     38,
			tabH:     32,
			padX:     10,
			gap:      6,
			iconSize: 16,
			btnSize:  28,
			typeRole: tokens.LabelMedium,
		}
	default:
		return tabStripMetrics{
			barH:     44,
			tabH:     38,
			padX:     12,
			gap:      8,
			iconSize: 18,
			btnSize:  32,
			typeRole: tokens.LabelLarge,
		}
	}
}

// TabStrip builds a desktop multi-document tab bar over ui.TabsBase with:
//   - Stable string ID projection onto TabsBase indices,
//   - Pinned prefix partition (compact pinned tabs without inline close buttons;
//     unpinned tabs cannot be dragged into the pinned partition),
//   - Independent inline close button hit targets & dirty indicators,
//   - Middle-click (Button=2) close with 4 DIP drag threshold validation,
//   - Right-click context menu (Close, Close Others, Close Tabs to the End via
//     snapshotted unpinned IDs, Pin/Unpin),
//   - Horizontal scrolling + fixed "All open tabs" dropdown & New Tab button,
//   - Drag-and-drop partition reordering (ui.Drag / ui.Drop) and window-outside
//     OnDetach (ui.DragMissed compared against c.Size()).
//
//	md3e.TabStrip(c.Key("documents"), &app.activeID, app.tabs, md3e.TabStripOptions{
//		Label:          "Open documents",
//		OnNew:          app.newDoc,
//		OnSelect:       app.selectDoc,
//		OnRequestClose: app.requestClose,
//		OnPin:          app.setPinned,
//		OnMove:         app.moveBefore,
//		OnDetach:       app.detachWindow,
//	})
func TabStrip(c *ui.Context, active *string, tabs []DocumentTab, opts ...TabStripOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: TabStrip takes at most one TabStripOptions")
	}
	if active == nil {
		panic("md3e: TabStrip requires a non-nil *string")
	}
	var o TabStripOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	m := tabStripMetricsFor(th.Density)
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft
	label := labelOr(o.Label, "Open documents")
	winW, winH := c.Size()

	troughBg := cs.SurfaceContainerLow
	if troughBg.A == 0 {
		troughBg = SurfaceColorForElevation(th, tokens.Level1)
	}
	if th.Dark {
		if cs.SurfaceContainer.A > 0 {
			troughBg = cs.SurfaceContainer
		}
	}
	activeBg := cs.SurfaceContainerLowest
	if activeBg.A == 0 {
		activeBg = cs.Surface
	}

	root := ui.Row(c).
		FillWidth().
		Height(m.barH).
		Padding(0, 6, 0, 6).
		Gap(4).
		AlignItems(ui.Center).
		Background(troughBg)
	if hcW, hcCol := highContrastBorder(th); hcW > 0 {
		root.Border(hcW, hcCol).BorderWidth(0, 0, hcW, 0)
	}

	stripToken := ui.Local(root, tabStripIDKey{}, func() int { return 0 })
	scrollState := localScrollState(root, tabStripScrollKey{})
	lastActive := ui.Local(root, tabStripLastActKey{}, func() string { return "" })
	lastRTL := ui.Local(root, tabStripLastRTLKey{}, func() bool { return rtl })
	midState := localPtr(root, tabStripMidClickKey{}, func() *tabStripMidState {
		return &tabStripMidState{}
	})
	dirFlipped := false
	if rtl != *lastRTL {
		*lastRTL = rtl
		*lastActive = ""
		dirFlipped = true
		c.Invalidate()
	}

	// Partition pinned tabs into a fixed prefix while keeping relative order.
	ordered := make([]tabStripEntry, 0, len(tabs))
	seenKeys := make(map[string]int, len(tabs))
	addEntry := func(t DocumentTab, idx int) {
		k := t.ID
		if k == "" {
			k = fmt.Sprintf("__tab_%d", idx)
		}
		if cnt := seenKeys[k]; cnt > 0 {
			seenKeys[k] = cnt + 1
			k = fmt.Sprintf("%s#%d", k, cnt)
		} else {
			seenKeys[k] = 1
		}
		ordered = append(ordered, tabStripEntry{tab: t, key: k})
	}
	for i := range tabs {
		if tabs[i].Pinned {
			addEntry(tabs[i], i)
		}
	}
	for i := range tabs {
		if !tabs[i].Pinned {
			addEntry(tabs[i], i)
		}
	}

	activeIdx := -1
	for i := range ordered {
		if ordered[i].tab.ID == *active {
			activeIdx = i
			break
		}
	}
	projIdx := max(0, activeIdx)

	var (
		pendingSelectID string
		pendingCloseIDs []string
		pendingPin      *tabStripPinOp
		pendingMove     *tabStripMoveOp
		pendingDetach   *tabStripDetachOp
		scrollEl        ui.Element
		tabListEl       ui.Element
		tabEls          = make([]ui.Element, len(ordered))
		tabsChanged     bool
	)

	const dragThreshSq = 16 // 4 DIP squared, matching ui.dragStart

	findOrderedIndex := func(id string) int {
		for i := range ordered {
			if ordered[i].tab.ID == id {
				return i
			}
		}
		return -1
	}

	nextBeforeInPartition := func(targetIdx int, pinned bool) string {
		for j := targetIdx + 1; j < len(ordered); j++ {
			if ordered[j].tab.Pinned == pinned {
				return ordered[j].tab.ID
			}
		}
		return ""
	}

	lastIDInPartition := func(pinned bool) string {
		last := ""
		for j := range ordered {
			if ordered[j].tab.Pinned == pinned {
				last = ordered[j].tab.ID
			}
		}
		return last
	}

	root.Children(func() {
		scrollEl = ui.ScrollHorizontal(c).
			TrackScroll(scrollState).
			Grow(1).
			FillHeight().
			MinWidth(0).
			Scrollbars(false)

		// Dropping onto the blank area inside the tab strip track moves the dragged
		// tab to the end of its own partition (no-op if already at partition end).
		if dropped, ok := ui.Drop[tabDragPayload](scrollEl); ok && dropped.stripToken == stripToken {
			if lastID := lastIDInPartition(dropped.pinned); lastID != "" && lastID != dropped.id {
				pendingMove = &tabStripMoveOp{id: dropped.id, beforeID: ""}
			}
		}

		scrollEl.Children(func() {
			if len(ordered) == 0 {
				return
			}
			tabsParts := ui.TabsBase(c.Key(tabStripTabsKey{}), &projIdx, len(ordered))
			tabListEl = tabsParts.List.
				FillHeight().
				AlignItems(ui.Center).
				Gap(3).
				Padding(3, 2, 3, 2).
				Label(label)

			tabListEl.Children(func() {
				for i := range ordered {
					ent := &ordered[i]
					t := ent.tab
					title := t.Title
					if title == "" {
						title = t.ID
					}
					if title == "" {
						title = "Untitled"
					}
					isActive := t.ID == *active

					c.Key(tabStripItemKey{id: ent.key})
					tab := tabsParts.Tab(i).
						DimDisabled(false).
						FocusRing(false).
						Height(m.tabH).
						Gap(m.gap).
						AlignItems(ui.Center).
						Radius(th.Shapes.Radius(tokens.ShapeSmall)).
						Label(title)
					if t.Pinned {
						tab.Padding(0, 10, 0, 10).MinWidth(38).MaxWidth(120)
					} else {
						tab.Padding(0, 6, 0, m.padX).MinWidth(108).MaxWidth(210)
					}
					tabEls[i] = tab

					var desc string
					if t.Pinned && t.Dirty {
						desc = "Pinned, Unsaved changes"
					} else if t.Pinned {
						desc = "Pinned"
					} else if t.Dirty {
						desc = "Unsaved changes"
					}
					if desc != "" {
						tab.Description(desc)
					}

					selMix := clampF32(animateValue(tab, animChan0, boolFloat(isActive), th.Animation(motion.FastEffects), reduce), 0, 1)
					bg := ui.Transparent
					if selMix > 0.005 && activeBg.A > 0 {
						bg = activeBg.Alpha(selMix)
					}
					ink := cs.OnSurfaceVariant.MixOklab(cs.OnSurface, selMix)
					tab.Background(bg).TextColor(ink)
					if hcW, hcCol := highContrastBorder(th); hcW > 0 && isActive {
						tab.Border(hcW, hcCol)
					}

					tabBox := ui.Local(tab, tabStripTabRectKey{}, func() ui.Rect { return ui.Rect{} })
					tab.Drag(tabDragPayload{stripToken: stripToken, id: t.ID, pinned: t.Pinned})

					// Drag-over insertion preview and drop reorder within same partition.
					var insertSide int // -1 leading, +1 trailing
					if over, ok := ui.DragOver[tabDragPayload](tab); ok && over.stripToken == stripToken && over.pinned == t.Pinned && over.id != t.ID {
						srcIdx := findOrderedIndex(over.id)
						if srcIdx >= 0 && srcIdx < i {
							insertSide = 1
						} else if srcIdx > i {
							insertSide = -1
						}
					}
					if dropped, ok := ui.Drop[tabDragPayload](tab); ok && dropped.stripToken == stripToken && dropped.id != t.ID {
						if dropped.pinned == t.Pinned {
							srcIdx := findOrderedIndex(dropped.id)
							beforeID := t.ID
							if srcIdx >= 0 && srcIdx < i {
								beforeID = nextBeforeInPartition(i, t.Pinned)
							}
							pendingMove = &tabStripMoveOp{id: dropped.id, beforeID: beforeID}
						}
					}

					// Only detach when released strictly outside the window content bounds.
					if at, missed := tab.DragMissed(); missed {
						if at.X < 0 || at.Y < 0 || at.X >= winW || at.Y >= winH {
							pendingDetach = &tabStripDetachOp{id: t.ID, at: at}
						}
					}

					// Middle-click (Button=2) press/release threshold check.
					tabID := t.ID
					tab.HandleInput(func(ev ui.InputEvent) bool {
						switch ev.Kind {
						case ui.InputPointerDown:
							if ev.Button == 2 {
								midState.activeID = tabID
								midState.startX = ev.X
								midState.startY = ev.Y
								midState.moved = false
								return true
							}
						case ui.InputPointerMove:
							if ev.Button == 2 && midState.activeID == tabID {
								dx, dy := ev.X-midState.startX, ev.Y-midState.startY
								if dx*dx+dy*dy >= dragThreshSq {
									midState.moved = true
								}
								return true
							}
						case ui.InputPointerUp:
							if ev.Button == 2 && midState.activeID == tabID {
								box := *tabBox
								inside := ev.X >= 0 && ev.Y >= 0 &&
									(box.W <= 0 || ev.X <= box.W) &&
									(box.H <= 0 || ev.Y <= box.H)
								ok := !ev.Canceled && !midState.moved && inside
								midState.activeID = ""
								if ok {
									midState.pendingCloseID = tabID
								}
								return true
							}
						}
						return false
					})
					if midState.pendingCloseID != "" && midState.pendingCloseID == t.ID {
						midState.pendingCloseID = ""
						pendingCloseIDs = append(pendingCloseIDs, t.ID)
					}

					// Snapshot unpinned IDs for safe batch context menu actions.
					tab.ContextMenu(func(m *ui.Menu) {
						if m.Item("Close").Chosen() {
							pendingCloseIDs = append(pendingCloseIDs, tabID)
						}
						var others []string
						var toEnd []string
						for j := range ordered {
							cand := ordered[j].tab
							if cand.Pinned || cand.ID == tabID {
								continue
							}
							others = append(others, cand.ID)
							if j > i {
								toEnd = append(toEnd, cand.ID)
							}
						}
						if m.Item("Close Others").Disabled(len(others) == 0).Chosen() {
							pendingCloseIDs = append(pendingCloseIDs, slices.Clone(others)...)
						}
						if m.Item("Close Tabs to the End").Disabled(len(toEnd) == 0).Chosen() {
							pendingCloseIDs = append(pendingCloseIDs, slices.Clone(toEnd)...)
						}
						m.Separator()
						pinLabel := "Pin Tab"
						if t.Pinned {
							pinLabel = "Unpin Tab"
						}
						if m.Item(pinLabel).Disabled(o.OnPin == nil).Chosen() {
							pendingPin = &tabStripPinOp{id: tabID, pinned: !t.Pinned}
						}
					})

					attachRippleWithContext(c, th, tab, StateLayerOptions{
						Color:     ink,
						Radius:    th.Shapes.Radius(tokens.ShapeSmall),
						FocusRing: FocusRingInset,
					})

					tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if tab.Valid() {
							*tabBox = r
						}
						if r.W <= 0 || r.H <= 0 {
							return
						}
						if isActive && selMix > 0.01 && cs.Primary.A > 0 {
							indW := max(12, r.W-16)
							p.Fill(ui.Rect{
								X: r.X + (r.W-indW)*0.5,
								Y: r.Y + r.H - 2,
								W: indW,
								H: 2,
							}, cs.Primary.Alpha(selMix), 1)
						}
						if insertSide != 0 && cs.Primary.A > 0 {
							ix := r.X
							if (insertSide > 0 && !rtl) || (insertSide < 0 && rtl) {
								ix = r.X + r.W - 2
							}
							p.Fill(ui.Rect{X: ix, Y: r.Y + 4, W: 2, H: max(0, r.H-8)}, cs.Primary, 1)
						}
					})

					tab.Children(func() {
						if t.Icon != nil {
							drawIconBox(c, t.Icon, m.iconSize, ink)
						} else if t.Pinned {
							drawIconBox(c, mdicon.Pin.Draw, 14, ink)
						}
						if !t.Pinned || t.Icon == nil {
							txt := ui.Text(c, title).SingleLine().Grow(1).MinWidth(0)
							applyTypeStyleWithTheme(th, txt, m.typeRole, isActive)
							txt.TextColor(ink)
						}
						if t.Dirty {
							dotCol := cs.Primary
							if !isActive {
								dotCol = cs.OnSurfaceVariant
							}
							ui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(dotCol)
						}
						if !t.Pinned {
							closeBtn := ui.ButtonBase(c.Key(tabStripCloseKey{})).
								DimDisabled(false).
								FocusRing(false).
								Size(20, 20).
								Shrink(0).
								Radius(10).
								AlignItems(ui.Center).
								Justify(ui.Center).
								Label("Close " + title)
							closeInk := cs.OnSurfaceVariant
							if isActive {
								closeInk = cs.OnSurface
							}
							attachRippleWithContext(c, th, closeBtn, StateLayerOptions{
								Color:  closeInk,
								Radius: 10,
							})
							closeBtn.Children(func() {
								drawIconBox(c, mdicon.Close.Draw, 12, closeInk)
							})
							PlainTooltip(c, closeBtn, "Close")
							if closeBtn.Clicked() {
								pendingCloseIDs = append(pendingCloseIDs, tabID)
							}
						}
					})

					if tab.Clicked() && t.ID != *active {
						pendingSelectID = t.ID
					}
				}
			})

			tabsChanged = tabsParts.List.Changed()
			if tabsChanged && projIdx >= 0 && projIdx < len(ordered) {
				if id := ordered[projIdx].tab.ID; id != *active {
					pendingSelectID = id
				}
			}
		})

		// Fixed "All open tabs" overflow dropdown menu.
		if len(ordered) > 0 {
			allOpen := localBool(root, tabStripAllOpenKey{})
			menuParts := ui.MenuBase(c.Key(tabStripAllMenuKey{}), allOpen)
			allBtn := menuParts.Trigger.
				DimDisabled(false).
				FocusRing(false).
				Size(m.btnSize, m.btnSize).
				Shrink(0).
				Radius(m.btnSize * 0.5).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Label("All open tabs")
			attachRippleWithContext(c, th, allBtn, StateLayerOptions{
				Color:  cs.OnSurfaceVariant,
				Radius: m.btnSize * 0.5,
			})
			allBtn.Children(func() {
				drawIconBox(c, mdicon.ChevronDown.Draw, 18, cs.OnSurfaceVariant)
			})
			PlainTooltip(c, allBtn, "All open tabs")
			menuParts.Popup(func(panel ui.Element) {
				styleMenuPanel(c, th, panel, MenuOptions{Label: "All open tabs"})
				items := make([]MenuItem, 0, len(ordered))
				for i := range ordered {
					t := ordered[i].tab
					lbl := t.Title
					if lbl == "" {
						lbl = t.ID
					}
					if t.Dirty {
						lbl = "• " + lbl
					}
					id := t.ID
					items = append(items, MenuItem{
						Label:     lbl,
						Icon:      t.Icon,
						Checkable: true,
						Checked:   id == *active,
						OnClick:   func() { pendingSelectID = id },
					})
				}
				buildMenuItems(c, th, menuParts, items, 0)
			})
		}

		// Fixed trailing New Tab button.
		if o.OnNew != nil {
			newBtn := ui.ButtonBase(c.Key(tabStripNewBtnKey{})).
				DimDisabled(false).
				FocusRing(false).
				Size(m.btnSize, m.btnSize).
				Shrink(0).
				Radius(m.btnSize * 0.5).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Label("New tab")
			attachRippleWithContext(c, th, newBtn, StateLayerOptions{
				Color:  cs.OnSurfaceVariant,
				Radius: m.btnSize * 0.5,
			})
			newBtn.Children(func() {
				drawIconBox(c, mdicon.Add.Draw, 18, cs.OnSurfaceVariant)
			})
			PlainTooltip(c, newBtn, "New tab")
			if newBtn.Clicked() {
				o.OnNew()
			}
		}
	})

	// Auto-scroll newly activated tab into horizontal viewport once the current
	// direction's layout bounds are ready.
	if !dirFlipped && activeIdx >= 0 && activeIdx < len(tabEls) && tabListEl.Valid() && scrollEl.Valid() {
		curID := ordered[activeIdx].tab.ID
		if curID != *lastActive {
			listBox := tabListEl.LayoutBounds()
			tabBox := tabEls[activeIdx].LayoutBounds()
			viewW := scrollEl.LayoutBounds().W
			if listBox.W > 0 && tabBox.W > 0 && viewW > 0 {
				firstAlign := *lastActive == ""
				*lastActive = curID
				relStart := tabBox.X - listBox.X
				if rtl {
					relStart = (listBox.X + listBox.W) - (tabBox.X + tabBox.W)
				}
				relEnd := relStart + tabBox.W
				scrollTarget := scrollState.X
				needScroll := false
				if relStart < scrollState.X {
					scrollTarget = relStart
					needScroll = true
				} else if relEnd > scrollState.X+viewW {
					scrollTarget = relEnd - viewW
					needScroll = true
				}
				if needScroll {
					clamped := clampF32(scrollTarget, 0, scrollState.MaxX)
					if absF32(scrollState.X-clamped) > 0.5 {
						if firstAlign || reduce {
							scrollState.X = clamped
						} else {
							scrollState.ScrollTo(clamped, 0, th.Animation(motion.DefaultSpatial))
						}
						c.Invalidate()
					}
				}
			}
		}
	} else if len(ordered) == 0 {
		*lastActive = ""
	}

	// Dispatch mutations cleanly after tab enumeration finishes.
	if pendingSelectID != "" && pendingSelectID != *active {
		*active = pendingSelectID
		if o.OnSelect != nil {
			o.OnSelect(pendingSelectID)
		}
	}
	if pendingPin != nil && o.OnPin != nil {
		o.OnPin(pendingPin.id, pendingPin.pinned)
	}
	if pendingMove != nil && o.OnMove != nil {
		o.OnMove(pendingMove.id, pendingMove.beforeID)
	}
	for _, cid := range pendingCloseIDs {
		if o.OnRequestClose != nil {
			o.OnRequestClose(cid)
		}
	}
	if pendingDetach != nil && o.OnDetach != nil {
		o.OnDetach(pendingDetach.id, pendingDetach.at)
	}

	return root
}
