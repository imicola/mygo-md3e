package md3e

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

type selectTestRoute string

const (
	routeRule   selectTestRoute = "r_rule"
	routeGlobal selectTestRoute = "r_global"
	routeDirect selectTestRoute = "r_direct"
)

func TestSelectOpenModesKeyIdentityVariantsAndA11y(t *testing.T) {
	choices := []SelectChoice[selectTestRoute]{
		{Value: routeRule, Label: "Rule Mode", Group: "Routing"},
		{Value: routeGlobal, Label: "Global Mode", Group: "Routing"},
		{Value: routeDirect, Label: "Direct Mode", Group: "Bypass"},
	}

	for _, controlled := range []bool{false, true} {
		name := "LocalOpen"
		if controlled {
			name = "ControlledOpen"
		}
		t.Run(name, func(t *testing.T) {
			th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
			val := selectTestRoute("unmatched")
			open := false
			var changes []selectTestRoute

			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					ui.Column(c).Size(420, 360).Padding(20).Gap(12).Background(canvasRGB).Children(func() {
						ui.Text(c, "current:"+string(val))
						opts := SelectOptions[selectTestRoute]{
							Label:     "Route",
							Variant:   TextFieldFilled,
							OnChanged: func(v selectTestRoute) { changes = append(changes, v) },
						}
						if controlled {
							opts.Open = &open
						}
						Select(c.Key("route"), &val, choices, opts).Width(240)
					})
				})
			}, 420, 360)

			trig := buttonInfo(t, tt, ui.RolePopUpButton, "Route")
			if trig.Bounds.W != 240 {
				t.Fatalf("trigger width = %v, want 240 (c.Key must land on returned Trigger)", trig.Bounds.W)
			}
			if trig.HasPopup != ui.PopupListBox || trig.Expanded {
				t.Fatalf("unexpected initial popup state: HasPopup=%v Expanded=%v", trig.HasPopup, trig.Expanded)
			}
			if trig.Value != "" || !tt.HasText("Select") {
				t.Fatalf("empty selection Value=%q texts=%v, want empty Value and visible \"Select\"", trig.Value, tt.Texts())
			}

			// Filled resting fill inside upper trigger interior uses SurfaceContainerHighest.
			bgPx := tt.Image().RGBAAt(int(trig.Bounds.X+trig.Bounds.W/2), int(trig.Bounds.Y+6))
			if absColorDiff(bgPx, rgbOf(th.Colors.SurfaceContainerHighest)) > 20 {
				t.Fatalf("filled trigger pixel = %v, want near SurfaceContainerHighest %v", bgPx, rgbOf(th.Colors.SurfaceContainerHighest))
			}

			// Click trigger to open popup.
			cx, cy := center(trig.Bounds)
			tt.ClickAt(cx, cy)
			trig = buttonInfo(t, tt, ui.RolePopUpButton, "Route")
			if !trig.Expanded {
				t.Fatal("expected trigger Expanded=true after click")
			}
			if controlled && !open {
				t.Fatal("expected caller *Open == true after opening")
			}

			// Verify ListBox options exclude group headers from PosInSet/SetSize.
			if n := len(selectAccessList(tt, ui.RoleListBox)); n != 1 {
				t.Fatalf("expected 1 RoleListBox popup, got %d", n)
			}
			optsA11y := selectAccessList(tt, ui.RoleOption)
			if len(optsA11y) != 3 {
				t.Fatalf("option count = %d, want 3 (group headers must not be RoleOption)", len(optsA11y))
			}
			for i, opt := range optsA11y {
				if opt.PosInSet != i+1 || opt.SetSize != 3 {
					t.Fatalf("option %d (%q) PosInSet=%d SetSize=%d, want %d/3", i, opt.Name, opt.PosInSet, opt.SetSize, i+1)
				}
			}
			if !tt.HasText("Routing") || !tt.HasText("Bypass") {
				t.Fatalf("expected visible group headers, texts=%v", tt.Texts())
			}

			// Clicking a group header must not pick an option or close the popup.
			if err := tt.Click("Bypass"); err != nil {
				t.Fatalf("click group header failed: %v", err)
			}
			if val != selectTestRoute("unmatched") || !buttonInfo(t, tt, ui.RolePopUpButton, "Route").Expanded {
				t.Fatalf("clicking group header altered state: val=%q", val)
			}

			// Click "Global Mode": writes routeGlobal, exposes human Label as trigger Value, fires OnChanged once.
			if err := tt.Click("Global Mode"); err != nil {
				t.Fatalf("click Global Mode failed: %v", err)
			}
			if val != routeGlobal {
				t.Fatalf("val = %q, want %q", val, routeGlobal)
			}
			if len(changes) != 1 || changes[0] != routeGlobal {
				t.Fatalf("changes = %v, want [%q]", changes, routeGlobal)
			}
			trig = buttonInfo(t, tt, ui.RolePopUpButton, "Route")
			if trig.Expanded || (controlled && open) {
				t.Fatalf("expected popup closed after selection: expanded=%v open=%v", trig.Expanded, open)
			}
			if trig.Value != "Global Mode" {
				t.Fatalf("trigger A11y Value = %q, want human label \"Global Mode\" (not raw enum %q)", trig.Value, val)
			}

			// External pointer reset updates trigger Value without firing OnChanged.
			prevChanges := len(changes)
			val = routeDirect
			tt.Frame()
			trig = buttonInfo(t, tt, ui.RolePopUpButton, "Route")
			if trig.Value != "Direct Mode" || !tt.HasText("Direct Mode") {
				t.Fatalf("after external reset Value=%q texts=%v, want \"Direct Mode\"", trig.Value, tt.Texts())
			}
			if len(changes) != prevChanges {
				t.Fatalf("external reset must not fire OnChanged: got %v", changes[prevChanges:])
			}
		})
	}

	// Outlined variant draws border and Surface fill, and shares keyframe-free hover stability.
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	val := routeRule
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ThemeScope(c, th, func() {
			ui.Column(c).Size(320, 200).Padding(20).Background(canvasRGB).Children(func() {
				Select(c.Key("outlined"), &val, choices, SelectOptions[selectTestRoute]{
					Label:   "Mode",
					Variant: TextFieldOutlined,
				}).Width(220)
			})
		})
	}, 320, 200)
	tt.Advance(200 * time.Millisecond)

	trig := buttonInfo(t, tt, ui.RolePopUpButton, "Mode")
	topBorder := tt.Image().RGBAAt(int(trig.Bounds.X+trig.Bounds.W/2), int(trig.Bounds.Y))
	if absColorDiff(topBorder, rgbOf(th.Colors.Outline)) > 36 {
		t.Fatalf("outlined top border = %v, want near Outline %v", topBorder, rgbOf(th.Colors.Outline))
	}
	interior := tt.Image().RGBAAt(int(trig.Bounds.X+trig.Bounds.W/2), int(trig.Bounds.Y+6))
	if absColorDiff(interior, rgbOf(th.Colors.Surface)) > 20 {
		t.Fatalf("outlined interior = %v, want near Surface %v", interior, rgbOf(th.Colors.Surface))
	}
	assertPureHoverZeroRebuilds(t, tt, &builds, ui.Point{X: trig.Bounds.X + 40, Y: trig.Bounds.Y + trig.Bounds.H/2}, ui.Point{X: 2, Y: 2}, 250*time.Millisecond)
}

