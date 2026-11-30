package md3e

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestCollapsibleStatesFocusEvacuationAccessHiddenAndSingleChannelProgress(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	open := false
	disabled := false
	builds := 0
	var changes []bool

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ThemeScope(c, th, func() {
			ui.Column(c).Size(420, 320).Padding(20).Gap(12).Background(canvasRGB).Children(func() {
				Collapsible(c.Key("col"), "Advanced Settings", &open, func() {
					ui.Column(c).Gap(8).Children(func() {
						ui.Text(c, "DNS resolver configuration")
						if Button(c.Key("inner"), "Inner Collapse").Clicked() {
							open = false
						}
					})
				}, DisclosureOptions{
					Disabled:  disabled,
					OnChanged: func(v bool) { changes = append(changes, v) },
				})
			})
		})
	}, 420, 320)

	trig := buttonInfo(t, tt, ui.RoleDisclosure, "Advanced Settings")
	if trig.Expanded {
		t.Fatal("expected initial Expanded=false")
	}

	// Hovering closed trigger must cause zero rebuilds.
	tx, ty := center(trig.Bounds)
	assertPureHoverZeroRebuilds(t, tt, &builds, ui.Point{X: tx, Y: ty}, ui.Point{X: 4, Y: 4}, 250*time.Millisecond)

	// Clicking trigger opens Collapsible cleanly over 200ms Progress channel and settles.
	tt.ClickAt(tx, ty)
	if !open || len(changes) != 1 || !changes[0] {
		t.Fatalf("after click open=%v changes=%v, want true/[true]", open, changes)
	}
	if !tt.FramePending() {
		t.Fatal("expected pending animation frame during 200ms Collapsible expand")
	}
	// Monotonic height reveal: verify midpoint vs full settled height.
	tt.Advance(80 * time.Millisecond)
	midInner := buttonInfo(t, tt, ui.RoleButton, "Inner Collapse")
	tt.Advance(180 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Collapsible expand did not settle after 200ms")
	}
	fullInner := buttonInfo(t, tt, ui.RoleButton, "Inner Collapse")
	if fullInner.Bounds.Y+fullInner.Bounds.H < midInner.Bounds.Y {
		t.Fatalf("unexpected layout after settle: mid=%+v full=%+v", midInner.Bounds, fullInner.Bounds)
	}
	trig = buttonInfo(t, tt, ui.RoleDisclosure, "Advanced Settings")
	if !trig.Expanded || len(trig.Controls) == 0 {
		t.Fatalf("expected Expanded=true and aria-controls while open: trig=%+v", trig)
	}

	// Focus inner button inside panel and click it to collapse:
	// - focus must evacuate back to the RoleDisclosure trigger
	// - collapsing panel must mark descendants AccessHidden(true) so screen readers don't see shrinking content.
	ix, iy := center(fullInner.Bounds)
	tt.ClickAt(ix, iy)
	if open {
		t.Fatal("expected Inner Collapse click to close panel")
	}
	if !tt.Focused("Advanced Settings") {
		t.Fatal("expected focus evacuated back to Advanced Settings trigger on collapse")
	}
	tt.Advance(60 * time.Millisecond)
	if _, visible := tt.AccessByRole(ui.RoleButton, "Inner Collapse"); visible {
		t.Fatal("closing panel descendant remained in Access tree instead of AccessHidden(true)")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Collapsible collapse did not settle cleanly")
	}

	// Disabled prevents click/Space toggles.
	disabled = true
	tt.Frame()
	trig = buttonInfo(t, tt, ui.RoleDisclosure, "Advanced Settings")
	if !trig.Disabled {
		t.Fatal("expected Disabled=true on trigger")
	}
	tt.ClickAt(tx, ty)
	tt.Key(0, ui.KeySpace)
	if open || len(changes) != 1 {
		t.Fatalf("disabled Collapsible toggled: open=%v changes=%v", open, changes)
	}
}

