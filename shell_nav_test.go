package md3e

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

func TestNavigationRailIconOnlyToggleAndFooter(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density: tokens.DensityDesktop,
	})
	dests := []NavigationDestination{
		{Label: "Inbox", Icon: mdicon.Add.Draw},
		{Label: "Search", Icon: mdicon.Search.Draw},
		{Label: "Pinned", Icon: mdicon.Pin.Draw},
	}
	selected := 0
	expanded := false
	footerClicks := 0

	tt := navigationCanvas(th, 720, 460, func(c *ui.Context) {
		ui.Row(c).FillHeight().Children(func() {
			NavigationRail(c.Key("rail"), dests, NavigationRailOptions{
				Selected:      &selected,
				Expanded:      &expanded,
				IconOnlyWidth: 56,
				ShowToggle:    true,
				Label:         "Workspace rail",
				Footer: func() {
					if Button(c.Key("foot"), "Sync", ButtonOptions{
						Variant: ButtonText,
						Size:    tokens.SizeXS,
					}).Clicked() {
						footerClicks++
					}
				},
			})
		})
	})
	tt.Advance(time.Second)

	rail, ok := tt.AccessByRole(ui.RoleNavigation, "Workspace rail")
	if !ok {
		t.Fatal("expected Workspace rail landmark")
	}
	if math.Abs(float64(rail.Bounds.W-56)) > 0.5 {
		t.Fatalf("icon-only collapsed rail width = %.1f, want 56", rail.Bounds.W)
	}
	// Icon-only mode must not render visible short/long label text nodes while collapsed
	// (only the button's accessible label exists in tt.Texts()).
	countLabel := func(s string) int {
		n := 0
		for _, txt := range tt.Texts() {
			if txt == s {
				n++
			}
		}
		return n
	}
	if countLabel("Inbox") != 1 || countLabel("Search") != 1 {
		t.Fatalf("collapsed IconOnlyWidth rail should hide text nodes, got texts %q", tt.Texts())
	}
	// Footer renders and is interactive.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Sync"); !ok {
		t.Fatal("expected Footer Sync button in Access tree")
	}
	if err := tt.Click("Sync"); err != nil {
		t.Fatalf("click Footer Sync: %v", err)
	}
	if footerClicks != 1 {
		t.Fatalf("footerClicks = %d, want 1", footerClicks)
	}

	// Hovering collapsed icon-only destination shows PlainTooltip after tooltip delay.
	inbox, ok := tt.AccessByRole(ui.RoleTab, "Inbox")
	if !ok {
		t.Fatal("expected Inbox tab in Access tree")
	}
	tt.Move(inbox.Bounds.X+inbox.Bounds.W/2, inbox.Bounds.Y+inbox.Bounds.H/2)
	tt.Advance(700 * time.Millisecond)
	if _, hasTip := tt.AccessByRole(ui.RoleTooltip, ""); !hasTip && countLabel("Inbox") < 2 {
		t.Fatalf("hovering collapsed icon-only destination did not show PlainTooltip, texts=%q", tt.Texts())
	}
	tt.Move(600, 400)
	tt.Advance(300 * time.Millisecond)

	// Built-in toggle button expands the rail smoothly and reveals full labels.
	toggle, ok := tt.AccessByRole(ui.RoleButton, "Expand navigation")
	if !ok {
		t.Fatal("expected Expand navigation toggle button")
	}
	if toggle.Expanded {
		t.Fatal("toggle should report Expanded=false before click")
	}
	if err := tt.Click("Expand navigation"); err != nil {
		t.Fatalf("click toggle: %v", err)
	}
	tt.Advance(time.Second)
	if !expanded {
		t.Fatal("clicking toggle did not set expanded=true")
	}
	if tt.FramePending() {
		t.Fatal("expanded rail still has pending frames after settle")
	}
	rail, _ = tt.AccessByRole(ui.RoleNavigation, "Workspace rail")
	wantExpanded := float64(tokens.DensityDesktop.NavRailExpandedWidth())
	if math.Abs(float64(rail.Bounds.W)-wantExpanded) > 0.5 {
		t.Fatalf("expanded rail width = %.1f, want %.0f", rail.Bounds.W, wantExpanded)
	}
	if countLabel("Inbox") < 2 || countLabel("Search") < 2 {
		t.Fatalf("expanded rail should render full labels, texts=%q", tt.Texts())
	}
	toggle, ok = tt.AccessByRole(ui.RoleButton, "Collapse navigation")
	if !ok || !toggle.Expanded {
		t.Fatalf("toggle after expand = (%+v, %v), want Collapse navigation with Expanded=true", toggle, ok)
	}
}

func TestNavigationRailIconOnlyClampAndReduceMotion(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		ReduceMotion: true,
	})
	expanded := false
	selected := 0
	tt := navigationCanvas(th, 600, 360, func(c *ui.Context) {
		ui.Row(c).FillHeight().Children(func() {
			NavigationRail(c.Key("clamped"), []NavigationDestination{
				{Label: "Home", Icon: mdicon.Add.Draw},
			}, NavigationRailOptions{
				Selected:      &selected,
				Expanded:      &expanded,
				IconOnlyWidth: 42, // clamps up to 56 DIP minimum
				ShowToggle:    true,
			})
		})
	})
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion rail should not schedule pending frames")
	}
	rail, _ := tt.AccessByRole(ui.RoleNavigation, "Navigation")
	if math.Abs(float64(rail.Bounds.W-56)) > 0.5 {
		t.Fatalf("clamped IconOnlyWidth = %.1f, want 56", rail.Bounds.W)
	}
	if err := tt.Click("Expand navigation"); err != nil {
		t.Fatalf("click toggle under ReduceMotion: %v", err)
	}
	if !expanded {
		t.Fatal("toggle did not expand under ReduceMotion")
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion toggle should settle with zero pending frames")
	}
}

