package md3e

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// ShellLayout selects the high-level chrome arrangement of AppShell on
// Medium and Expanded viewports.
type ShellLayout uint8

const (
	// TopBarAcross spans the TitleBar across the full window width at the top,
	// with Navigation and Content arranged below it.
	TopBarAcross ShellLayout = iota
	// SidebarToTop spans the Navigation sidebar to the top edge of the window
	// (automatically reserving c.TitleBar() physical start safe insets when
	// native caption buttons overlap), with TitleBar above the Content column.
	SidebarToTop
)

// AppShellOptions configures AppShell. The zero value uses TopBarAcross layout
// and preserves the window's current zoom factor.
type AppShellOptions struct {
	// Layout chooses between TopBarAcross and SidebarToTop on Medium/Expanded
	// windows. Both modes keep Content under the exact same parent element chain
	// so editors, scroll positions, and focus survive layout changes.
	Layout ShellLayout
	// TitleBar builds the optional top bar (typically WindowTitleBar).
	TitleBar func()
	// Navigation builds the optional navigation widget (typically
	// NavigationSidebar or NavigationRail). On WindowCompact, AppShell moves the
	// navigation slot to the bottom edge so NavigationSidebar projects cleanly
	// as a bottom bar.
	Navigation func()
	// Status builds the optional bottom bar (typically StatusBar).
	Status func()
	// Zoom optionally applies a content zoom factor via c.SetZoom once per
	// change. Zero preserves the window's current zoom factor.
	Zoom float32
}

type (
	shellNavSlotKey    struct{}
	shellNavSafeTopKey struct{}
	shellNavMeasKey    struct{}
	shellStatusSlotKey struct{}
)

type shellScopeEntry struct {
	srv               ui.Services
	vibrancy          bool
	titleOverVibrancy bool
	compact           bool
	sidebarToTop      bool
	navReported       bool
	navWidth          float32
	titleLeftTrim     float32
	titleRightTrim    float32
	titleBarAvailW    float32
	hasTitleBarAvailW bool
}

var (
	shellScopeMu sync.Mutex
	shellScopes  []shellScopeEntry
)

func pushShellScope(entry shellScopeEntry) func() {
	shellScopeMu.Lock()
	shellScopes = append(shellScopes, entry)
	shellScopeMu.Unlock()
	return func() {
		shellScopeMu.Lock()
		if n := len(shellScopes); n > 0 {
			shellScopes = shellScopes[:n-1]
		}
		shellScopeMu.Unlock()
	}
}

func findShellScopeLocked(srv ui.Services) *shellScopeEntry {
	for i := len(shellScopes) - 1; i >= 0; i-- {
		if shellScopes[i].srv == srv {
			return &shellScopes[i]
		}
	}
	return nil
}

func inShellVibrancy(c *ui.Context) bool {
	if c == nil {
		return false
	}
	srv := c.Services()
	shellScopeMu.Lock()
	s := findShellScopeLocked(srv)
	v := s != nil && s.vibrancy
	shellScopeMu.Unlock()
	return v
}

func inAppShellCompact(c *ui.Context) bool {
	if c == nil {
		return false
	}
	srv := c.Services()
	shellScopeMu.Lock()
	s := findShellScopeLocked(srv)
	v := s != nil && s.compact
	shellScopeMu.Unlock()
	return v
}

func reportShellNavWidth(c *ui.Context, w float32) {
	if c == nil || !isFiniteNonNegativeF32(w) {
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		return
	}
	shellScopeMu.Lock()
	if s := findShellScopeLocked(srv); s != nil {
		s.navReported = true
		s.navWidth = w
	}
	shellScopeMu.Unlock()
}

func resolveShellTitleChrome(c *ui.Context, left, right, winW float32) (vibrantTitle bool, adjLeft, adjRight, availW float32) {
	adjLeft, adjRight, availW = left, right, winW
	if c == nil {
		return false, adjLeft, adjRight, availW
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		return false, adjLeft, adjRight, availW
	}
	shellScopeMu.Lock()
	if s := findShellScopeLocked(srv); s != nil {
		vibrantTitle = s.vibrancy && s.titleOverVibrancy
		adjLeft = max(0, left-s.titleLeftTrim)
		adjRight = max(0, right-s.titleRightTrim)
		if s.hasTitleBarAvailW {
			availW = s.titleBarAvailW
		}
	}
	shellScopeMu.Unlock()
	return vibrantTitle, adjLeft, adjRight, availW
}

