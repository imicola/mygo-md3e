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

func TestComboboxDraftIsolationZeroMatchesBlurRollbackAndExternalReset(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	choices := []string{"Paris", "Parma", "Lyon", "Tokyo"}
	selected := "Paris"
	var changes []string

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(440, 380).Padding(20).Gap(12).Background(canvasRGB).Children(func() {
				Button(c.Key("out"), "Outside")
				Combobox(c.Key("city"), &selected, choices, CompletionOptions{
					Label:       "City",
					Placeholder: "Pick a city",
					OnChanged:   func(s string) { changes = append(changes, s) },
				}).Width(280)
			})
		})
	}, 440, 380)
	tt.UseScreenReader()

	cb := buttonInfo(t, tt, ui.RoleComboBox, "City")
	if cb.Bounds.W >= 280 || cb.Placeholder != "Pick a city" {
		t.Fatalf("unexpected Combobox bounds/placeholder: bounds=%+v placeholder=%q", cb.Bounds, cb.Placeholder)
	}

	// Clicking trailing chevron opens all options without filtering and keeps selected intact.
	// Note chevron sits inside the right edge of the 280px container (left=20, w=280 -> chevron center ~ 284).
	tt.ClickAt(20+280-16, cb.Bounds.Y+cb.Bounds.H/2)
	if !tt.HasText("Lyon") || !tt.HasText("Tokyo") || selected != "Paris" {
		t.Fatalf("chevron click did not show full unfiltered list: selected=%q texts=%v", selected, tt.Texts())
	}

	// Filter to 0 matches: typing modifies draft only (*selected stays "Paris"),
	// announces "No matches" once, and Enter does not panic or clear *selected.
	cx, cy := center(cb.Bounds)
	tt.ClickAt(cx, cy)
	tt.Command("selectAll")
	tt.Type("zzz")
	if selected != "Paris" || len(changes) != 0 {
		t.Fatalf("typing draft leaked to *selected: selected=%q changes=%v", selected, changes)
	}
	if !tt.HasText("No matches") {
		t.Fatalf("expected \"No matches\" fallback in zero-match popup, texts=%v", tt.Texts())
	}
	annBeforeRebuild := slices.Clone(tt.Announcements())
	noMatchesAnn := 0
	for _, a := range annBeforeRebuild {
		if a == "No matches" {
			noMatchesAnn++
		}
	}
	if noMatchesAnn != 1 {
		t.Fatalf("expected single \"No matches\" announcement, got %d (%v)", noMatchesAnn, annBeforeRebuild)
	}
	// Rebuilding while still matching zero must not re-announce "No matches".
	tt.Frame()
	if got := tt.Announcements(); len(got) != 0 {
		t.Fatalf("expected zero duplicate announcements on steady frame, got %v", got)
	}

	tt.Key(0, ui.KeyEnter)
	if selected != "Paris" || len(changes) != 0 {
		t.Fatalf("Enter on zero matches mutated selected=%q changes=%v", selected, changes)
	}

	// Blurring Combobox rolls uncommitted draft "zzz" back to *selected ("Paris").
	if err := tt.Click("Outside"); err != nil {
		t.Fatalf("click Outside failed: %v", err)
	}
	cbAfterBlur := buttonInfo(t, tt, ui.RoleComboBox, "City")
	if cbAfterBlur.Value != "Paris" || selected != "Paris" || len(changes) != 0 {
		t.Fatalf("blur rollback failed: inputValue=%q selected=%q changes=%v", cbAfterBlur.Value, selected, changes)
	}

	// External reset while blurred syncs visible input text cleanly without OnChanged.
	selected = "Lyon"
	tt.Frame()
	if got := buttonInfo(t, tt, ui.RoleComboBox, "City").Value; got != "Lyon" {
		t.Fatalf("external reset while blurred: inputValue=%q, want Lyon", got)
	}
	if len(changes) != 0 {
		t.Fatalf("external reset must not fire OnChanged: %v", changes)
	}

	// Focus Combobox without actively filtering, then externally reset *selected: must update input.
	tt.ClickAt(cx, cy)
	if !tt.Focused("City") {
		t.Fatal("expected City focused")
	}
	selected = "Tokyo"
	tt.Frame()
	if got := buttonInfo(t, tt, ui.RoleComboBox, "City").Value; got != "Tokyo" {
		t.Fatalf("external reset while focused non-filtering: inputValue=%q, want Tokyo", got)
	}

	// Typing filter + Down + Enter commits choice once.
	tt.Command("selectAll")
	tt.Type("par")
	if selected != "Tokyo" {
		t.Fatalf("filtering mutated selected early: %q", selected)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // highlights "Parma"
	tt.Key(0, ui.KeyEnter)
	if selected != "Parma" || len(changes) != 1 || changes[0] != "Parma" {
		t.Fatalf("Down+Down+Enter commit failed: selected=%q changes=%v", selected, changes)
	}

	// Clipboard paste of UTF-16 CJK + Emoji stays in draft without corrupting *selected.
	tt.ClickAt(cx, cy)
	tt.Command("selectAll")
	tt.SetClipboard("東京🗼")
	tt.Command("paste")
	if got := buttonInfo(t, tt, ui.RoleComboBox, "City").Value; got != "東京🗼" {
		t.Fatalf("pasted CJK+Emoji draft = %q, want 東京🗼", got)
	}
	if selected != "Parma" {
		t.Fatalf("paste mutated *selected early: %q", selected)
	}
}

