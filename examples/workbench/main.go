package main

import (
	"fmt"
	"log"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

const (
	pageMonitor  = 0
	pageMedia    = 1
	pageDocs     = 2
	pageSettings = 3

	sampleInterval = 500 * time.Millisecond
)

type seedPreset struct {
	name  string
	color ui.Color
}

var seedPresets = []seedPreset{
	{"Nebula", ui.Hex("#6750A4")},
	{"Amber", ui.Hex("#D97706")},
	{"Teal", ui.Hex("#0D9488")},
	{"Rose", ui.Hex("#E11D48")},
	{"Emerald", ui.Hex("#059669")},
}

type variantPreset struct {
	label   string
	variant tokens.Variant
}

var variantPresets = []variantPreset{
	{"TonalSpot", tokens.TonalSpot},
	{"Expressive", tokens.Expressive},
	{"Fidelity", tokens.Fidelity},
	{"Monochrome", tokens.Monochrome},
}

var densityNames = []string{"Comfort", "Desktop", "Compact"}

var surfaceStyleNames = []string{"Neutral", "Tonal"}

type workspaceTab struct {
	id     string
	kind   string // "monitor", "media", "docs", "settings"
	title  string
	icon   md3e.IconDraw
	pinned bool
	dirty  bool
	router *ui.Router
}

type themeSignature struct {
	seed            ui.Color
	variantIdx      int
	surfaceStyleIdx int
	dark            bool
	densityIdx      int
	reduce          bool
}

type appState struct {
	win           *mygo.Window
	hasSyncedWin  bool
	syncedWinDark bool
	syncedWinBg   ui.Color

	page            int
	seedIdx         int
	variantIdx      int
	surfaceStyleIdx int
	dark            bool
	densityIdx      int
	pinned          bool
	reduce          bool
	rtl             bool

	theme *md3e.Theme
	sig   themeSignature
	dirty bool

	navID           string
	sidebarExpanded bool
	tabs            []*workspaceTab
	activeTabID     string
	nextTabSeq      int

	settingsCommitted workbenchSettings
	settingsDraft     workbenchSettings

	paletteOpen      bool
	recentCommands   []string
	closeConfirmOpen bool
	pendingCloseTab  string

	findOpen        bool
	findQuery       string
	findReplace     string
	findCase        bool
	findRegex       bool
	findCurrent     int
	lastFindQuery   string
	lastFindCase    bool
	lastFindRegex   bool
	lastFindCurrent int

	monFiltersOpen bool
	pendingToasts  []md3e.SnackbarOptions

	mon         *monitorState
	media       *mediaState
	mediaScroll ui.ScrollState
	docs        *docsState
}

func newApp() *appState {
	initSettings := defaultWorkbenchSettings()
	a := &appState{
		page:              pageMonitor,
		seedIdx:           initSettings.seedIdx,
		variantIdx:        initSettings.variantIdx,
		surfaceStyleIdx:   initSettings.surfaceIdx,
		dark:              initSettings.darkMode,
		densityIdx:        initSettings.densityIdx,
		reduce:            initSettings.reduceMotion,
		rtl:               initSettings.rtlMode,
		navID:             "monitor",
		sidebarExpanded:   false, // Default 56 DIP icon-only collapsed Rail (§3.3)
		activeTabID:       "ws-monitor",
		nextTabSeq:        1,
		settingsCommitted: initSettings.clone(),
		settingsDraft:     initSettings.clone(),
		mon:               newMonitorState(),
		media:             newMediaState(),
		docs:              newDocsState(),
	}
	a.tabs = []*workspaceTab{
		{
			id:     "ws-monitor",
			kind:   "monitor",
			title:  "Monitor",
			icon:   symbols.Router.Draw,
			pinned: true,
			router: ui.NewRouter("/monitor"),
		},
		{
			id:     "ws-media",
			kind:   "media",
			title:  "Media",
			icon:   symbols.Album.Draw,
			pinned: true,
			router: ui.NewRouter("/media"),
		},
		{
			id:     "ws-docs",
			kind:   "docs",
			title:  "Docs",
			icon:   symbols.Article.Draw,
			pinned: false,
			router: ui.NewRouter("/docs"),
		},
	}
	return a
}

func pageIndexForKind(kind string) int {
	switch kind {
	case "media":
		return pageMedia
	case "docs":
		return pageDocs
	case "settings":
		return pageSettings
	default:
		return pageMonitor
	}
}

func kindTitle(kind string) string {
	switch kind {
	case "media":
		return "Media"
	case "docs":
		return "Docs"
	case "settings":
		return "Settings"
	default:
		return "Monitor"
	}
}

func kindIcon(kind string) md3e.IconDraw {
	switch kind {
	case "media":
		return symbols.Album.Draw
	case "docs":
		return symbols.Article.Draw
	case "settings":
		return symbols.Settings.Draw
	default:
		return symbols.Router.Draw
	}
}

func (a *appState) activeTab() *workspaceTab {
	for _, t := range a.tabs {
		if t.id == a.activeTabID {
			return t
		}
	}
	if len(a.tabs) > 0 {
		a.activeTabID = a.tabs[0].id
		return a.tabs[0]
	}
	return nil
}

func (a *appState) activateTab(id string) {
	for _, t := range a.tabs {
		if t.id == id {
			a.activeTabID = t.id
			a.navID = t.kind
			a.page = pageIndexForKind(t.kind)
			a.mon.inspectorOpen = false
			a.dirty = true
			return
		}
	}
}

func (a *appState) selectNav(kind string) {
	if cur := a.activeTab(); cur != nil && cur.kind == kind {
		a.navID = kind
		a.page = pageIndexForKind(kind)
		if cur.router.Path() != "/"+kind {
			cur.router.Push("/" + kind)
		}
		return
	}
	for _, t := range a.tabs {
		if t.kind == kind {
			a.activateTab(t.id)
			return
		}
	}
	a.nextTabSeq++
	tabID := fmt.Sprintf("ws-%s-%d", kind, a.nextTabSeq)
	tab := &workspaceTab{
		id:     tabID,
		kind:   kind,
		title:  kindTitle(kind),
		icon:   kindIcon(kind),
		pinned: false,
		router: ui.NewRouter("/" + kind),
	}
	a.tabs = append(a.tabs, tab)
	a.syncTabDirtyState()
	a.activateTab(tabID)
}

func (a *appState) openNewWorkspaceTab() {
	a.nextTabSeq++
	tab := &workspaceTab{
		id:     fmt.Sprintf("ws-monitor-%d", a.nextTabSeq),
		kind:   "monitor",
		title:  fmt.Sprintf("Monitor %d", a.nextTabSeq),
		icon:   symbols.Router.Draw,
		pinned: false,
		router: ui.NewRouter("/monitor"),
	}
	a.tabs = append(a.tabs, tab)
	a.activateTab(tab.id)
}

func (a *appState) requestCloseTab(id string) {
	for _, t := range a.tabs {
		if t.id == id {
			if t.dirty {
				a.pendingCloseTab = id
				a.closeConfirmOpen = true
				a.dirty = true
				return
			}
			a.closeTabImmediate(id)
			return
		}
	}
}

func (a *appState) closeTabImmediate(id string) {
	idx := -1
	for i, t := range a.tabs {
		if t.id == id {
			idx = i
			if t.kind == "settings" {
				a.settingsDraft = a.settingsCommitted.clone()
			} else if t.kind == "docs" && a.docs != nil {
				if doc := a.docs.activeDoc(); doc != nil {
					doc.edited = false
				}
			}
			break
		}
	}
	if idx < 0 {
		return
	}
	a.tabs = append(a.tabs[:idx], a.tabs[idx+1:]...)
	if len(a.tabs) == 0 {
		a.nextTabSeq++
		a.tabs = []*workspaceTab{{
			id:     fmt.Sprintf("ws-monitor-%d", a.nextTabSeq),
			kind:   "monitor",
			title:  "Monitor",
			icon:   symbols.Router.Draw,
			pinned: true,
			router: ui.NewRouter("/monitor"),
		}}
	}
	if a.activeTabID == id {
		nextIdx := min(idx, len(a.tabs)-1)
		a.activateTab(a.tabs[nextIdx].id)
	}
	a.dirty = true
}

func (a *appState) pinTab(id string, pinned bool) {
	for _, t := range a.tabs {
		if t.id == id {
			t.pinned = pinned
			break
		}
	}
	pinnedTabs := make([]*workspaceTab, 0, len(a.tabs))
	unpinnedTabs := make([]*workspaceTab, 0, len(a.tabs))
	for _, t := range a.tabs {
		if t.pinned {
			pinnedTabs = append(pinnedTabs, t)
		} else {
			unpinnedTabs = append(unpinnedTabs, t)
		}
	}
	a.tabs = append(pinnedTabs, unpinnedTabs...)
	a.dirty = true
}

func (a *appState) moveTab(id, beforeID string) {
	from := -1
	for i, t := range a.tabs {
		if t.id == id {
			from = i
			break
		}
	}
	if from < 0 {
		return
	}
	moving := a.tabs[from]
	rest := append(a.tabs[:from], a.tabs[from+1:]...)
	if beforeID == "" {
		insertAt := len(rest)
		if moving.pinned {
			insertAt = 0
			for insertAt < len(rest) && rest[insertAt].pinned {
				insertAt++
			}
		}
		a.tabs = append(rest[:insertAt], append([]*workspaceTab{moving}, rest[insertAt:]...)...)
		a.dirty = true
		return
	}
	target := len(rest)
	for i, t := range rest {
		if t.id == beforeID {
			target = i
			break
		}
	}
	a.tabs = append(rest[:target], append([]*workspaceTab{moving}, rest[target:]...)...)
	a.dirty = true
}

func (a *appState) syncTabDirtyState() {
	sDirty := a.settingsDirty()
	var docEdited bool
	if a.docs != nil {
		if doc := a.docs.activeDoc(); doc != nil {
			docEdited = doc.edited
		}
	}
	for _, t := range a.tabs {
		switch t.kind {
		case "settings":
			t.dirty = sDirty
		case "docs":
			t.dirty = docEdited
		}
	}
}

func (a *appState) enqueueToast(msg md3e.SnackbarOptions) {
	a.pendingToasts = append(a.pendingToasts, msg)
}

func (a *appState) density() tokens.Density {
	switch a.densityIdx {
	case 1:
		return tokens.DensityDesktop
	case 2:
		return tokens.DensityCompact
	default:
		return tokens.DensityComfortable
	}
}

func (a *appState) activeSeed() ui.Color {
	if a.page == pageMedia && a.media != nil && a.media.followCoverTheme {
		if s := a.media.activeCoverSeed(); s.A > 0 {
			return s
		}
	}
	if a.settingsCommitted.customSeedActive && a.settingsCommitted.customSeedColor.A > 0 {
		return a.settingsCommitted.customSeedColor
	}
	return seedPresets[clampIndex(a.seedIdx, len(seedPresets))].color
}

func (a *appState) surfaceStyle() tokens.SurfaceStyle {
	if a.surfaceStyleIdx == 1 {
		return tokens.SurfaceTonal
	}
	return tokens.SurfaceNeutral
}

func (a *appState) currentTheme() *md3e.Theme {
	seed := a.activeSeed()
	sig := themeSignature{
		seed:            seed,
		variantIdx:      a.variantIdx,
		surfaceStyleIdx: a.surfaceStyleIdx,
		dark:            a.dark,
		densityIdx:      a.densityIdx,
		reduce:          a.reduce,
	}
	if a.theme != nil && a.sig == sig {
		return a.theme
	}
	a.theme = md3e.ThemeFromSeed(seed, md3e.ThemeOptions{
		Variant:      variantPresets[clampIndex(a.variantIdx, len(variantPresets))].variant,
		SurfaceStyle: a.surfaceStyle(),
		Dark:         a.dark,
		Density:      a.density(),
		ReduceMotion: a.reduce,
	})
	a.sig = sig
	return a.theme
}

func (a *appState) intervalDuration() time.Duration {
	ms := a.settingsCommitted.sampleIntervalMs
	if ms < 100 {
		return sampleInterval
	}
	return time.Duration(ms) * time.Millisecond
}

func (a *appState) view(c *ui.Context) {
	if a.dirty {
		c.Invalidate()
		a.dirty = false
	}

	if c.Shortcut(ui.Cmd, ui.KeyK) {
		a.paletteOpen = !a.paletteOpen
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) {
		a.findOpen = !a.findOpen
	}

	a.syncTabDirtyState()
	now := c.Now()
	tab := a.activeTab()
	kind := "monitor"
	if tab != nil {
		kind = tab.kind
	}
	a.page = pageIndexForKind(kind)

	if a.page == pageMonitor {
		a.mon.advanceIfDue(now)
	} else {
		a.mon.lastTick = time.Time{}
	}
	if a.page == pageMedia && a.media != nil {
		a.media.advanceIfDue(now)
	} else if a.media != nil {
		a.media.pauseVideo()
		a.media.lightboxOpen = false
		a.media.videoFullscreen = false
		a.media.lastAudioTick = time.Time{}
	}
	if a.page == pageDocs && a.docs != nil {
		a.docs.advanceIfDue(now)
	} else if a.docs != nil {
		a.docs.pauseStream()
	}

	th := a.currentTheme()
	a.syncWindowTheme(th)

	dir := c.Direction()
	if a.rtl {
		dir = ui.RightToLeft
	}

	ui.Box(c).Fill().Direction(dir).Children(func() {
		md3e.AnimatedThemeScope(c, th, func() {
			a.buildShell(c, th, tab)
			a.buildOverlays(c)
		}).Fill()
	})

	if a.page == pageMonitor {
		a.mon.scheduleNext(c, c.Now())
	} else if a.page == pageMedia && a.media != nil {
		a.media.scheduleNext(c, c.Now())
	} else if a.page == pageDocs && a.docs != nil {
		a.docs.scheduleNext(c, c.Now())
	}
}

func (a *appState) buildShell(c *ui.Context, th *md3e.Theme, tab *workspaceTab) {
	cs := th.Colors
	class := md3e.WindowSizeClassOf(c)

	md3e.AppShell(c.Key("workbench-shell"), func() {
		ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(cs.Surface).Children(func() {
			a.workspaceTabBar(c, cs, tab, class)
			a.activeFindBar(c, tab)

			if tab != nil {
				md3e.RouterView(c.Key("router-"+tab.id), tab.router, func(r *ui.Route) {
					switch {
					case r.Match("/media"):
						r.Title("Media Studio")
						a.mediaView(c)
					case r.Match("/docs"):
						r.Title("Docs Reader")
						a.docsView(c)
					case r.Match("/settings"):
						r.Title("Workbench Settings")
						a.settingsView(c)
					default:
						r.Title("Traffic & Process Monitor")
						a.monitorView(c)
					}
				}).Fill()
			}
		})
	}, md3e.AppShellOptions{
		Layout: md3e.TopBarAcross,
		TitleBar: func() {
			a.titleBar(c, tab, class)
		},
		Navigation: func() {
			md3e.NavigationSidebar(c.Key("workbench-nav"), &a.navID, a.navGroups(), md3e.SidebarOptions{
				Label:         "Workbench sections",
				Expanded:      &a.sidebarExpanded,
				IconOnlyWidth: 56,
				OnSelected: func(id string) {
					a.selectNav(id)
					a.dirty = true
				},
				Footer: func() {
					label := "Expand sidebar"
					icon := symbols.MenuOpen.Draw
					if a.sidebarExpanded {
						label = "Collapse sidebar"
						icon = symbols.Menu.Draw
					}
					if md3e.IconButton(c.Key("sidebar-toggle"), label, icon, md3e.IconButtonOptions{
						Variant: md3e.IconButtonStandard,
						Size:    tokens.SizeXS,
					}).Clicked() {
						a.sidebarExpanded = !a.sidebarExpanded
						a.dirty = true
					}
				},
			})
		},
		Status: func() {
			a.statusBar(c, cs)
		},
	})
}

func (a *appState) navGroups() []md3e.NavGroup {
	return []md3e.NavGroup{
		{
			ID:    "workspace",
			Label: "Workspace",
			Items: []md3e.NavItem{
				{ID: "monitor", Label: "Monitor", Icon: symbols.Router.Draw},
				{ID: "media", Label: "Media", Icon: symbols.Album.Draw},
				{ID: "docs", Label: "Docs", Icon: symbols.Article.Draw},
			},
		},
		{
			ID:    "system",
			Label: "System",
			Items: []md3e.NavItem{
				{ID: "settings", Label: "Settings", Icon: symbols.Settings.Draw},
			},
		},
	}
}

func (a *appState) workspaceTabBar(c *ui.Context, cs tokens.ColorScheme, tab *workspaceTab, class md3e.WindowSizeClass) {
	docTabs := make([]md3e.DocumentTab, len(a.tabs))
	for i, t := range a.tabs {
		docTabs[i] = md3e.DocumentTab{
			ID:     t.id,
			Title:  t.title,
			Icon:   t.icon,
			Dirty:  t.dirty,
			Pinned: t.pinned,
		}
	}

	ui.Row(c).
		FillWidth().
		MinWidth(0).
		Background(cs.SurfaceContainerLowest).
		Padding(4, 10, 4, 10).
		Gap(8).
		AlignItems(ui.Center).
		Children(func() {
			if tab != nil && class != md3e.WindowCompact {
				md3e.HistoryButtons(c.Key("tab-history"), tab.router)
			}
			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				md3e.TabStrip(c.Key("workspace-tabs"), &a.activeTabID, docTabs, md3e.TabStripOptions{
					Label: "Open workspaces",
					OnSelect: func(id string) {
						a.activateTab(id)
					},
					OnNew: func() {
						a.openNewWorkspaceTab()
					},
					OnRequestClose: func(id string) {
						a.requestCloseTab(id)
					},
					OnPin: func(id string, pinned bool) {
						a.pinTab(id, pinned)
					},
					OnMove: func(id, beforeID string) {
						a.moveTab(id, beforeID)
					},
					OnDetach: func(id string, at ui.Point) {
						a.enqueueToast(md3e.SnackbarOptions{
							Message: fmt.Sprintf("Detached tab %s at (%.0f, %.0f)", id, at.X, at.Y),
						})
					},
				})
			})
		})
}

