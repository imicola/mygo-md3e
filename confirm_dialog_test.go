package md3e

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestConfirmDialogActionsDestructiveAndLifecycle(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	open := false
	destructive := true
	dismissOnScrim := false
	confirmCount := 0
	cancelCount := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(24).AlignItems(ui.Start).Background(ui.RGB(255, 255, 255)).Children(func() {
				if Button(c.Key("launch"), "Delete Item").Clicked() {
					open = true
				}
				ConfirmDialog(c.Key("confirm-dlg"), &open, ConfirmDialogOptions{
					Headline:       "Delete permanent record?",
					SupportingText: "This action cannot be undone.",
					Destructive:    destructive,
					DismissOnScrim: dismissOnScrim,
					OnConfirm:      func() { confirmCount++ },
					OnCancel:       func() { cancelCount++ },
				})
			})
		}).Fill()
	}, 640, 480)

	// Open via keyboard Tab + Enter so focus return can be verified.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(400 * time.Millisecond)
	if !open {
		t.Fatal("ConfirmDialog did not open")
	}

	// Default labels "Cancel" / "Confirm", and Destructive button renders with Error color fill.
	confirmInfo := buttonInfo(t, tt, ui.RoleButton, "Confirm")
	cx, cy := center(confirmInfo.Bounds)
	px := tt.Image().RGBAAt(int(cx), int(cy))
	if !colorMatches(px, th.Colors.Error, 12) {
		// Center hits text glyph; sample inside top edge of destructive confirm pill button.
		pillPx := tt.Image().RGBAAt(int(confirmInfo.Bounds.X)+6, int(confirmInfo.Bounds.Y)+4)
		if !colorMatches(pillPx, th.Colors.Error, 12) {
			t.Fatalf("Destructive Confirm button pill = %v, want Error color %v", pillPx, th.Colors.Error)
		}
	}

	// Scrim click ignored when DismissOnScrim == false.
	tt.ClickAt(10, 10)
	if !open || cancelCount != 0 {
		t.Fatalf("scrim click dismissed dialog despite DismissOnScrim=false: open=%v cancel=%d", open, cancelCount)
	}

	// Confirm fires OnConfirm strictly once, does not fire OnCancel, closes, and returns focus.
	tt.Click("Confirm")
	tt.Advance(250 * time.Millisecond)
	if open || confirmCount != 1 || cancelCount != 0 {
		t.Fatalf("Confirm mismatch: open=%v confirm=%d cancel=%d", open, confirmCount, cancelCount)
	}
	if !tt.Focused("Delete Item") {
		t.Fatal("ConfirmDialog did not restore focus to opener on Confirm")
	}

	// Scrim click dismisses cleanly & fires OnCancel when DismissOnScrim == true.
	dismissOnScrim = true
	tt.Key(0, ui.KeyEnter)
	tt.Advance(400 * time.Millisecond)
	tt.ClickAt(10, 10)
	tt.Advance(250 * time.Millisecond)
	if open || cancelCount != 1 || confirmCount != 1 {
		t.Fatalf("DismissOnScrim mismatch: open=%v confirm=%d cancel=%d", open, confirmCount, cancelCount)
	}
}

