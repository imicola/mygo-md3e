package md3e

import (
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestSearchFieldAndBarVariantsDensityAndPlaceholderReset(t *testing.T) {
	for _, tc := range []struct {
		name      string
		density   tokens.Density
		fieldH    float32
		barH      float32
	}{
		{"Comfortable", tokens.DensityComfortable, 44, 56},
		{"Desktop", tokens.DensityDesktop, 38, 48},
		{"Compact", tokens.DensityCompact, 34, 44},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
				Density:      tc.density,
				ReduceMotion: true,
			})
			qField, qBar := "", ""
			ph := "Filter hosts"
			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					ui.Column(c).Size(460, 240).Padding(16).Gap(12).Background(canvasRGB).Children(func() {
						SearchField(c.Key("sf"), &qField, SearchOptions{
							Label:        "FieldSearch",
							Placeholder:  ph,
							ShortcutHint: "/",
						}).FillWidth()
						SearchBar(c.Key("sb"), &qBar, SearchOptions{
							Label:        "BarSearch",
							Placeholder:  ph,
							ShortcutHint: "⌘K",
						}).FillWidth()
					})
				})
			}, 460, 240)

			sfRegion := buttonInfo(t, tt, ui.RoleSearch, "FieldSearch")
			sbRegion := buttonInfo(t, tt, ui.RoleSearch, "BarSearch")
			if sfRegion.Bounds.H != tc.fieldH {
				t.Fatalf("SearchField height = %v, want %v", sfRegion.Bounds.H, tc.fieldH)
			}
			if sbRegion.Bounds.H != tc.barH {
				t.Fatalf("SearchBar height = %v, want %v", sbRegion.Bounds.H, tc.barH)
			}

			sfInput := buttonInfo(t, tt, ui.RoleTextField, "FieldSearch")
			sbInput := buttonInfo(t, tt, ui.RoleTextField, "BarSearch")
			if !sfInput.Search || !sbInput.Search {
				t.Fatalf("expected Search a11y state on both inputs: field=%v bar=%v", sfInput.Search, sbInput.Search)
			}
			if sfInput.Placeholder != "Filter hosts" || sbInput.Placeholder != "Filter hosts" {
				t.Fatalf("placeholders = (%q, %q), want Filter hosts", sfInput.Placeholder, sbInput.Placeholder)
			}
			if !tt.HasText("/") || !tt.HasText("⌘K") {
				t.Fatalf("expected shortcut hints visible when empty, texts=%v", tt.Texts())
			}

			// Clearing Placeholder back to empty must overwrite upstream editor placeholder
			// unconditionally so no stale custom placeholder remains.
			ph = ""
			tt.Frame()
			sfInput = buttonInfo(t, tt, ui.RoleTextField, "FieldSearch")
			sbInput = buttonInfo(t, tt, ui.RoleTextField, "BarSearch")
			if sfInput.Placeholder != "Search" || sbInput.Placeholder != "Search" {
				t.Fatalf("reset placeholders = (%q, %q), want Search", sfInput.Placeholder, sbInput.Placeholder)
			}
		})
	}
}

