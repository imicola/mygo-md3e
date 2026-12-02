package md3e

import (
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// TestPartialShapeScaleAndIdempotentPreferences checks that a partial
// ShapeScale falls back per field, and that ThemeScope does not multiply
// TextScale twice after WithPreferences already resolved it.
func TestPartialShapeScaleAndIdempotentPreferences(t *testing.T) {
	partial := ShapeScale{Medium: 18}
	if got, want := partial.Radius(tokens.ShapeMedium), float32(18); got != want {
		t.Fatalf("custom ShapeMedium = %v, want %v", got, want)
	}
	for _, scale := range []tokens.ShapeScale{
		tokens.ShapeExtraSmall, tokens.ShapeSmall, tokens.ShapeLarge, tokens.ShapeExtraLarge, tokens.ShapeFull,
	} {
		if got, want := partial.Radius(scale), float32(scale.Radius()); got != want {
			t.Fatalf("partial ShapeScale %v = %v, want the default %v", scale, got, want)
		}
	}

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{TextScale: 1.2})
	prefs := ui.Preferences{TextScale: 1.5}
	var got *Theme
	ui.NewTesterWith(func(c *ui.Context) {
		ThemeScope(c, th.WithPreferences(prefs), func() {
			got = CurrentTheme(c)
			ui.Box(c).Size(10, 10)
		})
	}, 100, 100, ui.TesterOptions{Preferences: prefs})
	if got == nil {
		t.Fatal("the scoped theme was not resolved")
	}
	if math.Abs(float64(got.EffectiveTextScale()-1.8)) > 1e-4 {
		t.Fatalf("resolved TextScale = %v, want 1.2*1.5=1.8 once", got.EffectiveTextScale())
	}
}

// TestThemeRegistryDropsNaNScopes checks that a theme with a NaN field, which
// can never equal its map key, does not leak registry entries.
func TestThemeRegistryDropsNaNScopes(t *testing.T) {
	runtime.GC()
	uiBaseline := themeRegistryCountForTest()
	specBaseline := themeSpecRegistryCountForTest()

	th := ThemeFromSeed(DefaultSeedColor)
	th.Shapes.Medium = float32(math.NaN())
	for range 6 {
		ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				_ = CurrentTheme(c)
				ui.Box(c).Size(10, 10)
			})
		}, 60, 60)
	}

	for range 12 {
		runtime.GC()
		runtime.Gosched()
		if themeRegistryCountForTest() <= uiBaseline && themeSpecRegistryCountForTest() <= specBaseline {
			break
		}
	}
	if got := themeRegistryCountForTest(); got > uiBaseline {
		t.Fatalf("theme registry leaked NaN entries: count=%d baseline=%d", got, uiBaseline)
	}
	if got := themeSpecRegistryCountForTest(); got > specBaseline {
		t.Fatalf("theme spec index leaked NaN entries: count=%d baseline=%d", got, specBaseline)
	}
}

func TestThemeFromSeedOptionsAndDefaults(t *testing.T) {
	def := ThemeFromSeed(ui.Color{})
	if def.Dark {
		t.Fatal("default ThemeFromSeed should be light")
	}
	if def.Motion != motion.Expressive {
		t.Fatalf("default Motion = %v, want motion.Expressive", def.Motion)
	}
	if def.EffectiveTextScale() != 1 {
		t.Fatalf("default EffectiveTextScale = %v, want 1", def.EffectiveTextScale())
	}
	if def.Colors.Primary != ThemeFromSeed(DefaultSeedColor).Colors.Primary {
		t.Fatal("zero seed color should fall back to DefaultSeedColor")
	}
	if def.Shapes != DefaultShapeScale() {
		t.Fatal("default Shapes should match DefaultShapeScale()")
	}
	if got := def.TypeStyle(tokens.HeadlineMedium, true); got != def.Typography.Style(tokens.HeadlineMedium, true) {
		t.Fatalf("TypeStyle(HeadlineMedium, true) = %+v, want %+v", got, def.Typography.Style(tokens.HeadlineMedium, true))
	}
	if def.ContentColorFor(def.Colors.Primary) != def.Colors.OnPrimary {
		t.Fatal("ContentColorFor(Primary) did not return OnPrimary")
	}
	if def.ContentColorFor(def.Colors.PrimaryContainer) != def.Colors.OnPrimaryContainer {
		t.Fatal("ContentColorFor(PrimaryContainer) did not return OnPrimaryContainer")
	}
	if def.ContentColorFor(def.Warning) != def.OnWarning {
		t.Fatal("ContentColorFor(Warning) did not return OnWarning")
	}
	if def.ContentColorFor(def.Success) != def.OnSuccess {
		t.Fatal("ContentColorFor(Success) did not return OnSuccess")
	}

	customShapes := DefaultShapeScale()
	customShapes.Medium = 18
	darkExp := ThemeFromSeed(ui.Hex("#1b873f"), ThemeOptions{
		Dark:         true,
		Variant:      tokens.Expressive,
		Contrast:     tokens.ContrastHigh,
		Motion:       motion.Standard,
		Font:         "Inter",
		TextScale:    1.25,
		ReduceMotion: true,
		Shapes:       &customShapes,
	})
	if !darkExp.Dark || darkExp.Contrast != tokens.ContrastHigh || darkExp.Motion != motion.Standard {
		t.Fatalf("darkExp metadata mismatch: %+v", darkExp)
	}
	if darkExp.Shapes.Radius(tokens.ShapeMedium) != 18 {
		t.Fatalf("custom ShapeMedium radius = %v, want 18", darkExp.Shapes.Radius(tokens.ShapeMedium))
	}
	if darkExp.Font != "Inter" || darkExp.EffectiveTextScale() != 1.25 || !darkExp.ReduceMotion {
		t.Fatalf("darkExp text/motion options mismatch: Font=%q TextScale=%v ReduceMotion=%v",
			darkExp.Font, darkExp.EffectiveTextScale(), darkExp.ReduceMotion)
	}
	anim := darkExp.Animation(motion.DefaultSpatial)
	if anim.Duration != motion.Snap.Duration {
		t.Fatalf("ReduceMotion Animation.Duration = %v, want %v", anim.Duration, motion.Snap.Duration)
	}
	if relativeLuminance(darkExp.Colors.Surface) >= relativeLuminance(def.Colors.Surface) {
		t.Fatal("dark theme surface luminance should be lower than light theme surface")
	}
}

func TestToUIThemeBridgeAndSemanticMapping(t *testing.T) {
	th := ThemeFromSeed(ui.Hex("#006495"), ThemeOptions{
		Contrast:  tokens.ContrastHigh,
		TextScale: 1.5,
		Font:      "Roboto",
	})
	uiT := th.ToUITheme()
	if uiT == nil {
		t.Fatal("ToUITheme returned nil")
	}
	if uiT.Dark != th.Dark {
		t.Fatalf("uiT.Dark = %v, want %v", uiT.Dark, th.Dark)
	}
	if uiT.Background != th.Colors.Surface {
		t.Fatalf("uiT.Background = %+v, want Surface %+v", uiT.Background, th.Colors.Surface)
	}
	if uiT.Surface != th.Colors.SurfaceContainer {
		t.Fatalf("uiT.Surface = %+v, want SurfaceContainer %+v", uiT.Surface, th.Colors.SurfaceContainer)
	}
	if uiT.Accent != th.Colors.Primary || uiT.AccentText != th.Colors.OnPrimary {
		t.Fatalf("Accent/AccentText mismatch: got (%+v, %+v), want (%+v, %+v)",
			uiT.Accent, uiT.AccentText, th.Colors.Primary, th.Colors.OnPrimary)
	}
	if uiT.Text != th.Colors.OnSurface || uiT.TextMuted != th.Colors.OnSurfaceVariant {
		t.Fatal("Text/TextMuted did not bridge to OnSurface/OnSurfaceVariant")
	}
	if uiT.Border != th.Colors.Outline {
		t.Fatalf("high contrast uiT.Border = %+v, want Outline %+v", uiT.Border, th.Colors.Outline)
	}
	if uiT.Danger != th.Colors.Error || uiT.Warning != th.Warning || uiT.Success != th.Success {
		t.Fatal("semantic Danger/Warning/Success roles did not bridge cleanly")
	}
	if uiT.Inverse != th.Colors.InverseSurface || uiT.InverseText != th.Colors.InverseOnSurface {
		t.Fatal("Inverse/InverseText did not bridge to InverseSurface/InverseOnSurface")
	}
	if uiT.FocusRingWidth != 3 || uiT.FocusRingOffset != 2 {
		t.Fatalf("high-contrast focus ring = (%v, %v), want (3, 2)", uiT.FocusRingWidth, uiT.FocusRingOffset)
	}
	if uiT.FontSize != 21 || uiT.Font != "Roboto" {
		t.Fatalf("FontSize/Font = (%v, %q), want (21, Roboto)", uiT.FontSize, uiT.Font)
	}
	if uiT.Radius != th.Shapes.Small || uiT.Spacing != 4 {
		t.Fatalf("Radius/Spacing = (%v, %v), want (%v, 4)", uiT.Radius, uiT.Spacing, th.Shapes.Small)
	}

	// Mutating returned *ui.Theme must not affect another ToUITheme call.
	uiT.Accent = ui.Hex("#000000")
	if th.UITheme().Accent != th.Colors.Primary {
		t.Fatal("ToUITheme/UITheme must return fresh copies")
	}
}