func TestActionToolbarOverflowRovingFocusAndDisabled(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		Contrast:     tokens.ContrastHigh,
		ReduceMotion: true,
	})
	var calls []string
	barW := float32(600)

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(12).Children(func() {
				ui.Box(c).Width(barW).Children(func() {
					ActionToolbar(c.Key("actions"), []ToolbarAction{
						{ID: "new", Label: "New", Icon: mdicon.Add.Draw, Run: func() { calls = append(calls, "new") }},
						{ID: "edit", Label: "Edit", Icon: mdicon.Edit.Draw, Run: func() { calls = append(calls, "edit") }},
						{ID: "disabled", Label: "Locked", Icon: mdicon.Close.Draw, Disabled: true, Run: func() { calls = append(calls, "locked") }},
						{ID: "refresh", Label: "Refresh", Icon: mdicon.Refresh.Draw, Run: func() { calls = append(calls, "refresh") }},
						{ID: "star", Label: "Favorite", Icon: mdicon.Star.Draw, Run: func() { calls = append(calls, "star") }},
					}, ToolbarOptions{Label: "Doc actions"})
				})
			})
		}).Fill()
	}, 640, 260)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleToolbar, "Doc actions"); !ok {
		t.Fatal("expected named RoleToolbar in Access tree")
	}

	// Click visible button + test horizontal roving focus across toolbar buttons.
	if err := tt.Click("New"); err != nil {
		t.Fatalf("click New: %v", err)
	}
	if !slices.Equal(calls, []string{"new"}) {
		t.Fatalf("calls after New = %v, want [new]", calls)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(calls, []string{"new", "edit"}) {
		t.Fatalf("calls after KeyRight+Enter = %v, want [new edit]", calls)
	}

	// Shrink toolbar width so trailing items overflow into the More menu.
	barW = 190
	tt.Frame()
	if tt.HasText("Favorite") {
		t.Fatalf("expected Favorite to overflow at narrow width 190, texts=%q", tt.Texts())
	}
	if err := tt.Click("More"); err != nil {
		t.Fatalf("click toolbar overflow More button: %v", err)
	}
	menuItems := tt.Menu()
	if len(menuItems) == 0 {
		t.Fatal("expected overflow menu items when toolbar is narrow")
	}
	if err := tt.ChooseMenuItem("Favorite"); err != nil {
		t.Fatalf("choose overflow Favorite: %v (menu=%v)", err, menuItems)
	}
	if !slices.Equal(calls, []string{"new", "edit", "star"}) {
		t.Fatalf("calls after overflow Favorite = %v, want [new edit star]", calls)
	}

	// Disabled overflow action must not fire.
	if err := tt.Click("More"); err != nil {
		t.Fatalf("reopen More: %v", err)
	}
	_ = tt.ChooseMenuItem("Locked")
	if !slices.Equal(calls, []string{"new", "edit", "star"}) {
		t.Fatalf("disabled overflow item ran unexpectedly: %v", calls)
	}

	// RTL layout mirrors action order (leading "New" sits on the right of "Edit").
	barW = 600
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	newBtn, ok1 := tt.AccessByRole(ui.RoleButton, "New")
	editBtn, ok2 := tt.AccessByRole(ui.RoleButton, "Edit")
	if !ok1 || !ok2 || newBtn.Bounds.X <= editBtn.Bounds.X {
		t.Fatalf("RTL ActionToolbar did not mirror order: New=%+v Edit=%+v", newBtn.Bounds, editBtn.Bounds)
	}
}

func TestStatusBarAnnouncementsAndHighContrast(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		Contrast:     tokens.ContrastHigh,
		ReduceMotion: true,
	})
	sampleCount := 1
	discreteStatus := "Connected"

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Children(func() {
				ui.Box(c).Grow(1)
				StatusBar(c.Key("status"), func() {
					ui.Text(c, fmt.Sprintf("Rate: %d KB/s", sampleCount))
					ui.Text(c, discreteStatus).Role(ui.RoleStatus)
				}, StatusBarOptions{
					Label: "Workspace status",
					Trailing: func() {
						ui.Text(c, "UTF-8")
					},
				})
			})
		}).Fill()
	}, 600, 200)
	tt.UseScreenReader()
	tt.Frame()
	// Drain initial screen reader baseline.
	_ = tt.Announcements()

	bar, ok := tt.AccessByRole(ui.RoleRegion, "Workspace status")
	if !ok {
		t.Fatal("expected StatusBar RoleRegion landmark")
	}
	if bar.Bounds.H < 24 || bar.Bounds.H > 30 {
		t.Fatalf("StatusBar height = %.1f, want desktop 26", bar.Bounds.H)
	}

	// Continuous sampler updates outside RoleStatus must NOT trigger screen reader announcements.
	sampleCount = 42
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatalf("continuous non-RoleStatus update should not announce, got %q", got)
	}

	// Discrete state change inside RoleStatus MUST announce once.
	discreteStatus = "Disconnected"
	tt.Frame()
	if got := tt.Announcements(); !slices.Equal(got, []string{"Disconnected"}) {
		t.Fatalf("discrete RoleStatus change announcements = %q, want [Disconnected]", got)
	}

	// RTL layout mirrors leading status to the right and trailing text to the left.
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	leadingBox, okL := tt.Find("Disconnected")
	trailingBox, okT := tt.Find("UTF-8")
	if !okL || !okT || leadingBox.X <= trailingBox.X {
		t.Fatalf("RTL StatusBar did not mirror slots: leading=%+v trailing=%+v", leadingBox, trailingBox)
	}
}