func TestSearchSuggestionsRankEscapeClearAndSubmit(t *testing.T) {
	suggestions := []string{"Paris", "Parma", "Comparis", "Lyon"}
	for _, useBar := range []bool{false, true} {
		name := "SearchField"
		if useBar {
			name = "SearchBar"
		}
		t.Run(name, func(t *testing.T) {
			th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
			query := ""
			dialogOpen := true
			var changes []string
			var submits []string

			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					AlertDialog(c.Key("dlg"), &dialogOpen, AlertDialogOptions{
						Headline: "Quick Search",
						Content: func() ui.Element {
							opts := SearchOptions{
								Label:        "Find city",
								Placeholder:  "City",
								ShortcutHint: "/",
								Suggestions:  suggestions,
								OnChanged:    func(s string) { changes = append(changes, s) },
								OnSubmit:     func(s string) { submits = append(submits, s) },
							}
							if useBar {
								return SearchBar(c.Key("s"), &query, opts).FillWidth()
							}
							return SearchField(c.Key("s"), &query, opts).FillWidth()
						},
					})
				})
			}, 560, 480)

			in := buttonInfo(t, tt, ui.RoleComboBox, "Find city")
			tt.ClickAt(in.Bounds.X+in.Bounds.W/2, in.Bounds.Y+in.Bounds.H/2)
			tt.Type("par")
			if query != "par" {
				t.Fatalf("query = %q, want par", query)
			}
			// Prefix matches ("Paris", "Parma") must precede substring match ("Comparis").
			texts := tt.Texts()
			idxParis := slices.Index(texts, "Paris")
			idxParma := slices.Index(texts, "Parma")
			idxComp := slices.Index(texts, "Comparis")
			if idxParis < 0 || idxParma < 0 || idxComp < 0 || idxComp < idxParma || tt.HasText("Lyon") {
				t.Fatalf("unexpected suggestion ranking: texts=%v", texts)
			}
			if in := buttonInfo(t, tt, ui.RoleComboBox, "Find city"); !in.Expanded {
				t.Fatal("expected Expanded=true while suggestions are open")
			}

			// Enter with no suggestion highlighted submits the typed text once.
			tt.Key(0, ui.KeyEnter)
			if len(submits) != 1 || submits[0] != "par" {
				t.Fatalf("submits = %v, want [par]", submits)
			}

			// Re-open with typing, then test two-stage Escape:
			// 1st Escape dismisses suggestions keeping query; 2nd clears query; 3rd closes dialog.
			tt.Type("i")
			if query != "pari" || !tt.HasText("Paris") {
				t.Fatalf("expected Paris suggestion for pari, query=%q texts=%v", query, tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			if query != "pari" || !dialogOpen || tt.HasText("Paris") {
				t.Fatalf("first Escape: query=%q dialogOpen=%v hasParis=%v", query, dialogOpen, tt.HasText("Paris"))
			}
			tt.Key(0, ui.KeyEscape)
			if query != "" || !dialogOpen {
				t.Fatalf("second Escape: query=%q dialogOpen=%v", query, dialogOpen)
			}
			if len(changes) == 0 || changes[len(changes)-1] != "" {
				t.Fatalf("expected OnChanged(\"\") on Escape clear, changes=%v", changes)
			}

			// Filtering to 0 matches hides popup, so a single Escape clears query directly.
			tt.Type("zzz")
			if in := buttonInfo(t, tt, ui.RoleComboBox, "Find city"); in.Expanded {
				t.Fatal("expected popup closed when filtered to zero matches")
			}
			tt.Key(0, ui.KeyEscape)
			if query != "" || !dialogOpen {
				t.Fatalf("single Escape after 0 matches: query=%q dialogOpen=%v", query, dialogOpen)
			}

			// Down + Enter picks a suggestion: fires OnChanged once, NOT OnSubmit.
			prevSubmits := len(submits)
			prevChanges := len(changes)
			tt.Type("par")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyDown) // highlights "Parma"
			tt.Key(0, ui.KeyEnter)
			if query != "Parma" {
				t.Fatalf("Down+Down+Enter picked %q, want Parma", query)
			}
			if len(submits) != prevSubmits {
				t.Fatalf("picking suggestion must not fire OnSubmit: submits=%v", submits)
			}
			if len(changes) != prevChanges+2 { // "par" + "Parma"
				t.Fatalf("expected 1 OnChanged for typing + 1 for pick, got %v", changes[prevChanges:])
			}

			// Clicking Clear button clears query, restores ShortcutHint, and preserves focus.
			clearBtn := buttonInfo(t, tt, ui.RoleButton, "Clear search")
			cx, cy := center(clearBtn.Bounds)
			tt.ClickAt(cx, cy)
			if query != "" || !tt.Focused("Find city") || !tt.HasText("/") {
				t.Fatalf("after Clear: query=%q focused=%v hasHint=%v", query, tt.Focused("Find city"), tt.HasText("/"))
			}

			// Clicking a suggestion item picks it once and keeps focus.
			prevSubmits = len(submits)
			tt.Type("co")
			if err := tt.Click("Comparis"); err != nil {
				t.Fatal(err)
			}
			if query != "Comparis" || !tt.Focused("Find city") || len(submits) != prevSubmits {
				t.Fatalf("click suggestion: query=%q focused=%v submits=%v", query, tt.Focused("Find city"), submits)
			}

			// Clear and verify third Escape bubbles to dialog.
			tt.Key(0, ui.KeyEscape)
			tt.Key(0, ui.KeyEscape)
			if dialogOpen {
				t.Fatal("Escape on empty closed search field did not close enclosing AlertDialog")
			}
		})
	}
}