func TestDefaultThemeFollowsDarkAndPreferences(t *testing.T) {
	var seen []*Theme
	var seenUI []*ui.Theme

	tt := ui.NewTester(func(c *ui.Context) {
		seen = append(seen, CurrentTheme(c))
		seenUI = append(seenUI, c.Theme())
		ui.Box(c).Size(40, 40)
	}, 400, 300)

	light := seen[len(seen)-1]
	if light.Dark {
		t.Fatal("initial DefaultTheme should be light")
	}
	if light.Colors.Primary != ThemeFromSeed(DefaultSeedColor).Colors.Primary {
		t.Fatal("initial DefaultTheme should derive from DefaultSeedColor")
	}
	if light.Contrast != tokens.ContrastStandard || light.EffectiveTextScale() != 1 || light.ReduceMotion {
		t.Fatalf("unexpected baseline default preferences: %+v", light)
	}

	tt.SetDark(true)
	dark := seen[len(seen)-1]
	if !dark.Dark {
		t.Fatal("DefaultTheme did not react to SetDark(true)")
	}
	if dark.Colors.Surface == light.Colors.Surface {
		t.Fatal("dark Surface should differ from light Surface")
	}

	accent := ui.Hex("#e65100")
	tt.SetPreferences(ui.Preferences{
		Accent:       accent,
		HighContrast: true,
		TextScale:    1.5,
		ReduceMotion: true,
	})
	prefTheme := seen[len(seen)-1]
	if !prefTheme.Dark {
		t.Fatal("prefTheme should stay dark after SetDark(true)")
	}
	if prefTheme.Contrast != tokens.ContrastHigh {
		t.Fatalf("prefTheme.Contrast = %v, want ContrastHigh", prefTheme.Contrast)
	}
	if prefTheme.EffectiveTextScale() != 1.5 {
		t.Fatalf("prefTheme.TextScale = %v, want 1.5", prefTheme.EffectiveTextScale())
	}
	if !prefTheme.ReduceMotion {
		t.Fatal("prefTheme.ReduceMotion should be true")
	}
	expectedPrimary := ThemeFromSeed(accent, ThemeOptions{Dark: true, Contrast: tokens.ContrastHigh}).Colors.Primary
	if prefTheme.Colors.Primary != expectedPrimary {
		t.Fatalf("prefTheme Primary = %+v, want %+v derived from Accent preference", prefTheme.Colors.Primary, expectedPrimary)
	}
	if seenUI[len(seenUI)-1] == nil {
		t.Fatal("window ui.Theme unexpectedly nil")
	}
}

func TestNestedThemeScopeAndOverlayInheritance(t *testing.T) {
	outerTheme := ThemeFromSeed(ui.Hex("#6750a4"), ThemeOptions{Dark: false})
	innerTheme := ThemeFromSeed(ui.Hex("#1b873f"), ThemeOptions{Dark: true})

	var (
		outerBefore       *Theme
		outerAfter        *Theme
		innerGot          *Theme
		innerUIGot        *ui.Theme
		overlayGot        *Theme
		overlayUIGot      *ui.Theme
		overlayPaintTheme *ui.Theme
		popoverGot        *Theme
		dialogGot         *Theme
		menuGot           *Theme
		openPopover       = true
		openDialog        = true
		openMenu          = true
	)

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, outerTheme, func() {
			outerBefore = CurrentTheme(c)

			ThemeScope(c, innerTheme, func() {
				innerGot = CurrentTheme(c)
				innerUIGot = c.Theme()

				ui.Overlay(c, func() {
					overlayGot = CurrentTheme(c)
					overlayUIGot = c.Theme()
					ui.Box(c).Size(30, 20).Draw(func(p *ui.Painter, r ui.Rect) {
						overlayPaintTheme = p.Theme()
					})
				})

				anchor := ui.Box(c).Size(60, 24)
				ui.PopoverBase(c, anchor, &openPopover, func(panel ui.Element) {
					popoverGot = CurrentTheme(c)
					panel.Children(func() { ui.Text(c, "pop") })
				})

				ui.DialogBase(c, &openDialog, func(backdrop, panel ui.Element) {
					dialogGot = CurrentTheme(c)
					panel.Children(func() { ui.Text(c, "dlg") })
				})

				menu := ui.MenuBase(c.Key("menu"), &openMenu)
				menu.Trigger.Children(func() { ui.Text(c, "menu") })
				menu.Popup(func(panel ui.Element) {
					menuGot = CurrentTheme(c)
					panel.Children(func() { ui.Text(c, "item") })
				})
			})

			outerAfter = CurrentTheme(c)
		})
	}, 500, 400)

	if outerBefore == nil || outerAfter == nil {
		t.Fatal("outer theme snapshots missing")
	}
	if outerBefore.Dark || outerBefore.Colors.Primary != outerTheme.Colors.Primary {
		t.Fatalf("outerBefore = (Dark:%v Primary:%+v), want Light Purple", outerBefore.Dark, outerBefore.Colors.Primary)
	}
	if outerAfter.Dark || outerAfter.Colors.Primary != outerTheme.Colors.Primary {
		t.Fatalf("outerAfter did not restore cleanly: (Dark:%v Primary:%+v)", outerAfter.Dark, outerAfter.Colors.Primary)
	}
	if innerGot == nil || !innerGot.Dark || innerGot.Colors.Primary != innerTheme.Colors.Primary {
		t.Fatalf("innerGot = (Dark:%v Primary:%+v), want Dark Green", innerGot.Dark, innerGot.Colors.Primary)
	}
	if innerUIGot == nil || !innerUIGot.Dark || innerUIGot.Accent != innerTheme.Colors.Primary {
		t.Fatalf("c.Theme() inside inner ThemeScope did not bridge to inner ui.Theme: %+v", innerUIGot)
	}
	if overlayGot == nil || overlayGot.Colors.Primary != innerTheme.Colors.Primary || !overlayGot.Dark {
		t.Fatalf("CurrentTheme inside ui.Overlay = %+v, want inner Dark Green", overlayGot)
	}
	if overlayUIGot != innerUIGot || overlayPaintTheme != innerUIGot {
		t.Fatalf("Overlay c.Theme()/p.Theme() mismatch: overlayUIGot=%p paint=%p inner=%p",
			overlayUIGot, overlayPaintTheme, innerUIGot)
	}
	for name, got := range map[string]*Theme{
		"PopoverBase": popoverGot,
		"DialogBase":  dialogGot,
		"MenuBase":    menuGot,
	} {
		if got == nil || !got.Dark || got.Colors.Primary != innerTheme.Colors.Primary {
			t.Fatalf("%s CurrentTheme = %+v, want inner Dark Green", name, got)
		}
	}

	// Verify Preferences propagate into explicit ThemeScope AND native UITheme FontSize.
	tt.SetPreferences(ui.Preferences{
		HighContrast: true,
		TextScale:    1.5,
		ReduceMotion: true,
	})
	if innerGot.Contrast != tokens.ContrastHigh || innerGot.EffectiveTextScale() != 1.5 || !innerGot.ReduceMotion {
		t.Fatalf("explicit ThemeScope did not react to Preferences: Contrast=%v TextScale=%v ReduceMotion=%v",
			innerGot.Contrast, innerGot.EffectiveTextScale(), innerGot.ReduceMotion)
	}
	if innerUIGot.FontSize != 21 || innerUIGot.FocusRingWidth != 3 {
		t.Fatalf("bridged UITheme did not scale with Preferences: FontSize=%v FocusRingWidth=%v",
			innerUIGot.FontSize, innerUIGot.FocusRingWidth)
	}
}

func TestThemeScopeNestedUIThemedAndManualThemePreferences(t *testing.T) {
	outerTheme := ThemeFromSeed(ui.Hex("#6750a4"), ThemeOptions{Dark: false})
	customUI := ui.DarkTheme()
	customUI.Accent = ui.Hex("#00bfa5")

	var stockDarkGot, customDarkGot, manualResolved *Theme
	manual := Theme{
		Dark:   false,
		Colors: outerTheme.Colors,
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, outerTheme, func() {
			ui.Themed(c, ui.DarkTheme()).Children(func() {
				stockDarkGot = CurrentTheme(c)
			})
			ui.Themed(c, customUI).Children(func() {
				customDarkGot = CurrentTheme(c)
			})
		})
		ThemeScope(c, &manual, func() {
			manualResolved = CurrentTheme(c)
		})
	}, 400, 300)

	if stockDarkGot == nil || !stockDarkGot.Dark {
		t.Fatalf("nested ui.Themed(DarkTheme) should switch CurrentTheme to dark, got %+v", stockDarkGot)
	}
	if customDarkGot == nil || !customDarkGot.Dark {
		t.Fatal("nested custom ui.Themed should preserve Dark: true")
	}
	wantCustomPrimary := ThemeFromSeed(customUI.Accent, ThemeOptions{Dark: true}).Colors.Primary
	if customDarkGot.Colors.Primary != wantCustomPrimary {
		t.Fatalf("nested custom ui.Themed Accent = %+v, want %+v", customDarkGot.Colors.Primary, wantCustomPrimary)
	}

	tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1.25, ReduceMotion: true})
	if manualResolved.Contrast != tokens.ContrastHigh || manualResolved.EffectiveTextScale() != 1.25 || !manualResolved.ReduceMotion {
		t.Fatalf("manual theme under Preferences = Contrast:%v TextScale:%v ReduceMotion:%v",
			manualResolved.Contrast, manualResolved.EffectiveTextScale(), manualResolved.ReduceMotion)
	}
	if manualResolved.Colors.Primary != outerTheme.Colors.Primary {
		t.Fatal("manual unseeded theme HighContrast must preserve custom Primary color instead of replacing it with seed")
	}
}