// AppShell builds an integrated desktop application shell coordinating TitleBar,
// Navigation, Content, and Status regions. Across TopBarAcross, SidebarToTop,
// and WindowCompact breakpoints, Content always remains mounted under the same
// keyed Grid slot so editors, scroll positions, and focus stay intact.
//
// When c.Vibrancy() is true, AppShell sets the window root transparent so the
// native material shines through the navigation chrome while keeping Content
// backed by an opaque surface; when c.Vibrancy() is false, AppShell provides an
// opaque tonal fallback.
//
//	md3e.AppShell(c.Key("workspace"), func() {
//		app.buildContent(c)
//	}, md3e.AppShellOptions{
//		Layout: md3e.SidebarToTop,
//		Zoom:   app.zoom,
//		TitleBar: func() {
//			md3e.WindowTitleBar(c, md3e.WindowTitleBarOptions{Title: "Workspace"})
//		},
//		Navigation: func() {
//			md3e.NavigationSidebar(c, &app.dest, app.groups)
//		},
//		Status: func() {
//			md3e.StatusBar(c, func() { ui.Text(c, app.status) })
//		},
//	})
func AppShell(c *ui.Context, content func(), opts ...AppShellOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: AppShell takes at most one AppShellOptions")
	}
	var o AppShellOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	if c == nil {
		return ui.Element{}
	}

	if isPositiveFiniteF32(o.Zoom) {
		targetZoom := clampF32(o.Zoom, 0.25, 5)
		if absF32(c.Zoom()-targetZoom) > 1e-4 {
			c.SetZoom(targetZoom)
		}
	}

	th := CurrentTheme(c)
	vibrancy := c.Vibrancy()
	bg := th.Colors.Surface
	fg := th.ContentColorFor(bg)
	var contentBg ui.Color
	if vibrancy {
		c.Root().Background(ui.Transparent)
		contentBg = bg
		bg = ui.Transparent
	}

	winW, _ := c.Size()
	class := WindowSizeClassForWidth(winW)

	var sideNav func() (float32, bool)
	var bottomNav func()
	if o.Navigation != nil {
		if class != WindowCompact {
			sideNav = func() (float32, bool) {
				srv := c.Services()
				pop := pushShellScope(shellScopeEntry{
					srv:          srv,
					vibrancy:     vibrancy,
					sidebarToTop: o.Layout == SidebarToTop,
				})
				o.Navigation()
				shellScopeMu.Lock()
				var w float32
				var ok bool
				if n := len(shellScopes); n > 0 && shellScopes[n-1].srv == srv {
					w = shellScopes[n-1].navWidth
					ok = shellScopes[n-1].navReported
				}
				shellScopeMu.Unlock()
				pop()
				return w, ok
			}
		} else {
			bottomNav = func() {
				pop := pushShellScope(shellScopeEntry{
					srv:      c.Services(),
					vibrancy: vibrancy,
					compact:  true,
				})
				defer pop()
				o.Navigation()
			}
		}
	}

	return buildShellLayoutCore(c, shellLayoutCoreOptions{
		layout:         o.Layout,
		class:          class,
		winW:           winW,
		bg:             bg,
		fg:             fg,
		vibrancy:       vibrancy,
		contentBg:      contentBg,
		titleBar:       o.TitleBar,
		sideNavigation: sideNav,
		bottomNav:      bottomNav,
		status:         o.Status,
		content:        content,
	})
}

type shellLayoutCoreOptions struct {
	layout         ShellLayout
	class          WindowSizeClass
	winW           float32
	bg             ui.Color
	fg             ui.Color
	vibrancy       bool
	contentBg      ui.Color
	prepare        func(root ui.Element)
	titleBar       func()
	sideNavigation func() (float32, bool)
	bottomNav      func()
	status         func()
	content        func()
	fab            func()
}

