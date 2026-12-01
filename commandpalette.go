package md3e

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// Command describes one item or submenu group inside CommandPalette.
type Command struct {
	// ID uniquely identifies the command for Recent tracking, OnRun reporting,
	// and deterministic tie-breaking.
	ID string
	// Label is the visible primary label and searchable command title.
	Label string
	// Group names the category header shown in flat root lists and breadcrumbs.
	Group string
	// Keywords supplies optional extra search terms matched alongside Label.
	Keywords []string
	// Shortcut displays an optional display-only keyboard chord hint at the
	// trailing edge; CommandPalette never registers duplicate shortcuts for it.
	Shortcut KeyChord
	// Disabled marks the command (and all descendants if it has Children)
	// non-executable and non-focusable.
	Disabled bool
	// Children nests sub-commands navigated in-place when this command is
	// activated.
	Children []Command
	// Run invokes the leaf command once after closing the palette and running
	// bookkeeping (*Recent and OnRun). Groups with non-empty Children navigate
	// inward instead of calling Run.
	Run func()
}

// PaletteOptions configures CommandPalette.
type PaletteOptions struct {
	// Label names the modal command palette dialog for assistive technology;
	// "Command palette" when empty.
	Label string
	// Recent optionally points to the caller's MRU list of command IDs. When
	// provided, CommandPalette prepends executed leaf command IDs (deduplicated)
	// and ranks recent items higher.
	Recent *[]string
	// OnRun is invoked right before cmd.Run when a non-disabled leaf command is
	// activated, after the palette closes and *Recent is updated.
	OnRun func(id string)
}

type (
	commandPaletteStateKey struct{}
	commandPaletteInputKey struct{}
	commandPaletteScrollKey struct{}
)

type paletteStackFrame struct {
	key       string
	id        string
	label     string
	query     string
	activeKey string
}

type paletteState struct {
	pres             presence
	children         overlayChildTracker
	wasOpen          bool
	hadFocus         bool
	opener           weak.Pointer[ui.Handle]
	query            string
	prevQuery        string
	activeKey        string
	stack            []paletteStackFrame
	searchHandle     ui.Handle
	scroll           ui.ScrollState
	focusNext        bool
	needScrollActive bool
	pendingNav       int
	srv              ui.Services
}

type paletteMatchMetric struct {
	matched    bool
	startsWith bool
	contiguous bool
	gaps       int
	wordHits   int
	firstIdx   int
	fieldRank  int // 0=Label, 1=Keyword, 2=Group
	ranges     [][2]int
}

type paletteEntry struct {
	key             string
	cmd             Command
	disabled        bool
	groupBreadcrumb string
	sectionGroup    string
	isRecent        bool
	recentRank      int
	labelPrefix     bool
	best            paletteMatchMetric
	labelRanges     [][2]int
}

const commandPaletteRecentLimit = 32