func TestAccordionSingleOpenEdgeClampAndKeyboardNavigation(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	open0, open1, open2, open3 := true, false, true, false

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(440, 420).Padding(20).Background(canvasRGB).Children(func() {
				Accordion(c.Key("acc"), []AccordionSection{
					{ID: "s0", Title: "General", Open: &open0, Body: func() { ui.Text(c, "General Body") }},
					{ID: "s1", Title: "Locked", Open: &open1, Disabled: true, Body: func() { ui.Text(c, "Locked Body") }},
					{ID: "s2", Title: "Network", Open: &open2, Body: func() {
						if Button(c.Key("closeNet"), "Close Network").Clicked() {
							open2 = false
						}
					}},
					{ID: "s3", Title: "Storage", Open: &open3, Body: func() { ui.Text(c, "Storage Body") }},
				}, AccordionOptions{
					Label:      "Preferences",
					SingleOpen: true,
				})
			})
		})
	}, 440, 420)
	tt.Advance(300 * time.Millisecond)

	grp, ok := tt.AccessByRole(ui.RoleGroup, "Preferences")
	if !ok {
		t.Fatalf("expected RoleGroup Preferences, got %+v", grp)
	}

	// Initial multi-true (open0=true, open2=true) clamps first-wins -> open0 stays true, open2 clamps false.
	if !open0 || open1 || open2 || open3 {
		t.Fatalf("initial SingleOpen clamp failed: (%v,%v,%v,%v)", open0, open1, open2, open3)
	}

	// Clicking Network (s2) opening-edge exclusivity closes General (s0) and settles.
	if err := tt.Click("Network"); err != nil {
		t.Fatalf("click Network failed: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if open0 || open1 || !open2 || open3 {
		t.Fatalf("opening edge failed SingleOpen: (%v,%v,%v,%v)", open0, open1, open2, open3)
	}
	if tt.FramePending() {
		t.Fatal("Accordion did not settle after SingleOpen transition")
	}

	// Focus evacuation inside Accordion section: clicking Close Network evacuates focus to Network header.
	if err := tt.Click("Close Network"); err != nil {
		t.Fatalf("click Close Network failed: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if open2 || !tt.Focused("Network") {
		t.Fatalf("Accordion collapse focus evacuation: open2=%v focused=%v", open2, tt.Focused("Network"))
	}

	// Keyboard navigation from Network (index 2):
	// Up skips Disabled Locked (index 1) -> lands on General (index 0).
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("General") {
		t.Fatal("Up from Network did not skip disabled Locked to General")
	}
	// Down from General skips Disabled Locked -> Network.
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Network") {
		t.Fatal("Down from General did not skip disabled Locked to Network")
	}
	// End jumps to Storage, Home jumps back to General.
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Storage") {
		t.Fatal("End did not jump to Storage")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("General") {
		t.Fatal("Home did not jump to General")
	}

	// Disabled header click & Space do nothing.
	locked := buttonInfo(t, tt, ui.RoleDisclosure, "Locked")
	if !locked.Disabled {
		t.Fatal("expected Locked RoleDisclosure Disabled=true")
	}
	lx, ly := center(locked.Bounds)
	tt.ClickAt(lx, ly)
	if open1 {
		t.Fatal("disabled Accordion section opened on click")
	}

	// External simultaneous multi-true clamp (open1=true, open3=true while open0=false, open2=false)
	// resolves first-wins: open1 wins, open3 clamps false.
	open0, open1, open2, open3 = false, true, false, true
	tt.Frame()
	if open0 || !open1 || open2 || open3 {
		t.Fatalf("external simultaneous multi-true first-wins clamp failed: (%v,%v,%v,%v)", open0, open1, open2, open3)
	}

	// External single opening edge (open3=true while open1==true): open3 wins, open1 closes.
	open3 = true
	tt.Frame()
	if open0 || open1 || open2 || !open3 {
		t.Fatalf("external single opening edge failed: (%v,%v,%v,%v)", open0, open1, open2, open3)
	}
}

func TestCollapsibleAndAccordionReduceMotionZeroFramesAndHover(t *testing.T) {
	// Test BOTH theme-only ReduceMotion AND system ReduceMotion produce 0 pending frames.
	for _, sysPref := range []bool{false, true} {
		name := "ThemeOnlyReduceMotion"
		if sysPref {
			name = "SystemPrefReduceMotion"
		}
		t.Run(name, func(t *testing.T) {
			th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: !sysPref})
			colOpen := false
			s0, s1, s2 := true, false, false
			builds := 0

			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ThemeScope(c, th, func() {
					ui.Column(c).Size(440, 460).Padding(20).Gap(12).Background(canvasRGB).Children(func() {
						Collapsible(c.Key("rmcol"), "Static Details", &colOpen, func() {
							if Button(c.Key("rmbtn"), "Inside Static").Clicked() {
								colOpen = false
							}
						})
						Accordion(c.Key("rmacc"), []AccordionSection{
							{ID: "a", Title: "Alpha", Open: &s0, Body: func() { ui.Text(c, "Body A") }},
							{ID: "b", Title: "Blocked", Open: &s1, Disabled: true, Body: func() { ui.Text(c, "Body B") }},
							{ID: "c", Title: "Charlie", Open: &s2, Body: func() { ui.Text(c, "Body C") }},
						}, AccordionOptions{Label: "Sections", SingleOpen: true})
					})
				})
			}, 440, 460)
			if sysPref {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}

			// Clicking Collapsible opens immediately with zero pending animation frames.
			trig := buttonInfo(t, tt, ui.RoleDisclosure, "Static Details")
			tx, ty := center(trig.Bounds)
			assertPureHoverZeroRebuilds(t, tt, &builds, ui.Point{X: tx, Y: ty}, ui.Point{X: 2, Y: 2}, 200*time.Millisecond)

			tt.ClickAt(tx, ty)
			assertReduceMotionZeroFrames(t, tt, 200*time.Millisecond)
			if !colOpen || !tt.HasText("Inside Static") {
				t.Fatalf("ReduceMotion Collapsible failed open: colOpen=%v texts=%v", colOpen, tt.Texts())
			}
			// Collapse via button inside panel: evacuates focus to trigger with zero pending frames.
			if err := tt.Click("Inside Static"); err != nil {
				t.Fatalf("click Inside Static failed: %v", err)
			}
			assertReduceMotionZeroFrames(t, tt, 200*time.Millisecond)
			if colOpen || !tt.Focused("Static Details") {
				t.Fatalf("ReduceMotion collapse focus evacuation failed: colOpen=%v focused=%v", colOpen, tt.Focused("Static Details"))
			}

			// Accordion SingleOpen + Up/Down skipping disabled Blocked section, zero pending frames.
			if err := tt.Click("Charlie"); err != nil {
				t.Fatalf("click Charlie failed: %v", err)
			}
			assertReduceMotionZeroFrames(t, tt, 200*time.Millisecond)
			if s0 || s1 || !s2 {
				t.Fatalf("ReduceMotion SingleOpen failed: (%v,%v,%v)", s0, s1, s2)
			}
			tt.Key(0, ui.KeyUp)
			if !tt.Focused("Alpha") {
				t.Fatal("ReduceMotion Up from Charlie did not skip disabled Blocked to Alpha")
			}
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Charlie") {
				t.Fatal("ReduceMotion Down from Alpha did not skip disabled Blocked to Charlie")
			}
			tt.Key(0, ui.KeyHome)
			if !tt.Focused("Alpha") {
				t.Fatal("ReduceMotion Home did not jump to Alpha")
			}
			tt.Key(0, ui.KeyEnd)
			if !tt.Focused("Charlie") {
				t.Fatal("ReduceMotion End did not jump to Charlie")
			}
		})
	}
}

