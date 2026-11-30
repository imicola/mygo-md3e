package md3e

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestRouterViewOverridesRestoreReduceMotionAndDoubleMount(t *testing.T) {
	r := ui.NewRouter("/home")
	origAnim := ui.Animation{Duration: 120 * time.Millisecond}
	r.Transition = ui.TransitionFade
	r.Animation = &origAnim

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		ReduceMotion: false,
	})
	overrideT := ui.TransitionAuto
	overrideAnim := ui.Animation{Duration: 240 * time.Millisecond}
	var observedT ui.Transition
	var observedAnim *ui.Animation

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			RouterView(c.Key("rv"), r, func(rt *ui.Route) {
				observedT = r.Transition
				observedAnim = r.Animation
				rt.Title("Home")
				Text(c, "Page "+rt.Path(), tokens.BodyMedium)
			}, RouterViewOptions{
				Transition: &overrideT,
				Animation:  &overrideAnim,
			}).Fill()
		}).Fill()
	}, 480, 320)
	tt.Frame()

	// Inside RouterView build, temporary overrides are visible; after return, original fields are restored.
	if observedT != ui.TransitionAuto || observedAnim != &overrideAnim {
		t.Fatalf("inside build got (%v, %p), want (%v, %p)", observedT, observedAnim, ui.TransitionAuto, &overrideAnim)
	}
	if r.Transition != ui.TransitionFade || r.Animation != &origAnim {
		t.Fatalf("after RouterView return got (%v, %p), want restored (%v, %p)", r.Transition, r.Animation, ui.TransitionFade, &origAnim)
	}

	// ReduceMotion forces TransitionNone and leaves zero pending frames on route navigation.
	th = ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	r.Push("/details")
	tt.Frame()
	if observedT != ui.TransitionNone {
		t.Fatalf("under Theme.ReduceMotion, effective Transition = %v, want TransitionNone", observedT)
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion RouterView still has pending frames after Push")
	}
	if r.Transition != ui.TransitionFade || r.Animation != &origAnim {
		t.Fatalf("ReduceMotion build leaked onto Router: (%v, %p)", r.Transition, r.Animation)
	}

	// System-level ReduceMotion preference also forces TransitionNone.
	th = ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Push("/next")
	tt.Frame()
	if observedT != ui.TransitionNone || tt.FramePending() {
		t.Fatalf("system ReduceMotion failed: observedT=%v pending=%v", observedT, tt.FramePending())
	}

	// Simultaneous re-entrant mount of the same *ui.Router must panic clearly.
	defer func() {
		if rec := recover(); rec == nil {
			t.Fatal("expected panic on concurrent RouterView mount of same *ui.Router")
		}
	}()
	ttPanic := ui.NewTester(func(c *ui.Context) {
		RouterView(c.Key("outer"), r, func(_ *ui.Route) {
			RouterView(c.Key("inner"), r, func(_ *ui.Route) {})
		})
	}, 200, 200)
	ttPanic.Frame()
}