func TestAppShellLayoutSwitchZoomTitleBarSafeInsetsAndVibrancy(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	layout := SidebarToTop
	zoom := float32(1.0)
	expanded := true
	dest := "inbox"
	draft := "hello"
	leadClicks := 0
	var localCounter *int
	type contentStateKey struct{}

	groups := []NavGroup{
		{
			ID:    "main",
			Label: "Workspace",
			Items: []NavItem{
				{ID: "inbox", Label: "Inbox", Icon: mdicon.Add.Draw},
				{ID: "docs", Label: "Docs", Icon: mdicon.Edit.Draw},
			},
		},
	}

	var gotContentClass WindowSizeClass
	var gotVibrancy bool
	var gotZoom float32

	tt := ui.NewTester(func(c *ui.Context) {
		gotVibrancy = c.Vibrancy()
		gotZoom = c.Zoom()
		ThemeScope(c, th, func() {
			AppShell(c.Key("shell"), func() {
				gotContentClass = ContentSizeClassOf(c)
				box := ui.Column(c.Key("editor-host")).Fill().Padding(16).Gap(8)
				localCounter = ui.Local(box, contentStateKey{}, func() int { return 0 })
				box.Children(func() {
					if Button(c.Key("inc"), "Bump").Clicked() {
						*localCounter++
					}
					TextField(c.Key("draft"), &draft, TextFieldOptions{Label: "Draft"})
				})
			}, AppShellOptions{
				Layout: layout,
				Zoom:   zoom,
				TitleBar: func() {
					WindowTitleBar(c, WindowTitleBarOptions{
						Title: "Studio",
						Leading: func() ui.Element {
							btn := Button(c.Key("tb-lead"), "Lead", ButtonOptions{
								Variant: ButtonText,
								Size:    tokens.SizeXS,
							})
							if btn.Clicked() {
								leadClicks++
							}
							return btn
						},
					})
				},
				Navigation: func() {
					NavigationSidebar(c.Key("nav"), &dest, groups, SidebarOptions{
						Expanded:      &expanded,
						IconOnlyWidth: 56,
						Label:         "Sidebar",
					})
				},
				Status: func() {
					StatusBar(c.Key("st"), func() {
						ui.Text(c, "Ready")
					})
				},
			})
		}).Fill()
	}, 1200, 720)

	tt.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Right: 48})
	tt.Frame()

	// 1. SidebarToTop protects macOS-style left safe inset above sidebar items,
	//    and Leading button in TitleBar starts right of sidebar (>= 192) without double-padding 78px.
	inboxInfo, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox")
	if !ok {
		t.Fatal("missing Inbox tree item in SidebarToTop")
	}
	if inboxInfo.Bounds.Y < 38 {
		t.Fatalf("SidebarToTop first item Y = %.1f, overlaps TitleBar safe height 38", inboxInfo.Bounds.Y)
	}
	leadInfo, ok := tt.AccessByRole(ui.RoleButton, "Lead")
	if !ok {
		t.Fatal("missing Lead button in TitleBar")
	}
	if leadInfo.Bounds.X < 192 || leadInfo.Bounds.X > 220 {
		t.Fatalf("SidebarToTop TitleBar Leading X = %.1f, expected near sidebar edge [192..220]", leadInfo.Bounds.X)
	}
	if err := tt.Click("Lead"); err != nil {
		t.Fatalf("click TitleBar Lead: %v", err)
	}
	if leadClicks != 1 {
		t.Fatalf("leadClicks = %d, want 1", leadClicks)
	}

	// 2. Collapse sidebar to 56 DIP (< tb.Left 78 DIP): TitleBar Leading must stay past 78 DIP.
	expanded = false
	tt.Frame()
	leadInfo, _ = tt.AccessByRole(ui.RoleButton, "Lead")
	if leadInfo.Bounds.X < 78 {
		t.Fatalf("with 56 DIP icon rail, TitleBar Leading X = %.1f overlaps tb.Left=78", leadInfo.Bounds.X)
	}
	expanded = true
	tt.Frame()

	// Mutate content state and focus the Draft input before layout & zoom switches.
	if err := tt.Click("Bump"); err != nil {
		t.Fatalf("click Bump: %v", err)
	}
	if err := tt.Click("Draft"); err != nil {
		t.Fatalf("focus Draft: %v", err)
	}
	tt.Type(" world")
	if draft != "hello world" || *localCounter != 1 {
		t.Fatalf("before switch: draft=%q counter=%d", draft, *localCounter)
	}

	// 3. Switch SidebarToTop -> TopBarAcross AND zoom to 150% (1200/1.5 = 800 DIP -> Medium!).
	layout = TopBarAcross
	zoom = 1.5
	tt.Frame()
	if absF32(gotZoom-1.5) > 1e-3 {
		t.Fatalf("gotZoom = %.2f, want 1.50", gotZoom)
	}
	if *localCounter != 1 || draft != "hello world" {
		t.Fatalf("state lost across layout+zoom switch: draft=%q counter=%d", draft, *localCounter)
	}
	if gotContentClass != WindowExpanded && gotContentClass != WindowMedium {
		t.Fatalf("unexpected content class at 150%% zoom: %v", gotContentClass)
	}
	// At 150% zoom on 1200px window (800 content DIP - 192 sidebar = 608 DIP), typing must still go into Draft!
	tt.Type("!")
	if draft != "hello world!" {
		t.Fatalf("Draft lost focus across layout+zoom switch, draft=%q", draft)
	}

	// 4. Zoom 200% (1200/2 = 600 DIP, minus 192 = 408 DIP -> Compact ContentSizeClassOf).
	zoom = 2.0
	tt.Frame()
	if gotContentClass != WindowCompact {
		t.Fatalf("at 200%% zoom (600 - 192 = 408 DIP), ContentSizeClassOf = %v, want WindowCompact", gotContentClass)
	}
	// Resetting Zoom to 0 keeps current window zoom (2.0).
	zoom = 0
	tt.Frame()
	if absF32(gotZoom-2.0) > 1e-3 {
		t.Fatalf("Zoom:0 unexpectedly changed zoom from 2.0 to %.2f", gotZoom)
	}

	// 5. Vibrancy enabled vs disabled fallback.
	zoom = 1.0
	tt.SetZoom(1.0)
	tt.SetVibrancy(true)
	tt.Frame()
	if !gotVibrancy {
		t.Fatal("expected c.Vibrancy() == true after tt.SetVibrancy(true)")
	}
	tt.SetVibrancy(false)
	tt.Frame()
	if gotVibrancy {
		t.Fatal("expected c.Vibrancy() == false after tt.SetVibrancy(false)")
	}
	// Non-vibrant window still draws opaque Surface background on shell.
	img := tt.Image()
	px := img.RGBAAt(10, 10)
	if px.A != 255 {
		t.Fatalf("non-vibrant fallback shell pixel alpha = %d, want opaque 255", px.A)
	}
}