func TestSearchIMECompositionPasteAndUTF16(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	query := ""
	dialogOpen := true
	changes := 0
	submits := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			AlertDialog(c.Key("dlg"), &dialogOpen, AlertDialogOptions{
				Headline: "IME Search",
				Content: func() ui.Element {
					return SearchField(c.Key("sf"), &query, SearchOptions{
						Label:       "Query",
						Suggestions: []string{"東京", "大阪", "你好🚀"},
						OnChanged:   func(string) { changes++ },
						OnSubmit:    func(string) { submits++ },
					}).FillWidth()
				},
			})
		})
	}, 520, 400)

	in := buttonInfo(t, tt, ui.RoleComboBox, "Query")
	tt.ClickAt(in.Bounds.X+in.Bounds.W/2, in.Bounds.Y+in.Bounds.H/2)

	// Start IME composition: Escape and Enter must stay in IME without changing query,
	// submitting, or closing the dialog.
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if query != "" || changes != 0 || submits != 0 || !dialogOpen {
		t.Fatalf("IME Escape/Enter leaked: query=%q changes=%d submits=%d dialogOpen=%v", query, changes, submits, dialogOpen)
	}

	// Commit CJK + emoji text and verify suggestion matching & UTF-16 handling.
	tt.Type("你")
	if query != "你" || changes != 1 || !tt.HasText("你好🚀") {
		t.Fatalf("IME commit: query=%q changes=%d texts=%v", query, changes, tt.Texts())
	}

	// Paste via clipboard command.
	tt.SetClipboard("東京")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Command("paste")
	if query != "東京" || !tt.HasText("東京") {
		t.Fatalf("paste failed: query=%q texts=%v", query, tt.Texts())
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion search should settle with zero pending frames")
	}
}

func TestSearchExternalResetDisabledHoverKeyframesOverlayExitAndRTL(t *testing.T) {
	// 1. External reset, multi-pass stability, disabled block, and pure hover zero rebuilds.
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	query := "init"
	disabled := false
	changes := 0
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ThemeScope(c, th, func() {
			ui.Box(c).Size(480, 200).Padding(24).Background(canvasRGB).Children(func() {
				SearchField(c.Key("sf"), &query, SearchOptions{
					Label:       "Filter",
					Disabled:    disabled,
					Suggestions: []string{"init", "alpha", "alpine"},
					OnChanged:   func(string) { changes++ },
				}).Width(300)
			})
		})
	}, 480, 200)
	tt.Advance(250 * time.Millisecond)

	// External reset must update A11y Value without firing OnChanged.
	query = "external"
	tt.Frame()
	if info := buttonInfo(t, tt, ui.RoleComboBox, "Filter"); info.Value != "external" || changes != 0 {
		t.Fatalf("external reset: value=%q changes=%d", info.Value, changes)
	}

	// Pure hover over SearchField must not trigger view rebuilds.
	r := buttonInfo(t, tt, ui.RoleSearch, "Filter").Bounds
	assertPureHoverZeroRebuilds(t, tt, &builds, ui.Point{X: r.X + 20, Y: r.Y + r.H/2}, ui.Point{X: 4, Y: 4}, 250*time.Millisecond)

	// Disabled blocks editing and clear.
	disabled = true
	tt.Frame()
	in := buttonInfo(t, tt, ui.RoleComboBox, "Filter")
	tt.ClickAt(in.Bounds.X+20, in.Bounds.Y+in.Bounds.H/2)
	tt.Type("abc")
	if query != "external" || changes != 0 {
		t.Fatalf("disabled field accepted input: query=%q changes=%d", query, changes)
	}

	// 2. L2 suggestion popup keyframes (180ms O enter, 130ms I exit) + ReduceMotion + AlertDialog parent exit cleanup.
	query = ""
	dialogOpen := true
	reduce := false
	tt2 := ui.NewTester(func(c *ui.Context) {
		t2 := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: reduce})
		ThemeScope(c, t2, func() {
			AlertDialog(c.Key("dlg"), &dialogOpen, AlertDialogOptions{
				Headline: "Modal",
				Content: func() ui.Element {
					return SearchField(c.Key("sf"), &query, SearchOptions{
						Label:       "Search",
						Suggestions: []string{"Alpha", "Alps"},
					}).Width(260)
				},
			})
		})
	}, 480, 380)
	tt2.Advance(500 * time.Millisecond)
	in2 := buttonInfo(t, tt2, ui.RoleComboBox, "Search")
	tt2.ClickAt(in2.Bounds.X+20, in2.Bounds.Y+in2.Bounds.H/2)
	tt2.Type("al")
	if !tt2.HasText("Alpha") {
		t.Fatal("suggestion popup did not open")
	}
	// Programmatic dialog close must tear down child suggestion popup cleanly and settle.
	dialogOpen = false
	tt2.Advance(300 * time.Millisecond)
	if tt2.FramePending() {
		t.Fatal("expected zero pending frames after dialog + suggestion exit")
	}
	if tt2.HasText("Alpha") {
		t.Fatal("suggestion popup remained visible after parent dialog closed")
	}

	// ReduceMotion produces zero pending frames immediately.
	reduce = true
	dialogOpen = true
	query = ""
	tt2.Frame()
	in2 = buttonInfo(t, tt2, ui.RoleComboBox, "Search")
	tt2.ClickAt(in2.Bounds.X+20, in2.Bounds.Y+in2.Bounds.H/2)
	tt2.Type("al")
	assertReduceMotionZeroFrames(t, tt2, 200*time.Millisecond)

	// 3. RTL layout mirrors Clear button to the left of the input.
	rtlQ := "rtl"
	rtl := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true}), func() {
			SearchBar(c.Key("sb"), &rtlQ, SearchOptions{Label: "RTL Search"}).Width(360)
		})
	}, 400, 100)
	rtl.SetDirection(ui.RightToLeft)
	rtlIn := buttonInfo(t, rtl, ui.RoleTextField, "RTL Search")
	rtlClear := buttonInfo(t, rtl, ui.RoleButton, "Clear search")
	if rtlClear.Bounds.X >= rtlIn.Bounds.X {
		t.Fatalf("RTL Clear button X=%v should be left of input X=%v", rtlClear.Bounds.X, rtlIn.Bounds.X)
	}
}