func TestThemeAliasWarmRegistrationAndRebind(t *testing.T) {
	light, dark := *ui.LightTheme(), *ui.DarkTheme()
	first := ThemeFromSeed(ui.RGB(200, 64, 64))
	second := ThemeFromSeed(ui.RGB(64, 96, 200))
	registerThemeAlias(&light, first)
	registerThemeAlias(&dark, second)
	if got := testing.AllocsPerRun(100, func() {
		registerThemeAlias(&light, first)
		registerThemeAlias(&dark, second)
	}); got != 0 {
		t.Errorf("warm alias registrations allocate %g times per pair, want zero", got)
	}

	// Rebind an alias in the secondary slot, then populate both slots again.
	registerThemeAlias(&light, second)
	if got, ok := lookupScopedTheme(&light); !ok || got != second {
		t.Fatal("rebinding the secondary alias returned its old theme")
	}
	registerThemeAlias(&dark, first)
	if got, ok := lookupScopedTheme(&dark); !ok || got != first {
		t.Fatal("rebinding the other alias returned its old theme")
	}
	if got, ok := lookupScopedTheme(&light); !ok || got != second {
		t.Fatal("publishing a new primary entry lost the rebound theme")
	}
}

func TestThemeScopeWeakRegistryNoMemoryLeak(t *testing.T) {
	runOnce := func(seed ui.Color) {
		th := ThemeFromSeed(seed)
		ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				_ = CurrentTheme(c)
				ui.Box(c).Size(10, 10)
			})
		}, 200, 200)
	}

	runtime.GC()
	baseline := themeRegistryCountForTest()

	for i := range 24 {
		runOnce(ui.RGBA(uint8(40+i*7), 90, 200, 1))
	}

	for range 12 {
		runtime.GC()
		runtime.Gosched()
		if themeRegistryCountForTest() <= baseline {
			break
		}
	}
	if got := themeRegistryCountForTest(); got > baseline {
		t.Fatalf("theme registry leaked entries after scopes dropped: count=%d baseline=%d", got, baseline)
	}
}

func TestWithPreferencesRoundTripAndManualEdits(t *testing.T) {
	seed := ui.Hex("#1E88E5")
	base := ThemeFromSeed(seed)
	highPrefs := ui.Preferences{HighContrast: true, ReduceMotion: true, TextScale: 1.5}
	normalPrefs := ui.Preferences{HighContrast: false, ReduceMotion: false, TextScale: 1}

	high := base.WithPreferences(highPrefs)
	if high.Contrast != tokens.ContrastHigh || !high.ReduceMotion || high.TextScale != 1.5 {
		t.Fatalf("high preferences not applied: contrast=%v rm=%v scale=%v", high.Contrast, high.ReduceMotion, high.TextScale)
	}
	if high.Colors == base.Colors {
		t.Fatal("expected high contrast seeded theme to regenerate colors")
	}

	restored := high.WithPreferences(normalPrefs)
	if restored.Contrast != base.Contrast || restored.ReduceMotion != base.ReduceMotion || restored.TextScale != base.TextScale {
		t.Fatalf("restored theme did not recover baseline prefs: got=(c=%v rm=%v s=%v) want=(c=%v rm=%v s=%v)",
			restored.Contrast, restored.ReduceMotion, restored.TextScale, base.Contrast, base.ReduceMotion, base.TextScale)
	}
	if restored.Colors != base.Colors || restored.Warning != base.Warning || restored.Success != base.Success {
		t.Fatal("restored seeded theme colors/semantic roles did not match baseline")
	}

	// Repeated high -> normal -> high -> normal remains strictly idempotent.
	restoredAgain := restored.WithPreferences(highPrefs).WithPreferences(normalPrefs)
	if restoredAgain.Contrast != base.Contrast || restoredAgain.ReduceMotion != base.ReduceMotion ||
		restoredAgain.TextScale != base.TextScale || restoredAgain.Colors != base.Colors {
		t.Fatal("repeated WithPreferences round-trip was not idempotent")
	}

	// Manual un-seeded theme restores original un-mixed Outline and Contrast.
	manual := &Theme{Colors: base.Colors, Font: "Custom"}
	manualHigh := manual.WithPreferences(highPrefs)
	if manualHigh.Colors.Outline == manual.Colors.Outline {
		t.Fatal("expected manual high-contrast theme to strengthen Outline")
	}
	manualRestored := manualHigh.WithPreferences(normalPrefs)
	if manualRestored.Colors.Outline != manual.Colors.Outline || manualRestored.Contrast != 0 || manualRestored.ReduceMotion {
		t.Fatalf("manual theme did not recover baseline on normal prefs: got c=%v rm=%v", manualRestored.Contrast, manualRestored.ReduceMotion)
	}

	// Explicit post-WithPreferences caller edits survive while untouched fields recover.
	edited := high.Clone()
	edited.Font = "RobotoMono"
	editedRestored := edited.WithPreferences(normalPrefs)
	if editedRestored.Font != "RobotoMono" {
		t.Fatalf("caller Font override lost: got %q", editedRestored.Font)
	}
	if editedRestored.Contrast != base.Contrast || editedRestored.ReduceMotion || editedRestored.TextScale != 1 {
		t.Fatalf("untouched preference fields did not restore after Font edit: c=%v rm=%v s=%v",
			editedRestored.Contrast, editedRestored.ReduceMotion, editedRestored.TextScale)
	}

	// Theme's own explicit strict settings are never relaxed by normal prefs.
	strict := ThemeFromSeed(seed, ThemeOptions{Contrast: tokens.ContrastHigh, ReduceMotion: true, TextScale: 1.25})
	strictAfter := strict.WithPreferences(normalPrefs)
	if strictAfter.Contrast != tokens.ContrastHigh || !strictAfter.ReduceMotion || strictAfter.TextScale != 1.25 {
		t.Fatalf("explicit theme baseline should be preserved: c=%v rm=%v s=%v",
			strictAfter.Contrast, strictAfter.ReduceMotion, strictAfter.TextScale)
	}

	// ThemeScope toggling HighContrast/ReduceMotion dynamically also recovers.
	var seen *Theme
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, base, func() {
			seen = CurrentTheme(c)
			ui.Text(c, "Scope")
		})
	}, 200, 100)

	tt.SetPreferences(highPrefs)
	if seen == nil || seen.Contrast != tokens.ContrastHigh || !seen.ReduceMotion {
		t.Fatalf("ThemeScope failed to apply high prefs: %+v", seen)
	}
	tt.SetPreferences(normalPrefs)
	if seen.Contrast != base.Contrast || seen.ReduceMotion != base.ReduceMotion || seen.Colors != base.Colors {
		t.Fatalf("ThemeScope failed to restore normal prefs: c=%v rm=%v", seen.Contrast, seen.ReduceMotion)
	}
}

func TestThemeScopeHighContrastSteadyRebuildSkipsDynamicScheme(t *testing.T) {
	uniqueSeed := ui.RGBA(0x31, 0x77, 0x99, 1)
	base := ThemeFromSeed(uniqueSeed)
	tick := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, base, func() {
			if tick >= 0 {
				ui.Text(c, "Tick")
			}
		})
	}, 200, 100)

	tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1})
	tt.Frame()
	before := schemeComputeCount.Load()

	for i := 1; i <= 20; i++ {
		tick = i
		tt.Frame()
	}
	if after := schemeComputeCount.Load(); after != before {
		t.Fatalf("steady HighContrast ThemeScope rebuilds recomputed DynamicScheme %d times", after-before)
	}
}

func TestNaNPreferencesDoNotBloatThemeCaches(t *testing.T) {
	nan := float32(math.NaN())
	infPos := float32(math.Inf(1))
	infNeg := float32(math.Inf(-1))

	th := ThemeFromSeed(ui.Hex("#6750A4"), ThemeOptions{
		Contrast:  tokens.Contrast(math.NaN()),
		TextScale: nan,
		Shapes:    &ShapeScale{ExtraSmall: nan, Large: infPos, Medium: 12},
	})
	if got := th.EffectiveTextScale(); got != 1 {
		t.Fatalf("EffectiveTextScale with NaN = %v, want 1", got)
	}
	if got := th.Shapes.Radius(tokens.ShapeExtraSmall); got != float32(tokens.ShapeExtraSmall.Radius()) {
		t.Fatalf("ShapeScale NaN radius = %v, want fallback %v", got, tokens.ShapeExtraSmall.Radius())
	}

	_ = cachedThemeFromSeed(DefaultSeedColor, false, tokens.TonalSpot, ui.Preferences{TextScale: 1})
	defaultThemeMu.RLock()
	defBefore := len(defaultThemes)
	defaultThemeMu.RUnlock()

	for range 20 {
		_ = cachedThemeFromSeed(DefaultSeedColor, false, tokens.TonalSpot, ui.Preferences{TextScale: nan})
		_ = cachedThemeFromSeed(DefaultSeedColor, false, tokens.TonalSpot, ui.Preferences{TextScale: infPos})
		_ = cachedThemeFromSeed(DefaultSeedColor, false, tokens.TonalSpot, ui.Preferences{TextScale: infNeg})
	}
	defaultThemeMu.RLock()
	defAfter := len(defaultThemes)
	defaultThemeMu.RUnlock()
	if defAfter != defBefore {
		t.Fatalf("defaultThemes cache bloated on NaN/Inf TextScale: before=%d after=%d", defBefore, defAfter)
	}

	runtime.GC()
	baseSpec := themeSpecRegistryCountForTest()
	for range 20 {
		func() {
			tmp := ui.NewTester(func(c *ui.Context) {
				dirty := &Theme{
					Contrast:  tokens.Contrast(math.NaN()),
					TextScale: nan,
					Shapes:    ShapeScale{Small: nan},
				}
				ThemeScope(c, dirty, func() {
					ui.Text(c, "nan")
				})
			}, 200, 100)
			tmp.SetPreferences(ui.Preferences{TextScale: nan})
		}()
	}
	if gotSpec := themeSpecRegistryCountForTest(); gotSpec > baseSpec+1 {
		t.Fatalf("themeBySpec bloated on NaN scopes: before=%d after=%d", baseSpec, gotSpec)
	}
	for range 25 {
		runtime.GC()
		runtime.Gosched()
		if themeRegistryCountForTest() <= baseSpec && themeSpecRegistryCountForTest() <= baseSpec {
			break
		}
	}
	if gotSpec := themeSpecRegistryCountForTest(); gotSpec > baseSpec {
		t.Fatalf("O(1) cleanup left stale spec entries: count=%d baseline=%d", gotSpec, baseSpec)
	}
}