func TestSelectDisabledItemsDynamicDisableAndKeyboard(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	choices := []SelectChoice[string]{
		{Value: "alpha", Label: "Alpha"},
		{Value: "beta", Label: "Beta", Disabled: true},
		{Value: "gamma", Label: "Gamma"},
		{Value: "delta", Label: "Delta", Disabled: true},
		{Value: "omega", Label: "Omega"},
	}
	val := "alpha"
	disabled := false
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(360, 320).Padding(20).Background(canvasRGB).Children(func() {
				Select(c.Key("sel"), &val, choices, SelectOptions[string]{
					Label:     "Greek",
					Disabled:  disabled,
					OnChanged: func(string) { changes++ },
				}).Width(240)
			})
		})
	}, 360, 320)

	trig := buttonInfo(t, tt, ui.RolePopUpButton, "Greek")
	cx, cy := center(trig.Bounds)
	tt.ClickAt(cx, cy)

	// Disabled option reports Disabled A11y state and ignores pointer clicks.
	betaInfo := buttonInfo(t, tt, ui.RoleOption, "Beta")
	if !betaInfo.Disabled {
		t.Fatal("expected Beta RoleOption to report Disabled=true")
	}
	bx, by := center(betaInfo.Bounds)
	tt.ClickAt(bx, by)
	if val != "alpha" || changes != 0 || !buttonInfo(t, tt, ui.RolePopUpButton, "Greek").Expanded {
		t.Fatalf("clicking disabled Beta altered selection/popup: val=%q changes=%d", val, changes)
	}

	// Arrow Down from Alpha skips disabled Beta -> Gamma, End skips disabled Delta -> Omega, Home -> Alpha.
	tt.Key(0, ui.KeyDown)
	if !buttonInfo(t, tt, ui.RoleOption, "Gamma").Focused {
		t.Fatal("Down from Alpha did not skip disabled Beta to Gamma")
	}
	tt.Key(0, ui.KeyEnd)
	if !buttonInfo(t, tt, ui.RoleOption, "Omega").Focused {
		t.Fatal("End did not land on last enabled option Omega")
	}
	tt.Key(0, ui.KeyUp)
	if !buttonInfo(t, tt, ui.RoleOption, "Gamma").Focused {
		t.Fatal("Up from Omega did not skip disabled Delta to Gamma")
	}
	tt.Key(0, ui.KeyHome)
	if !buttonInfo(t, tt, ui.RoleOption, "Alpha").Focused {
		t.Fatal("Home did not jump to first enabled option Alpha")
	}

	// Move to Gamma and commit with Space.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if val != "gamma" || changes != 1 || buttonInfo(t, tt, ui.RolePopUpButton, "Greek").Expanded {
		t.Fatalf("Space on Gamma: val=%q changes=%d", val, changes)
	}

	// Open again, then dynamically disable Select: must close popup and block keyboard + click.
	tt.ClickAt(cx, cy)
	if !buttonInfo(t, tt, ui.RolePopUpButton, "Greek").Expanded {
		t.Fatal("expected reopen before dynamic disable")
	}
	disabled = true
	tt.Frame()

	trig = buttonInfo(t, tt, ui.RolePopUpButton, "Greek")
	if !trig.Disabled || trig.Expanded || len(selectAccessList(tt, ui.RoleListBox)) != 0 {
		t.Fatalf("dynamic Disabled did not close popup: disabled=%v expanded=%v listboxes=%d",
			trig.Disabled, trig.Expanded, len(selectAccessList(tt, ui.RoleListBox)))
	}
	tt.ClickAt(cx, cy)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if val != "gamma" || changes != 1 {
		t.Fatalf("disabled Select still changed: val=%q changes=%d", val, changes)
	}
}