func TestRouterViewNestedMatchEscapedParamAndBeyondCacheLimit(t *testing.T) {
	r := ui.NewRouter("/settings/general")
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	// Model-owned per-page drafts & ScrollStates survive beyond upstream's 10-page cache limit.
	drafts := map[string]*string{}
	scrolls := map[string]*ui.ScrollState{}
	draftFor := func(id string) *string {
		if s, ok := drafts[id]; ok {
			return s
		}
		v := "init-" + id
		drafts[id] = &v
		return &v
	}
	scrollFor := func(id string) *ui.ScrollState {
		if s, ok := scrolls[id]; ok {
			return s
		}
		s := &ui.ScrollState{}
		scrolls[id] = s
		return s
	}

	var matchedParam string
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			RouterView(c.Key("root"), r, func(rt *ui.Route) {
				switch {
				case rt.Match("/settings/{section...}"):
					ui.Row(c).Fill().Children(func() {
						Text(c, "SettingsShell", tokens.TitleSmall)
						rt.View(c, func(sub *ui.Route) {
							switch {
							case sub.Match("/general"):
								sub.Title("General")
								Text(c, "GeneralSection", tokens.BodyMedium)
							case sub.Match("/doc/{id}"):
								matchedParam = sub.Param("id")
								sub.Title("Doc " + matchedParam)
								d := draftFor(matchedParam)
								sc := scrollFor(matchedParam)
								ui.Column(c).Fill().Gap(8).Children(func() {
									TextField(c.Key("doc-draft"), d, TextFieldOptions{Label: "DocDraft"})
									ui.Scroll(c.Key("doc-scroll")).Height(120).TrackScroll(sc).Children(func() {
										for row := range 100 {
											Text(c, fmt.Sprintf("Row %d", row), tokens.BodySmall)
										}
									})
								})
							}
						})
					})
				case rt.Match("/hero/{id}"):
					rt.Title("HeroDetail")
					ui.Box(c).Size(120, 80).Transition(ui.ElementTransition{Match: "hero-" + rt.Param("id"), Fly: true}).
						Background(th.Colors.Primary)
				}
			}).Fill()
		}).Fill()
	}, 640, 400)
	tt.Frame()
	if !tt.HasText("SettingsShell") || !tt.HasText("GeneralSection") {
		t.Fatalf("nested Route.View failed on initial route, texts=%q", tt.Texts())
	}

	// Escaped %2F stays intact in nested Route.Param.
	r.Push("/settings/doc/a%2Fb")
	tt.Frame()
	if matchedParam != "a/b" {
		t.Fatalf("escaped Param(id) = %q, want %q", matchedParam, "a/b")
	}
	if err := tt.Click("DocDraft"); err != nil {
		t.Fatalf("focus DocDraft: %v", err)
	}
	tt.Type("-edited")
	row0, ok := tt.Find("Row 0")
	if !ok {
		t.Fatal("missing Row 0 inside doc-scroll")
	}
	tt.Scroll(row0.X+row0.W/2, row0.Y+row0.H/2, 0, 240)
	tt.Frame()
	savedScroll := scrollFor("a/b").Y
	if savedScroll <= 0 {
		t.Fatalf("expected non-zero scroll Y on a/b, got %.1f", savedScroll)
	}

	// Push 12 more routes (> 10 keptPages cache limit) to evict /settings/doc/a%2Fb from view cache.
	for i := range 12 {
		r.Push(fmt.Sprintf("/settings/doc/page-%d", i))
		tt.Frame()
	}

	// Navigate back 12 steps to a/b: model-owned draft and TrackScroll state restore losslessly.
	r.Go(-12)
	tt.Frame()
	if matchedParam != "a/b" {
		t.Fatalf("after Go(-12), Param(id) = %q, want a/b", matchedParam)
	}
	if *draftFor("a/b") != "init-a/b-edited" {
		t.Fatalf("draft lost beyond 10-page cache limit: got %q", *draftFor("a/b"))
	}
	if absF32(scrollFor("a/b").Y-savedScroll) > 1 {
		t.Fatalf("scroll Y = %.1f after returning past 10-page limit, want %.1f", scrollFor("a/b").Y, savedScroll)
	}

	// TransitionMatch does not crash or conflict when switching to a shared-element route.
	matchMode := ui.TransitionMatch
	th = ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	r2 := ui.NewRouter("/gallery")
	ttMatch := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			RouterView(c.Key("m"), r2, func(rt *ui.Route) {
				if rt.Match("/gallery") {
					ui.Box(c).Size(40, 40).Transition(ui.ElementTransition{Match: "card-1", Fly: true}).Background(th.Colors.Primary)
				} else {
					ui.Box(c).Size(160, 120).Transition(ui.ElementTransition{Match: "card-1", Fly: true}).Background(th.Colors.Primary)
				}
			}, RouterViewOptions{Transition: &matchMode}).Fill()
		}).Fill()
	}, 400, 300)
	ttMatch.Frame()
	r2.Push("/hero")
	ttMatch.Frame()
	ttMatch.Advance(400 * time.Millisecond)
	if ttMatch.FramePending() {
		t.Fatal("TransitionMatch RouterView did not settle within 400ms")
	}
}