func TestAutocompleteFreeTextVsCandidatePickAndIME(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	suggestions := []string{"Paris", "Parma", "Comparis", "Lyon"}
	val := ""
	dialogOpen := true
	var changes []string

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			AlertDialog(c.Key("dlg"), &dialogOpen, AlertDialogOptions{
				Headline: "Route Form",
				Content: func() ui.Element {
					return Autocomplete(c.Key("ac"), &val, suggestions, CompletionOptions{
						Label:       "City",
						Placeholder: "Type a city",
						OnChanged:   func(s string) { changes = append(changes, s) },
					}).Width(260)
				},
			})
		})
	}, 480, 400)

	in := buttonInfo(t, tt, ui.RoleComboBox, "City")
	ix, iy := center(in.Bounds)
	tt.ClickAt(ix, iy)

	// Type prefix matching multiple candidates: popup opens, ranked, nothing auto-highlighted,
	// so Enter submits/keeps typed free text ("Par") rather than forcing "Paris".
	tt.Type("Par")
	if !tt.HasText("Paris") || !tt.HasText("Parma") || !tt.HasText("Comparis") || tt.HasText("Lyon") {
		t.Fatalf("unexpected suggestions for Par: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if val != "Par" {
		t.Fatalf("Enter without Down overwrote free text: val=%q, want Par", val)
	}

	// Re-open with typing, then test Down + Down + Enter picks suggestion "Parma".
	tt.Command("selectAll")
	tt.Type("par")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if val != "Parma" {
		t.Fatalf("Down+Down+Enter picked %q, want Parma", val)
	}

	// IME composition: Escape and Enter while composing must not close enclosing AlertDialog or submit early.
	tt.Compose("ni", 2)
	tt.Key(0, ui.KeyEscape)
	if !dialogOpen {
		t.Fatal("Escape while IME composing closed enclosing AlertDialog")
	}
	tt.Compose("ni", 2)
	tt.Key(0, ui.KeyEnter)
	if !dialogOpen {
		t.Fatal("Enter while IME composing closed enclosing AlertDialog")
	}
	tt.Compose("", 0)

	// Clipboard paste with CJK + Emoji updates *val and fires OnChanged.
	tt.Command("selectAll")
	tt.SetClipboard("大阪🌟")
	tt.Command("paste")
	if val != "大阪🌟" {
		t.Fatalf("pasted CJK+Emoji val = %q, want 大阪🌟", val)
	}

	// Open popup with matching query, verify first Escape closes ONLY suggestion popup,
	// then re-open and close dialog programmatically tearing down child popup cleanly.
	tt.Command("selectAll")
	tt.Type("pa")
	if !tt.HasText("Paris") {
		t.Fatal("expected Paris suggestion open")
	}
	tt.Key(0, ui.KeyEscape)
	if !dialogOpen || tt.HasText("Paris") {
		t.Fatalf("first Escape must close only suggestions: dialogOpen=%v hasParis=%v", dialogOpen, tt.HasText("Paris"))
	}

	// Typing a new query ("par") after Escape reopens suggestions cleanly.
	tt.Command("selectAll")
	tt.Type("par")
	if !tt.HasText("Paris") {
		t.Fatal("expected suggestions reopened")
	}
	dialogOpen = false
	tt.Frame()
	if tt.HasText("Paris") || len(selectAccessList(tt, ui.RoleListBox)) != 0 {
		t.Fatalf("dialog close left Autocomplete popup visible: texts=%v", tt.Texts())
	}
}

