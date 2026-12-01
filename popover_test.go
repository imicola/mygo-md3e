package md3e

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestPopoverPlacementFlipMinWidthOutsideClickAndFocus(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	open := false
	sideOpen := false
	flipOpen := false
	newModalOpen := false
	disableTrigger := false
	outsideClicks := 0
	var popBounds ui.Rect
	var trigBounds ui.Rect
	var sideBounds ui.Rect
	var sideTrigBounds ui.Rect
	var flipBounds ui.Rect
	var flipTrigBounds ui.Rect
	var extText string

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			root := ui.Box(c).Size(520, 360).Background(th.Colors.Surface)
			root.Children(func() {
				col := ui.Column(c).Fill().Padding(16).Gap(12).AlignItems(ui.Start)
				col.Children(func() {
					row := ui.Row(c).Gap(12).AlignItems(ui.Center)
					row.Children(func() {
						trig := Button(c.Key("pop-trig"), "Open Popover", ButtonOptions{
							Disabled: disableTrigger,
						})
						if trig.Clicked() {
							open = !open
						}
						trigBounds = trig.Bounds()
						Popover(c.Key("pop-main"), trig, &open, func() {
							Text(c, "Popover Body", tokens.BodyMedium)
							Button(c.Key("pop-inner"), "Inner Action")
							if Button(c.Key("pop-open-modal"), "Launch Modal").Clicked() {
								open = false
								newModalOpen = true
							}
						}, PopoverOptions{
							Label:    "Main Popover",
							MinWidth: 220,
						})

						if Button(c.Key("outside-btn"), "Outside Action").Clicked() {
							outsideClicks++
						}

						TextField(c.Key("ext-tf"), &extText, TextFieldOptions{
							Label:       "External Input",
							Placeholder: "Type",
						}).Width(180)
					})

					// Separate clamped MinWidth test with oversized MinWidth: 800.
					wideTrig := Button(c.Key("wide-trig"), "Wide Anchor")
					Popover(c.Key("pop-wide"), wideTrig, &sideOpen, func() {
						Text(c, "Side Content", tokens.BodyMedium)
					}, PopoverOptions{
						Label:    "Wide Popover",
						MinWidth: 800,
					})

					sideTrig := Button(c.Key("side-trig"), "Side Anchor")
					sideTrigBounds = sideTrig.Bounds()
					Popover(c.Key("pop-side"), sideTrig, &sideOpen, func() {
						Text(c, "Side Content", tokens.BodyMedium)
					}, PopoverOptions{
						Label: "Side Popover",
						Placement: &PopoverPlacement{
							At:   ui.AnchorEnd,
							Self: ui.AnchorStart,
						},
					})
				})

				bottomTrig := Button(c.Key("bottom-trig"), "Bottom Anchor")
				bottomTrig.Absolute().Left(16).Bottom(16)
				flipTrigBounds = bottomTrig.Bounds()
				Popover(c.Key("pop-flip"), bottomTrig, &flipOpen, func() {
					ui.Box(c).Size(140, 80).Children(func() {
						Text(c, "Flipped Panel", tokens.BodyMedium)
					})
				}, PopoverOptions{Label: "Flipped Popover"})

				AlertDialog(c.Key("new-modal"), &newModalOpen, AlertDialogOptions{
					Headline: "Confirm Launch",
					Dismiss:  &DialogAction{Label: "Dismiss Modal"},
				})
			})
		})
	}, 520, 360)

	// 1. Focus trigger via Tab, open via Enter -> Expanded(true), RolePopup, opens below trigger.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open Popover") {
		t.Fatal("expected Tab to focus Open Popover")
	}
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("Enter on Open Popover did not open Popover")
	}
	popNode := buttonInfo(t, tt, ui.RolePopup, "Main Popover")
	popBounds = popNode.Bounds
	if popBounds.W < 219.5 {
		t.Fatalf("popover width = %.1f, want >= 220", popBounds.W)
	}
	if popBounds.Y < trigBounds.Y+trigBounds.H {
		t.Fatalf("default popover did not open below trigger: pop=%+v trig=%+v", popBounds, trigBounds)
	}
	if !buttonInfo(t, tt, ui.RoleButton, "Open Popover").Expanded {
		t.Fatal("trigger Expanded should be true while Popover is open")
	}

	// Tab into Inner Action, then Escape -> closes Popover and restores focus to Open Popover.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inner Action") {
		t.Fatal("expected Tab inside Popover to focus Inner Action")
	}
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape did not close Popover")
	}
	if !tt.Focused("Open Popover") {
		t.Fatal("Escape closing Popover did not restore focus to Open Popover")
	}
	if buttonInfo(t, tt, ui.RoleButton, "Open Popover").Expanded {
		t.Fatal("trigger Expanded should be false after Popover closed")
	}

	// 2. Outside click closes Popover AND passes through to underlying Outside Action button.
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("failed to reopen Popover")
	}
	if err := tt.Click("Outside Action"); err != nil {
		t.Fatalf("click Outside Action: %v", err)
	}
	if open {
		t.Fatal("outside click did not dismiss Popover")
	}
	if outsideClicks != 1 {
		t.Fatalf("outside click did not pass through to Outside Action: clicks=%d", outsideClicks)
	}

	// 3. Clicking an external TextField outside Popover closes Popover and keeps focus on the TextField.
	open = true
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if err := tt.Click("External Input"); err != nil {
		t.Fatalf("click External Input: %v", err)
	}
	if open {
		t.Fatal("clicking External Input did not close Popover")
	}
	if !tt.Focused("External Input") {
		t.Fatal("Popover stole focus back from clicked External Input")
	}

	// 4. Launching a newer Modal from inside Popover keeps focus inside the Modal (not returned to opener).
	tt.Click("Open Popover")
	tt.Key(0, ui.KeyTab)
	if err := tt.Click("Launch Modal"); err != nil {
		t.Fatalf("click Launch Modal: %v", err)
	}
	if open || !newModalOpen {
		t.Fatalf("expected Popover closed and newModal open: open=%v modal=%v", open, newModalOpen)
	}
	if tt.Focused("Open Popover") {
		t.Fatal("Popover restored focus to trigger even though a newer Modal opened")
	}
	if !tt.Focused("Dismiss Modal") {
		t.Fatal("newer AlertDialog did not capture focus")
	}
	tt.Key(0, ui.KeyEscape)
	if newModalOpen {
		t.Fatal("Escape did not dismiss newer AlertDialog")
	}

	// 5. Disabling the trigger closes an open Popover and must not focus the disabled trigger.
	open = true
	tt.Frame()
	disableTrigger = true
	tt.Frame()
	if open {
		t.Fatal("disabling trigger did not close open Popover")
	}
	if tt.Focused("Open Popover") {
		t.Fatal("disabled trigger received focus when Popover closed")
	}
	disableTrigger = false
	tt.Frame()

	// 6. MinWidth clamping (800 -> <= 504 DIP) & explicit Placement (AnchorEnd -> AnchorStart) with RTL mirroring.
	sideOpen = true
	tt.Frame()
	wideBounds := buttonInfo(t, tt, ui.RolePopup, "Wide Popover").Bounds
	if wideBounds.W > 504.5 || wideBounds.W < 400 {
		t.Fatalf("clamped MinWidth popover width = %.1f, want <= 504.5", wideBounds.W)
	}
	sideBounds = buttonInfo(t, tt, ui.RolePopup, "Side Popover").Bounds
	if sideBounds.X < sideTrigBounds.X+sideTrigBounds.W-0.5 {
		t.Fatalf("LTR side popover should sit at end (right) of trigger: side=%+v trig=%+v", sideBounds, sideTrigBounds)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	sideBounds = buttonInfo(t, tt, ui.RolePopup, "Side Popover").Bounds
	if sideBounds.X+sideBounds.W > sideTrigBounds.X+0.5 {
		t.Fatalf("RTL side popover should mirror to left of trigger: side=%+v trig=%+v", sideBounds, sideTrigBounds)
	}
	sideOpen = false
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()

	// 7. Bottom-edge Flip places the popover above the bottom trigger.
	flipOpen = true
	tt.Frame()
	flipBounds = buttonInfo(t, tt, ui.RolePopup, "Flipped Popover").Bounds
	if flipBounds.Y+flipBounds.H > flipTrigBounds.Y+0.5 {
		t.Fatalf("bottom-edge Popover did not Flip above trigger: pop=%+v trig=%+v", flipBounds, flipTrigBounds)
	}
	flipOpen = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion Popover left pending frames")
	}
}