// CommandPalette builds a modal L3 searchable command hub overlay while *open is
// true, returning a fixed zero-size host element that stores all palette UI
// state (query, navigation stack, highlight, scroll) per window in ui.Local
// with zero package-global state.
//
// Activating a parent Command with Children pushes into that sub-level without
// closing the palette or running callbacks; Escape pops back up one level with
// its prior query and selection intact until reaching the root, where Escape or
// scrim click closes the palette and restores focus cleanly. Activating an
// enabled leaf closes *open first, updates *Recent and calls OnRun, and then
// invokes cmd.Run once.
func CommandPalette(c *ui.Context, open *bool, commands []Command, opts ...PaletteOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: CommandPalette takes at most one PaletteOptions")
	}
	var o PaletteOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	host := ui.Box(c).Size(0, 0).MinWidth(0).MinHeight(0)
	if open == nil {
		return host
	}
	st := localPtr(host, commandPaletteStateKey{}, func() *paletteState { return &paletteState{} })
	st.srv = c.Services()

	if inExitingOverlay(c) {
		if *open {
			*open = false
		}
		st.children.clearAll()
	} else {
		registerChildOverlayOpen(c, open)
	}

	isOpen := *open
	if !st.wasOpen && isOpen {
		st.opener = captureOverlayOpener(c)
		st.stack = st.stack[:0]
		st.query = ""
		st.prevQuery = ""
		st.activeKey = ""
		st.scroll.Y = 0
		st.focusNext = true
		st.needScrollActive = false
		st.pendingNav = 0
		st.hadFocus = false
	}

	th := CurrentTheme(c)
	cs := th.Colors
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	pf := st.pres.step(
		c, host, animChan1, animChan0,
		isOpen, reduce,
		th.Animation(motion.DefaultSpatial),
		th.Animation(motion.DefaultEffects),
	)

	if st.wasOpen && !isOpen {
		st.children.clearAll()
		if st.hadFocus {
			restorePopoverFocus(c, &st.opener)
		}
		st.opener = weak.Pointer[ui.Handle]{}
		st.hadFocus = false
		st.pendingNav = 0
	}
	st.wasOpen = isOpen

	if !pf.visible {
		return host
	}

	exiting := pf.exiting
	winW, winH := c.Size()
	if !isPositiveFiniteF32(winW) {
		winW = 800
	}
	if !isPositiveFiniteF32(winH) {
		winH = 600
	}

	panelW := min(float32(560), max(float32(220), winW-32))
	maxH := min(float32(460), max(float32(180), winH-72))
	topPad := clampF32(winH*0.11, 16, 72)
	if topPad+maxH > winH-16 {
		topPad = max(12, winH-maxH-16)
	}

	levelCmds, parentDisabled := resolvePaletteLevel(commands, &st.stack)
	entries := buildPaletteEntries(levelCmds, parentDisabled, st.query, o.Recent)

	if st.query != st.prevQuery {
		st.prevQuery = st.query
		st.activeKey = firstEnabledPaletteKey(entries)
		st.scroll.Y = 0
	}

	// Ensure activeKey points to an enabled entry whenever at least one exists.
	activeIdx := indexOfEnabledPaletteKey(entries, st.activeKey)
	if activeIdx < 0 {
		firstIdx := indexOfFirstEnabledPalette(entries)
		if firstIdx >= 0 {
			st.activeKey = entries[firstIdx].key
			activeIdx = firstIdx
		} else {
			st.activeKey = ""
		}
	}

	scrim := cs.Scrim
	if scrim.A == 0 {
		scrim = ui.RGB(0, 0, 0)
	}
	panelBg := SurfaceColorForElevation(th, tokens.Level3)
	radius := th.Shapes.Radius(tokens.ShapeExtraLarge)
	radii := [4]float32{radius, radius, radius, radius}
	hcW, hcCol := highContrastBorder(th)
	hairline := resolveHairlineColor(th, panelBg)
	label := labelOr(o.Label, "Command palette")

	var searchInput ui.Element
	var activatedEntry *paletteEntry
	var triggeredThisPass bool

	ui.Overlay(c, func() {
		back := ui.Row(c.Key(st.pres.overlayKey())).
			Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Padding(topPad, 16, 16, 16).
			Justify(ui.Center).
			AlignItems(ui.Start).
			Background(scrim.Alpha(0.32 * clampF32(pf.scrim, 0, 1)))
		if !exiting {
			back.Modal()
		}
		back.IgnoreInput(exiting).AccessHidden(exiting)

		back.Children(func() {
			showClamped := clampF32(pf.show, 0, 1)
			scale := 0.94 + 0.06*showClamped
			panel := ui.Column(c).
				Width(panelW).
				MaxHeight(maxH).
				Clip().
				Radius(radius).
				Background(panelBg).
				TextColor(cs.OnSurface).
				Role(ui.RoleDialog).
				Label(label).
				Scale(scale, scale).
				Opacity(showClamped)
			if hcW > 0 && hcCol.A > 0 {
				panel.Border(hcW, hcCol)
			}
			attachTopSpecular(panel, th, tokens.Level3, radii)
			ApplyElevationShadows(th, panel, tokens.Level3)

			withOverlayOwner(c, &st.children, exiting, func() {
				panel.Children(func() {
					// Breadcrumb strip when drilled into a parent command group.
					if len(st.stack) > 0 {
						crumbRow := ui.Row(c).
							FillWidth().
							Padding(10, 16, 0, 16).
							Gap(6).
							AlignItems(ui.Center)
						crumbRow.Children(func() {
							parts := make([]string, 0, len(st.stack)+1)
							parts = append(parts, "Commands")
							for _, f := range st.stack {
								parts = append(parts, f.label)
							}
							crumbTxt := ui.Text(c, strings.Join(parts, " / ")).SingleLine().Shrink(1).MinWidth(0)
							applyTypeStyleWithTheme(th, crumbTxt, tokens.LabelSmall)
							crumbTxt.TextColor(cs.Primary)
						})
					}

					// Search bar header.
					searchRow := ui.Row(c).
						FillWidth().
						MinHeight(52).
						Padding(8, 16, 8, 16).
						Gap(10).
						AlignItems(ui.Center)
					searchRow.Children(func() {
						drawIconBox(c, mdicon.Search.Draw, 20, cs.OnSurfaceVariant)
						searchInput = ui.TextInputBase(c.Key(commandPaletteInputKey{}), &st.query).
							Bind(&st.searchHandle).
							Placeholder("Type a command or search...").
							Label(label).
							DimDisabled(false).
							FocusRing(false).
							Grow(1).
							MinWidth(0).
							TextColor(cs.OnSurface).
							PlaceholderColor(cs.OnSurfaceVariant).
							CaretColor(cs.Primary)
						applyTypeStyleWithTheme(th, searchInput, tokens.BodyLarge)
						searchInput.OnTextKey(func(k ui.TextKey) bool {
							if k.Mods != 0 {
								return false
							}
							switch k.Key {
							case ui.KeyUp:
								st.pendingNav--
								return true
							case ui.KeyDown:
								st.pendingNav++
								return true
							case ui.KeyHome:
								if k.Text() == "" {
									st.pendingNav = math.MinInt / 2
									return true
								}
							case ui.KeyEnd:
								if k.Text() == "" {
									st.pendingNav = math.MaxInt / 2
									return true
								}
							}
							return false
						})
						Kbd(c, KeyChord{Key: ui.KeyEscape})
					})

					if hairline.A > 0 {
						ui.Box(c).FillWidth().Height(1).Background(hairline)
					}

					// Drain any queued Up/Down/Home/End from OnTextKey before building rows
					// so highlight and ScrollIntoView apply in the very same frame.
					if !exiting && st.pendingNav != 0 {
						movePaletteSelection(st, entries, st.pendingNav)
						st.pendingNav = 0
					}

					// Also allow Up/Down/Home/End when focus lives inside the panel
					// outside TextInputBase.
					if !exiting {
						switch {
						case panel.Shortcut(0, ui.KeyUp):
							movePaletteSelection(st, entries, -1)
						case panel.Shortcut(0, ui.KeyDown):
							movePaletteSelection(st, entries, +1)
						case panel.Shortcut(0, ui.KeyHome):
							movePaletteSelection(st, entries, math.MinInt/2)
						case panel.Shortcut(0, ui.KeyEnd):
							movePaletteSelection(st, entries, math.MaxInt/2)
						}
					}

					var activeRowEl ui.Element
					scroll := ui.Scroll(c.Key(commandPaletteScrollKey{})).
						TrackScroll(&st.scroll).
						Grow(1).
						FillWidth().
						MinWidth(0).
						MinHeight(0)
					scroll.Children(func() {
						listCol := ui.Column(c).FillWidth().Padding(6, 0, 8, 0).Gap(2).Role(ui.RoleListBox)
						listCol.Children(func() {
							if len(entries) == 0 {
								empty := ui.Row(c).FillWidth().Padding(24, 16, 24, 16).Justify(ui.Center)
								empty.Children(func() {
									et := ui.Text(c, "No matching commands")
									applyTypeStyleWithTheme(th, et, tokens.BodyMedium)
									et.TextColor(cs.OnSurfaceVariant)
								})
								return
							}

							var lastGroup string
							hasQuery := strings.TrimSpace(st.query) != ""
							for i := range entries {
								entry := &entries[i]
								if !hasQuery && entry.sectionGroup != "" && entry.sectionGroup != lastGroup {
									lastGroup = entry.sectionGroup
									hdr := ui.Row(c).FillWidth().Padding(8, 16, 4, 16)
									hdr.Children(func() {
										ht := ui.Text(c, entry.sectionGroup).SingleLine()
										applyTypeStyleWithTheme(th, ht, tokens.LabelSmall)
										ht.TextColor(cs.Primary)
									})
								}

								isActive := !entry.disabled && entry.key == st.activeKey
								rowEl := buildPaletteRow(c, th, entry, isActive, reduce)
								if isActive {
									activeRowEl = rowEl
								}
								if isActive && st.needScrollActive {
									if reduce {
										rowEl.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollNearest})
									} else {
										rowEl.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollNearest, Animation: &ui.Smooth})
									}
									st.needScrollActive = false
								}
								if !exiting && !entry.disabled && rowEl.Clicked() {
									eCopy := *entry
									activatedEntry = &eCopy
									triggeredThisPass = true
								}
							}
						})
					})
					if activeRowEl.Valid() && searchInput.Valid() {
						searchInput.ActiveDescendant(activeRowEl)
					}
				})
			})

			panel.Clicked()

			if !exiting {
				if !triggeredThisPass && ((searchInput.Valid() && searchInput.Submitted()) || panel.Shortcut(0, ui.KeyEnter)) {
					if idx := indexOfEnabledPaletteKey(entries, st.activeKey); idx >= 0 {
						eCopy := entries[idx]
						activatedEntry = &eCopy
						triggeredThisPass = true
					}
				}

				composing := searchInput.Valid() && searchInput.Composing()
				if !composing && back.OverlayShortcut(0, ui.KeyEscape) {
					if len(st.stack) > 0 {
						top := st.stack[len(st.stack)-1]
						st.stack = st.stack[:len(st.stack)-1]
						st.query = top.query
						st.prevQuery = top.query
						st.activeKey = top.activeKey
						st.focusNext = true
						st.needScrollActive = true
					} else {
						*open = false
					}
				} else if back.Clicked() {
					*open = false
				}

				if st.focusNext && searchInput.Valid() {
					st.searchHandle.Focus(c)
					st.focusNext = false
				}
				if panel.FocusWithin() {
					st.hadFocus = true
				}
			}
		})
	})

	if activatedEntry != nil && !activatedEntry.disabled {
		if len(activatedEntry.cmd.Children) > 0 {
			st.stack = append(st.stack, paletteStackFrame{
				key:       activatedEntry.key,
				id:        activatedEntry.cmd.ID,
				label:     activatedEntry.cmd.Label,
				query:     st.query,
				activeKey: activatedEntry.key,
			})
			st.query = ""
			st.prevQuery = ""
			st.activeKey = ""
			st.scroll.Y = 0
			st.focusNext = true
			st.needScrollActive = true
		} else {
			*open = false
			st.wasOpen = false
			if st.hadFocus {
				restorePopoverFocus(c, &st.opener)
			}
			st.opener = weak.Pointer[ui.Handle]{}
			st.hadFocus = false
			if o.Recent != nil && activatedEntry.cmd.ID != "" {
				prependPaletteRecent(o.Recent, activatedEntry.cmd.ID)
			}
			if o.OnRun != nil {
				o.OnRun(activatedEntry.cmd.ID)
			}
			if activatedEntry.cmd.Run != nil {
				activatedEntry.cmd.Run()
			}
		}
	}

	return host
}

