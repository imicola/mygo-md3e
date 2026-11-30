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
