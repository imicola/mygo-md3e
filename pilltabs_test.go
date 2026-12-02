package md3e

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

func TestPillTabsClickKeyboardDisabledAndBadges(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	sel := 0
	var history []int

	items := []TabItem{
		{Label: "Overview", Icon: mdicon.Star.Draw},
		{Label: "Locked", Disabled: true},
		{Label: "Alerts", Badge: "12"},
		{Label: "Logs", BadgeDot: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(520, 140).Background(canvasRGB).Padding(20).Children(func() {
				PillTabs(c.Key("main-pills"), items, PillTabsOptions{
					Selected:  &sel,
					FullWidth: true,
					Label:     "Sections",
					Changed:   func(i int) { history = append(history, i) },
				})
			})
		})
	}, 520, 140)

	// Settle initial layout frame.
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("initial PillTabs frame should land immediately without sliding from 0")
	}

	listInfo, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
	if !ok {
		t.Fatal("PillTabs missing RoleTabList")
	}
	if listInfo.Bounds.H < 43 || listInfo.Bounds.H > 45 {
		t.Fatalf("PillTabs comfortable height = %v, want 44", listInfo.Bounds.H)
	}

	overviewInfo, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok || !overviewInfo.Selected {
		t.Fatalf("Overview tab access=%+v ok=%v", overviewInfo, ok)
	}
	alertsInfo, ok := tt.AccessByRole(ui.RoleTab, "Alerts")
	if !ok {
		t.Fatal("Alerts tab missing")
	}
	if alertsInfo.Description != "12" {
		t.Fatalf("Alerts tab badge Description = %q, want \"12\"", alertsInfo.Description)
	}

	// Click Alerts tab -> moves selection from 0 to 2.
	cx, cy := center(alertsInfo.Bounds)
	tt.ClickAt(cx, cy)
	if sel != 2 {
		t.Fatalf("after clicking Alerts, sel=%d want 2", sel)
	}
	tt.Move(2, 2)
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("PillTabs sliding capsule did not settle")
	}

	// Verify active capsule painted Primary inside Alerts bounds.
	img := tt.Image()
	px := img.RGBAAt(int(alertsInfo.Bounds.X)+6, int(alertsInfo.Bounds.Y+alertsInfo.Bounds.H/2))
	if !colorMatches(px, th.Colors.Primary, 20) {
		t.Fatalf("Alerts active capsule color = %+v, want Primary %+v", px, rgbOf(th.Colors.Primary))
	}

	// Keyboard navigation: Right moves 2 -> 3, Home -> 0, Right skips disabled 1 -> 2, End -> 3.
	tt.Key(0, ui.KeyRight)
	if sel != 3 {
		t.Fatalf("KeyRight from 2 gave sel=%d want 3", sel)
	}
	tt.Key(0, ui.KeyHome)
	if sel != 0 {
		t.Fatalf("KeyHome gave sel=%d want 0", sel)
	}
	tt.Key(0, ui.KeyRight)
	if sel != 2 {
		t.Fatalf("KeyRight from 0 should skip disabled tab 1 -> sel=%d want 2", sel)
	}
	tt.Key(0, ui.KeyEnd)
	if sel != 3 {
		t.Fatalf("KeyEnd gave sel=%d want 3", sel)
	}

	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("PillTabs did not settle after keyboard navigation")
	}
	if len(history) != 5 {
		t.Fatalf("Changed callbacks = %v, want 5 transitions", history)
	}
}