func buildPaletteRow(c *ui.Context, th *Theme, entry *paletteEntry, isActive, reduce bool) ui.Element {
	cs := th.Colors
	row := ui.ButtonBase(c.Key(entry.key)).
		FillWidth().
		Padding(8, 12).
		Margin(0, 8, 0, 8).
		Radius(10).
		MinHeight(40).
		DimDisabled(false).
		FocusRing(false).
		Disabled(entry.disabled).
		Role(ui.RoleOption).
		Label(entry.cmd.Label).
		AccessSelected(isActive)

	ink := cs.OnSurface
	subInk := cs.OnSurfaceVariant
	bg := ui.Transparent
	if entry.disabled {
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		subInk = ink
	} else if isActive {
		bg = cs.SecondaryContainer
		if bg.A == 0 {
			bg = cs.Primary.Alpha(0.14)
		}
		if cs.OnSecondaryContainer.A > 0 {
			ink = cs.OnSecondaryContainer
			subInk = cs.OnSecondaryContainer.Alpha(0.75)
		}
	}
	if bg.A > 0 {
		row.Background(bg)
	}
	if !entry.disabled {
		attachRippleWithContext(c, th, row, StateLayerOptions{
			Color:  ink,
			Radius: 10,
		})
	}

	hiInk := cs.Primary
	hiBg := cs.PrimaryContainer
	if hiBg.A == 0 {
		hiBg = cs.Primary.Alpha(0.18)
	}
	if entry.disabled {
		hiInk = ink
		hiBg = ui.Transparent
	} else if isActive && cs.OnPrimaryContainer.A > 0 {
		hiInk = cs.OnPrimaryContainer
	}

	row.Children(func() {
		line := ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10)
		line.Children(func() {
			titleCol := ui.Column(c).Grow(1).MinWidth(0).Gap(2)
			titleCol.Children(func() {
				if len(entry.labelRanges) > 0 {
					spans := buildPaletteHighlightSpans(entry.cmd.Label, entry.labelRanges, hiInk, hiBg)
					rt := ui.RichText(c, spans...).SingleLine().TextColor(ink).AccessHidden(true)
					applyTypeStyleWithTheme(th, rt, tokens.BodyMedium)
				} else {
					lbl := ui.Text(c, entry.cmd.Label).SingleLine().TextColor(ink).AccessHidden(true)
					applyTypeStyleWithTheme(th, lbl, tokens.BodyMedium)
				}
				if entry.groupBreadcrumb != "" {
					gt := ui.Text(c, entry.groupBreadcrumb).SingleLine().TextColor(subInk).AccessHidden(true)
					applyTypeStyleWithTheme(th, gt, tokens.LabelSmall)
				}
			})

			if entry.isRecent {
				tagBg := cs.TertiaryContainer
				tagInk := cs.OnTertiaryContainer
				if tagBg.A == 0 {
					tagBg = cs.SurfaceContainerHighest
					tagInk = subInk
				}
				if entry.disabled {
					tagBg = ui.Transparent
					tagInk = ink
				}
				tag := ui.Row(c).Padding(2, 6).Radius(6).Background(tagBg).Shrink(0).AccessHidden(true)
				tag.Children(func() {
					tt := ui.Text(c, "Recent").NoWrap().TextColor(tagInk)
					applyTypeStyleWithTheme(th, tt, tokens.LabelSmall)
				})
			}

			if entry.cmd.Shortcut.Key != ui.KeyUnknown {
				Kbd(c, entry.cmd.Shortcut)
			}
			if len(entry.cmd.Children) > 0 {
				drawIconBox(c, mdicon.ChevronRight.Draw, 18, subInk)
			}
		})
	})

	_ = reduce
	return row
}