// buildShellLayoutCore is the single shared Grid layout engine used by both
// AppShell and AdaptiveScaffold. Because Title, Navigation, Content, Status,
// and BottomNav remain direct keyed children of the same Grid root across all
// ShellLayout and WindowSizeClass transitions, Content never switches parent
// chains.
func buildShellLayoutCore(c *ui.Context, o shellLayoutCoreOptions) ui.Element {
	root := ui.Grid(c).
		Fill().
		MinWidth(0).
		MinHeight(0).
		ColumnTracks(ui.FitContent(), ui.Fr(1)).
		RowTracks(ui.FitContent(), ui.Fr(1), ui.FitContent(), ui.FitContent()).
		Background(o.bg).
		TextColor(o.fg)

	if o.prepare != nil {
		o.prepare(root)
	}

	srv := c.Services()
	tb := c.TitleBar()
	rtl := c.Direction() == ui.RightToLeft

	root.Children(func() {
		liveNavW := float32(0)

		buildSideNav := func() {
			if o.sideNavigation == nil {
				return
			}
			navSlot := ui.Column(c.Key(shellNavSlotKey{})).
				ColumnStart(1).
				ColumnSpan(1).
				MinWidth(0).
				MinHeight(0).
				Shrink(0)
			if o.layout == SidebarToTop {
				navSlot.RowStart(1).RowSpan(2)
			} else {
				navSlot.RowStart(2).RowSpan(1)
			}
			lastNavW := ui.Local(navSlot, shellNavMeasKey{}, func() float32 { return 0 })
			var reported bool
			navSlot.Children(func() {
				startInset := sanitizeNonNegF32(tb.Left)
				if rtl {
					startInset = sanitizeNonNegF32(tb.Right)
				}
				if o.layout == SidebarToTop && tb.Height > 0 && startInset > 0 {
					ui.Box(c.Key(shellNavSafeTopKey{})).
						FillWidth().
						Height(sanitizeNonNegF32(tb.Height)).
						Shrink(0).
						DragWindow()
				}
				var w float32
				w, reported = o.sideNavigation()
				if reported && isFiniteNonNegativeF32(w) {
					liveNavW = w
				} else {
					if lb := navSlot.LayoutBounds(); lb.W > 0 {
						*lastNavW = lb.W
					}
					liveNavW = *lastNavW
				}
			})
			if !reported {
				builtW := liveNavW
				navSlot.DrawOver(func(_ *ui.Painter, r ui.Rect) {
					if r.W > 0 && absF32(r.W-builtW) > 0.5 {
						*lastNavW = r.W
						srv.Invalidate()
					}
				})
			}
		}

		buildTitleBar := func() {
			if o.titleBar == nil {
				return
			}
			titleSlot := ui.Box(c.Key(adaptiveHeaderKey{})).
				RowStart(1).
				RowSpan(1).
				FillWidth().
				MinWidth(0).
				Shrink(0)
			var trimLeft, trimRight float32
			titleAvailW := o.winW
			if o.layout == SidebarToTop && o.sideNavigation != nil {
				titleSlot.ColumnStart(2).ColumnSpan(1)
				titleAvailW = max(0, o.winW-liveNavW)
				if rtl {
					trimRight = liveNavW
				} else {
					trimLeft = liveNavW
				}
			} else {
				titleSlot.ColumnStart(1).ColumnSpan(2)
			}
			titleSlot.Children(func() {
				pop := pushShellScope(shellScopeEntry{
					srv:               srv,
					vibrancy:          o.vibrancy,
					titleOverVibrancy: o.vibrancy && (o.layout == TopBarAcross || o.sideNavigation == nil),
					titleLeftTrim:     trimLeft,
					titleRightTrim:    trimRight,
					titleBarAvailW:    titleAvailW,
					hasTitleBarAvailW: true,
				})
				defer pop()
				o.titleBar()
			})
		}

		if o.layout == SidebarToTop {
			buildSideNav()
			buildTitleBar()
		} else {
			buildTitleBar()
			buildSideNav()
		}

		contentSlot := ui.Box(c.Key(adaptiveContentKey{})).
			Fill().
			RowStart(2).
			RowSpan(1).
			MinWidth(0).
			MinHeight(0)
		if o.sideNavigation != nil {
			contentSlot.ColumnStart(2).ColumnSpan(1)
		} else {
			contentSlot.ColumnStart(1).ColumnSpan(2)
		}
		if o.contentBg.A > 0 {
			contentSlot.Background(o.contentBg)
		}
		contentW := max(0, o.winW-liveNavW)
		contentSlot.Children(func() {
			withContentWidth(c, contentW, func() {
				if o.content != nil {
					o.content()
				}
				if o.fab != nil {
					ui.Box(c.Key(adaptiveFABKey{})).
						Attach(ui.AnchorBottomEnd, ui.AnchorBottomEnd).
						End(16).
						Bottom(16).
						Children(o.fab)
				}
			})
		})

		if o.status != nil {
			ui.Box(c.Key(shellStatusSlotKey{})).
				ColumnStart(1).
				ColumnSpan(2).
				RowStart(3).
				RowSpan(1).
				FillWidth().
				Shrink(0).
				Children(o.status)
		}

		if o.bottomNav != nil {
			ui.Box(c.Key(adaptiveNavBarKey{})).
				ColumnStart(1).
				ColumnSpan(2).
				RowStart(4).
				RowSpan(1).
				FillWidth().
				Shrink(0).
				Children(o.bottomNav)
		}
	})
	return root
}