func (a *appState) activeFindBar(c *ui.Context, tab *workspaceTab) {
	if !a.findOpen || tab == nil {
		return
	}
	matches := 0
	var replacePtr *string
	var onReplace func(all bool)

	switch tab.kind {
	case "monitor":
		matches = a.mon.syncFindMatches(a.findOpen, a.findQuery, a.findCase, a.findRegex)
		if matches > 0 && a.findCurrent >= matches {
			a.findCurrent = matches - 1
		}
		if a.findQuery != a.lastFindQuery ||
			a.findCase != a.lastFindCase ||
			a.findRegex != a.lastFindRegex ||
			a.findCurrent != a.lastFindCurrent {
			a.lastFindQuery = a.findQuery
			a.lastFindCase = a.findCase
			a.lastFindRegex = a.findRegex
			a.lastFindCurrent = a.findCurrent
			if matches > 0 {
				a.mon.jumpToFindMatch(a.findCurrent)
			}
		}
	case "docs":
		doc := a.docs.activeDoc()
		if doc != nil {
			matches = countStringMatches(doc.content, a.findQuery, a.findCase, a.findRegex)
			if matches > 0 && a.findCurrent >= matches {
				a.findCurrent = matches - 1
			}
			replacePtr = &a.findReplace
			onReplace = func(all bool) {
				prev := doc.content
				updated, changed := replaceStringMatches(doc.content, a.findQuery, a.findReplace, a.findCase, a.findRegex, all)
				if !changed {
					return
				}
				doc.content = updated
				doc.edited = doc.content != doc.defaultContent
				a.syncTabDirtyState()
				a.dirty = true
				msg := "Replaced match in " + doc.fileName
				if all {
					msg = "Replaced all matches in " + doc.fileName
				}
				a.enqueueToast(md3e.SnackbarOptions{
					Message:     msg,
					ActionLabel: "Undo",
					OnAction: func() {
						doc.content = prev
						doc.edited = doc.content != doc.defaultContent
						a.syncTabDirtyState()
						a.dirty = true
					},
				})
			}
		}
	case "media":
		matches = a.countMediaMatches()
	}

	ui.Box(c).FillWidth().Padding(6, 12, 0, 12).Children(func() {
		md3e.FindBar(c.Key("workbench-findbar"), &a.findOpen, &a.findQuery, matches, &a.findCurrent, md3e.FindOptions{
			CaseSensitive: &a.findCase,
			Regex:         &a.findRegex,
			Replacement:   replacePtr,
			OnReplace:     onReplace,
		})
	})
}