func resolvePaletteLevel(commands []Command, stack *[]paletteStackFrame) ([]Command, bool) {
	cur := commands
	parentDisabled := false
	valid := 0
	for _, f := range *stack {
		found := -1
		for i := range cur {
			k := paletteEntryKey("", cur[i].ID, i)
			if (f.id != "" && cur[i].ID == f.id) || k == f.key {
				found = i
				break
			}
		}
		if found < 0 || len(cur[found].Children) == 0 {
			break
		}
		parentDisabled = parentDisabled || cur[found].Disabled
		cur = cur[found].Children
		valid++
	}
	if valid < len(*stack) {
		*stack = (*stack)[:valid]
	}
	return cur, parentDisabled
}

func paletteEntryKey(prefix, id string, idx int) string {
	if id != "" && prefix == "" {
		return id
	}
	if id != "" {
		return prefix + "/" + id
	}
	if prefix == "" {
		return "#" + strconv.Itoa(idx)
	}
	return prefix + "/#" + strconv.Itoa(idx)
}

func buildPaletteEntries(level []Command, parentDisabled bool, rawQuery string, recentPtr *[]string) []paletteEntry {
	recentIdx := map[string]int{}
	if recentPtr != nil {
		for i, id := range *recentPtr {
			if id != "" {
				if _, seen := recentIdx[id]; !seen {
					recentIdx[id] = i
				}
			}
		}
	}
	rankFor := func(id string) (rank int, recent bool) {
		if id == "" {
			return math.MaxInt, false
		}
		if idx, ok := recentIdx[id]; ok {
			return idx, true
		}
		return math.MaxInt, false
	}

	trimmed := strings.TrimSpace(rawQuery)
	if trimmed == "" {
		var recentEntries []paletteEntry
		var regularEntries []paletteEntry
		for i, cmd := range level {
			key := paletteEntryKey("", cmd.ID, i)
			rk, isRec := rankFor(cmd.ID)
			ent := paletteEntry{
				key:          key,
				cmd:          cmd,
				disabled:     parentDisabled || cmd.Disabled,
				sectionGroup: cmd.Group,
				isRecent:     isRec,
				recentRank:   rk,
			}
			if isRec {
				ent.sectionGroup = "Recent"
				recentEntries = append(recentEntries, ent)
			} else {
				regularEntries = append(regularEntries, ent)
			}
		}
		if len(recentEntries) > 1 {
			slices.SortStableFunc(recentEntries, func(a, b paletteEntry) int {
				return cmp.Compare(a.recentRank, b.recentRank)
			})
		}
		return append(recentEntries, regularEntries...)
	}

	qRunes := toLowerRunes([]rune(trimmed))
	var out []paletteEntry
	var walk func(cmds []Command, prefix, groupCrumb string, ancDisabled bool)
	walk = func(cmds []Command, prefix, groupCrumb string, ancDisabled bool) {
		for i, cmd := range cmds {
			key := paletteEntryKey(prefix, cmd.ID, i)
			disabled := ancDisabled || cmd.Disabled
			labelM := matchSubsequence(cmd.Label, qRunes, 0)
			best := labelM

			for _, kw := range cmd.Keywords {
				m := matchSubsequence(kw, qRunes, 1)
				if m.matched && (!best.matched || compareMatchMetric(m, best) < 0) {
					best = m
				}
			}
			if cmd.Group != "" {
				m := matchSubsequence(cmd.Group, qRunes, 2)
				if m.matched && (!best.matched || compareMatchMetric(m, best) < 0) {
					best = m
				}
			}

			if best.matched {
				rk, isRec := rankFor(cmd.ID)
				crumb := cmd.Group
				if groupCrumb != "" {
					if crumb != "" && crumb != groupCrumb {
						crumb = groupCrumb + " / " + crumb
					} else {
						crumb = groupCrumb
					}
				}
				out = append(out, paletteEntry{
					key:             key,
					cmd:             cmd,
					disabled:        disabled,
					groupBreadcrumb: crumb,
					isRecent:        isRec,
					recentRank:      rk,
					labelPrefix:     labelM.matched && labelM.startsWith,
					best:            best,
					labelRanges:     labelM.ranges,
				})
			}

			if len(cmd.Children) > 0 {
				nextCrumb := cmd.Label
				if groupCrumb != "" {
					nextCrumb = groupCrumb + " / " + cmd.Label
				}
				walk(cmd.Children, key, nextCrumb, disabled)
			}
		}
	}
	walk(level, "", "", parentDisabled)

	slices.SortStableFunc(out, func(a, b paletteEntry) int {
		// 1. Label startsWith prefix
		if a.labelPrefix != b.labelPrefix {
			if a.labelPrefix {
				return -1
			}
			return 1
		}
		// 2. Match contiguity (contiguous > fewer gaps > more word boundary hits > earlier start > Label vs Keyword/Group)
		if c := compareMatchMetric(a.best, b.best); c != 0 {
			return c
		}
		// 3. Recent MRU rank
		if a.recentRank != b.recentRank {
			return cmp.Compare(a.recentRank, b.recentRank)
		}
		// 4. ID lexicographical order
		return cmp.Compare(a.cmd.ID, b.cmd.ID)
	})

	return out
}

