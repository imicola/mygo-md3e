package md3e_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

type dropTaskPayload struct {
	ID       int
	Title    string
	Accepted bool
}

func TestDropZoneTypedDragCanAcceptEscapeAndMismatch(t *testing.T) {
	th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{
		Density: tokens.DensityDesktop,
	})
	var payload any = dropTaskPayload{ID: 7, Title: "Deploy build", Accepted: true}
	var drops []dropTaskPayload
	var activeSeen bool

	tt := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
				dragChip := ui.Box(c).
					Size(140, 36).
					Label("Drag source").
					Drag(payload)
				dragChip.Children(func() {
					ui.Text(c, "Drag source")
				})

				md3e.DropZone(c, func(active bool) {
					if active {
						activeSeen = true
						ui.Text(c, "Release to queue")
					} else {
						ui.Text(c, "Drop task here")
					}
				}, md3e.DropZoneOptions[dropTaskPayload]{
					Label: "Task Queue",
					CanAccept: func(v dropTaskPayload) bool {
						return v.Accepted
					},
					OnDrop: func(v dropTaskPayload) {
						drops = append(drops, v)
					},
				}).Size(240, 96)
			})
		})
	}, 480, 320)

	reg, ok := tt.AccessByRole(ui.RoleRegion, "Task Queue")
	if !ok {
		t.Fatal("expected RoleRegion 'Task Queue'")
	}
	target := reg.Bounds
	tx, ty := target.X+target.W/2, target.Y+target.H/2
	sx, sy := float32(70), float32(34)

	// 1. Successful typed drop.
	tt.Press(sx, sy)
	tt.Move(sx+8, sy) // Exceed 4 DIP drag threshold.
	tt.Move(tx, ty)
	if _, found := tt.Find("Release to queue"); !activeSeen || !found {
		t.Fatal("expected DropZone active=true while dragging accepted payload")
	}
	tt.Release(tx, ty)
	if len(drops) != 1 || drops[0].ID != 7 {
		t.Fatalf("expected accepted payload {ID:7}, got %+v", drops)
	}
	tt.Advance(250 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("expected DropZone ramp to settle after drop")
	}

	// 2. Escape cancels active drag without invoking OnDrop.
	activeSeen = false
	tt.Press(sx, sy)
	tt.Move(sx+8, sy)
	tt.Move(tx, ty)
	if !activeSeen {
		t.Fatal("expected DropZone active before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(tx, ty)
	if len(drops) != 1 {
		t.Fatalf("Escape cancel must not trigger OnDrop, got %+v", drops)
	}

	// 3. CanAccept rejects payload.
	activeSeen = false
	payload = dropTaskPayload{ID: 8, Title: "Blocked", Accepted: false}
	tt.Press(sx, sy)
	tt.Move(sx+8, sy)
	tt.Move(tx, ty)
	if activeSeen {
		t.Fatal("expected CanAccept=false payload not to activate DropZone")
	}
	tt.Release(tx, ty)
	if len(drops) != 1 {
		t.Fatalf("rejected payload must not trigger OnDrop, got %+v", drops)
	}

	// 4. Mismatched payload type is ignored.
	activeSeen = false
	payload = "untyped-string-payload"
	tt.Press(sx, sy)
	tt.Move(sx+8, sy)
	tt.Move(tx, ty)
	if activeSeen {
		t.Fatal("expected mismatched payload type not to activate DropZone")
	}
	tt.Release(tx, ty)
	if len(drops) != 1 {
		t.Fatalf("mismatched payload type must not trigger OnDrop, got %+v", drops)
	}
}

func TestFileDropZoneExtensionsDisabledReduceMotionAndGhostExit(t *testing.T) {
	th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{
		Density: tokens.DensityDesktop,
	})
	var delivered [][]string
	disabled := false
	showZone := true

	tt := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Children(func() {
				if showZone {
					md3e.FileDropZone(c.Key("zone-tx"), nil, md3e.FileDropZoneOptions{
						Label:      "Markdown Drop",
						Hint:       "Drop Markdown or PNG files",
						Extensions: []string{".md", "png"},
						Disabled:   disabled,
						OnDropFiles: func(files []string) {
							delivered = append(delivered, files)
						},
					}).Size(300, 140).Transition(ui.ElementTransition{
						Duration: 180 * time.Millisecond,
						Exit:     &ui.Motion{Opacity: 0},
					})
				}
			})
		})
	}, 420, 260)

	reg, ok := tt.AccessByRole(ui.RoleRegion, "Markdown Drop")
	if !ok {
		t.Fatal("expected RoleRegion 'Markdown Drop'")
	}
	cx, cy := reg.Bounds.X+reg.Bounds.W/2, reg.Bounds.Y+reg.Bounds.H/2

	// 1. DragFiles highlights with pure DrawOver ramp; DragFilesOut settles back.
	if !tt.DragFiles(cx, cy) {
		t.Fatal("expected tt.DragFiles to target FileDropZone")
	}
	tt.Advance(60 * time.Millisecond)
	tt.DragFilesOut()
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("expected FileDropZone DrawOver leave ramp to converge")
	}

	// 2. Extension filtering (case-insensitive) + ignore non-matching files.
	tt.DropFiles(cx, cy, "/tmp/notes.MD", "/tmp/ignore.txt", "/tmp/shot.png")
	if len(delivered) != 1 || len(delivered[0]) != 2 ||
		delivered[0][0] != "/tmp/notes.MD" || delivered[0][1] != "/tmp/shot.png" {
		t.Fatalf("unexpected filtered dropped files: %+v", delivered)
	}
	tt.DropFiles(cx, cy, "/tmp/archive.zip")
	if len(delivered) != 1 {
		t.Fatalf("non-matching file drop must not call OnDropFiles, got %+v", delivered)
	}

	// 3. ReduceMotion produces zero pending animation frames on drag hover/exit.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.DragFiles(cx, cy)
	if tt.FramePending() {
		t.Fatal("ReduceMotion FileDropZone drag-over should not schedule animation frames")
	}
	tt.DragFilesOut()
	if tt.FramePending() {
		t.Fatal("ReduceMotion FileDropZone drag-out should not schedule animation frames")
	}
	tt.SetPreferences(ui.Preferences{})

	// 4. Disabled FileDropZone exposes AccessDisabled and blocks drops.
	disabled = true
	tt.Frame()
	reg, ok = tt.AccessByRole(ui.RoleRegion, "Markdown Drop")
	if !ok || !reg.Disabled {
		t.Fatalf("expected Disabled=true on disabled FileDropZone, got ok=%v %+v", ok, reg)
	}
	tt.DropFiles(cx, cy, "/tmp/should-ignore.md")
	if len(delivered) != 1 {
		t.Fatalf("disabled FileDropZone must ignore DropFiles, got %+v", delivered)
	}

	// 5. Ghost draw safety during ElementTransition exit.
	disabled = false
	tt.Frame()
	tt.DragFiles(cx, cy)
	showZone = false
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Advance(400 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("exited FileDropZone under ElementTransition should settle cleanly")
	}
}