func (a *appState) countMediaMatches() int {
	if a.findQuery == "" || a.media == nil {
		return 0
	}
	needle := a.findQuery
	if !a.findCase && !a.findRegex {
		needle = strings.ToLower(needle)
	}
	matches := 0
	for i := range a.media.artworks {
		title := a.media.artworks[i].title
		if a.findCase {
			if strings.Contains(title, needle) {
				matches++
			}
		} else if strings.Contains(strings.ToLower(title), needle) {
			matches++
		}
	}
	return matches
}

func (a *appState) titleBar(c *ui.Context, tab *workspaceTab, class md3e.WindowSizeClass) ui.Element {
	var win md3e.WindowController
	if a.win != nil {
		win = a.win
	}
	showControls := win != nil && (runtime.GOOS != "darwin" || c.TitleBar().Height <= 0)
	title := "MyGo MD3E Workbench — Monitor"
	if tab != nil {
		title = "MyGo MD3E Workbench — " + tab.title
	}

	return md3e.WindowTitleBar(c, md3e.WindowTitleBarOptions{
		Title:              title,
		Height:             40,
		Divider:            false, // §3.3 borderless titlebar
		Window:             win,
		ShowWindowControls: showControls,
		Pinned:             &a.pinned,
		Trailing: func() ui.Element {
			return ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				btn := md3e.Button(c.Key("cmd-palette-trigger"), "Commands", md3e.ButtonOptions{
					Variant:     md3e.ButtonTonal,
					Size:        tokens.SizeXS,
					LeadingIcon: symbols.Search.Draw,
					Label:       "Command palette",
				})
				if btn.Clicked() {
					a.paletteOpen = true
				}
				if class != md3e.WindowCompact {
					md3e.Kbd(c, md3e.KeyChord{Mods: ui.Cmd, Key: ui.KeyK})
				}
			})
		},
	})
}