func TestThemeDensityAndMonoFontPropagation(t *testing.T) {
	// Zero options remain Comfortable with empty MonoFont and Spacing == 4.
	def := ThemeFromSeed(DefaultSeedColor)
	if def.Density != tokens.DensityComfortable || def.MonoFont != "" {
		t.Fatalf("default Density/MonoFont = (%v, %q), want (Comfortable, empty)", def.Density, def.MonoFont)
	}
	if got := def.ToUITheme().Spacing; got != 4 {
		t.Fatalf("default ui.Theme.Spacing = %v, want 4", got)
	}

	// Out-of-range Density in ThemeOptions falls back safely to Comfortable.
	invalid := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Density: tokens.Density(99)})
	if invalid.Density != tokens.DensityComfortable {
		t.Fatalf("out-of-range Density = %v, want DensityComfortable", invalid.Density)
	}

	// Desktop/Compact Density and MonoFont survive WithPreferences, manual edits,
	// and nested ThemeScope + Overlay inheritance.
	desk := ThemeFromSeed(ui.Hex("#2e7d32"), ThemeOptions{
		Density:  tokens.DensityDesktop,
		MonoFont: "JetBrains Mono",
	})
	if desk.Density != tokens.DensityDesktop || desk.MonoFont != "JetBrains Mono" {
		t.Fatalf("desk Density/MonoFont = (%v, %q)", desk.Density, desk.MonoFont)
	}
	if got := desk.ToUITheme().Spacing; got != float32(tokens.DensityDesktop.SpacingUnit()) {
		t.Fatalf("desk ui.Theme.Spacing = %v, want %v", got, tokens.DensityDesktop.SpacingUnit())
	}

	high := desk.WithPreferences(ui.Preferences{HighContrast: true, TextScale: 1.25})
	if high.Density != tokens.DensityDesktop || high.MonoFont != "JetBrains Mono" {
		t.Fatalf("WithPreferences dropped Density/MonoFont: (%v, %q)", high.Density, high.MonoFont)
	}
	edited := high.Clone()
	edited.Density = tokens.DensityCompact
	edited.MonoFont = "Cascadia Code"
	restored := edited.WithPreferences(ui.Preferences{TextScale: 1})
	if restored.Density != tokens.DensityCompact || restored.MonoFont != "Cascadia Code" {
		t.Fatalf("caller edits to Density/MonoFont lost on restore: (%v, %q)", restored.Density, restored.MonoFont)
	}

	var outerGot, innerGot, overlayGot *Theme
	ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, desk, func() {
			outerGot = CurrentTheme(c)
			ThemeScope(c, restored, func() {
				innerGot = CurrentTheme(c)
				ui.Overlay(c, func() {
					overlayGot = CurrentTheme(c)
					ui.Box(c).Size(10, 10)
				})
			})
		})
	}, 200, 160)

	if outerGot == nil || outerGot.Density != tokens.DensityDesktop || outerGot.MonoFont != "JetBrains Mono" {
		t.Fatalf("outer ThemeScope Density/MonoFont = %+v", outerGot)
	}
	if innerGot == nil || innerGot.Density != tokens.DensityCompact || innerGot.MonoFont != "Cascadia Code" {
		t.Fatalf("inner ThemeScope Density/MonoFont = %+v", innerGot)
	}
	if overlayGot == nil || overlayGot.Density != tokens.DensityCompact || overlayGot.MonoFont != "Cascadia Code" {
		t.Fatalf("overlay ThemeScope Density/MonoFont = %+v", overlayGot)
	}
}

func TestTextWithAndTabularNums(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{MonoFont: "Fira Code"})
	var defR, singleR, middleR, startR, tabR ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Width(120).Gap(4).Children(func() {
				TextWith(c, "Default body text").DrawOver(func(_ *ui.Painter, r ui.Rect) { defR = r })
				TextWith(c, "A very long file path /usr/local/share/mygo-md3e/typography.go", TextOptions{
					Role:     tokens.BodySmall,
					MaxLines: 1,
					Truncate: TruncateEnd,
				}).DrawOver(func(_ *ui.Painter, r ui.Rect) { singleR = r })
				TextWith(c, "A very long file path /usr/local/share/mygo-md3e/typography.go", TextOptions{
					Role:     tokens.BodySmall,
					Truncate: TruncateMiddle,
					Mono:     true,
				}).DrawOver(func(_ *ui.Painter, r ui.Rect) { middleR = r })
				TextWith(c, "A very long file path /usr/local/share/mygo-md3e/typography.go", TextOptions{
					Role:     tokens.BodySmall,
					MaxLines: 1,
					Truncate: TruncateStart,
					Color:    th.Colors.Primary,
				}).DrawOver(func(_ *ui.Painter, r ui.Rect) { startR = r })
				TabularNums(TextWith(c, "123,456.78 ms", TextOptions{
					Role:        tokens.LabelLarge,
					Emphasized:  true,
					TabularNums: true,
				})).DrawOver(func(_ *ui.Painter, r ui.Rect) { tabR = r })
				// Out-of-range Role falls back safely to BodyMedium (non-zero height).
				TextWith(c, "Fallback role", TextOptions{Role: tokens.TypeRole(99)})
			})
		})
	}, 240, 220)

	for name, r := range map[string]ui.Rect{
		"default": defR,
		"single":  singleR,
		"middle":  middleR,
		"start":   startR,
		"tabular": tabR,
	} {
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("TextWith(%s) laid out with empty rect %+v", name, r)
		}
	}
	if middleR.W > 120.5 || startR.W > 120.5 || singleR.W > 120.5 {
		t.Fatalf("truncated texts overflowed 120 DIP container: single=%v middle=%v start=%v",
			singleR.W, middleR.W, startR.W)
	}
	// Single-line BodySmall should not wrap taller than one line (~16 DIP).
	if middleR.H > 22 || singleR.H > 22 || startR.H > 22 {
		t.Fatalf("single-line truncated text wrapped unexpectedly: single=%v middle=%v start=%v",
			singleR.H, middleR.H, startR.H)
	}
	if tt.FramePending() {
		t.Fatal("static TextWith should not leave frames pending")
	}

	// Passing more than one TextOptions must panic.
	defer func() {
		if recover() == nil {
			t.Fatal("expected TextWith with 2 options to panic")
		}
	}()
	ui.NewTester(func(c *ui.Context) {
		TextWith(c, "panic", TextOptions{}, TextOptions{})
	}, 100, 50)
}