func TestPopoverNestedDialogSelectEscapeAndParentClose(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		name := "animated"
		if reduce {
			name = "reduceMotion"
		}
		t.Run(name, func(t *testing.T) {
			th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: reduce})
			dialogOpen := true
			popOpen := false
			selOpen := false
			selVal := "rule"

			choices := []SelectChoice[string]{
				{Value: "rule", Label: "Rule"},
				{Value: "global", Label: "Global"},
			}

			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					ui.Box(c).Size(520, 400).Background(th.Colors.Surface).Children(func() {
						AlertDialog(c.Key("dlg"), &dialogOpen, AlertDialogOptions{
							Headline: "Parent Dialog",
							Content: func() ui.Element {
								return ui.Column(c).Gap(8).Children(func() {
									trig := Button(c.Key("pop-trig"), "Open Popover")
									if trig.Clicked() {
										popOpen = !popOpen
									}
									Popover(c.Key("nested-pop"), trig, &popOpen, func() {
										Select(c.Key("nested-sel"), &selVal, choices, SelectOptions[string]{
											Label: "Mode",
											Open:  &selOpen,
										}).Width(180)
									}, PopoverOptions{Label: "Dialog Popover"})
								})
							},
							Dismiss: &DialogAction{Label: "Cancel"},
						})
					})
				})
			}, 520, 400)

			tt.Advance(400 * time.Millisecond)

			// Open Popover, then open Select inside Popover.
			if err := tt.Click("Open Popover"); err != nil {
				t.Fatalf("click Open Popover: %v", err)
			}
			tt.Advance(250 * time.Millisecond)
			if !popOpen {
				t.Fatal("Popover did not open inside AlertDialog")
			}
			selTrig := buttonInfo(t, tt, ui.RolePopUpButton, "Mode")
			sx, sy := center(selTrig.Bounds)
			tt.ClickAt(sx, sy)
			tt.Advance(250 * time.Millisecond)
			if !selOpen {
				t.Fatal("Select did not open inside Popover")
			}

			// 1st Escape: closes ONLY Select; Popover and AlertDialog remain open.
			tt.Key(0, ui.KeyEscape)
			tt.Advance(250 * time.Millisecond)
			if selOpen || !popOpen || !dialogOpen {
				t.Fatalf("after 1st Escape: selOpen=%v popOpen=%v dialogOpen=%v, want (false, true, true)", selOpen, popOpen, dialogOpen)
			}

			// 2nd Escape: closes ONLY Popover; AlertDialog remains open.
			tt.Key(0, ui.KeyEscape)
			tt.Advance(250 * time.Millisecond)
			if popOpen || !dialogOpen {
				t.Fatalf("after 2nd Escape: popOpen=%v dialogOpen=%v, want (false, true)", popOpen, dialogOpen)
			}

			// 3rd Escape: closes AlertDialog.
			tt.Key(0, ui.KeyEscape)
			tt.Advance(250 * time.Millisecond)
			if dialogOpen {
				t.Fatal("after 3rd Escape: AlertDialog remained open")
			}

			// Reopen all 3 layers, then programmatically close AlertDialog:
			// BOTH Popover and Select must clear on the exact same frame!
			dialogOpen = true
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
			popOpen = true
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			selOpen = true
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			if !dialogOpen || !popOpen || !selOpen {
				t.Fatalf("failed to reopen 3 layers: dlg=%v pop=%v sel=%v", dialogOpen, popOpen, selOpen)
			}

			dialogOpen = false
			tt.Frame()
			if popOpen || selOpen {
				t.Fatalf("programmatic AlertDialog close did not clear nested layers on same frame: popOpen=%v selOpen=%v", popOpen, selOpen)
			}
			tt.Advance(400 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("nested dialog+popover+select left pending frames")
			}
		})
	}
}