func TestPromptDialogDraftIsolationValidationAndKeyframes(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)
	scrimCol := th.Colors.Scrim
	if scrimCol.A == 0 {
		scrimCol = ui.RGB(0, 0, 0)
	}

	open := false
	value := "alpha"
	confirmVals := []string{}
	cancelCount := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(24).AlignItems(ui.Start).Background(bg).Children(func() {
				if Button(c.Key("open-prompt"), "Rename").Clicked() {
					open = true
				}
				PromptDialog(c.Key("rename-dlg"), &open, &value, PromptDialogOptions{
					Headline:       "Rename Workspace",
					FieldLabel:     "Workspace Name",
					ConfirmLabel:   "Save",
					CancelLabel:    "Discard",
					DismissOnScrim: true,
					Validate: func(draft string) string {
						if draft == "" {
							return "Name cannot be empty"
						}
						if draft == "reserved" {
							return "Name is reserved"
						}
						return ""
					},
					OnConfirm: func(v string) { confirmVals = append(confirmVals, v) },
					OnCancel:  func() { cancelCount++ },
				})
			})
		}).Fill()
	}, 640, 480)
	tt.Advance(100 * time.Millisecond)

	// Open via keyboard Tab + Enter; draft clones "alpha" and TextField takes focus.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(400 * time.Millisecond)
	if !open {
		t.Fatal("PromptDialog did not open")
	}

	// Edit draft to "alpha-edited" -> external *value must stay untouched ("alpha")!
	tt.Type("-edited")
	tt.Frame()
	if value != "alpha" {
		t.Fatalf("PromptDialog leaked live draft edits into *value: got %q, want \"alpha\"", value)
	}

	// Discard (Cancel) leaves *value untouched and returns focus immediately.
	tt.Click("Discard")
	if open {
		t.Fatal("Discard did not close PromptDialog")
	}
	if value != "alpha" || cancelCount != 1 || len(confirmVals) != 0 {
		t.Fatalf("Discard side-effects unexpected: value=%q cancel=%d confirms=%v", value, cancelCount, confirmVals)
	}
	if !tt.Focused("Rename") {
		t.Fatal("Discard did not return focus to Rename opener")
	}
	tt.Advance(250 * time.Millisecond)

	// External mutation while closed reloads cleanly into draft on reopen;
	// verify Validate rejects "reserved" -> stays open, preserves draft, shows RoleAlert/error message!
	value = "external"
	open = true
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if fInfo := buttonInfo(t, tt, ui.RoleTextField, "Workspace Name"); fInfo.Value != "external" {
		t.Fatalf("reopening PromptDialog did not sync updated external *value into draft: field.Value=%q, hasText=%v", fInfo.Value, tt.HasText("external"))
	}

	// Replace draft with "reserved" via select-all + type, then submit with Enter in field.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("reserved")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !open {
		t.Fatal("Validate returning non-empty error failed to keep PromptDialog open")
	}
	if value != "external" {
		t.Fatalf("failed Validate mutated *value: got %q, want \"external\"", value)
	}
	if !tt.HasText("Name is reserved") {
		t.Fatal("PromptDialog did not display validation error message")
	}
	if len(confirmVals) != 0 {
		t.Fatalf("OnConfirm fired despite validation failure: %v", confirmVals)
	}

	// Escape after invalid draft closes without mutating *value and runs 160ms Curve I exit fade.
	tt.Key(0, ui.KeyEscape)
	if open || value != "external" || cancelCount != 2 {
		t.Fatalf("Escape after validation failed: open=%v value=%q cancel=%d", open, value, cancelCount)
	}
	prevA := 1.0
	sampleKeyframesExact(tt, 160*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, frame *image.RGBA) {
		wantA := 0.32 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		px := frame.RGBAAt(4, 4)
		assertCompositedAlphaNear(t, "PromptDialog exit scrim "+absT.String(), px, scrimCol, bg, wantA, 2)
		gotA := invertCompositedAlpha(px, scrimCol, bg)
		if gotA > prevA+0.015 {
			t.Fatalf("PromptDialog exit scrim bounced at %v: prev=%.3f got=%.3f", absT, prevA, gotA)
		}
		prevA = gotA
	})
	tt.Advance(30 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("PromptDialog exit left pending frames")
	}

	// Valid submission commits *value atomically and fires OnConfirm once (test Enter in field too).
	open = true
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("production-v2")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if open {
		t.Fatal("valid Enter submission did not close PromptDialog")
	}
	if value != "production-v2" {
		t.Fatalf("valid PromptDialog submission did not update *value: got %q", value)
	}
	if len(confirmVals) != 1 || confirmVals[0] != "production-v2" {
		t.Fatalf("OnConfirm log = %v, want [\"production-v2\"]", confirmVals)
	}

	// ReduceMotion settles immediately with zero pending frames.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion PromptDialog open left pending frames")
	}
	open = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion PromptDialog close left pending frames")
	}
}