func TestSearchL2SuggestionKeyframesFlipAndHighContrast(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	bg := ui.RGB(255, 255, 255)
	query := ""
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

	// Place SearchField near bottom edge so suggestions Flip above it and run 180ms O / 130ms I.
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(360, 260).Background(bg).Children(func() {
				sf := SearchField(c.Key("sf"), &query, SearchOptions{
					Label:       "BottomSearch",
					Suggestions: []string{"Alpha", "Alpine", "Alps"},
				})
				sf.Absolute().Left(20).Top(200).Width(300)
			})
		})
	}, 360, 260)
	tt.Advance(200 * time.Millisecond)

	field := buttonInfo(t, tt, ui.RoleComboBox, "BottomSearch")
	tt.ClickAt(field.Bounds.X+20, field.Bounds.Y+field.Bounds.H/2)
	tt.Type("al")
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("suggestion enter did not settle")
	}
	popRect, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("suggestion item Alpha not laid out")
	}
	if popRect.Y >= field.Bounds.Y {
		t.Fatalf("expected suggestion popup to flip above field (popY=%v < fieldY=%v)", popRect.Y, field.Bounds.Y)
	}

	// Escape closes suggestion popup monotonically over 130ms I (ghost visible at 40ms, gone by 180ms).
	tt.Key(0, ui.KeyEscape)
	tt.Advance(40 * time.Millisecond)
	if inkInRect(tt.Image(), popRect) == 0 {
		t.Fatal("suggestion popup vanished instantaneously instead of running 130ms I exit")
	}
	tt.Advance(140 * time.Millisecond)
	if inkInRect(tt.Image(), popRect) != 0 {
		t.Fatal("suggestion popup ghost remained after 130ms exit")
	}
	if tt.FramePending() {
		t.Fatal("suggestion popup exit left pending frames")
	}

	// HighContrast draws crisp 1.5 DIP Outline border around resting SearchField.
	hc := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Contrast:     tokens.ContrastHigh,
		ReduceMotion: true,
	})
	hcQ := ""
	hcTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, hc, func() {
			ui.Box(c).Size(340, 120).Background(canvasRGB).Padding(24).Children(func() {
				SearchField(c.Key("hc-sf"), &hcQ, SearchOptions{Label: "HCSearch"}).FillWidth()
			})
		})
	}, 340, 120)
	hcBounds := buttonInfo(t, hcTT, ui.RoleSearch, "HCSearch").Bounds
	topPx := hcTT.Image().RGBAAt(int(hcBounds.X+hcBounds.W/2), int(hcBounds.Y))
	if absColorDiff(topPx, rgbOf(hc.Colors.Outline)) > 32 {
		t.Fatalf("HighContrast top border pixel = %v, want near Outline %v", topPx, rgbOf(hc.Colors.Outline))
	}
}