func TestAppShellScopesStayWithTheirWindowAcrossOverlappingBuilds(t *testing.T) {
	var otherServices ui.Services
	var otherCompact bool
	other := ui.NewTester(func(c *ui.Context) {
		otherServices = c.Services()
		otherCompact = inAppShellCompact(c)
		ui.Box(c)
	}, 420, 240)
	other.Frame()

	var otherScopeActive bool
	t.Cleanup(func() {
		if otherScopeActive {
			shellScopes.pop(otherServices)
		}
	})
	var firstContentWidth float32
	var measured bool
	primary := ui.NewTester(func(c *ui.Context) {
		AppShell(c, func() {
			if !measured {
				firstContentWidth, measured = scopedContentWidth(c)
			}
			ui.Box(c).Fill()
		}, AppShellOptions{
			Navigation: func() {
				ui.Box(c).Width(192).FillHeight()
				reportShellNavWidth(c, 192)
				if !otherScopeActive {
					// Leave the other window's build scope active while the
					// primary window completes its navigation and content.
					shellScopes.push(otherServices, shellScopeEntry{compact: true})
					otherScopeActive = true
				}
			},
		})
	}, 900, 400)
	primary.Frame()
	if !measured || firstContentWidth != 708 {
		t.Errorf("first content width=%g (measured=%t), want 708", firstContentWidth, measured)
	}
	other.Frame()
	if !otherCompact {
		t.Error("completing the primary build removed the other window's scope")
	}
}