func TestPaintDropInsertionLineAndRTL(t *testing.T) {
	th := md3e.ThemeFromSeed(md3e.DefaultSeedColor)
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	tt := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, th, func() {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, th.Colors.Surface, 0)
				// Horizontal insertion line.
				md3e.PaintDropInsertionLine(p, ui.Rect{X: 20, Y: 40, W: 100, H: 4}, th, false)
				// Vertical insertion line.
				md3e.PaintDropInsertionLine(p, ui.Rect{X: 160, Y: 20, W: 4, H: 80}, th, true)
				// Non-finite / zero-size defensive guards.
				md3e.PaintDropInsertionLine(p, ui.Rect{X: nan, Y: 10, W: 50, H: 4}, th, false)
				md3e.PaintDropInsertionLine(p, ui.Rect{X: 10, Y: inf, W: 50, H: 4}, th, true)
				md3e.PaintDropInsertionLine(p, ui.Rect{X: 10, Y: 10, W: 0, H: 4}, th, false)
				md3e.PaintDropInsertionLine(nil, r, th, false)
			})
		})
	}, 240, 140)

	img := tt.Image()
	surfCol := img.RGBAAt(10, 10)
	// Center of horizontal 2 DIP line at (70, 42) and cap at (21, 42).
	midCol := img.RGBAAt(70, 42)
	capCol := img.RGBAAt(21, 42)
	if midCol == surfCol || capCol == surfCol {
		t.Fatalf("expected horizontal insertion line pixels != surface; mid=%v cap=%v surf=%v", midCol, capCol, surfCol)
	}

	// Vertical line midpoint (162, 60) and top cap (162, 21).
	vMid := img.RGBAAt(162, 60)
	vCap := img.RGBAAt(162, 21)
	if vMid == surfCol || vCap == surfCol {
		t.Fatalf("expected vertical insertion line pixels != surface; mid=%v cap=%v surf=%v", vMid, vCap, surfCol)
	}

	// Verify DropZone default content lays out cleanly in RTL without pending frames.
	rtlTester := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(12).Children(func() {
				md3e.DropZone(c, nil, md3e.DropZoneOptions[dropTaskPayload]{
					Label: "RTL Zone",
				}).Fill()
			})
		})
	}, 300, 160)
	rtlTester.SetDirection(ui.RightToLeft)
	rtlTester.Advance(50 * time.Millisecond)
	if rtlTester.FramePending() {
		t.Fatal("idle RTL DropZone should have no pending animation frames")
	}
}