func TestRoleSafeTextHelpersPreserveBackwardCompatibility(t *testing.T) {
	if tokens.DisplayLarge != 0 {
		t.Fatalf("tokens.DisplayLarge = %d, want 0", tokens.DisplayLarge)
	}
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{MonoFont: "Fira Code"})
	var bodyRef, bodyColor, bodySmall ui.Rect
	var labelRef, labelColor, titleRef, titleColor, headRef, headColor, dispRef, dispZero, compatDisp ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Width(600).Gap(4).Children(func() {
				Text(c, "RefBody", tokens.BodyMedium).DrawOver(func(_ *ui.Painter, r ui.Rect) { bodyRef = r })
				BodyText(c, "ColorBody", TextOptions{Color: th.Colors.OnSurfaceVariant, TabularNums: true}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { bodyColor = r })
				BodyText(c, "SmallBody", TextOptions{Role: tokens.BodySmall}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { bodySmall = r })

				Text(c, "RefLabel", tokens.LabelMedium).DrawOver(func(_ *ui.Painter, r ui.Rect) { labelRef = r })
				LabelText(c, "ColorLabel", TextOptions{Color: th.Colors.Primary, Mono: true}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { labelColor = r })

				Text(c, "RefTitle", tokens.TitleMedium).DrawOver(func(_ *ui.Painter, r ui.Rect) { titleRef = r })
				TitleText(c, "ColorTitle", TextOptions{Color: th.Colors.OnSurface, Emphasized: true}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { titleColor = r })

				Text(c, "RefHead", tokens.HeadlineMedium).DrawOver(func(_ *ui.Painter, r ui.Rect) { headRef = r })
				HeadlineText(c, "ColorHead", TextOptions{Color: th.Colors.OnSurface, MaxLines: 1, Truncate: TruncateEnd}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { headColor = r })

				Text(c, "RefDisp", tokens.DisplayLarge).DrawOver(func(_ *ui.Painter, r ui.Rect) { dispRef = r })
				DisplayText(c, "ZeroDisp", TextOptions{Color: th.Colors.Primary}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { dispZero = r })
				TextWith(c, "CompatDisp", TextOptions{Role: tokens.DisplayLarge}).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { compatDisp = r })
			})
		})
	}, 640, 600)

	if tt.FramePending() {
		t.Fatal("static role text helpers left frames pending")
	}
	checkSameH := func(name string, got, want ui.Rect) {
		t.Helper()
		if got.H <= 0 || math.Abs(float64(got.H-want.H)) > 1.5 {
			t.Fatalf("%s height = %.1f, want ~%.1f (must not jump to DisplayLarge %.1f)", name, got.H, want.H, dispRef.H)
		}
	}
	checkSameH("BodyText(TextOptions{Color})", bodyColor, bodyRef)
	checkSameH("LabelText(TextOptions{Color})", labelColor, labelRef)
	checkSameH("TitleText(TextOptions{Color})", titleColor, titleRef)
	checkSameH("HeadlineText(TextOptions{Color})", headColor, headRef)
	checkSameH("DisplayText(TextOptions{Color})", dispZero, dispRef)
	checkSameH("TextWith(TextOptions{Role: DisplayLarge})", compatDisp, dispRef)
	if bodySmall.H >= bodyColor.H {
		t.Fatalf("explicit BodySmall override height %.1f should be smaller than BodyMedium %.1f", bodySmall.H, bodyColor.H)
	}
	if dispRef.H <= headRef.H+10 {
		t.Fatalf("expected DisplayLarge (%.1f) strictly taller than HeadlineMedium (%.1f)", dispRef.H, headRef.H)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected BodyText with 2 options to panic")
		}
	}()
	ui.NewTester(func(c *ui.Context) {
		BodyText(c, "panic", TextOptions{}, TextOptions{})
	}, 100, 50)
}

func colorBetween(c, a, b ui.Color) bool {
	inRange := func(v, x, y uint8) bool {
		lo, hi := min(x, y), max(x, y)
		// Allow ±1 rounding tolerance from sRGB Mix rounding.
		if lo > 0 {
			lo--
		}
		if hi < 255 {
			hi++
		}
		return v >= lo && v <= hi
	}
	return inRange(c.R, a.R, b.R) && inRange(c.G, a.G, b.G) && inRange(c.B, a.B, b.B) && inRange(c.A, a.A, b.A)
}

func assertAllColorsOpaque(t *testing.T, label string, th *Theme) {
	t.Helper()
	cs := th.Colors
	roles := map[string]ui.Color{
		"Primary":                 cs.Primary,
		"OnPrimary":               cs.OnPrimary,
		"PrimaryContainer":        cs.PrimaryContainer,
		"OnPrimaryContainer":      cs.OnPrimaryContainer,
		"InversePrimary":          cs.InversePrimary,
		"PrimaryFixed":            cs.PrimaryFixed,
		"PrimaryFixedDim":         cs.PrimaryFixedDim,
		"OnPrimaryFixed":          cs.OnPrimaryFixed,
		"OnPrimaryFixedVariant":   cs.OnPrimaryFixedVariant,
		"Secondary":               cs.Secondary,
		"OnSecondary":             cs.OnSecondary,
		"SecondaryContainer":      cs.SecondaryContainer,
		"OnSecondaryContainer":    cs.OnSecondaryContainer,
		"SecondaryFixed":          cs.SecondaryFixed,
		"SecondaryFixedDim":       cs.SecondaryFixedDim,
		"OnSecondaryFixed":        cs.OnSecondaryFixed,
		"OnSecondaryFixedVariant": cs.OnSecondaryFixedVariant,
		"Tertiary":                cs.Tertiary,
		"OnTertiary":              cs.OnTertiary,
		"TertiaryContainer":       cs.TertiaryContainer,
		"OnTertiaryContainer":     cs.OnTertiaryContainer,
		"TertiaryFixed":           cs.TertiaryFixed,
		"TertiaryFixedDim":        cs.TertiaryFixedDim,
		"OnTertiaryFixed":         cs.OnTertiaryFixed,
		"OnTertiaryFixedVariant":  cs.OnTertiaryFixedVariant,
		"Error":                   cs.Error,
		"OnError":                 cs.OnError,
		"ErrorContainer":          cs.ErrorContainer,
		"OnErrorContainer":        cs.OnErrorContainer,
		"Background":              cs.Background,
		"OnBackground":            cs.OnBackground,
		"Surface":                 cs.Surface,
		"SurfaceDim":              cs.SurfaceDim,
		"SurfaceBright":           cs.SurfaceBright,
		"OnSurface":               cs.OnSurface,
		"OnSurfaceVariant":        cs.OnSurfaceVariant,
		"SurfaceVariant":          cs.SurfaceVariant,
		"SurfaceContainerLowest":  cs.SurfaceContainerLowest,
		"SurfaceContainerLow":     cs.SurfaceContainerLow,
		"SurfaceContainer":        cs.SurfaceContainer,
		"SurfaceContainerHigh":    cs.SurfaceContainerHigh,
		"SurfaceContainerHighest": cs.SurfaceContainerHighest,
		"SurfaceTint":             cs.SurfaceTint,
		"Outline":                 cs.Outline,
		"OutlineVariant":          cs.OutlineVariant,
		"InverseSurface":          cs.InverseSurface,
		"InverseOnSurface":        cs.InverseOnSurface,
		"Scrim":                   cs.Scrim,
		"Shadow":                  cs.Shadow,
		"Warning":                 th.Warning,
		"OnWarning":               th.OnWarning,
		"WarningContainer":        th.WarningContainer,
		"OnWarningContainer":      th.OnWarningContainer,
		"Success":                 th.Success,
		"OnSuccess":               th.OnSuccess,
		"SuccessContainer":        th.SuccessContainer,
		"OnSuccessContainer":      th.OnSuccessContainer,
	}
	for name, col := range roles {
		if col.A == 0 {
			t.Fatalf("%s: color role %s became transparent", label, name)
		}
	}
}