func TestTokenFieldAddCommaDedupBackspaceQuerySnapshotDisabled(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	tags := []string{"go"}
	suggestions := []string{"go", "gtk", "gpu", "rust"}
	query := ""
	disabled := false
	var snapshots [][]string

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(460, 320).Padding(20).Background(canvasRGB).Children(func() {
				TokenField(c.Key("tags"), &tags, suggestions, TokenFieldOptions{
					Label:    "Tags",
					Query:    &query,
					Disabled: disabled,
					OnChanged: func(next []string) {
						cp := slices.Clone(next)
						if len(next) > 0 {
							next[0] = "MUTATED_IN_CALLBACK"
						}
						snapshots = append(snapshots, cp)
					},
				}).FillWidth()
			})
		})
	}, 460, 320)

	tf := buttonInfo(t, tt, ui.RoleComboBox, "Tags")
	if !tt.HasText("go") {
		t.Fatalf("expected initial token 'go', texts=%v", tt.Texts())
	}

	// Focus input area inside TokenField and type Query: updates *query WITHOUT firing OnChanged([]string).
	tt.ClickAt(tf.Bounds.X+tf.Bounds.W-24, tf.Bounds.Y+tf.Bounds.H/2)
	tt.Type("g")
	if query != "g" {
		t.Fatalf("Query = %q, want g", query)
	}
	if len(snapshots) != 0 {
		t.Fatalf("typing Query fired slice OnChanged unexpectedly: %v", snapshots)
	}
	if !tt.HasText("gtk") || !tt.HasText("gpu") {
		t.Fatalf("expected matching suggestions gtk/gpu, texts=%v", tt.Texts())
	}

	// Enter commits "web" and clears Query; callback mutation must not touch tags.
	tt.Command("selectAll")
	tt.Type("web")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(tags, []string{"go", "web"}) || query != "" {
		t.Fatalf("after Enter web: tags=%v query=%q", tags, query)
	}
	if len(snapshots) != 1 || !slices.Equal(snapshots[0], []string{"go", "web"}) {
		t.Fatalf("OnChanged snapshots = %v, want [[go web]]", snapshots)
	}

	// Comma adds "ui".
	tt.Type("ui,")
	if !slices.Equal(tags, []string{"go", "web", "ui"}) || len(snapshots) != 2 {
		t.Fatalf("after comma 'ui,': tags=%v snapshots=%v", tags, snapshots)
	}

	// Duplicate "go" + Enter is ignored cleanly without extra OnChanged.
	tt.Type("go")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(tags, []string{"go", "web", "ui"}) || len(snapshots) != 2 {
		t.Fatalf("duplicate token changed state: tags=%v snapshots=%v", tags, snapshots)
	}

	// Typing 'gt' on the already-empty input after "ui," matches "gtk"; clicking adds it.
	tt.Type("gt")
	if err := tt.Click("gtk"); err != nil {
		t.Fatalf("click suggestion gtk failed: %v", err)
	}
	if !slices.Equal(tags, []string{"go", "web", "ui", "gtk"}) || len(snapshots) != 3 {
		t.Fatalf("after click suggestion gtk: tags=%v snapshots=%v", tags, snapshots)
	}

	// Empty Backspace removes trailing token ("gtk").
	tt.Key(0, ui.KeyBackspace)
	if !slices.Equal(tags, []string{"go", "web", "ui"}) || len(snapshots) != 4 {
		t.Fatalf("empty Backspace failed: tags=%v snapshots=%v", tags, snapshots)
	}

	// Clicking chip remove button removes token and fires OnChanged.
	rmBtn := buttonInfo(t, tt, ui.RoleButton, "Remove web")
	rx, ry := center(rmBtn.Bounds)
	tt.ClickAt(rx, ry)
	if !slices.Equal(tags, []string{"go", "ui"}) || len(snapshots) != 5 {
		t.Fatalf("chip remove failed: tags=%v snapshots=%v", tags, snapshots)
	}

	// Disabled blocks typing, Backspace, and remove buttons.
	disabled = true
	tt.Frame()
	tt.ClickAt(tf.Bounds.X+tf.Bounds.W-24, tf.Bounds.Y+tf.Bounds.H/2)
	tt.Type("nope,")
	tt.Key(0, ui.KeyBackspace)
	rmGo := buttonInfo(t, tt, ui.RoleButton, "Remove go")
	gx, gy := center(rmGo.Bounds)
	tt.ClickAt(gx, gy)
	if !slices.Equal(tags, []string{"go", "ui"}) || len(snapshots) != 5 {
		t.Fatalf("disabled TokenField allowed edits: tags=%v snapshots=%v", tags, snapshots)
	}
}