func TestDisclosureRTLArrowMirroringAndHighContrast(t *testing.T) {
	hc := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Contrast:     tokens.ContrastHigh,
		ReduceMotion: true,
	})
	openA := false
	openB := false
	rtl := false

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, hc, func() {
			ui.Column(c).Size(360, 220).Padding(24).Gap(16).Background(canvasRGB).Children(func() {
				Collapsible(c.Key("dir"), "Mirror Section", &openA, func() {})
				Accordion(c.Key("hcacc"), []AccordionSection{
					{ID: "x", Title: "HC Header", Open: &openB, Body: func() {}},
				})
			})
		})
		_ = rtl
	}, 360, 220)

	inkInBox := func(r ui.Rect) int {
		img := tt.Image()
		b := img.Bounds()
		x0 := max(int(r.X), b.Min.X)
		y0 := max(int(r.Y), b.Min.Y)
		x1 := min(int(r.X+r.W), b.Max.X)
		y1 := min(int(r.Y+r.H), b.Max.Y)
		bg := canvasRGB
		n := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if keyframeAbsInt(int(px.R)-int(bg.R)) > 10 ||
					keyframeAbsInt(int(px.G)-int(bg.G)) > 10 ||
					keyframeAbsInt(int(px.B)-int(bg.B)) > 10 {
					n++
				}
			}
		}
		return n
	}

	// LTR: chevron sits inside PaddingStart(12) on the left edge [X+12..X+30],
	// while the right chevron slot [X+W-30..X+W-12] has no icon ink.
	trigLTR := buttonInfo(t, tt, ui.RoleDisclosure, "Mirror Section").Bounds
	leftSlotLTR := ui.Rect{X: trigLTR.X + 12, Y: trigLTR.Y + 12, W: 18, H: trigLTR.H - 24}
	rightSlotLTR := ui.Rect{X: trigLTR.X + trigLTR.W - 30, Y: trigLTR.Y + 12, W: 18, H: trigLTR.H - 24}
	if inkInBox(leftSlotLTR) == 0 || inkInBox(rightSlotLTR) != 0 {
		t.Fatalf("expected LTR chevron on left side only: leftInk=%d rightInk=%d", inkInBox(leftSlotLTR), inkInBox(rightSlotLTR))
	}

	// RTL: chevron mirrors to the right edge [X+W-30..X+W-12] and Accordion keeps Outline border.
	rtl = true
	tt.SetDirection(ui.RightToLeft)
	trigRTL := buttonInfo(t, tt, ui.RoleDisclosure, "Mirror Section").Bounds
	leftSlotRTL := ui.Rect{X: trigRTL.X + 12, Y: trigRTL.Y + 12, W: 18, H: trigRTL.H - 24}
	rightSlotRTL := ui.Rect{X: trigRTL.X + trigRTL.W - 30, Y: trigRTL.Y + 12, W: 18, H: trigRTL.H - 24}
	if inkInBox(rightSlotRTL) == 0 || inkInBox(leftSlotRTL) != 0 {
		t.Fatalf("expected RTL chevron mirrored to right side only: leftInk=%d rightInk=%d", inkInBox(leftSlotRTL), inkInBox(rightSlotRTL))
	}
	hcHeader := buttonInfo(t, tt, ui.RoleDisclosure, "HC Header")
	topBorder := tt.Image().RGBAAt(int(hcHeader.Bounds.X+hcHeader.Bounds.W/2), int(hcHeader.Bounds.Y))
	if absColorDiff(topBorder, rgbOf(hc.Colors.Outline)) > 32 {
		t.Fatalf("HighContrast Accordion top border = %v, want near Outline %v", topBorder, rgbOf(hc.Colors.Outline))
	}
}