func TestHistoryButtonsLinkAndIndependentDocRouters(t *testing.T) {
	docA := ui.NewRouter("/a/1")
	docB := ui.NewRouter("/b/1")
	activeDoc := "A"
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
				cur := docA
				if activeDoc == "B" {
					cur = docB
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					HistoryButtons(c.Key("hist"), cur, HistoryOptions{Label: "Doc history"})
					Text(c, cur.Location(), tokens.LabelMedium)
				})
				RouterView(c.Key(activeDoc), cur, func(rt *ui.Route) {
					switch {
					case rt.Match("/a/1"):
						rt.Title("A-1")
						Link(c, "Next A", "/a/2")
						Link(c, "External Docs", "https://example.com/docs", LinkOptions{Label: "Open external docs"})
					case rt.Match("/a/2"):
						rt.Title("A-2")
						Text(c, "At A-2", tokens.BodyMedium)
					case rt.Match("/b/1"):
						rt.Title("B-1")
						Link(c, "Next B", "/b/2")
					case rt.Match("/b/2"):
						rt.Title("B-2")
						Text(c, "At B-2", tokens.BodyMedium)
					}
				}).Fill()
			})
		}).Fill()
	}, 640, 420)
	tt.Frame()

	backBtn, ok := tt.AccessByRole(ui.RoleButton, "Back")
	fwdBtn, ok2 := tt.AccessByRole(ui.RoleButton, "Forward")
	if !ok || !ok2 || !backBtn.Disabled || !fwdBtn.Disabled {
		t.Fatalf("at history start, expected Back & Forward disabled: back=%+v fwd=%+v", backBtn, fwdBtn)
	}

	// Internal Link pushes onto active document router; external Link calls openURL.
	if err := tt.Click("Next A"); err != nil {
		t.Fatalf("click Next A link: %v", err)
	}
	if docA.Location() != "/a/2" {
		t.Fatalf("docA location = %q, want /a/2", docA.Location())
	}

	// Push 16 more entries on docA to verify Back context menu caps at 15 items and jumps cleanly.
	for i := 3; i <= 18; i++ {
		docA.Push(fmt.Sprintf("/a/%d", i))
	}
	tt.Frame()
	if err := tt.RightClick("Back"); err != nil {
		t.Fatalf("right click Back: %v", err)
	}
	histMenu := tt.Menu()
	if len(histMenu) != 15 {
		t.Fatalf("Back context menu length = %d, want 15 (%v)", len(histMenu), histMenu)
	}
	if err := tt.ChooseMenuItem("/a/15"); err != nil {
		t.Fatalf("choose /a/15 from Back menu: %v", err)
	}
	if docA.Location() != "/a/15" {
		t.Fatalf("docA after Back menu = %q, want /a/15", docA.Location())
	}

	// Switch to docB, navigate B, then run docA.Back() -> docB.Location() stays unaffected.
	activeDoc = "B"
	tt.Frame()
	if err := tt.Click("Next B"); err != nil {
		t.Fatalf("click Next B: %v", err)
	}
	if docB.Location() != "/b/2" {
		t.Fatalf("docB = %q, want /b/2", docB.Location())
	}
	docA.Back()
	tt.Frame()
	if docB.Location() != "/b/2" || docA.Location() != "/a/14" {
		t.Fatalf("docA.Back affected docB: docA=%q docB=%q", docA.Location(), docB.Location())
	}

	// Back to A/1 and test external Link + RTL HistoryButtons layout.
	activeDoc = "A"
	docA.Go(-13)
	tt.Frame()
	if err := tt.Click("Open external docs"); err != nil {
		t.Fatalf("click external Link: %v", err)
	}
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/docs"}) {
		t.Fatalf("OpenedURLs = %q, want [https://example.com/docs]", got)
	}

	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	backBtn, _ = tt.AccessByRole(ui.RoleButton, "Back")
	fwdBtn, _ = tt.AccessByRole(ui.RoleButton, "Forward")
	if backBtn.Bounds.X <= fwdBtn.Bounds.X {
		t.Fatalf("RTL HistoryButtons did not mirror: back=%+v fwd=%+v", backBtn.Bounds, fwdBtn.Bounds)
	}
}

func TestRouterFirstAndSecondShortcutOwnership(t *testing.T) {
	winRouter := ui.NewRouter("/win/1")
	winRouter.Push("/win/2")
	docRouter := ui.NewRouter("/doc/1")
	docRouter.Push("/doc/2")
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Row(c).Fill().Children(func() {
				RouterView(c.Key("first-win"), winRouter, func(rt *ui.Route) {
					Button(c.Key("win-btn"), "WinBtn "+rt.Path())
				})
				RouterView(c.Key("second-doc"), docRouter, func(rt *ui.Route) {
					Button(c.Key("doc-btn"), "DocBtn "+rt.Path())
				})
			})
		}).Fill()
	}, 600, 300)
	tt.Frame()

	// Window-level back shortcut with no focus inside second-doc goes to the first Router.
	tt.Key(0, ui.KeyBack)
	if winRouter.Location() != "/win/1" || docRouter.Location() != "/doc/2" {
		t.Fatalf("window KeyBack routed unexpectedly: win=%q doc=%q", winRouter.Location(), docRouter.Location())
	}

	// When focus is inside the second Router, KeyBack navigates the second Router only.
	if err := tt.Click("DocBtn /doc/2"); err != nil {
		t.Fatalf("focus doc button: %v", err)
	}
	tt.Key(0, ui.KeyBack)
	if docRouter.Location() != "/doc/1" || winRouter.Location() != "/win/1" {
		t.Fatalf("focused second router KeyBack failed: win=%q doc=%q", winRouter.Location(), docRouter.Location())
	}
}