func toLowerRunes(rs []rune) []rune {
	out := make([]rune, len(rs))
	for i, r := range rs {
		out[i] = unicode.ToLower(r)
	}
	return out
}

func isWordBoundaryAt(orig []rune, i int) bool {
	if i <= 0 {
		return true
	}
	prev := orig[i-1]
	switch prev {
	case ' ', '\t', '/', '-', '_', '.', ':':
		return true
	}
	return unicode.IsLower(prev) && unicode.IsUpper(orig[i])
}

func matchSubsequence(target string, qRunes []rune, fieldRank int) paletteMatchMetric {
	if target == "" || len(qRunes) == 0 {
		return paletteMatchMetric{}
	}
	orig := []rune(target)
	low := toLowerRunes(orig)
	qn := len(qRunes)
	if len(low) < qn {
		return paletteMatchMetric{}
	}

	// Fast path: check contiguous substring matches first, preferring start of
	// string, then word boundary, then earliest occurrence.
	bestSub := -1
	bestSubScore := -1
	for start := 0; start <= len(low)-qn; start++ {
		if low[start] != qRunes[0] {
			continue
		}
		eq := true
		for j := 1; j < qn; j++ {
			if low[start+j] != qRunes[j] {
				eq = false
				break
			}
		}
		if !eq {
			continue
		}
		sc := 0
		if start == 0 {
			sc = 2
		} else if isWordBoundaryAt(orig, start) {
			sc = 1
		}
		if bestSub < 0 || sc > bestSubScore {
			bestSub = start
			bestSubScore = sc
			if sc == 2 {
				break
			}
		}
	}
	if bestSub >= 0 {
		hits := 0
		for j := 0; j < qn; j++ {
			if isWordBoundaryAt(orig, bestSub+j) {
				hits++
			}
		}
		var ranges [][2]int
		if fieldRank == 0 {
			ranges = [][2]int{{bestSub, bestSub + qn}}
		}
		return paletteMatchMetric{
			matched:    true,
			startsWith: bestSub == 0,
			contiguous: true,
			gaps:       0,
			wordHits:   hits,
			firstIdx:   bestSub,
			fieldRank:  fieldRank,
			ranges:     ranges,
		}
	}

	// Subsequence match: forward greedy pass followed by backward tightening.
	pos := make([]int, qn)
	qi := 0
	for ti := 0; ti < len(low) && qi < qn; ti++ {
		if low[ti] == qRunes[qi] {
			pos[qi] = ti
			qi++
		}
	}
	if qi < qn {
		return paletteMatchMetric{}
	}
	bound := pos[qn-1]
	for qi = qn - 2; qi >= 0; qi-- {
		for ti := bound - 1; ti >= pos[qi]; ti-- {
			if low[ti] == qRunes[qi] {
				pos[qi] = ti
				break
			}
		}
		bound = pos[qi]
	}

	gaps := 0
	hits := 0
	for i, p := range pos {
		if isWordBoundaryAt(orig, p) {
			hits++
		}
		if i > 0 && p != pos[i-1]+1 {
			gaps++
		}
	}
	var ranges [][2]int
	if fieldRank == 0 {
		ranges = mergePaletteRuneRanges(pos)
	}
	return paletteMatchMetric{
		matched:    true,
		startsWith: false,
		contiguous: false,
		gaps:       gaps,
		wordHits:   hits,
		firstIdx:   pos[0],
		fieldRank:  fieldRank,
		ranges:     ranges,
	}
}