func (a *appState) statusBar(c *ui.Context, cs tokens.ColorScheme) {
	statusText := "Engine running · Simulated 2 Hz"
	if !a.mon.running {
		statusText = "Engine paused"
	}
	md3e.StatusBar(c, func() {
		ui.Text(c.Key("engine-status-text"), statusText).
			Role(ui.RoleStatus).
			TextColor(cs.OnSurfaceVariant)
	}, md3e.StatusBarOptions{
		Trailing: func() {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				md3e.TextWith(c, fmt.Sprintf("Heap %s · %s", a.mon.mem.heapText, seedPresets[clampIndex(a.seedIdx, len(seedPresets))].name), md3e.TextOptions{
					Role:        tokens.LabelSmall,
					Mono:        true,
					TabularNums: true,
					Color:       cs.OnSurfaceVariant,
				})
			})
		},
	})
}

func (a *appState) buildOverlays(c *ui.Context) {
	md3e.CommandPalette(c.Key("workbench-palette"), &a.paletteOpen, a.commands(c), md3e.PaletteOptions{
		Label:  "Command palette",
		Recent: &a.recentCommands,
	})

	md3e.ConfirmDialog(c.Key("confirm-close-dirty"), &a.closeConfirmOpen, md3e.ConfirmDialogOptions{
		Headline:       "Discard unsaved changes?",
		SupportingText: "This workspace tab contains edits that have not been saved yet.",
		ConfirmLabel:   "Close anyway",
		CancelLabel:    "Keep editing",
		Destructive:    true,
		DismissOnScrim: true,
		OnConfirm: func() {
			id := a.pendingCloseTab
			a.pendingCloseTab = ""
			a.closeTabImmediate(id)
		},
		OnCancel: func() {
			a.pendingCloseTab = ""
		},
	})

	for _, msg := range a.pendingToasts {
		md3e.PostSnackbar(c, msg)
	}
	a.pendingToasts = a.pendingToasts[:0]

	toastCorner := ui.AnchorBottom
	md3e.ToastStack(c.Key("workbench-toasts"), md3e.ToastStackOptions{
		Corner:   &toastCorner,
		MaxWidth: 360,
	})
}