func TestSelectTypeAheadUnicodeAndFocusIsolation(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	choices := []SelectChoice[string]{
		{Value: "apricot", Label: "Apricot"},
		{Value: "berry", Label: "Berry", Disabled: true},
		{Value: "banana", Label: "Banana"},
		{Value: "blueberry", Label: "Blueberry"},
		{Value: "tokyo", Label: "東京"},
		{Value: "tohoku", Label: "東北"},
	}
	val := "apricot"
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(360, 380).Padding(20).Gap(12).Background(canvasRGB).Children(func() {
				Button(c.Key("other"), "Other Focus")
				Select(c.Key("fruit"), &val, choices, SelectOptions[string]{
					Label:     "Fruit",
					OnChanged: func(string) { changes++ },
				}).Width(240)
			})
		})
	}, 360, 380)

	// Unrelated focused widget: typing "b" must NOT open Select or move highlight.
	other := buttonInfo(t, tt, ui.RoleButton, "Other Focus")
	ox, oy := center(other.Bounds)
	tt.ClickAt(ox, oy)
	if !tt.Focused("Other Focus") {
		t.Fatal("expected Other Focus focused")
	}
	tt.Type("b")
	if buttonInfo(t, tt, ui.RolePopUpButton, "Fruit").Expanded || val != "apricot" {
		t.Fatal("type-ahead leaked to unfocused Select")
	}

	// Focus Select (via Tab from Other Focus) without clicking it open yet.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Fruit") {
		t.Fatal("expected Tab to focus Fruit trigger")
	}

	// Closed trigger: typing "b" opens popup and highlights Banana (skipping disabled Berry) WITHOUT committing.
	tt.Type("b")
	if !buttonInfo(t, tt, ui.RolePopUpButton, "Fruit").Expanded {
		t.Fatal("type-ahead on focused closed Select did not open popup")
	}
	if val != "apricot" || changes != 0 {
		t.Fatalf("type-ahead must not commit before Enter/Space: val=%q changes=%d", val, changes)
	}
	if !buttonInfo(t, tt, ui.RoleOption, "Banana").Focused {
		t.Fatal("expected Banana highlighted on 'b'")
	}

	// Typing "b" immediately cycles past Banana to Blueberry ("bb" still matches single-rune cycle);
	// then let 1s buffer expire and type multi-rune prefix "BL" (case-insensitive) from Apricot -> Blueberry.
	tt.Type("b")
	if !buttonInfo(t, tt, ui.RoleOption, "Blueberry").Focused {
		t.Fatal("expected second 'b' to cycle to Blueberry")
	}
	tt.Key(0, ui.KeyHome) // move cursor to Apricot
	tt.Advance(1100 * time.Millisecond)
	tt.Type("BL")
	if !buttonInfo(t, tt, ui.RoleOption, "Blueberry").Focused {
		t.Fatal("expected 'BL' prefix match to highlight Blueberry")
	}
	tt.Key(0, ui.KeyEnter)
	if val != "blueberry" || changes != 1 {
		t.Fatalf("Enter commit after type-ahead: val=%q changes=%d", val, changes)
	}

	// Commit clears buffer immediately: typing "東" then "東北" jumps to 東北 without waiting 1s.
	tt.Type("東")
	if !buttonInfo(t, tt, ui.RoleOption, "東京").Focused {
		t.Fatal("expected '東' to highlight 東京")
	}
	tt.Type("北")
	if !buttonInfo(t, tt, ui.RoleOption, "東北").Focused {
		t.Fatal("expected '東北' to refine highlight to 東北")
	}
	tt.Key(0, ui.KeyEnter)
	if val != "tohoku" || changes != 2 {
		t.Fatalf("Unicode type-ahead Enter commit: val=%q changes=%d", val, changes)
	}
}