func TestLerpThemeEndpointsMidpointContrastAndClamping(t *testing.T) {
	lightShapes := DefaultShapeScale()
	lightShapes.Medium = 10
	darkShapes := DefaultShapeScale()
	darkShapes.Medium = 20

	light := ThemeFromSeed(ui.Hex("#6750A4"), ThemeOptions{
		Dark:      false,
		Motion:    motion.Expressive,
		Density:   tokens.DensityComfortable,
		Font:      "Inter",
		MonoFont:  "JetBrains Mono",
		TextScale: 1.0,
		Shapes:    &lightShapes,
	})
	dark := ThemeFromSeed(ui.Hex("#1B873F"), ThemeOptions{
		Dark:         true,
		Contrast:     tokens.ContrastHigh,
		Motion:       motion.Standard,
		Density:      tokens.DensityCompact,
		Font:         "Roboto",
		MonoFont:     "Fira Code",
		TextScale:    1.5,
		ReduceMotion: true,
		Shapes:       &darkShapes,
	})

	// t=0, NaN, -Inf, and negative values clamp cleanly to from.
	for name, tv := range map[string]float32{
		"zero":   0,
		"neg":    -0.5,
		"nan":    float32(math.NaN()),
		"negInf": float32(math.Inf(-1)),
	} {
		got := LerpTheme(light, dark, tv)
		if got.Colors != light.Colors || got.Dark != light.Dark || got.Warning != light.Warning || got.Success != light.Success {
			t.Fatalf("LerpTheme(t=%s) did not match light endpoint", name)
		}
		if got.TextScale != light.TextScale || got.Font != light.Font || got.MonoFont != light.MonoFont || got.Density != light.Density {
			t.Fatalf("LerpTheme(t=%s) discrete/scale fields mismatch: %+v", name, got)
		}
	}

	// t=1, +Inf, and >1 clamp cleanly to to.
	for name, tv := range map[string]float32{
		"one":    1,
		"gtOne":  2.5,
		"posInf": float32(math.Inf(1)),
	} {
		got := LerpTheme(light, dark, tv)
		if got.Colors != dark.Colors || got.Dark != dark.Dark || got.Warning != dark.Warning || got.Success != dark.Success {
			t.Fatalf("LerpTheme(t=%s) did not match dark endpoint", name)
		}
		if got.TextScale != dark.TextScale || got.Font != dark.Font || got.MonoFont != dark.MonoFont || got.Density != dark.Density {
			t.Fatalf("LerpTheme(t=%s) discrete/scale fields mismatch: %+v", name, got)
		}
	}

	// Discrete fields switch at t >= 0.5; TextScale interpolates linearly.
	below := LerpTheme(light, dark, 0.49)
	if below.Dark || below.Motion != motion.Expressive || below.Density != tokens.DensityComfortable ||
		below.Font != "Inter" || below.MonoFont != "JetBrains Mono" || below.Shapes.Medium != 10 {
		t.Fatalf("LerpTheme(0.49) switched discrete fields too early: %+v", below)
	}

	beforeCount := schemeComputeCount.Load()
	mid := LerpTheme(light, dark, 0.5)
	if afterCount := schemeComputeCount.Load(); afterCount != beforeCount {
		t.Fatalf("LerpTheme incremented schemeComputeCount by %d, must not pollute schemeCache", afterCount-beforeCount)
	}
	if mid.hasSeed {
		t.Fatal("intermediate LerpTheme must clear hasSeed to prevent schemeCache pollution")
	}
	if !mid.Dark || mid.Motion != motion.Standard || mid.Density != tokens.DensityCompact ||
		mid.Font != "Roboto" || mid.MonoFont != "Fira Code" || mid.Shapes.Medium != 20 || !mid.ReduceMotion {
		t.Fatalf("LerpTheme(0.5) did not switch discrete fields at t >= 0.5: %+v", mid)
	}
	if math.Abs(float64(mid.EffectiveTextScale()-1.25)) > 1e-4 {
		t.Fatalf("LerpTheme(0.5).TextScale = %v, want 1.25", mid.EffectiveTextScale())
	}

	assertAllColorsOpaque(t, "mid(0.5)", mid)
	if mid.Colors.Surface == light.Colors.Surface || mid.Colors.Surface == dark.Colors.Surface {
		t.Fatal("mid Surface should differ from both endpoints")
	}
	if !colorBetween(mid.Colors.Surface, light.Colors.Surface, dark.Colors.Surface) {
		t.Fatalf("mid Surface %+v not between %+v and %+v", mid.Colors.Surface, light.Colors.Surface, dark.Colors.Surface)
	}
	if !colorBetween(mid.Colors.Primary, light.Colors.Primary, dark.Colors.Primary) {
		t.Fatalf("mid Primary %+v not between %+v and %+v", mid.Colors.Primary, light.Colors.Primary, dark.Colors.Primary)
	}
	if !colorBetween(mid.Warning, light.Warning, dark.Warning) || !colorBetween(mid.Success, light.Success, dark.Success) {
		t.Fatal("mid Warning/Success not between endpoints")
	}

	// Verify usable foreground contrast across Light <-> Dark luminance crossing at t=0.5.
	for _, pair := range []struct {
		name   string
		fg, bg ui.Color
	}{
		{"OnSurface/Surface", mid.Colors.OnSurface, mid.Colors.Surface},
		{"OnSurface/SurfaceContainer", mid.Colors.OnSurface, mid.Colors.SurfaceContainer},
		{"OnSurfaceVariant/Surface", mid.Colors.OnSurfaceVariant, mid.Colors.Surface},
		{"OnPrimary/Primary", mid.Colors.OnPrimary, mid.Colors.Primary},
		{"OnPrimaryContainer/PrimaryContainer", mid.Colors.OnPrimaryContainer, mid.Colors.PrimaryContainer},
		{"OnSecondary/Secondary", mid.Colors.OnSecondary, mid.Colors.Secondary},
		{"OnTertiary/Tertiary", mid.Colors.OnTertiary, mid.Colors.Tertiary},
		{"OnError/Error", mid.Colors.OnError, mid.Colors.Error},
		{"InverseOnSurface/InverseSurface", mid.Colors.InverseOnSurface, mid.Colors.InverseSurface},
		{"OnWarning/Warning", mid.OnWarning, mid.Warning},
		{"OnSuccess/Success", mid.OnSuccess, mid.Success},
	} {
		if r := contrastRatio(pair.fg, pair.bg); r < 4.49 {
			t.Fatalf("mid(0.5) %s contrast ratio = %.2f (< 4.5): fg=%+v bg=%+v", pair.name, r, pair.fg, pair.bg)
		}
	}

	// Non-transparent protection when one side leaves a color unset.
	sparse := &Theme{Colors: tokens.ColorScheme{Primary: ui.Hex("#123456")}}
	blendedSparse := LerpTheme(sparse, light, 0.5)
	assertAllColorsOpaque(t, "blendedSparse", blendedSparse)
}

func TestAnimatedThemeScopeLightDarkSeedAndOverlay(t *testing.T) {
	lightPurple := ThemeFromSeed(ui.Hex("#6750A4"), ThemeOptions{Dark: false})
	darkGreen := ThemeFromSeed(ui.Hex("#1B873F"), ThemeOptions{Dark: true})
	highContrastAmber := ThemeFromSeed(ui.Hex("#E65100"), ThemeOptions{Dark: false, Contrast: tokens.ContrastHigh})

	active := lightPurple
	var childTheme, overlayTheme *Theme
	openOverlay := true

	tt := ui.NewTester(func(c *ui.Context) {
		AnimatedThemeScope(c, active, func() {
			childTheme = CurrentTheme(c)
			ui.Box(c).Size(80, 40)
			if openOverlay {
				ui.Overlay(c, func() {
					overlayTheme = CurrentTheme(c)
					ui.Box(c).Size(20, 20)
				})
			}
		}).Fill()
	}, 320, 240)

	if tt.FramePending() {
		t.Fatal("initial AnimatedThemeScope frame should start settled")
	}
	if childTheme == nil || childTheme.Colors != lightPurple.Colors {
		t.Fatalf("initial childTheme mismatch: %+v", childTheme)
	}
	if overlayTheme == nil || overlayTheme.Colors != childTheme.Colors {
		t.Fatal("overlay did not inherit initial AnimatedThemeScope theme")
	}

	// Switch Light Purple -> Dark Green.
	active = darkGreen
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("AnimatedThemeScope should schedule animation frames when target theme changes")
	}

	schemeCountBefore := schemeComputeCount.Load()
	tt.Advance(48 * time.Millisecond)
	if after := schemeComputeCount.Load(); after != schemeCountBefore {
		t.Fatalf("AnimatedThemeScope transition computed %d DynamicSchemes during interpolation", after-schemeCountBefore)
	}
	if childTheme.Colors == lightPurple.Colors || childTheme.Colors == darkGreen.Colors {
		t.Fatalf("mid-transition Colors did not interpolate: surface=%+v", childTheme.Colors.Surface)
	}
	if !colorBetween(childTheme.Colors.Surface, lightPurple.Colors.Surface, darkGreen.Colors.Surface) {
		t.Fatalf("mid-transition Surface %+v not between endpoints", childTheme.Colors.Surface)
	}
	if !colorBetween(childTheme.Colors.Primary, lightPurple.Colors.Primary, darkGreen.Colors.Primary) {
		t.Fatalf("mid-transition Primary %+v not between endpoints", childTheme.Colors.Primary)
	}
	if r := contrastRatio(childTheme.Colors.OnSurface, childTheme.Colors.Surface); r < 4.49 {
		t.Fatalf("mid-transition OnSurface/Surface contrast dropped to %.2f", r)
	}
	if overlayTheme.Colors != childTheme.Colors {
		t.Fatal("overlay did not track mid-transition interpolated theme")
	}

	// Advance past DefaultEffects settle (~230ms).
	tt.Advance(350 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("AnimatedThemeScope still has frames pending after settle window")
	}
	if childTheme.Colors != darkGreen.Colors || !childTheme.Dark {
		t.Fatalf("settled AnimatedThemeScope did not reach darkGreen: Dark=%v Surface=%+v want=%+v",
			childTheme.Dark, childTheme.Colors.Surface, darkGreen.Colors.Surface)
	}
	if overlayTheme.Colors != darkGreen.Colors {
		t.Fatal("overlay did not converge to darkGreen")
	}

	// Switch Seed + Contrast mid-flight and verify reversing back to lightPurple settles cleanly.
	active = highContrastAmber
	tt.Frame()
	tt.Advance(32 * time.Millisecond)
	midAmber := childTheme.Colors
	if midAmber == darkGreen.Colors || midAmber == highContrastAmber.Colors {
		t.Fatal("seed/contrast change did not interpolate")
	}
	active = lightPurple
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("reverted AnimatedThemeScope still has frames pending after settle")
	}
	if childTheme.Colors != lightPurple.Colors || childTheme.Dark {
		t.Fatal("reverted AnimatedThemeScope did not converge to lightPurple")
	}
}