func compareMatchMetric(a, b paletteMatchMetric) int {
	if a.contiguous != b.contiguous {
		if a.contiguous {
			return -1
		}
		return 1
	}
	if a.gaps != b.gaps {
		return cmp.Compare(a.gaps, b.gaps)
	}
	if a.fieldRank != b.fieldRank {
		return cmp.Compare(a.fieldRank, b.fieldRank)
	}
	if a.wordHits != b.wordHits {
		return cmp.Compare(b.wordHits, a.wordHits)
	}
	return cmp.Compare(a.firstIdx, b.firstIdx)
}

func mergePaletteRuneRanges(pos []int) [][2]int {
	if len(pos) == 0 {
		return nil
	}
	ranges := make([][2]int, 0, len(pos))
	start := pos[0]
	end := pos[0] + 1
	for i := 1; i < len(pos); i++ {
		if pos[i] == end {
			end++
		} else {
			ranges = append(ranges, [2]int{start, end})
			start = pos[i]
			end = pos[i] + 1
		}
	}
	ranges = append(ranges, [2]int{start, end})
	return ranges
}

func buildPaletteHighlightSpans(label string, ranges [][2]int, hiInk, hiBg ui.Color) []ui.Span {
	if label == "" || len(ranges) == 0 {
		return []ui.Span{{Text: label}}
	}
	orig := []rune(label)
	spans := make([]ui.Span, 0, len(ranges)*2+1)
	cursor := 0
	for _, rg := range ranges {
		s := max(0, min(rg[0], len(orig)))
		e := max(s, min(rg[1], len(orig)))
		if s > cursor {
			spans = append(spans, ui.Span{Text: string(orig[cursor:s])})
		}
		if e > s {
			spans = append(spans, ui.Span{
				Text:       string(orig[s:e]),
				Color:      hiInk,
				Background: hiBg,
				Weight:     700,
				Radius:     3,
			})
		}
		cursor = e
	}
	if cursor < len(orig) {
		spans = append(spans, ui.Span{Text: string(orig[cursor:])})
	}
	return spans
}

