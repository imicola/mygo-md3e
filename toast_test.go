package md3e

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestToastStackConcurrencyOverflowHoverFocusUndoAndCoexistence(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	var queue []ui.Toast
	var bgClicks int
	var editorText string
	var modalOpen bool
	var corner *ui.Anchor

	topLeftInit := ui.AnchorTopLeft
	_ = topLeftInit
	tt := ui.NewTester(func(c *ui.Context) {
		for _, qt := range queue {
			c.AddToast(qt)
		}
		queue = nil

		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Gap(12).AlignItems(ui.Start).Children(func() {
				Button(c.Key("bg-btn"), "Background Action").OnClick(func() {
					bgClicks++
				})
				TextField(c.Key("ed"), &editorText, TextFieldOptions{
					Label: "Notes",
				})
				AlertDialog(c.Key("dlg"), &modalOpen, AlertDialogOptions{
					Headline:       "Confirm Action",
					SupportingText: "Modal stays focused while toast appears.",
					Confirm:        &DialogAction{Label: "OK"},
				})
			})
			ToastStack(c.Key("toasts"), ToastStackOptions{Corner: corner})
		}).Fill()
	}, 900, 560)

	// Focus TextField before posting toasts -> toasts must NOT steal focus!
	edInfo := buttonInfo(t, tt, ui.RoleTextField, "Notes")
	tt.ClickAt(center(edInfo.Bounds))
	tt.Frame()
	if !tt.Focused("Notes") {
		t.Fatal("editor failed to focus initially")
	}

	// 1. Enqueue 4 concurrent toasts (oldest T1=2s, T2=6s, T3=6s, T4=6s):
	//    ToastViewportBase renders the newest 3 (T2, T3, T4) while hidden T1 continues counting down!
	var t1Closed, t2Undo, t2Closed int
	queue = append(queue,
		ui.Toast{ID: "t1", Title: "Toast One", Timeout: 2 * time.Second, OnClose: func() { t1Closed++ }},
		ui.Toast{ID: "t2", Title: "Toast Two", Timeout: 6 * time.Second, Action: "Undo", OnAction: func() { t2Undo++ }, OnClose: func() { t2Closed++ }},
		ui.Toast{ID: "t3", Title: "Toast Three", Timeout: 6 * time.Second},
		ui.Toast{ID: "t4", Title: "Toast Four", Timeout: 6 * time.Second},
	)
	tt.Frame()
	if tt.HasText("Toast One") {
		t.Fatal("ToastStack rendered more than 3 concurrent toasts (Toast One should overflow)")
	}
	if !tt.HasText("Toast Two") || !tt.HasText("Toast Three") || !tt.HasText("Toast Four") {
		t.Fatal("ToastStack missing one of newest 3 toasts")
	}
	if !tt.Focused("Notes") {
		t.Fatal("posting toasts stole focus away from TextField")
	}

	// Pass-through verification: clicking Background Action far from toast corner succeeds!
	tt.Click("Background Action")
	if bgClicks != 1 {
		t.Fatalf("ToastStack blocked pointer pass-through to Background Action: bgClicks=%d", bgClicks)
	}

	// Hidden older toast T1 expires after 2s even though hidden behind 3 visible toasts.
	tt.Advance(2500 * time.Millisecond)
	if t1Closed != 1 {
		t.Fatalf("hidden older toast T1 did not expire on schedule: t1Closed=%d", t1Closed)
	}

	// Action button ("Undo") runs OnAction strictly ONCE and closes T2 (even when OnClose counts separately).
	tt.Click("Undo")
	tt.Frame()
	if t2Undo != 1 || t2Closed != 1 {
		t.Fatalf("Undo toast callbacks wrong: onAction=%d onClose=%d, want 1/1", t2Undo, t2Closed)
	}
	if tt.HasText("Toast Two") {
		t.Fatal("Toast Two remained visible after Undo action")
	}

	// Same-ID update: update "t3" in-place -> resets timer, updates title, does NOT call OnClose!
	var t3Closed int
	queue = append(queue, ui.Toast{
		ID: "t3", Title: "Toast Three Updated", Timeout: 4 * time.Second, OnClose: func() { t3Closed++ },
	})
	tt.Frame()
	if !tt.HasText("Toast Three Updated") || t3Closed != 0 {
		t.Fatalf("same-ID toast replace failed: hasUpdated=%v t3Closed=%d", tt.HasText("Toast Three Updated"), t3Closed)
	}

	// Hovering over toast pauses countdown; leaving resumes and closes.
	r3, ok := tt.Find("Toast Three Updated")
	if !ok {
		t.Fatal("Toast Three Updated rect not found")
	}
	tt.Move(center(r3))
	tt.Advance(4500 * time.Millisecond)
	if !tt.HasText("Toast Three Updated") || t3Closed != 0 {
		t.Fatalf("hovering toast did not pause countdown: closed=%d", t3Closed)
	}
	tt.Move(10, 10)
	tt.Advance(4500 * time.Millisecond)
	if tt.HasText("Toast Three Updated") || t3Closed != 1 {
		t.Fatalf("unhovered toast did not expire after resuming countdown: has=%v closed=%d", tt.HasText("Toast Three Updated"), t3Closed)
	}

	// Overflow queuing: 4 active toasts (all 10s) -> closing q4 promotes the waiting toast ("Queued First").
	cClose := 0
	queue = append(queue,
		ui.Toast{ID: "q1", Title: "Queued First", Timeout: 10 * time.Second},
		ui.Toast{ID: "q2", Title: "Queued Second", Timeout: 10 * time.Second},
		ui.Toast{ID: "q3", Title: "Queued Third", Timeout: 10 * time.Second},
		ui.Toast{ID: "q4", Title: "Queued Fourth", Timeout: 10 * time.Second, Action: "Drop", OnClose: func() { cClose++ }},
	)
	tt.Frame()
	if tt.HasText("Queued First") || !tt.HasText("Queued Fourth") {
		t.Fatal("overflow queue cap of 3 not enforced")
	}
	tt.Click("Drop")
	tt.Frame()
	if cClose != 1 || tt.HasText("Queued Fourth") || !tt.HasText("Queued First") {
		t.Fatalf("closing q4 did not promote Queued First: cClose=%d hasQ4=%v hasQ1=%v", cClose, tt.HasText("Queued Fourth"), tt.HasText("Queued First"))
	}

	// Persistent Timeout < 0 stays open indefinitely.
	var stickyClosed int
	queue = append(queue, ui.Toast{
		ID: "sticky", Title: "Sticky Upload", Timeout: -1, OnClose: func() { stickyClosed++ },
	})
	tt.Frame()
	tt.Advance(15 * time.Second)
	if !tt.HasText("Sticky Upload") || stickyClosed != 0 {
		t.Fatalf("Timeout < 0 persistent toast expired unexpectedly: has=%v closed=%d", tt.HasText("Sticky Upload"), stickyClosed)
	}

	// Focus-within pauses countdown while window has focus, then background/unfocused window runs timer down!
	var bgClosed int
	queue = append(queue, ui.Toast{
		ID: "bg-timed", Title: "Background Timed", Timeout: 2 * time.Second, Action: "KeepFocus", OnClose: func() { bgClosed++ },
	})
	tt.Frame()
	if !tt.HasText("Background Timed") {
		t.Fatal("Background Timed did not appear")
	}
	for range 12 {
		if tt.Focused("KeepFocus") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("KeepFocus") {
		t.Fatal("could not Tab into toast ActionButton")
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Background Timed") || bgClosed != 0 {
		t.Fatalf("focus-within pause failed on Background Timed: has=%v closed=%d", tt.HasText("Background Timed"), bgClosed)
	}
	// Moving focus out of toast resumes countdown; hiding/backgrounding window continues running timer down!
	tt.ClickAt(center(edInfo.Bounds))
	tt.Advance(1 * time.Second)
	if !tt.HasText("Background Timed") || bgClosed != 0 {
		t.Fatalf("Background Timed expired too early at 1s: has=%v closed=%d", tt.HasText("Background Timed"), bgClosed)
	}
	tt.SetWindowHidden(true)
	tt.Advance(1500 * time.Millisecond)
	tt.SetWindowHidden(false)
	tt.Frame()
	if tt.HasText("Background Timed") || bgClosed != 1 {
		t.Fatalf("background/hidden toast did not expire in background: has=%v closed=%d", tt.HasText("Background Timed"), bgClosed)
	}

	// Modal AlertDialog coexistence + non-focus-stealing.
	modalOpen = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Confirm Action"); !ok {
		t.Fatal("AlertDialog did not open")
	}
	queue = append(queue, ui.Toast{ID: "while-modal", Title: "Modal Background Toast", Timeout: 3 * time.Second})
	tt.Frame()
	if !tt.HasText("Modal Background Toast") {
		t.Fatal("ToastStack did not render while AlertDialog was open")
	}
	// Modal remains dismissible via Escape cleanly (ToastStack did not steal focus).
	tt.Key(0, ui.KeyEscape)
	if modalOpen {
		t.Fatal("Escape did not dismiss AlertDialog cleanly with active ToastStack")
	}
	_ = cClose
}