func TestAnimatedThemeScopeTokensReduceMotionAndNoWeakRegistryLeak(t *testing.T) {
	light := ThemeFromSeed(ui.Hex("#6750A4"), ThemeOptions{Dark: false})
	dark := ThemeFromSeed(ui.Hex("#6750A4"), ThemeOptions{Dark: true})

	// FastEffects settles significantly faster than SlowEffects.
	runSettle := func(tok motion.Token) time.Duration {
		cur := light
		tt := ui.NewTester(func(c *ui.Context) {
			AnimatedThemeScope(c, cur, func() {
				ui.Box(c).Size(20, 20)
			}, ThemeTransitionOptions{Token: tok})
		}, 100, 100)
		cur = dark
		tt.Frame()
		var elapsed time.Duration
		for tt.FramePending() && elapsed < 2*time.Second {
			tt.Advance(16 * time.Millisecond)
			elapsed += 16 * time.Millisecond
		}
		if tt.FramePending() {
			t.Fatalf("token %v never settled within 2s", tok)
		}
		return elapsed
	}
	fastDur := runSettle(motion.FastEffects)
	slowDur := runSettle(motion.SlowEffects)
	if !(fastDur < slowDur) {
		t.Fatalf("expected FastEffects (%v) < SlowEffects (%v)", fastDur, slowDur)
	}

	// ReduceMotion via Preferences snaps immediately with zero pending frames.
	cur := light
	var got *Theme
	ttPref := ui.NewTesterWith(func(c *ui.Context) {
		AnimatedThemeScope(c, cur, func() {
			got = CurrentTheme(c)
			ui.Box(c).Size(20, 20)
		})
	}, 120, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, TextScale: 1.5}})
	if got == nil || math.Abs(float64(got.EffectiveTextScale()-1.5)) > 1e-4 {
		t.Fatalf("Preferences.TextScale mismatch: got=%+v", got)
	}
	cur = dark
	ttPref.Frame()
	if ttPref.FramePending() {
		t.Fatal("ReduceMotion preference must not leave animation frames pending")
	}
	if got.Colors != dark.Colors || !got.Dark || math.Abs(float64(got.EffectiveTextScale()-1.5)) > 1e-4 {
		t.Fatalf("ReduceMotion did not snap immediately to dark with TextScale=1.5: %+v", got)
	}

	// ReduceMotion on the target Theme itself also snaps immediately.
	darkRM := ThemeFromSeed(ui.Hex("#1B873F"), ThemeOptions{Dark: true, ReduceMotion: true})
	cur2 := light
	var got2 *Theme
	ttThemeRM := ui.NewTester(func(c *ui.Context) {
		AnimatedThemeScope(c, cur2, func() {
			got2 = CurrentTheme(c)
			ui.Box(c).Size(20, 20)
		})
	}, 120, 100)
	cur2 = darkRM
	ttThemeRM.Frame()
	if ttThemeRM.FramePending() {
		t.Fatal("target Theme.ReduceMotion=true must not leave animation frames pending")
	}
	if got2.Colors != darkRM.Colors || !got2.Dark {
		t.Fatal("target Theme.ReduceMotion=true did not snap immediately")
	}

	// Repeated round-trip transitions must not leak themeByUI or themeBySpec entries.
	runtime.GC()
	uiBaseline := themeRegistryCountForTest()
	specBaseline := themeSpecRegistryCountForTest()

	for range 4 {
		func() {
			target := light
			tt := ui.NewTester(func(c *ui.Context) {
				AnimatedThemeScope(c, target, func() {
					_ = CurrentTheme(c)
					ui.Box(c).Size(20, 20)
				})
			}, 120, 100)
			for _, next := range []*Theme{dark, light, dark, light} {
				target = next
				tt.Frame()
				for range 6 {
					tt.Advance(32 * time.Millisecond)
				}
				tt.Advance(350 * time.Millisecond)
			}
		}()
	}

	for range 20 {
		runtime.GC()
		runtime.Gosched()
		if themeRegistryCountForTest() <= uiBaseline && themeSpecRegistryCountForTest() <= specBaseline {
			break
		}
	}
	if got := themeRegistryCountForTest(); got > uiBaseline {
		t.Fatalf("themeByUI leaked after AnimatedThemeScope transitions: count=%d baseline=%d", got, uiBaseline)
	}
	if got := themeSpecRegistryCountForTest(); got > specBaseline {
		t.Fatalf("themeBySpec leaked after AnimatedThemeScope transitions: count=%d baseline=%d", got, specBaseline)
	}

	// Passing more than one ThemeTransitionOptions must panic.
	defer func() {
		if recover() == nil {
			t.Fatal("expected AnimatedThemeScope with 2 options to panic")
		}
	}()
	ui.NewTester(func(c *ui.Context) {
		AnimatedThemeScope(c, light, func() {}, ThemeTransitionOptions{}, ThemeTransitionOptions{})
	}, 100, 50)
}

func testCustomColdWhiteColorScheme() tokens.ColorScheme {
	cs := tokens.NewDynamicScheme(tokens.DynamicSchemeOptions{
		Seed:         ui.Hex("#2563EB"),
		Dark:         false,
		Variant:      tokens.TonalSpot,
		SurfaceStyle: tokens.SurfaceNeutral,
	}).Colors
	// Override surfaces to exact Android MaterialExpressiveTheme cold-white tokens.
	cs.Background = ui.Hex("#F5F6FA")
	cs.Surface = ui.Hex("#F5F6FA")
	cs.SurfaceContainerLowest = ui.Hex("#FFFFFF")
	cs.SurfaceContainerLow = ui.Hex("#FAFBFD")
	cs.SurfaceContainer = ui.Hex("#FFFFFF")
	cs.SurfaceContainerHigh = ui.Hex("#EEF0F6")
	cs.SurfaceContainerHighest = ui.Hex("#E4E7F0")
	cs.SurfaceDim = ui.Hex("#ECEEF4")
	cs.SurfaceBright = ui.Hex("#FFFFFF")
	cs.Outline = ui.Hex("#74777F")
	cs.OutlineVariant = ui.Hex("#C4C6D0")
	return cs
}

func testCustomDarkSlateColorScheme() tokens.ColorScheme {
	cs := tokens.NewDynamicScheme(tokens.DynamicSchemeOptions{
		Seed:         ui.Hex("#60A5FA"),
		Dark:         true,
		Variant:      tokens.TonalSpot,
		SurfaceStyle: tokens.SurfaceNeutral,
	}).Colors
	cs.Background = ui.Hex("#0F172A")
	cs.Surface = ui.Hex("#0F172A")
	cs.SurfaceContainerLowest = ui.Hex("#090E1A")
	cs.SurfaceContainerLow = ui.Hex("#162033")
	cs.SurfaceContainer = ui.Hex("#1E293B")
	cs.SurfaceContainerHigh = ui.Hex("#27354A")
	cs.SurfaceContainerHighest = ui.Hex("#334155")
	return cs
}

func TestThemeFromColorSchemeExactPreservationAndPreferences(t *testing.T) {
	customCS := testCustomColdWhiteColorScheme()
	customWarn := ui.Hex("#B45309")
	customOnWarn := ui.Hex("#FFFFFF")
	customWarnCont := ui.Hex("#FEF3C7")
	customOnWarnCont := ui.Hex("#451A03")
	customSuccess := ui.Hex("#047857")
	customOnSuccess := ui.Hex("#FFFFFF")
	customSuccessCont := ui.Hex("#D1FAE5")
	customOnSuccessCont := ui.Hex("#064E3B")

	beforeCompute := schemeComputeCount.Load()
	th := ThemeFromColorScheme(customCS, ThemeOptions{
		Motion:             motion.Standard,
		Density:            tokens.DensityDesktop,
		Font:               "Inter",
		MonoFont:           "JetBrains Mono",
		TextScale:          1.1,
		Warning:            customWarn,
		OnWarning:          customOnWarn,
		WarningContainer:   customWarnCont,
		OnWarningContainer: customOnWarnCont,
		Success:            customSuccess,
		OnSuccess:          customOnSuccess,
		SuccessContainer:   customSuccessCont,
		OnSuccessContainer: customOnSuccessCont,
	})
	if afterCompute := schemeComputeCount.Load(); afterCompute != beforeCompute {
		t.Fatalf("ThemeFromColorScheme computed DynamicScheme %d times, want 0", afterCompute-beforeCompute)
	}
	if th.hasSeed {
		t.Fatal("ThemeFromColorScheme must clear hasSeed")
	}
	if th.Colors != customCS {
		t.Fatalf("ThemeFromColorScheme altered ColorScheme: Surface=%+v want=%+v", th.Colors.Surface, customCS.Surface)
	}
	if th.Warning != customWarn || th.OnWarning != customOnWarn ||
		th.WarningContainer != customWarnCont || th.OnWarningContainer != customOnWarnCont ||
		th.Success != customSuccess || th.OnSuccess != customOnSuccess ||
		th.SuccessContainer != customSuccessCont || th.OnSuccessContainer != customOnSuccessCont {
		t.Fatal("ThemeFromColorScheme did not preserve explicit semantic color overrides")
	}
	if got := SurfaceColorForElevation(th, tokens.Level0); got != ui.Hex("#F5F6FA") {
		t.Fatalf("Level0 = %+v, want #F5F6FA", got)
	}
	if got := SurfaceColorForElevation(th, tokens.Level2); got != ui.Hex("#FFFFFF") {
		t.Fatalf("Level2 = %+v, want #FFFFFF", got)
	}
	uiT := th.ToUITheme()
	if uiT.Background != ui.Hex("#F5F6FA") || uiT.Surface != ui.Hex("#FFFFFF") || uiT.Warning != customWarn || uiT.Success != customSuccess {
		t.Fatalf("ToUITheme mismatch: bg=%+v surf=%+v warn=%+v succ=%+v", uiT.Background, uiT.Surface, uiT.Warning, uiT.Success)
	}

	// Partial semantic overrides fill only zero fields without wiping set fields.
	partialSem := ThemeFromColorScheme(customCS, ThemeOptions{
		Warning: ui.Hex("#C2410C"),
	})
	if partialSem.Warning != ui.Hex("#C2410C") || partialSem.Success.A == 0 || partialSem.OnWarning.A == 0 {
		t.Fatalf("partial semantic override lost custom or default roles: %+v", partialSem)
	}

	// WithPreferences applies HighContrast outline strengthening while keeping custom
	// ColorScheme and custom semantic colors intact, and restores cleanly on normal prefs.
	highPrefs := ui.Preferences{HighContrast: true, TextScale: 1.5, ReduceMotion: true}
	normalPrefs := ui.Preferences{HighContrast: false, TextScale: 1, ReduceMotion: false}
	high := th.WithPreferences(highPrefs)
	if high.Contrast != tokens.ContrastHigh || !high.ReduceMotion || math.Abs(float64(high.TextScale-1.65)) > 1e-4 {
		t.Fatalf("WithPreferences mismatch: c=%v rm=%v scale=%v", high.Contrast, high.ReduceMotion, high.TextScale)
	}
	if high.Colors.Surface != customCS.Surface || high.Colors.SurfaceContainer != customCS.SurfaceContainer ||
		high.Colors.Primary != customCS.Primary {
		t.Fatal("WithPreferences overwrote custom ColorScheme roles")
	}
	if high.Colors.Outline == customCS.Outline {
		t.Fatal("HighContrast should strengthen Outline on standard-contrast ThemeFromColorScheme")
	}
	if high.Warning != customWarn || high.Success != customSuccess ||
		high.WarningContainer != customWarnCont || high.SuccessContainer != customSuccessCont {
		t.Fatal("HighContrast overwrote custom semantic Warning/Success roles")
	}
	restored := high.WithPreferences(normalPrefs)
	if restored.Colors != customCS || restored.Contrast != tokens.ContrastStandard ||
		restored.ReduceMotion || math.Abs(float64(restored.TextScale-1.1)) > 1e-4 ||
		restored.Warning != customWarn || restored.Success != customSuccess {
		t.Fatalf("WithPreferences round-trip did not restore exact custom theme: %+v", restored)
	}

	// Theme constructed already at ContrastHigh preserves even Outline verbatim.
	explicitHC := ThemeFromColorScheme(customCS, ThemeOptions{Contrast: tokens.ContrastHigh})
	hcAfter := explicitHC.WithPreferences(highPrefs)
	if hcAfter.Colors.Outline != customCS.Outline || hcAfter.Colors.OutlineVariant != customCS.OutlineVariant {
		t.Fatal("ContrastHigh ThemeFromColorScheme had Outline altered by HighContrast preference")
	}

	// Zero ColorScheme falls back safely without transparent text/surface roles.
	zeroTh := ThemeFromColorScheme(tokens.ColorScheme{})
	assertAllColorsOpaque(t, "ThemeFromColorScheme(zero)", zeroTh)

	// Passing more than one ThemeOptions must panic.
	defer func() {
		if recover() == nil {
			t.Fatal("expected ThemeFromColorScheme with 2 options to panic")
		}
	}()
	_ = ThemeFromColorScheme(customCS, ThemeOptions{}, ThemeOptions{})
}