func TestNavigationSidebarProjectionsTypeSelectInsertAndFocus(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	selected := "files"
	expanded := true
	groupOpen := true
	var selectedCalls []string
	var menuCalls int

	groups := []NavGroup{
		{
			ID:    "core",
			Label: "Core",
			Items: []NavItem{
				{ID: "home", Label: "Home", Icon: mdicon.Add.Draw},
				{
					ID:    "files",
					Label: "Files",
					Badge: "7",
					Icon:  mdicon.Edit.Draw,
					Menu: func(m *ui.Menu) {
						if m.Item("Reveal").Chosen() {
							menuCalls++
						}
					},
				},
				{ID: "settings", Label: "Settings", Icon: mdicon.Search.Draw},
			},
		},
		{
			ID:    "extra",
			Label: "Extra",
			Open:  &groupOpen,
			Items: []NavItem{
				{ID: "logs", Label: "Logs", Icon: mdicon.Refresh.Draw},
				{ID: "metrics", Label: "Metrics", Icon: mdicon.Star.Draw},
				{ID: "alerts", Label: "Alerts", Icon: mdicon.ErrorOutline.Draw},
			},
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			AppShell(c.Key("app"), func() {
				ui.Column(c).Fill().Padding(16).Children(func() {
					Button(c.Key("outside"), "OutsideBtn")
				})
			}, AppShellOptions{
				Navigation: func() {
					NavigationSidebar(c.Key("sidebar"), &selected, groups, SidebarOptions{
						Label:         "Main",
						Expanded:      &expanded,
						IconOnlyWidth: 56,
						OnSelected: func(id string) {
							selectedCalls = append(selectedCalls, id)
						},
						Footer: func() {
							Text(c, "v1.0", tokens.LabelSmall)
						},
					})
				},
			})
		}).Fill()
	}, 1000, 620)
	tt.Frame()

	// 1. Click Files, verify context menu, then type-select "s" -> Enter chooses Settings.
	if err := tt.RightClick("Files"); err != nil {
		t.Fatalf("right click Files: %v", err)
	}
	if err := tt.ChooseMenuItem("Reveal"); err != nil {
		t.Fatalf("choose Reveal context menu item: %v", err)
	}
	if menuCalls != 1 {
		t.Fatalf("menuCalls = %d, want 1", menuCalls)
	}
	if err := tt.Click("Files"); err != nil {
		t.Fatalf("click Files: %v", err)
	}
	// Move focus onto tree item and use type-select 's' -> Settings, then Space/Enter to select.
	tt.Key(0, ui.KeyS)
	if !tt.Focused("Settings") {
		t.Fatalf("type-select 's' did not focus Settings, texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "settings" {
		t.Fatalf("selected = %q after Enter on Settings, want settings", selected)
	}

	// 2. Insert a new item BEFORE item #2 ("files"): selected ID & focus on "settings" must survive.
	groups[0].Items = []NavItem{
		{ID: "home", Label: "Home", Icon: mdicon.Add.Draw},
		{ID: "pinned", Label: "Pinned", Icon: mdicon.Pin.Draw},
		groups[0].Items[1],
		groups[0].Items[2],
	}
	tt.Frame()
	if selected != "settings" || !tt.Focused("Settings") {
		t.Fatalf("after inserting before item #2: selected=%q focusedSettings=%v", selected, tt.Focused("Settings"))
	}

	// 3. Collapse sidebar Tree -> IconOnly Rail while focus is on "Settings": focus transfers to Rail item "Settings".
	expanded = false
	tt.Frame()
	nav, _ := tt.AccessByRole(ui.RoleNavigation, "Main")
	if absF32(nav.Bounds.W-56) > 0.5 {
		t.Fatalf("collapsed sidebar width = %.1f, want 56", nav.Bounds.W)
	}
	if !tt.Focused("Settings") {
		t.Fatal("focus on Settings did not transfer from Tree to collapsed Rail projection")
	}

	// 4. Focus OutsideBtn in Content, then expand back to Tree: focus must STAY on OutsideBtn.
	if err := tt.Click("OutsideBtn"); err != nil {
		t.Fatalf("click OutsideBtn: %v", err)
	}
	expanded = true
	tt.Frame()
	if !tt.Focused("OutsideBtn") {
		t.Fatal("expanding sidebar stole focus from OutsideBtn")
	}

	// 5. Collapsible group focus evacuation: focus Logs, collapse Extra -> focus moves to Extra header.
	if err := tt.Click("Logs"); err != nil {
		t.Fatalf("click Logs: %v", err)
	}
	tt.Key(0, ui.KeyLeft) // TreeBase Left on open branch or child -> parent/collapse
	if !groupOpen {
		// In case Left closed group directly when on group; otherwise click header.
	}
	if groupOpen {
		if err := tt.Click("Extra"); err != nil {
			t.Fatalf("click Extra header to collapse: %v", err)
		}
	}
	if groupOpen {
		t.Fatal("expected Extra group to collapse")
	}
	if !tt.Focused("Extra") {
		t.Fatal("collapsing Extra group should return child focus to Extra header")
	}
	groupOpen = true
	tt.Frame()

	// 6. WindowCompact (< 600 DIP): projects as bottom NavigationBar with 4 tabs + "More" menu for overflow items.
	tt.SetSize(480, 620)
	tt.Frame()
	nav, _ = tt.AccessByRole(ui.RoleNavigation, "Main")
	if absF32(nav.Bounds.W-480) > 1 {
		t.Fatalf("Compact bottom nav width = %.1f, want 480", nav.Bounds.W)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); !ok {
		t.Fatal("expected More overflow menu button in Compact projection with >5 items")
	}
	if tt.HasText("Alerts") {
		t.Fatalf("overflow item Alerts must not be rendered inline in Compact bar before opening More, texts=%q", tt.Texts())
	}
	// Selecting Alerts via the More MenuBase popup updates selected.
	if err := tt.Click("More"); err != nil {
		t.Fatalf("click More in Compact bar: %v", err)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Alerts"); !ok {
		t.Fatalf("expected Alerts menu item inside More popup, texts=%q", tt.Texts())
	}
	if err := tt.Click("Alerts"); err != nil {
		t.Fatalf("click Alerts in More popup: %v", err)
	}
	if selected != "alerts" {
		t.Fatalf("selected = %q after choosing Alerts from More menu, want alerts", selected)
	}

	// 7. Standalone RTL NavigationSidebar mirrors Tree and Rail to physical right.
	tt.SetSize(1000, 620)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	nav, _ = tt.AccessByRole(ui.RoleNavigation, "Main")
	if nav.Bounds.X < 750 {
		t.Fatalf("RTL sidebar X = %.1f, expected on physical right (>= 750)", nav.Bounds.X)
	}
}

func sidebarItemInfo(t *testing.T, tt *ui.Tester, name string, role ui.Role) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("%q (role=%v) not in the access tree", name, role)
	}
	return info
}