func TestPillTabsRTLMirrorAndReduceMotion(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	sel := 0
	items := []TabItem{
		{Label: "First"},
		{Label: "Second"},
		{Label: "Third"},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Direction(ui.RightToLeft).Size(440, 120).Background(canvasRGB).Padding(16).Children(func() {
				PillTabs(c.Key("rtl-pills"), items, PillTabsOptions{
					Selected:  &sel,
					FullWidth: true,
					Tone:      PillTabsToneSecondary,
				})
			})
		})
	}, 440, 120)
	tt.Frame()

	first, _ := tt.AccessByRole(ui.RoleTab, "First")
	third, _ := tt.AccessByRole(ui.RoleTab, "Third")
	if first.Bounds.X <= third.Bounds.X {
		t.Fatalf("RTL layout did not mirror tabs: First.X=%v Third.X=%v", first.Bounds.X, third.Bounds.X)
	}

	// Focus first tab and press Left (advances forward in RTL).
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if sel != 1 {
		t.Fatalf("RTL KeyLeft from 0 gave sel=%d want 1", sel)
	}
	tt.Key(0, ui.KeyLeft)
	if sel != 2 {
		t.Fatalf("RTL KeyLeft from 1 gave sel=%d want 2", sel)
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion PillTabs left frames pending")
	}
}

func TestSegmentedTabsDensityAndInitialPlacement(t *testing.T) {
	wantH := map[tokens.Density]float32{
		tokens.DensityComfortable: 38,
		tokens.DensityDesktop:     32,
		tokens.DensityCompact:     28,
	}
	for d, want := range wantH {
		th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Density: d})
		sel := 2
		items := []TabItem{
			{Label: "Day"},
			{Label: "Week"},
			{Label: "Month"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				ui.Column(c).Size(360, 100).Background(canvasRGB).Padding(16).Children(func() {
					SegmentedTabs(c.Key("seg"), items, PillTabsOptions{
						Selected: &sel,
						Label:    "Range",
					})
				})
			})
		}, 360, 100)
		tt.Frame()

		// Must land directly on index 2 with no spring animation pending on first mount.
		if tt.FramePending() {
			t.Fatalf("density=%d: SegmentedTabs animated on initial mount instead of jumping", d)
		}
		info, ok := tt.AccessByRole(ui.RoleTabList, "Range")
		if !ok {
			t.Fatalf("density=%d: SegmentedTabs missing RoleTabList", d)
		}
		if math.Abs(float64(info.Bounds.H-want)) > 0.5 {
			t.Fatalf("density=%d: height=%v want %v", d, info.Bounds.H, want)
		}
		month, ok := tt.AccessByRole(ui.RoleTab, "Month")
		if !ok || !month.Selected {
			t.Fatalf("density=%d: Month should start selected", d)
		}
		px := tt.Image().RGBAAt(int(month.Bounds.X)+6, int(month.Bounds.Y+month.Bounds.H/2))
		if !colorMatches(px, th.Colors.SurfaceContainerLowest, 20) {
			t.Fatalf("density=%d: SegmentedTabs active capsule = %+v, want SurfaceContainerLowest %+v",
				d, px, rgbOf(th.Colors.SurfaceContainerLowest))
		}
	}
}

func TestPillTabsEmptyAndScrollableSafe(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(240, 160).Background(canvasRGB).Padding(12).Gap(12).Children(func() {
				PillTabs(c.Key("empty"), nil)
				PillTabs(c.Key("scroll"), []TabItem{
					{Label: "Alpha"},
					{Label: "Beta"},
					{Label: "Gamma"},
					{Label: "Delta"},
					{Label: "Epsilon"},
				}, PillTabsOptions{Scrollable: true})
			})
		})
	}, 240, 160)
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("empty/scrollable PillTabs left frames pending")
	}
}