func TestThemeFromColorSchemeScopesLerpAndAnimation(t *testing.T) {
	lightCS := testCustomColdWhiteColorScheme()
	darkCS := testCustomDarkSlateColorScheme()
	altCS := lightCS
	altCS.Primary = ui.Hex("#7C3AED")
	altCS.Surface = ui.Hex("#F0F4F8")

	lightCustom := ThemeFromColorScheme(lightCS, ThemeOptions{Dark: false, Font: "Inter"})
	altCustom := ThemeFromColorScheme(altCS, ThemeOptions{Dark: false, Font: "Inter"})
	darkCustom := ThemeFromColorScheme(darkCS, ThemeOptions{Dark: true, Font: "Inter"})

	// Two distinct ThemeFromColorScheme themes in ThemeScope never collide in cache.
	var outerGot, altGot, innerGot, overlayGot, uiDarkGot *Theme
	activeOuter := lightCustom
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, activeOuter, func() {
			outerGot = CurrentTheme(c)
			ThemeScope(c, darkCustom, func() {
				innerGot = CurrentTheme(c)
				ui.Overlay(c, func() {
					overlayGot = CurrentTheme(c)
					ui.Box(c).Size(10, 10)
				})
			})
			ui.Themed(c, ui.DarkTheme()).Children(func() {
				uiDarkGot = CurrentTheme(c)
			})
		})
	}, 320, 200)
	if outerGot == nil || outerGot.Colors != lightCS {
		t.Fatalf("outer ThemeScope lost custom light ColorScheme: %+v", outerGot)
	}
	if innerGot == nil || innerGot.Colors != darkCS || !innerGot.Dark {
		t.Fatalf("inner ThemeScope lost custom dark ColorScheme: %+v", innerGot)
	}
	if overlayGot == nil || overlayGot.Colors != darkCS {
		t.Fatalf("Overlay did not inherit custom ColorScheme: %+v", overlayGot)
	}
	if uiDarkGot == nil || !uiDarkGot.Dark {
		t.Fatalf("nested ui.Themed(DarkTheme) did not override CurrentTheme: %+v", uiDarkGot)
	}

	activeOuter = altCustom
	tt.Frame()
	altGot = outerGot
	if altGot == nil || altGot.Colors != altCS {
		t.Fatalf("switching between two custom ColorSchemes collided in cache: got Surface=%+v want=%+v", altGot.Colors.Surface, altCS.Surface)
	}

	// ThemeScope Preferences toggling preserves custom colors and recovers cleanly.
	tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1.25, ReduceMotion: true})
	if outerGot.Colors.Surface != altCS.Surface || outerGot.Contrast != tokens.ContrastHigh ||
		!outerGot.ReduceMotion || math.Abs(float64(outerGot.TextScale-1.25)) > 1e-4 {
		t.Fatalf("ThemeScope preferences corrupted custom ColorScheme: %+v", outerGot)
	}
	tt.SetPreferences(ui.Preferences{HighContrast: false, TextScale: 1, ReduceMotion: false})
	if outerGot.Colors != altCS || outerGot.Contrast != tokens.ContrastStandard || outerGot.ReduceMotion {
		t.Fatalf("ThemeScope failed to restore custom ColorScheme after prefs reset: %+v", outerGot)
	}

	// LerpTheme endpoints and midpoint contrast.
	beforeCount := schemeComputeCount.Load()
	if got := LerpTheme(lightCustom, darkCustom, 0); got.Colors != lightCS {
		t.Fatal("LerpTheme(custom, 0) did not preserve light custom ColorScheme")
	}
	if got := LerpTheme(lightCustom, darkCustom, 1); got.Colors != darkCS {
		t.Fatal("LerpTheme(custom, 1) did not preserve dark custom ColorScheme")
	}
	mid := LerpTheme(lightCustom, darkCustom, 0.5)
	if after := schemeComputeCount.Load(); after != beforeCount {
		t.Fatalf("LerpTheme on custom ColorSchemes triggered %d DynamicScheme computations", after-beforeCount)
	}
	if r := contrastRatio(mid.Colors.OnSurface, mid.Colors.Surface); r < 4.49 {
		t.Fatalf("LerpTheme(custom, 0.5) OnSurface/Surface contrast = %.2f (< 4.5)", r)
	}

	// AnimatedThemeScope smoothly transitions between two custom ColorSchemes without
	// invoking DynamicScheme or leaking registry entries.
	target := lightCustom
	var animGot, animOverlay *Theme
	animTT := ui.NewTester(func(c *ui.Context) {
		AnimatedThemeScope(c, target, func() {
			animGot = CurrentTheme(c)
			ui.Box(c).Size(40, 40)
			ui.Overlay(c, func() {
				animOverlay = CurrentTheme(c)
				ui.Box(c).Size(10, 10)
			})
		}).Fill()
	}, 240, 180)
	if animGot == nil || animGot.Colors != lightCS || animTT.FramePending() {
		t.Fatalf("initial AnimatedThemeScope state mismatch: pending=%v", animTT.FramePending())
	}

	target = darkCustom
	animTT.Frame()
	if !animTT.FramePending() {
		t.Fatal("AnimatedThemeScope did not schedule frames when switching custom ColorSchemes")
	}
	animBefore := schemeComputeCount.Load()
	animTT.Advance(48 * time.Millisecond)
	if after := schemeComputeCount.Load(); after != animBefore {
		t.Fatalf("AnimatedThemeScope computed %d DynamicSchemes mid-flight", after-animBefore)
	}
	if animGot.Colors == lightCS || animGot.Colors == darkCS {
		t.Fatal("AnimatedThemeScope did not interpolate between custom ColorSchemes")
	}
	if animOverlay.Colors != animGot.Colors {
		t.Fatal("Overlay did not follow AnimatedThemeScope custom ColorScheme transition")
	}
	animTT.Advance(400 * time.Millisecond)
	if animTT.FramePending() {
		t.Fatal("AnimatedThemeScope custom ColorScheme transition did not settle")
	}
	if animGot.Colors != darkCS || animOverlay.Colors != darkCS {
		t.Fatal("AnimatedThemeScope did not converge to exact custom dark ColorScheme")
	}
}

func TestContentColorForCustomMidLuminanceContrast(t *testing.T) {
	light := ThemeFromSeed(DefaultSeedColor)
	dark := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Dark: true})

	for _, th := range []*Theme{light, dark} {
		for _, bg := range []ui.Color{
			ui.Hex("#D97706"),
			ui.Hex("#059669"),
			ui.Hex("#0284C7"),
			ui.Hex("#2563EB"),
			ui.Hex("#FEF3C7"),
			ui.Hex("#1E293B"),
		} {
			fg := th.ContentColorFor(bg)
			if fg.A == 0 {
				t.Fatalf("ContentColorFor(%+v) returned transparent ink", bg)
			}
			got := contrastRatio(fg, bg)
			altDark := contrastRatio(ui.Hex("#1d1b20"), bg)
			altLight := contrastRatio(ui.Hex("#ffffff"), bg)
			if got+0.25 < min(4.5, max(altDark, altLight)) {
				t.Fatalf("ContentColorFor(%+v) picked suboptimal ink %+v (ratio %.2f vs best %.2f)",
					bg, fg, got, max(altDark, altLight))
			}
		}
	}

	// Partial theme with unset OnSurface must still return opaque contrasting ink.
	partial := &Theme{Colors: tokens.ColorScheme{Primary: ui.Hex("#2563EB")}}
	if fg := partial.ContentColorFor(ui.Hex("#FFFFFF")); fg.A == 0 {
		t.Fatal("partial Theme.ContentColorFor returned transparent ink")
	}
}