func TestPopoverL2KeyframeEnterExitAndFlip(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)
	popColor := SurfaceColorForElevation(th, tokens.Level3)

	open := false
	flipOpen := false
	var popRect ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(360, 280).Background(bg).Children(func() {
				trig := ui.Box(c.Key("top-trig")).Absolute().Left(24).Top(24).Size(80, 24).Label("TopTrig")
				Popover(c.Key("top-pop"), trig, &open, func() {
					ui.Box(c).Size(96, 48).Background(popColor).DrawOver(func(_ *ui.Painter, r ui.Rect) {
						popRect = r
					})
				}, PopoverOptions{Label: "TopPop"})

				botTrig := ui.Box(c.Key("bot-trig")).Absolute().Left(24).Top(236).Size(80, 24).Label("BotTrig")
				Popover(c.Key("bot-pop"), botTrig, &flipOpen, func() {
					ui.Box(c).Size(96, 48).Background(popColor)
				}, PopoverOptions{Label: "BotPop"})
			})
		})
	}, 360, 280)
	tt.Advance(100 * time.Millisecond)

	// Enter 180ms Curve O.
	open = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("Popover L2 enter did not schedule animation frames")
	}
	tt.Advance(220 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Popover L2 enter did not settle")
	}

	// Exit 130ms Curve I: must stay partially visible at 40ms, vanish and settle by 180ms.
	inkInRect := func(img *image.RGBA, r ui.Rect) int {
		hits := 0
		b := img.Bounds()
		x0, y0 := max(b.Min.X, int(r.X)), max(b.Min.Y, int(r.Y))
		x1, y1 := min(b.Max.X, int(r.X+r.W)), min(b.Max.Y, int(r.Y+r.H))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if keyframeAbsInt(int(px.R)-int(bg.R)) > 4 ||
					keyframeAbsInt(int(px.G)-int(bg.G)) > 4 ||
					keyframeAbsInt(int(px.B)-int(bg.B)) > 4 {
					hits++
				}
			}
		}
		return hits
	}

	open = false
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	if inkInRect(tt.Image(), popRect) == 0 {
		t.Fatal("Popover vanished immediately instead of playing 130ms Curve I exit")
	}
	tt.Advance(140 * time.Millisecond)
	if inkInRect(tt.Image(), popRect) != 0 || tt.FramePending() {
		t.Fatal("Popover did not complete 130ms exit cleanly")
	}

	// Flipped bottom-edge Popover glides upward toward its final resting Y.
	flipOpen = true
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	earlyB, hasEarly := scanPanelBounds(tt.Image(), bg, 4)
	tt.Advance(220 * time.Millisecond)
	finalB, hasFinal := scanPanelBounds(tt.Image(), bg, 4)
	if !hasEarly || !hasFinal || earlyB.Y <= finalB.Y {
		t.Fatalf("flipped Popover did not enter upward from bottom trigger: early=%+v (ok=%v) final=%+v (ok=%v)",
			earlyB, hasEarly, finalB, hasFinal)
	}
	flipOpen = false
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("flipped Popover left pending frames after exit")
	}
}