func TestElasticWormIndicatorPillAndSegmentedTabsRTL(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	items := []TabItem{
		{Label: "One"},
		{Label: "Two"},
		{Label: "Three"},
		{Label: "Four"},
	}

	for _, segmented := range []bool{false, true} {
		sel := 0
		capColor := th.Colors.Primary
		if segmented {
			capColor = th.Colors.SurfaceContainerLowest
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				ui.Box(c).Size(360, 80).Background(ui.RGB(230, 232, 238)).Padding(16).Children(func() {
					if segmented {
						SegmentedTabs(c.Key("seg"), items, PillTabsOptions{
							Selected:  &sel,
							FullWidth: true,
							Label:     "WormPills",
						})
					} else {
						PillTabs(c.Key("pill"), items, PillTabsOptions{
							Selected:  &sel,
							FullWidth: true,
							Label:     "WormPills",
						})
					}
				})
			}).Fill()
		}, 360, 80)
		tt.Frame()

		listInfo, ok := tt.AccessByRole(ui.RoleTabList, "WormPills")
		if !ok {
			t.Fatalf("segmented=%v: missing RoleTabList", segmented)
		}
		// Sample just inside top edge of capsule (above label glyphs) within trough bounds.
		tol := 12
		lx0, lx1 := int(listInfo.Bounds.X), int(listInfo.Bounds.X+listInfo.Bounds.W)
		oneTab := tabInfo(t, tt, "One")
		y0 := int(oneTab.Bounds.Y + 2)
		y1 := int(oneTab.Bounds.Y + 6)
		r0Min, r0Max, r0Cnt := horizontalColorSpan(tt.Image(), lx0, lx1, y0, y1, capColor, tol)
		if r0Cnt == 0 {
			t.Fatalf("segmented=%v: initial capsule missing", segmented)
		}
		restW := float32(r0Max - r0Min + 1)

		// Forward 0 -> 3: capsule stretches elastically >1.4x rest width around 112ms before settling.
		sel = 3
		tt.Frame()
		tt.Advance(112 * time.Millisecond)
		fMin, fMax, fCnt := horizontalColorSpan(tt.Image(), lx0, lx1, y0, y1, capColor, tol)
		if fCnt == 0 || float32(fMax-fMin+1) <= restW*1.4 {
			t.Fatalf("segmented=%v forward worm width = %d (cnt=%d), want > %.1f (rest %.1f)",
				segmented, fMax-fMin+1, fCnt, restW*1.4, restW)
		}
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatalf("segmented=%v forward worm did not settle", segmented)
		}

		// Backward 3 -> 0: symmetric leftward stretch.
		sel = 0
		tt.Frame()
		tt.Advance(112 * time.Millisecond)
		bMin, bMax, bCnt := horizontalColorSpan(tt.Image(), lx0, lx1, y0, y1, capColor, tol)
		if bCnt == 0 || float32(bMax-bMin+1) <= restW*1.4 {
			t.Fatalf("segmented=%v backward worm width = %d (cnt=%d), want > %.1f",
				segmented, bMax-bMin+1, bCnt, restW*1.4)
		}

		// Mid-flight interruption 0 -> 1.
		sel = 1
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatalf("segmented=%v interrupted worm did not settle", segmented)
		}

		// RTL 0 -> 3 mirrors worm stretch leftward.
		tt.SetDirection(ui.RightToLeft)
		sel = 0
		tt.Frame()
		tt.Advance(time.Second)
		rtlListInfo, _ := tt.AccessByRole(ui.RoleTabList, "WormPills")
		rlx0, rlx1 := int(rtlListInfo.Bounds.X), int(rtlListInfo.Bounds.X+rtlListInfo.Bounds.W)
		sel = 3
		tt.Frame()
		tt.Advance(112 * time.Millisecond)
		rtlMin, rtlMax, rtlCnt := horizontalColorSpan(tt.Image(), rlx0, rlx1, y0, y1, capColor, tol)
		if rtlCnt == 0 || float32(rtlMax-rtlMin+1) <= restW*1.4 {
			t.Fatalf("segmented=%v RTL worm width = %d (cnt=%d), want > %.1f",
				segmented, rtlMax-rtlMin+1, rtlCnt, restW*1.4)
		}
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatalf("segmented=%v RTL worm did not settle", segmented)
		}

		// ReduceMotion snaps in zero frames.
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		sel = 0
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("segmented=%v ReduceMotion capsule switch left pending frames", segmented)
		}
		redMin, redMax, _ := horizontalColorSpan(tt.Image(), rlx0, rlx1, y0, y1, capColor, tol)
		if absF32(float32(redMax-redMin+1)-restW) > 3 {
			t.Fatalf("segmented=%v ReduceMotion capsule width = %d, want ~%.1f", segmented, redMax-redMin+1, restW)
		}
	}
}