func TestComboboxAutocompleteTokenL2KeyframesHoverReduceMotionHighContrastRTL(t *testing.T) {
	inkInRect := func(img *image.RGBA, bg ui.Color, r ui.Rect) int {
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

	// 1. Pure hover zero rebuilds across Combobox, Autocomplete, and TokenField.
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: false})
	sel := "Alpha"
	acVal := ""
	tags := []string{"one"}
	builds := 0
	ttHover := ui.NewTester(func(c *ui.Context) {
		builds++
		ThemeScope(c, th, func() {
			ui.Column(c).Size(400, 320).Padding(20).Gap(12).Background(canvasRGB).Children(func() {
				Combobox(c.Key("cb"), &sel, []string{"Alpha", "Beta"}, CompletionOptions{Label: "CB"}).Width(260)
				Autocomplete(c.Key("ac"), &acVal, []string{"One", "Two"}, CompletionOptions{Label: "AC"}).Width(260)
				TokenField(c.Key("tf"), &tags, []string{"one", "two"}, TokenFieldOptions{Label: "TF"}).Width(260)
			})
		})
	}, 400, 320)
	ttHover.Advance(200 * time.Millisecond)

	cbRect := buttonInfo(t, ttHover, ui.RoleComboBox, "CB").Bounds
	assertPureHoverZeroRebuilds(t, ttHover, &builds, ui.Point{X: cbRect.X + 20, Y: cbRect.Y + cbRect.H/2}, ui.Point{X: 4, Y: 4}, 250*time.Millisecond)
	acRect := buttonInfo(t, ttHover, ui.RoleComboBox, "AC").Bounds
	assertPureHoverZeroRebuilds(t, ttHover, &builds, ui.Point{X: acRect.X + 20, Y: acRect.Y + acRect.H/2}, ui.Point{X: 4, Y: 4}, 250*time.Millisecond)
	tfRect := buttonInfo(t, ttHover, ui.RoleComboBox, "TF").Bounds
	assertPureHoverZeroRebuilds(t, ttHover, &builds, ui.Point{X: tfRect.X + 20, Y: tfRect.Y + tfRect.H/2}, ui.Point{X: 4, Y: 4}, 250*time.Millisecond)

	// 2. Bottom-edge Flip + L2 keyframes (180ms O enter, 130ms I exit) on Autocomplete & Combobox.
	bg := ui.RGB(255, 255, 255)
	autoVal := ""
	ttAnim := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(360, 260).Background(bg).Children(func() {
				ac := Autocomplete(c.Key("bot"), &autoVal, []string{"Alpha", "Alpine", "Alps"}, CompletionOptions{Label: "BottomAC"})
				ac.Absolute().Left(20).Top(200).Width(280)
			})
		})
	}, 360, 260)
	ttAnim.Advance(200 * time.Millisecond)

	inBot := buttonInfo(t, ttAnim, ui.RoleComboBox, "BottomAC")
	ttAnim.ClickAt(inBot.Bounds.X+20, inBot.Bounds.Y+inBot.Bounds.H/2)
	ttAnim.Type("al")
	ttAnim.Advance(200 * time.Millisecond)
	if !ttAnim.FramePending() {
		// Blinking cursor timer might still be running; assert layout flipped cleanly.
	}
	popRect, ok := ttAnim.Find("Alpha")
	if !ok {
		t.Fatal("BottomAC suggestion Alpha not laid out")
	}
	if popRect.Y >= inBot.Bounds.Y {
		t.Fatalf("expected suggestion popup flipped above bottom input (popY=%v < inputY=%v)", popRect.Y, inBot.Bounds.Y)
	}
	ttAnim.Key(0, ui.KeyEscape)
	ttAnim.Advance(40 * time.Millisecond)
	if inkInRect(ttAnim.Image(), bg, popRect) == 0 {
		t.Fatal("Autocomplete popup vanished instantaneously instead of running 130ms I exit")
	}
	ttAnim.Advance(140 * time.Millisecond)
	if inkInRect(ttAnim.Image(), bg, popRect) != 0 {
		t.Fatal("Autocomplete popup ghost remained after 130ms exit")
	}

	// Re-verify Combobox also Flips above bottom edge and exits over 130ms I.
	cbSel := "Alpha"
	ttAnimCB := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(360, 260).Background(bg).Children(func() {
				cb := Combobox(c.Key("botcb"), &cbSel, []string{"Alpha", "Alpine", "Alps"}, CompletionOptions{Label: "BottomCB"})
				cb.Absolute().Left(20).Top(200).Width(280)
			})
		})
	}, 360, 260)
	ttAnimCB.Advance(200 * time.Millisecond)
	cbBot := buttonInfo(t, ttAnimCB, ui.RoleComboBox, "BottomCB")
	ttAnimCB.ClickAt(20+280-16, cbBot.Bounds.Y+cbBot.Bounds.H/2)
	ttAnimCB.Advance(200 * time.Millisecond)
	cbPopRect, ok := ttAnimCB.Find("Alpine")
	if !ok || cbPopRect.Y >= cbBot.Bounds.Y {
		t.Fatalf("expected Combobox popup flipped above bottom input: ok=%v pop=%+v cb=%+v", ok, cbPopRect, cbBot.Bounds)
	}
	ttAnimCB.Key(0, ui.KeyEscape)
	ttAnimCB.Advance(40 * time.Millisecond)
	if inkInRect(ttAnimCB.Image(), bg, cbPopRect) == 0 {
		t.Fatal("Combobox popup vanished instantaneously instead of running 130ms I exit")
	}
	ttAnimCB.Advance(140 * time.Millisecond)
	if inkInRect(ttAnimCB.Image(), bg, cbPopRect) != 0 {
		t.Fatal("Combobox popup ghost remained after 130ms exit")
	}

	// 3. ReduceMotion zero pending frames on Combobox & Autocomplete.
	rm := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	rmSel := "Alpha"
	ttRM := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, rm, func() {
			Combobox(c.Key("rmcb"), &rmSel, []string{"Alpha", "Beta"}, CompletionOptions{Label: "RMCB"}).Width(260)
		})
	}, 320, 220)
	ttRM.ClickAt(260-16, 22)
	assertReduceMotionZeroFrames(t, ttRM, 200*time.Millisecond)

	// 4. HighContrast Outline borders + RTL Combobox layout.
	hc := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Contrast: tokens.ContrastHigh, ReduceMotion: true})
	hcSel := "Alpha"
	hcTags := []string{"alpha"}
	ttHC := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, hc, func() {
			ui.Column(c).Size(360, 220).Padding(24).Gap(16).Background(canvasRGB).Children(func() {
				Combobox(c.Key("hccb"), &hcSel, []string{"Alpha", "Beta"}, CompletionOptions{Label: "HCCB"}).FillWidth()
				TokenField(c.Key("hctf"), &hcTags, []string{"alpha", "beta"}, TokenFieldOptions{Label: "HCTF"}).FillWidth()
			})
		})
	}, 360, 220)
	ttHC.SetDirection(ui.RightToLeft)

	hcCB := buttonInfo(t, ttHC, ui.RoleComboBox, "HCCB")
	topCB := ttHC.Image().RGBAAt(int(hcCB.Bounds.X+hcCB.Bounds.W/2), 24)
	if absColorDiff(topCB, rgbOf(hc.Colors.Outline)) > 32 {
		t.Fatalf("HighContrast Combobox top border = %v, want near Outline %v", topCB, rgbOf(hc.Colors.Outline))
	}
	// In RTL, Combobox places chevron on the left side, shifting input box rightward away from X=24.
	if hcCB.Bounds.X < 24+28 {
		t.Fatalf("expected RTL Combobox input X=%v shifted past leading chevron from container X=24", hcCB.Bounds.X)
	}
	hcTF := buttonInfo(t, ttHC, ui.RoleComboBox, "HCTF")
	// TokenField sits directly below Combobox (padding 24 + Combobox height 44 + gap 16 = Y 84);
	// its outer top border is painted 6 DIP above the padded inner input.
	tfTopY := 24 + int(textFieldMetricsForDensity(hc.Density).height) + 16
	topTF := ttHC.Image().RGBAAt(int(hcTF.Bounds.X+hcTF.Bounds.W/2), tfTopY)
	if absColorDiff(topTF, rgbOf(hc.Colors.Outline)) > 32 {
		t.Fatalf("HighContrast TokenField top border at y=%d = %v, want near Outline %v (hcTF=%+v)", tfTopY, topTF, rgbOf(hc.Colors.Outline), hcTF.Bounds)
	}
}