func (a *appState) commands(c *ui.Context) []md3e.Command {
	return []md3e.Command{
		{
			ID:       "nav.monitor",
			Label:    "Go to Monitor",
			Group:    "Navigation",
			Keywords: []string{"traffic", "ledger", "connections"},
			Run:      func() { a.selectNav("monitor"); a.dirty = true },
		},
		{
			ID:       "nav.media",
			Label:    "Go to Media Studio",
			Group:    "Navigation",
			Keywords: []string{"audio", "video", "gallery"},
			Run:      func() { a.selectNav("media"); a.dirty = true },
		},
		{
			ID:       "nav.docs",
			Label:    "Go to Docs Reader",
			Group:    "Navigation",
			Keywords: []string{"markdown", "guide", "outline"},
			Run:      func() { a.selectNav("docs"); a.dirty = true },
		},
		{
			ID:       "nav.settings",
			Label:    "Open Settings",
			Group:    "Navigation",
			Keywords: []string{"theme", "preferences", "density"},
			Run:      func() { a.selectNav("settings"); a.dirty = true },
		},
		{
			ID:    "ws.new_tab",
			Label: "New Workspace Tab",
			Group: "Workspace",
			Run:   func() { a.openNewWorkspaceTab() },
		},
		{
			ID:    "ws.sidebar",
			Label: "Toggle Navigation Sidebar",
			Group: "Workspace",
			Run: func() {
				a.sidebarExpanded = !a.sidebarExpanded
				a.dirty = true
			},
		},
		{
			ID:       "find.open",
			Label:    "Find in Workspace",
			Group:    "Edit",
			Shortcut: md3e.KeyChord{Mods: ui.Cmd, Key: ui.KeyF},
			Run: func() {
				a.findOpen = !a.findOpen
				a.dirty = true
			},
		},
		{
			ID:    "mon.toggle",
			Label: "Pause / Resume Engine",
			Group: "Monitor",
			Run: func() {
				a.mon.running = !a.mon.running
				if !a.mon.running {
					a.mon.lastTick = time.Time{}
				}
				a.dirty = true
			},
		},
		{
			ID:    "mon.gc",
			Label: "Run Go Runtime GC",
			Group: "Monitor",
			Run: func() {
				a.mon.triggerGC()
				a.enqueueToast(md3e.SnackbarOptions{
					Message: fmt.Sprintf("GC complete · Live heap %s", a.mon.mem.heapText),
				})
			},
		},
		{
			ID:    "theme.menu",
			Label: "Theme & Appearance",
			Group: "Appearance",
			Children: []md3e.Command{
				{
					ID:    "theme.nebula",
					Label: "Seed: Nebula (#6750A4)",
					Group: "Seed Palette",
					Run:   func() { a.applySeedQuick(0) },
				},
				{
					ID:    "theme.amber",
					Label: "Seed: Amber (#D97706)",
					Group: "Seed Palette",
					Run:   func() { a.applySeedQuick(1) },
				},
				{
					ID:    "theme.rose",
					Label: "Seed: Rose (#E11D48)",
					Group: "Seed Palette",
					Run:   func() { a.applySeedQuick(3) },
				},
				{
					ID:    "theme.dark",
					Label: "Toggle Dark Mode",
					Group: "Mode",
					Run: func() {
						a.settingsDraft.darkMode = !a.settingsCommitted.darkMode
						a.commitSettingsDraft()
					},
				},
				{
					ID:    "theme.reduce",
					Label: "Toggle Reduce Motion",
					Group: "Accessibility",
					Run: func() {
						a.settingsDraft.reduceMotion = !a.settingsCommitted.reduceMotion
						a.commitSettingsDraft()
					},
				},
			},
		},
	}
}