func firstEnabledPaletteKey(entries []paletteEntry) string {
	for i := range entries {
		if !entries[i].disabled {
			return entries[i].key
		}
	}
	return ""
}

func indexOfFirstEnabledPalette(entries []paletteEntry) int {
	for i := range entries {
		if !entries[i].disabled {
			return i
		}
	}
	return -1
}

func indexOfEnabledPaletteKey(entries []paletteEntry, key string) int {
	if key == "" {
		return -1
	}
	for i := range entries {
		if !entries[i].disabled && entries[i].key == key {
			return i
		}
	}
	return -1
}

func movePaletteSelection(st *paletteState, entries []paletteEntry, delta int) {
	var enabled []int
	curPos := -1
	for i := range entries {
		if entries[i].disabled {
			continue
		}
		if entries[i].key == st.activeKey {
			curPos = len(enabled)
		}
		enabled = append(enabled, i)
	}
	if len(enabled) == 0 {
		st.activeKey = ""
		return
	}
	switch {
	case delta <= math.MinInt/4:
		curPos = 0
	case delta >= math.MaxInt/4:
		curPos = len(enabled) - 1
	case curPos < 0:
		if delta < 0 {
			curPos = len(enabled) - 1
		} else {
			curPos = 0
		}
	default:
		n := len(enabled)
		curPos = ((curPos+delta)%n + n) % n
	}
	st.activeKey = entries[enabled[curPos]].key
	st.needScrollActive = true
}

func prependPaletteRecent(recent *[]string, id string) {
	if recent == nil || id == "" {
		return
	}
	dst := make([]string, 0, min(commandPaletteRecentLimit, len(*recent)+1))
	dst = append(dst, id)
	for _, old := range *recent {
		if old != "" && old != id {
			dst = append(dst, old)
			if len(dst) >= commandPaletteRecentLimit {
				break
			}
		}
	}
	*recent = dst
}