func TestSelectL2KeyframesFlipReduceMotionModalAndRTL(t *testing.T) {
	choices := []SelectChoice[string]{
		{Value: "one", Label: "One"},
		{Value: "two", Label: "Two"},
		{Value: "three", Label: "Three"},
	}

	// 1. Bottom-edge Flip + L2 keyframes (180ms O enter, 130ms I exit).
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	bg := ui.RGB(255, 255, 255)
	val := "one"
	inkInRect := func(img *image.RGBA, r ui.Rect) int {
		b := img.Bounds()
		x0 := max(int(math.Floor(float64(r.X))), b.Min.X)
		y0 := max(int(math.Floor(float64(r.Y))), b.Min.Y)
		x1 := min(int(math.Ceil(float64(r.X+r.W))), b.Max.X)
		y1 := min(int(math.Ceil(float64(r.Y+r.H))), b.Max.Y)
		n := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if keyframeAbsInt(int(px.R)-int(bg.R)) > 4 ||
					keyframeAbsInt(int(px.G)-int(bg.G)) > 4 ||
					keyframeAbsInt(int(px.B)-int(bg.B)) > 4 {
					n++
				}
			}
		}
		return n
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(360, 260).Background(bg).Children(func() {
				s := Select(c.Key("bottom"), &val, choices, SelectOptions[string]{Label: "BottomSelect"})
				s.Absolute().Left(20).Top(200).Width(260)
			})
		})
	}, 360, 260)
	tt.Advance(200 * time.Millisecond)

	trig := buttonInfo(t, tt, ui.RolePopUpButton, "BottomSelect")
	cx, cy := center(trig.Bounds)
	tt.ClickAt(cx, cy)
	if !tt.FramePending() {
		t.Fatal("expected L2 180ms enter animation frames on open")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Select L2 enter did not settle after 180ms")
	}
	optRect, ok := tt.Find("Two")
	if !ok {
		t.Fatal("option Two not laid out")
	}
	if optRect.Y >= trig.Bounds.Y {
		t.Fatalf("expected popup to Flip above bottom trigger (optY=%v < trigY=%v)", optRect.Y, trig.Bounds.Y)
	}

	// Escape triggers 130ms I exit ghost (visible at 40ms, cleared by 180ms).
	tt.Key(0, ui.KeyEscape)
	tt.Advance(40 * time.Millisecond)
	if inkInRect(tt.Image(), optRect) == 0 {
		t.Fatal("Select popup vanished instantaneously instead of 130ms I exit")
	}
	tt.Advance(140 * time.Millisecond)
	if inkInRect(tt.Image(), optRect) != 0 || tt.FramePending() {
		t.Fatalf("Select popup exit failed to settle cleanly: pending=%v", tt.FramePending())
	}

	// 2. ReduceMotion zero pending frames + AlertDialog Escape isolation + parent exit cleanup.
	dialogOpen := true
	reduce := false
	dlgVal := "one"
	tt2 := ui.NewTester(func(c *ui.Context) {
		t2 := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: reduce})
		ThemeScope(c, t2, func() {
			AlertDialog(c.Key("dlg"), &dialogOpen, AlertDialogOptions{
				Headline: "Settings",
				Content: func() ui.Element {
					return Select(c.Key("dsel"), &dlgVal, choices, SelectOptions[string]{Label: "Choice"}).Width(220)
				},
			})
		})
	}, 460, 380)
	tt2.Advance(500 * time.Millisecond)

	dsel := buttonInfo(t, tt2, ui.RolePopUpButton, "Choice")
	dx, dy := center(dsel.Bounds)
	tt2.ClickAt(dx, dy)
	tt2.Advance(200 * time.Millisecond)
	if !buttonInfo(t, tt2, ui.RolePopUpButton, "Choice").Expanded {
		t.Fatal("expected Select open inside AlertDialog")
	}
	// First Escape closes Select popup only; AlertDialog stays open.
	tt2.Key(0, ui.KeyEscape)
	tt2.Advance(200 * time.Millisecond)
	if !dialogOpen || buttonInfo(t, tt2, ui.RolePopUpButton, "Choice").Expanded {
		t.Fatalf("first Escape must close only Select popup: dialogOpen=%v expanded=%v",
			dialogOpen, buttonInfo(t, tt2, ui.RolePopUpButton, "Choice").Expanded)
	}

	// Programmatic dialog close while Select is open tears down child popup cleanly.
	tt2.ClickAt(dx, dy)
	tt2.Advance(200 * time.Millisecond)
	dialogOpen = false
	tt2.Frame()
	tt2.Advance(300 * time.Millisecond)
	if tt2.FramePending() || len(selectAccessList(tt2, ui.RoleListBox)) != 0 {
		t.Fatalf("parent dialog exit left child popup or frames: pending=%v listboxes=%d",
			tt2.FramePending(), len(selectAccessList(tt2, ui.RoleListBox)))
	}

	// ReduceMotion produces zero pending frames immediately, and closing parent dialog tears down cleanly.
	reduce = true
	dialogOpen = true
	tt2.Frame()
	dsel = buttonInfo(t, tt2, ui.RolePopUpButton, "Choice")
	dx, dy = center(dsel.Bounds)
	tt2.ClickAt(dx, dy)
	assertReduceMotionZeroFrames(t, tt2, 200*time.Millisecond)
	dialogOpen = false
	tt2.Frame()
	if len(selectAccessList(tt2, ui.RoleListBox)) != 0 {
		t.Fatalf("ReduceMotion dialog close left child popup open: listboxes=%d", len(selectAccessList(tt2, ui.RoleListBox)))
	}
	assertReduceMotionZeroFrames(t, tt2, 200*time.Millisecond)

	// 3. HighContrast border + RTL arrow mirroring.
	hc := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Contrast:     tokens.ContrastHigh,
		ReduceMotion: true,
	})
	hcVal := "one"
	rtl := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, hc, func() {
			ui.Box(c).Size(340, 120).Background(canvasRGB).Padding(24).Children(func() {
				Select(c.Key("hc"), &hcVal, choices, SelectOptions[string]{Label: "Mode"}).FillWidth()
			})
		})
	}, 340, 120)
	rtl.SetDirection(ui.RightToLeft)

	hcTrig := buttonInfo(t, rtl, ui.RolePopUpButton, "Mode")
	topEdge := rtl.Image().RGBAAt(int(hcTrig.Bounds.X+hcTrig.Bounds.W/2), int(hcTrig.Bounds.Y))
	if absColorDiff(topEdge, rgbOf(hc.Colors.Outline)) > 32 {
		t.Fatalf("HighContrast Select top border = %v, want near Outline %v", topEdge, rgbOf(hc.Colors.Outline))
	}
	oneRect, ok := rtl.Find("One")
	if !ok {
		t.Fatal("selected value text One not found in RTL Select")
	}
	// In RTL, value text aligns toward the right side of the trigger, while the chevron arrow sits on the left.
	if oneRect.X < hcTrig.Bounds.X+30 {
		t.Fatalf("expected RTL selected text (%v) shifted right past leading chevron from trigger X (%v)", oneRect.X, hcTrig.Bounds.X)
	}
}

func selectAccessList(tt *ui.Tester, role ui.Role) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == role {
			out = append(out, a)
		}
	}
	return out
}