func TestNavigationSidebarHeaderTreeIndicatorAndProjectionCarry(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density: tokens.DensityDesktop,
	})
	cs := th.Colors
	selected := "alerts"
	expanded := true
	groupOpen := true

	groups := []NavGroup{
		{
			ID:    "core",
			Label: "Core",
			Items: []NavItem{
				{ID: "home", Label: "Home", Icon: mdicon.Add.Draw},
				{ID: "files", Label: "Files", Icon: mdicon.Edit.Draw},
				{ID: "settings", Label: "Settings", Icon: mdicon.Search.Draw},
			},
		},
		{
			ID:    "extra",
			Label: "Extra",
			Open:  &groupOpen,
			Items: []NavItem{
				{ID: "logs", Label: "Logs", Icon: mdicon.Refresh.Draw},
				{ID: "alerts", Label: "Alerts", Icon: mdicon.ErrorOutline.Draw},
			},
		},
	}

	tt := navigationCanvas(th, 720, 420, func(c *ui.Context) {
		ui.Row(c).FillHeight().Children(func() {
			NavigationSidebar(c.Key("sb"), &selected, groups, SidebarOptions{
				Label:         "Sidebar",
				Expanded:      &expanded,
				IconOnlyWidth: 56,
				Header: func() {
					ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).Children(func() {
						Text(c, "WorkspaceHeader", tokens.TitleSmall, true)
					})
				},
				Footer: func() {
					Text(c, "FooterSlot", tokens.LabelSmall)
				},
			})
		})
	})

	// 1. Frame 0 lands immediately on bottom group item "alerts" below sticky Header and above Footer.
	if tt.FramePending() {
		t.Fatal("initial NavigationSidebar Tree mount left pending animation frames")
	}
	hdrR, okHdr := tt.Find("WorkspaceHeader")
	footR, okFoot := tt.Find("FooterSlot")
	homeInfo := sidebarItemInfo(t, tt, "Home", ui.RoleTreeItem)
	alertsInfo := sidebarItemInfo(t, tt, "Alerts", ui.RoleTreeItem)
	nav, _ := tt.AccessByRole(ui.RoleNavigation, "Sidebar")
	if !okHdr || !okFoot {
		t.Fatalf("expected Header and Footer slots, got okHdr=%v okFoot=%v", okHdr, okFoot)
	}
	if !(hdrR.Y+hdrR.H <= homeInfo.Bounds.Y && alertsInfo.Bounds.Y+alertsInfo.Bounds.H <= footR.Y) {
		t.Fatalf("expected Header above items and Footer below items: hdr=%+v home=%+v alerts=%+v foot=%+v",
			hdrR, homeInfo.Bounds, alertsInfo.Bounds, footR)
	}

	probeX0 := int(alertsInfo.Bounds.X + 20)
	probeX1 := int(alertsInfo.Bounds.X + 40)
	barX0 := int(alertsInfo.Bounds.X + 1)
	barX1 := int(alertsInfo.Bounds.X + 7)
	_, _, a0Cnt := verticalColorSpan(tt.Image(), probeX0, probeX1, int(alertsInfo.Bounds.Y), int(alertsInfo.Bounds.Y+alertsInfo.Bounds.H), cs.SecondaryContainer, 14)
	if a0Cnt == 0 {
		t.Fatal("initial Tree pill did not paint on selected Alerts row")
	}
	bar0Min, bar0Max, bar0Cnt := verticalColorSpan(tt.Image(), barX0, barX1, int(alertsInfo.Bounds.Y), int(alertsInfo.Bounds.Y+alertsInfo.Bounds.H), cs.Primary, 16)
	if bar0Cnt == 0 {
		t.Fatal("initial Tree leading Primary accent bar did not paint on Alerts row")
	}
	barRestH := float32(bar0Max - bar0Min + 1)
	if barRestH < 15 || barRestH > 21 {
		t.Fatalf("initial Tree resting Primary bar height = %.1f, want within [15, 21]", barRestH)
	}

	// 2. Switching destination in Tree ("alerts" -> "home") stretches the leading
	// Primary accent bar elastically across intermediate rows while each row's
	// SecondaryContainer capsule cross-fades cleanly in place (no multi-row smear).
	homeCenterY := homeInfo.Bounds.Y + homeInfo.Bounds.H*0.5
	alertsCenterY := alertsInfo.Bounds.Y + alertsInfo.Bounds.H*0.5
	settingsInfo := sidebarItemInfo(t, tt, "Settings", ui.RoleTreeItem)
	if err := tt.Click("Home"); err != nil {
		t.Fatalf("click Home in Tree: %v", err)
	}
	if !tt.FramePending() {
		t.Fatal("switching Tree destination did not schedule sliding animation frames")
	}
	tt.Advance(48 * time.Millisecond)
	barMidMin, barMidMax, barMidCnt := verticalColorSpan(tt.Image(), barX0, barX1, 0, 420, cs.Primary, 16)
	if barMidCnt == 0 {
		t.Fatal("Tree elastic Primary accent bar disappeared mid-flight")
	}
	barMidH := float32(barMidMax - barMidMin + 1)
	if barMidH <= barRestH*1.5 {
		t.Fatalf("Tree mid-flight Primary bar height = %.1f, want elastic stretch > %.1f (1.5x rest %.1f)",
			barMidH, barRestH*1.5, barRestH)
	}
	barMidCenterY := float32(barMidMin+barMidMax) * 0.5
	if !(barMidCenterY > homeCenterY+10 && barMidCenterY < alertsCenterY-10) {
		t.Fatalf("Tree mid-flight Primary bar center Y = %.1f, want strictly between Home %.1f and Alerts %.1f",
			barMidCenterY, homeCenterY, alertsCenterY)
	}
	if _, _, midSmear := verticalColorSpan(tt.Image(), probeX0, probeX1, int(settingsInfo.Bounds.Y), int(settingsInfo.Bounds.Y+settingsInfo.Bounds.H), cs.SecondaryContainer, 14); midSmear != 0 {
		t.Fatalf("Tree mid-flight SecondaryContainer smeared across intermediate Settings row (%d pixels)", midSmear)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("Tree sliding indicator kept requesting frames after settle")
	}
	barEndMin, barEndMax, barEndCnt := verticalColorSpan(tt.Image(), barX0, barX1, 0, 420, cs.Primary, 16)
	if barEndCnt == 0 || absF32(float32(barEndMax-barEndMin+1)-barRestH) > 2.5 {
		t.Fatalf("settled Tree Primary bar span=[%d,%d] (cnt=%d), want height ~%.1f", barEndMin, barEndMax, barEndCnt, barRestH)
	}
	if _, _, leftover := verticalColorSpan(tt.Image(), probeX0, probeX1, int(alertsInfo.Bounds.Y), int(alertsInfo.Bounds.Y+alertsInfo.Bounds.H), cs.SecondaryContainer, 14); leftover != 0 {
		t.Fatal("settled Tree pill left SecondaryContainer pixels behind on Alerts row")
	}
	if _, _, barLeftover := verticalColorSpan(tt.Image(), barX0, barX1, int(alertsInfo.Bounds.Y), int(alertsInfo.Bounds.Y+alertsInfo.Bounds.H), cs.Primary, 16); barLeftover != 0 {
		t.Fatal("settled Tree Primary accent bar left pixels behind on Alerts row")
	}

	// 3. Sticky Header and Footer stay pinned when the destination tree scrolls in a short height.
	tt.SetSize(720, 260)
	tt.Frame()
	hdrBefore, _ := tt.Find("WorkspaceHeader")
	footBefore, _ := tt.Find("FooterSlot")
	tt.Scroll(nav.Bounds.X+nav.Bounds.W*0.5, hdrBefore.Y+hdrBefore.H+40, 0, 120)
	hdrAfter, _ := tt.Find("WorkspaceHeader")
	footAfter, _ := tt.Find("FooterSlot")
	if absF32(hdrBefore.Y-hdrAfter.Y) > 0.5 || absF32(footBefore.Y-footAfter.Y) > 0.5 {
		t.Fatalf("Header/Footer moved during Tree scroll: hdr %.1f->%.1f foot %.1f->%.1f",
			hdrBefore.Y, hdrAfter.Y, footBefore.Y, footAfter.Y)
	}
	tt.SetSize(720, 420)
	tt.Frame()

	// 4. Collapsing active group fades indicator cleanly and expanding restores it.
	if err := tt.Click("Alerts"); err != nil {
		t.Fatalf("click Alerts: %v", err)
	}
	tt.Advance(time.Second)

	groupOpen = false
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("Tree indicator fade on collapsed active group did not settle")
	}
	if _, _, cnt := verticalColorSpan(tt.Image(), probeX0, probeX1, int(hdrR.Y+hdrR.H), int(footR.Y), cs.SecondaryContainer, 14); cnt != 0 {
		t.Fatal("Tree pill lingered visible after collapsing active group")
	}
	if _, _, cnt := verticalColorSpan(tt.Image(), barX0, barX1, int(hdrR.Y+hdrR.H), int(footR.Y), cs.Primary, 16); cnt != 0 {
		t.Fatal("Tree Primary accent bar lingered visible after collapsing active group")
	}
	groupOpen = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("re-expanding active group indicator did not settle")
	}

	// 5. Tree -> Rail projection switch carries the Primary accent bar's relative Y
	// interval cleanly instead of snapping from 0, while SecondaryContainer stays in place.
	if err := tt.Click("Home"); err != nil {
		t.Fatalf("click Home before projection switch: %v", err)
	}
	tt.Advance(time.Second)
	homeTreeInfo := sidebarItemInfo(t, tt, "Home", ui.RoleTreeItem)
	treeHomeY := homeTreeInfo.Bounds.Y + homeTreeInfo.Bounds.H*0.5

	expanded = false
	tt.Frame()
	if !tt.HasText("WorkspaceHeader") {
		t.Fatal("expected Header slot to remain visible in Rail projection")
	}
	homeRailInfo := sidebarItemInfo(t, tt, "Home", ui.RoleTab)
	railHomeY := homeRailInfo.Bounds.Y + homeRailInfo.Bounds.H*0.5
	if treeHomeY-railHomeY < 16 {
		t.Fatalf("expected Tree Home Y (%.1f) below Rail Home Y (%.1f) due to Core group header", treeHomeY, railHomeY)
	}
	railNav, _ := tt.AccessByRole(ui.RoleNavigation, "Sidebar")
	railBarX0 := int(railNav.Bounds.X + 3)
	railBarX1 := int(railNav.Bounds.X + 8)
	railProbeX0 := int(homeRailInfo.Bounds.X + 12)
	railProbeX1 := int(homeRailInfo.Bounds.X + 36)
	tt.Advance(16 * time.Millisecond)
	rMin, rMax, rCnt := verticalColorSpan(tt.Image(), railBarX0, railBarX1, 0, 420, cs.Primary, 16)
	if rCnt == 0 {
		t.Fatal("Rail Primary accent bar missing mid-transition after Tree -> Rail carry")
	}
	if rCarriedH := float32(rMax - rMin + 1); absF32(rCarriedH-barRestH) > 4.5 {
		t.Fatalf("Tree -> Rail carried Primary bar height = %.1f, expected ~%.1f (must carry bar span without jumping to full pill height)", rCarriedH, barRestH)
	}
	rMidY := float32(rMin+rMax) * 0.5
	if !(rMidY > railHomeY+2 && rMidY <= treeHomeY+2) {
		t.Fatalf("Tree -> Rail Primary bar Y = %.1f, expected carried glide strictly between Rail target %.1f and Tree origin %.1f",
			rMidY, railHomeY, treeHomeY)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("Tree -> Rail projection switch kept requesting frames after settle")
	}
	if _, _, cnt := verticalColorSpan(tt.Image(), railProbeX0, railProbeX1, int(homeRailInfo.Bounds.Y), int(homeRailInfo.Bounds.Y+homeRailInfo.Bounds.H), cs.SecondaryContainer, 14); cnt == 0 {
		t.Fatal("settled Rail pill missed Home bounds after Tree -> Rail switch")
	}
	if rSettleMin, rSettleMax, rSettleCnt := verticalColorSpan(tt.Image(), railBarX0, railBarX1, int(homeRailInfo.Bounds.Y), int(homeRailInfo.Bounds.Y+homeRailInfo.Bounds.H), cs.Primary, 16); rSettleCnt == 0 || absF32(float32(rSettleMax-rSettleMin+1)-barRestH) > 2.5 {
		t.Fatalf("settled Rail Primary bar span=[%d,%d] (cnt=%d), want height ~%.1f", rSettleMin, rSettleMax, rSettleCnt, barRestH)
	}

	// And Rail -> Tree projection switch glides the Primary accent bar back from railHomeY -> treeHomeY.
	expanded = true
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	bMin, bMax, bCnt := verticalColorSpan(tt.Image(), barX0, barX1, 0, 420, cs.Primary, 16)
	if bCnt == 0 {
		t.Fatal("Tree Primary accent bar missing mid-transition after Rail -> Tree carry")
	}
	if bCarriedH := float32(bMax - bMin + 1); absF32(bCarriedH-barRestH) > 4.5 {
		t.Fatalf("Rail -> Tree carried Primary bar height = %.1f, expected ~%.1f", bCarriedH, barRestH)
	}
	bMidY := float32(bMin+bMax) * 0.5
	if !(bMidY >= railHomeY-2 && bMidY < treeHomeY-2) {
		t.Fatalf("Rail -> Tree Primary bar Y = %.1f, expected carried glide between %.1f and %.1f",
			bMidY, railHomeY, treeHomeY)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("Rail -> Tree projection switch kept requesting frames after settle")
	}

	// 6. RTL Tree mirrors accent bar to physical right edge and stretches elastically on jump.
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	homeRTL := sidebarItemInfo(t, tt, "Home", ui.RoleTreeItem)
	rtlBarX0, rtlBarX1 := int(homeRTL.Bounds.X+homeRTL.Bounds.W-7), int(homeRTL.Bounds.X+homeRTL.Bounds.W-1)
	if r0Min, r0Max, barCnt := verticalColorSpan(tt.Image(), rtlBarX0, rtlBarX1, int(homeRTL.Bounds.Y), int(homeRTL.Bounds.Y+homeRTL.Bounds.H), cs.Primary, 16); barCnt == 0 || absF32(float32(r0Max-r0Min+1)-barRestH) > 2.5 {
		t.Fatalf("RTL Tree Primary accent bar span=[%d,%d] (cnt=%d) at right edge of %+v, want height ~%.1f", r0Min, r0Max, barCnt, homeRTL.Bounds, barRestH)
	}
	if err := tt.Click("Alerts"); err != nil {
		t.Fatalf("click Alerts in RTL Tree: %v", err)
	}
	tt.Advance(48 * time.Millisecond)
	rtlMidMin, rtlMidMax, rtlMidCnt := verticalColorSpan(tt.Image(), rtlBarX0, rtlBarX1, 0, 420, cs.Primary, 16)
	if rtlMidCnt == 0 || float32(rtlMidMax-rtlMidMin+1) <= barRestH*1.5 {
		t.Fatalf("RTL Tree Primary bar mid-flight height = %d (cnt=%d), want elastic stretch > %.1f", rtlMidMax-rtlMidMin+1, rtlMidCnt, barRestH*1.5)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("RTL Tree indicator did not settle after jump")
	}
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()

	// 7. Compact bottom bar projection inside AppShell omits desktop Header and Footer slots,
	// and ReduceMotion converges Tree <-> Rail and selection changes in zero pending frames.
	redSel := "home"
	redExpanded := true
	compactTT := ui.NewTester(func(c *ui.Context) {
		redTh := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
			Density:      tokens.DensityDesktop,
			ReduceMotion: true,
		})
		ThemeScope(c, redTh, func() {
			AppShell(c.Key("compact-shell"), func() {
				ui.Box(c).Fill()
			}, AppShellOptions{
				Navigation: func() {
					NavigationSidebar(c.Key("compact-sb"), &redSel, groups, SidebarOptions{
						Label:    "CompactNav",
						Expanded: &redExpanded,
						Header: func() {
							Text(c, "HiddenCompactHeader", tokens.TitleSmall)
						},
						Footer: func() {
							Text(c, "HiddenCompactFooter", tokens.LabelSmall)
						},
					})
				},
			})
		}).Fill()
	}, 480, 420)
	compactTT.Frame()
	if compactTT.HasText("HiddenCompactHeader") || compactTT.HasText("HiddenCompactFooter") {
		t.Fatalf("expected Compact bottom bar projection to omit desktop Header/Footer, texts=%q", compactTT.Texts())
	}

	compactTT.SetSize(960, 420)
	compactTT.Frame()
	if compactTT.FramePending() {
		t.Fatal("ReduceMotion Tree mount left pending frames")
	}
	redSel = "alerts"
	compactTT.Frame()
	if compactTT.FramePending() {
		t.Fatal("ReduceMotion Tree destination switch left pending frames")
	}
	redExpanded = false
	compactTT.Frame()
	if compactTT.FramePending() {
		t.Fatal("ReduceMotion Tree -> Rail projection switch left pending frames")
	}

	// 8. Exit ghost safety & zero-rebuild hover: exiting NavigationSidebar (both
	// Tree and Rail projections) inside an ElementTransition draws safely and settles.
	for _, initExp := range []bool{true, false} {
		show := true
		gsel := "alerts"
		gexp := initExp
		builds := 0
		gtt := navigationCanvas(th, 420, 320, func(c *ui.Context) {
			builds++
			ui.Box(c).Fill().Children(func() {
				if show {
					NavigationSidebar(c.Key("ghost-sb"), &gsel, groups, SidebarOptions{
						Label:         "GhostSidebar",
						Expanded:      &gexp,
						IconOnlyWidth: 56,
					}).Transition(ui.ElementTransition{
						Duration: 150 * time.Millisecond,
						Exit:     &ui.Motion{Opacity: 0},
					})
				}
			})
		})
		gtt.Advance(time.Second)
		role := ui.RoleTab
		if initExp {
			role = ui.RoleTreeItem
		}
		filesInfo := sidebarItemInfo(t, gtt, "Files", role)
		gtt.Move(filesInfo.Bounds.X+filesInfo.Bounds.W*0.5, filesInfo.Bounds.Y+filesInfo.Bounds.H*0.5)
		afterHover := builds
		gtt.Advance(140 * time.Millisecond)
		if builds != afterHover {
			t.Fatalf("expanded=%v hover fade-in rebuilt UI tree (%d -> %d)", initExp, afterHover, builds)
		}
		show = false
		gtt.Frame()
		for range 5 {
			gtt.Advance(30 * time.Millisecond)
		}
		gtt.Advance(300 * time.Millisecond)
		if gtt.FramePending() {
			t.Fatalf("exiting NavigationSidebar (expanded=%v) ghost kept requesting frames", initExp)
		}
	}
}