func (a *appState) applySeedQuick(idx int) {
	a.settingsDraft.seedIdx = clampIndex(idx, len(seedPresets))
	a.settingsDraft.customSeedActive = false
	a.settingsDraft.customSeedColor = seedPresets[a.settingsDraft.seedIdx].color
	a.commitSettingsDraft()
}

func (a *appState) syncWindowTheme(th *md3e.Theme) {
	if a.win == nil || a.win.IsDestroyed() || th == nil {
		return
	}
	bg := th.Colors.Surface
	if !a.hasSyncedWin || a.syncedWinBg != bg {
		a.win.SetBackgroundColor(formatHexRGB(bg))
		a.syncedWinBg = bg
	}
	if !a.hasSyncedWin || a.syncedWinDark != th.Dark {
		src := mygo.ThemeLight
		if th.Dark {
			src = mygo.ThemeDark
		}
		mygo.Theme.SetSource(src)
		a.syncedWinDark = th.Dark
	}
	a.hasSyncedWin = true
}

func formatHexRGB(c ui.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func countStringMatches(haystack, query string, caseSens, regexMode bool) int {
	if query == "" || haystack == "" {
		return 0
	}
	if regexMode {
		pat := query
		if !caseSens {
			pat = "(?i)" + query
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return 0
		}
		return len(re.FindAllStringIndex(haystack, -1))
	}
	if caseSens {
		return strings.Count(haystack, query)
	}
	return strings.Count(strings.ToLower(haystack), strings.ToLower(query))
}

func replaceStringMatches(haystack, query, repl string, caseSens, regexMode, all bool) (string, bool) {
	if query == "" {
		return haystack, false
	}
	if regexMode {
		pat := query
		if !caseSens {
			pat = "(?i)" + query
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return haystack, false
		}
		if !re.MatchString(haystack) {
			return haystack, false
		}
		if all {
			return re.ReplaceAllString(haystack, repl), true
		}
		loc := re.FindStringIndex(haystack)
		if loc == nil {
			return haystack, false
		}
		return haystack[:loc[0]] + repl + haystack[loc[1]:], true
	}
	if all {
		if caseSens {
			if !strings.Contains(haystack, query) {
				return haystack, false
			}
			return strings.ReplaceAll(haystack, query, repl), true
		}
		re := regexp.MustCompile("(?i)" + regexp.QuoteMeta(query))
		if !re.MatchString(haystack) {
			return haystack, false
		}
		return re.ReplaceAllString(haystack, repl), true
	}
	if caseSens {
		idx := strings.Index(haystack, query)
		if idx < 0 {
			return haystack, false
		}
		return haystack[:idx] + repl + haystack[idx+len(query):], true
	}
	idx := strings.Index(strings.ToLower(haystack), strings.ToLower(query))
	if idx < 0 {
		return haystack, false
	}
	return haystack[:idx] + repl + haystack[idx+len(query):], true
}

func main() {
	a := newApp()
	defer a.media.close()
	initTheme := a.currentTheme()
	mygo.Theme.SetSource(mygo.ThemeDark)
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:             "MyGo MD3E Workbench",
			Width:             1280,
			Height:            800,
			MinWidth:          420,
			MinHeight:         540,
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: runtime.GOOS != "darwin",
			BackgroundColor:   formatHexRGB(initTheme.Colors.Surface),
			Content:           ui.View(a.view),
		})
		a.syncedWinDark = initTheme.Dark
		a.syncedWinBg = initTheme.Colors.Surface
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