func TestToastStackCornersRTLReduceMotionExitAndPostSnackbar(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)

	var cornerPtr *ui.Anchor
	var sbState SnackbarState
	var sbPost []SnackbarOptions
	var sbHostCount int

	topLeftInit := ui.AnchorTopLeft
	_ = topLeftInit
	tt := ui.NewTester(func(c *ui.Context) {
		for _, msg := range sbPost {
			PostSnackbar(c, msg)
		}
		sbPost = nil

		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Background(ui.RGB(255, 255, 255)).Children(func() {
				Text(c, "Workspace", tokens.BodyMedium)
			})
			SnackbarHost(c.Key("legacy-sb"), &sbState)
			ToastStack(c.Key("toast-stack"), ToastStackOptions{
				Corner:   cornerPtr,
				MaxWidth: 320,
			})
		}).Fill()
	}, 800, 480)
	tt.Advance(50 * time.Millisecond)

	// Verify PostSnackbar maps SnackbarOptions (including Duration <= 0 -> 4s, ShowClose, DoubleLine, Action)
	// onto ToastStack while leaving legacy SnackbarHost completely unaffected.
	var sbUndo int
	sbPost = append(sbPost, SnackbarOptions{
		Message:     "File archived",
		ActionLabel: "Restore",
		OnAction:    func() { sbUndo++ },
		ShowClose:   true,
		DoubleLine:  true,
		Duration:    0,
	})
	sbState.Show(SnackbarOptions{Message: "Legacy Queued", ActionLabel: "Ok", OnAction: func() { sbHostCount++ }})
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("File archived") || !tt.HasText("Legacy Queued") {
		t.Fatal("PostSnackbar and SnackbarHost failed to coexist cleanly")
	}
	rArchived, ok := tt.Find("File archived")
	if !ok {
		t.Fatal("PostSnackbar toast rect missing")
	}
	// Default Corner == nil (AnchorBottomEnd): in LTR, sits in bottom-right quadrant.
	if rArchived.X < 400 || rArchived.Y < 240 {
		t.Fatalf("default Corner LTR rect = %+v, want bottom-right quadrant", rArchived)
	}
	// RTL mirrors logical AnchorBottomEnd to bottom-left quadrant!
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	rArchivedRTL, _ := tt.Find("File archived")
	if rArchivedRTL.X > 400 || rArchivedRTL.Y < 240 {
		t.Fatalf("default Corner RTL rect = %+v, want bottom-left quadrant", rArchivedRTL)
	}

	// Explicit physical ui.AnchorTopLeft stays physically top-left even under RTL!
	topLeft := ui.AnchorTopLeft
	cornerPtr = &topLeft
	tt.Frame()
	rTopLeftRTL, _ := tt.Find("File archived")
	if rTopLeftRTL.X > 400 || rTopLeftRTL.Y > 240 {
		t.Fatalf("explicit AnchorTopLeft under RTL moved from physical top-left: %+v", rTopLeftRTL)
	}
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	rTopLeftLTR, _ := tt.Find("File archived")
	if rTopLeftLTR.X > 400 || rTopLeftLTR.Y > 240 {
		t.Fatalf("explicit AnchorTopLeft under LTR invalid: %+v", rTopLeftLTR)
	}

	// Default duration 4s from PostSnackbar expires at 4s (still present at 3.8s, exits cleanly at 4s) and plays monotonic 130ms Curve I exit transition!
	tt.Advance(3500 * time.Millisecond)
	if !tt.HasText("File archived") {
		t.Fatal("PostSnackbar default 4s toast vanished before 4s")
	}
	bg := ui.RGB(255, 255, 255)
	toastBg := th.Colors.InverseSurface
	// Sample the solid panel padding above the title, away from text and
	// rounded edges as the exiting panel translates and scales.
	sampleX, sampleY := 16+120, 16+5
	tt.Click("Restore")
	if sbUndo != 1 || sbHostCount != 0 {
		t.Fatalf("PostSnackbar action misfired: sbUndo=%d sbHostCount=%d", sbUndo, sbHostCount)
	}
	prevA := 1.0
	sampleKeyframesExact(tt, 130*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, frame *image.RGBA) {
		pixel := frame.RGBAAt(sampleX, sampleY)
		wantA := 1 - cubicBezierY(0.40, 0, 1, 1, frac)
		assertCompositedAlphaNear(t, absT.String(), pixel, toastBg, bg, wantA, 2)
		gotA := invertCompositedAlpha(pixel, toastBg, bg)
		if gotA > prevA+0.05 {
			t.Fatalf("last toast exit bounced at %v: prev=%.3f got=%.3f", absT, prevA, gotA)
		}
		prevA = gotA
	})
	tt.Advance(40 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("last toast exit left pending frames after settling")
	}

	// ReduceMotion suppresses toast enter/exit frames cleanly.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	sbPost = append(sbPost, SnackbarOptions{Message: "Static toast", Duration: 4 * time.Second})
	tt.Frame()
	// Close manually with Close button or Advance past 4s: exit under ReduceMotion should settle with 0 frames.
	tt.Advance(4100 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ReduceMotion toast lifecycle left pending frames")
	}
}
