package md3e

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/motion"
)

// Canonical MD3E Phase 3 choreography curves (docs/md3e-spec.md §12.3–12.4).
var (
	keyframeQuarterFracs = []float64{0, 0.25, 0.5, 0.75, 1.0}
	keyframeCurveO       = ui.CubicBezier(0.20, 0, 0, 1)
	keyframeCurveI       = ui.CubicBezier(0.40, 0, 1, 1)
	keyframeCurveS       = ui.CubicBezier(0.20, 0, 0.20, 1)
)

// sampleKeyframes steps tt across absolute timestamps frac*duration by
// advancing only the delta between consecutive sample points, avoiding the
// classic bug of advancing by cumulative duration on every step.
func sampleKeyframes(tt *ui.Tester, duration time.Duration, fracs []float64, fn func(absT time.Duration, frac float64, img *image.RGBA)) {
	var prev time.Duration
	for _, f := range fracs {
		absT := time.Duration(math.Round(float64(duration) * f))
		if delta := absT - prev; delta > 0 {
			tt.Advance(delta)
			prev = absT
		}
		fn(absT, f, tt.Image())
	}
}

// sampleKeyframesExact advances tt to each exact absT = frac*duration and
// renders a frame at that exact clock instant (eliminating 60Hz 16.67ms frame
// quantization when duration/4 is not a multiple of 16.67ms, such as 160ms/4=40ms).
func sampleKeyframesExact(tt *ui.Tester, duration time.Duration, fracs []float64, fn func(absT time.Duration, frac float64, img *image.RGBA)) {
	var prev time.Duration
	for _, f := range fracs {
		absT := time.Duration(math.Round(float64(duration) * f))
		if delta := absT - prev; delta > 0 {
			tt.Advance(delta)
			tt.Frame()
			prev = absT
		}
		fn(absT, f, tt.Image())
	}
}

// invertCompositedAlpha solves got = alpha*fg + (1-alpha)*bg using the RGB
// channel with the widest contrast delta between fg and bg.
func invertCompositedAlpha(got color.RGBA, fg, bg ui.Color) float64 {
	deltas := [3]float64{
		float64(fg.R) - float64(bg.R),
		float64(fg.G) - float64(bg.G),
		float64(fg.B) - float64(bg.B),
	}
	vals := [3]float64{
		float64(got.R) - float64(bg.R),
		float64(got.G) - float64(bg.G),
		float64(got.B) - float64(bg.B),
	}
	best := 0
	for i := 1; i < 3; i++ {
		if math.Abs(deltas[i]) > math.Abs(deltas[best]) {
			best = i
		}
	}
	if math.Abs(deltas[best]) < 1 {
		return 0
	}
	return vals[best] / deltas[best]
}

// assertCompositedAlphaNear verifies that pixel got matches alpha*fg + (1-alpha)*bg
// within tol8Bit (typically 2 8-bit code values per docs/md3e-spec.md §12.4).
func assertCompositedAlphaNear(t *testing.T, label string, got color.RGBA, fg, bg ui.Color, wantAlpha float64, tol8Bit int) {
	t.Helper()
	wantR := float64(bg.R) + wantAlpha*(float64(fg.R)-float64(bg.R))
	wantG := float64(bg.G) + wantAlpha*(float64(fg.G)-float64(bg.G))
	wantB := float64(bg.B) + wantAlpha*(float64(fg.B)-float64(bg.B))
	dr := math.Abs(float64(got.R) - wantR)
	dg := math.Abs(float64(got.G) - wantG)
	db := math.Abs(float64(got.B) - wantB)
	if dr > float64(tol8Bit) || dg > float64(tol8Bit) || db > float64(tol8Bit) {
		gotAlpha := invertCompositedAlpha(got, fg, bg)
		t.Fatalf("%s: got RGBA(%d,%d,%d) (alpha≈%.3f), want alpha=%.3f RGBA(%.0f,%.0f,%.0f) ±%d",
			label, got.R, got.G, got.B, gotAlpha, wantAlpha, wantR, wantG, wantB, tol8Bit)
	}
}

func keyframeAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// scanPanelBounds returns the tight pixel bounding box of all pixels in img
// differing from bg by more than tol in any RGB channel.
func scanPanelBounds(img *image.RGBA, bg ui.Color, tol int) (ui.Rect, bool) {
	b := img.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px := img.RGBAAt(x, y)
			if keyframeAbsInt(int(px.R)-int(bg.R)) > tol ||
				keyframeAbsInt(int(px.G)-int(bg.G)) > tol ||
				keyframeAbsInt(int(px.B)-int(bg.B)) > tol {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX || maxY < minY {
		return ui.Rect{}, false
	}
	return ui.Rect{
		X: float32(minX),
		Y: float32(minY),
		W: float32(maxX - minX + 1),
		H: float32(maxY - minY + 1),
	}, true
}

func assertBoundsNear(t *testing.T, label string, got, want ui.Rect, tolPx float32) {
	t.Helper()
	if absF32(got.X-want.X) > tolPx || absF32(got.Y-want.Y) > tolPx ||
		absF32(got.W-want.W) > tolPx || absF32(got.H-want.H) > tolPx {
		t.Fatalf("%s: bounds %+v differ from want %+v by more than %.1fpx", label, got, want, tolPx)
	}
}

// cubicBezierY solves B_x(u) = t on [0,1] via Newton/bisection and returns B_y(u).
func cubicBezierY(x1, y1, x2, y2, t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	eval := func(a, b, u float64) float64 {
		inv := 1 - u
		return 3*inv*inv*u*a + 3*inv*u*u*b + u*u*u
	}
	lo, hi := 0.0, 1.0
	u := t
	for range 40 {
		x := eval(x1, x2, u)
		if math.Abs(x-t) < 1e-9 {
			break
		}
		if x < t {
			lo = u
		} else {
			hi = u
		}
		u = (lo + hi) * 0.5
	}
	return eval(y1, y2, u)
}

// assertPureHoverZeroRebuilds verifies that hovering onto target and leaving to
// leave produces zero tree rebuilds during the hover/leave paint animations and
// leaves zero pending frames once settled.
func assertPureHoverZeroRebuilds(t *testing.T, tt *ui.Tester, builds *int, target, leave ui.Point, settle time.Duration) {
	t.Helper()
	tt.Move(leave.X, leave.Y)
	tt.Advance(settle)
	beforeEnter := *builds

	tt.Move(target.X, target.Y)
	afterEnterMove := *builds
	if afterEnterMove > beforeEnter+1 {
		t.Fatalf("hover enter caused %d builds on pointer move (want <= 1)", afterEnterMove-beforeEnter)
	}
	tt.Advance(settle)
	if *builds != afterEnterMove {
		t.Fatalf("hover enter paint ramp caused %d tree rebuilds during Advance, want 0", *builds-afterEnterMove)
	}
	if tt.FramePending() {
		t.Fatal("hover enter did not settle to FramePending() == false")
	}

	tt.Move(leave.X, leave.Y)
	afterLeaveMove := *builds
	if afterLeaveMove > afterEnterMove+1 {
		t.Fatalf("hover leave caused %d builds on pointer move (want <= 1)", afterLeaveMove-afterEnterMove)
	}
	tt.Advance(settle)
	if *builds != afterLeaveMove {
		t.Fatalf("hover leave paint ramp caused %d tree rebuilds during Advance, want 0", *builds-afterLeaveMove)
	}
	if tt.FramePending() {
		t.Fatal("hover leave did not settle to FramePending() == false")
	}
}

// assertReduceMotionZeroFrames asserts immediate zero pending frames and checks
// an extra advance window to rule out lingering timers.
func assertReduceMotionZeroFrames(t *testing.T, tt *ui.Tester, extra time.Duration) {
	t.Helper()
	if tt.FramePending() {
		t.Fatal("ReduceMotion left FramePending() == true immediately")
	}
	if extra > 0 {
		tt.Advance(extra)
		if tt.FramePending() {
			t.Fatalf("ReduceMotion resurrected pending frames within %v", extra)
		}
	}
}

func TestKeyframeBezierQuarterPointsAndSolidPanelTransition(t *testing.T) {
	// 1. Verify exact mathematical quarter points from docs/md3e-spec.md §12.4.
	curves := []struct {
		name           string
		x1, y1, x2, y2 float64
		easing         ui.Easing
		wantQuarters   [3]float64
	}{
		{"O", 0.20, 0, 0, 1, keyframeCurveO, [3]float64{0.607, 0.878, 0.975}},
		{"I", 0.40, 0, 1, 1, keyframeCurveI, [3]float64{0.099, 0.325, 0.630}},
		{"S", 0.20, 0, 0.20, 1, keyframeCurveS, [3]float64{0.448, 0.814, 0.962}},
	}

	bg := ui.RGB(240, 240, 240)
	fg := ui.RGB(20, 60, 200)
	const dur = 200 * time.Millisecond

	for _, tc := range curves {
		t.Run(tc.name, func(t *testing.T) {
			for qi, frac := range []float64{0.25, 0.50, 0.75} {
				gotY := cubicBezierY(tc.x1, tc.y1, tc.x2, tc.y2, frac)
				if math.Abs(gotY-tc.wantQuarters[qi]) > 0.003 {
					t.Fatalf("curve %s at %.2f = %.4f, want %.3f", tc.name, frac, gotY, tc.wantQuarters[qi])
				}
			}

			// 2. Drive a text-free solid panel with ui.ElementTransition and sample
			// at t = 0, D/4, D/2, 3D/4, D verifying composited alpha and bounds.
			shown := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Size(200, 160).Background(bg).Children(func() {
					if shown {
						ui.Box(c.Key("solid-panel")).
							Absolute().Left(40).Top(40).Size(120, 80).
							Background(fg).
							Transition(ui.ElementTransition{
								Duration: dur,
								Ease:     tc.easing,
								Enter:    &ui.Motion{Opacity: 0},
								Exit:     &ui.Motion{Opacity: 0},
							})
					}
				})
			}, 200, 160)
			tt.Frame()

			shown = true
			tt.Frame()
			sampleKeyframes(tt, dur, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
				wantA := cubicBezierY(tc.x1, tc.y1, tc.x2, tc.y2, frac)
				centerPx := img.RGBAAt(100, 80)
				assertCompositedAlphaNear(t, tc.name+" enter "+absT.String(), centerPx, fg, bg, wantA, 2)
				if frac >= 0.25 {
					bounds, ok := scanPanelBounds(img, bg, 3)
					if !ok {
						t.Fatalf("%s enter %v: solid panel bounds not detected", tc.name, absT)
					}
					assertBoundsNear(t, tc.name+" enter bounds", bounds, ui.Rect{X: 40, Y: 40, W: 120, H: 80}, 1)
				}
			})
			tt.Advance(20 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s enter did not settle after t=D", tc.name)
			}

			// Exit transition: alpha decays as 1 - curve(frac).
			shown = false
			tt.Frame()
			sampleKeyframes(tt, dur, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
				wantA := 1 - cubicBezierY(tc.x1, tc.y1, tc.x2, tc.y2, frac)
				centerPx := img.RGBAAt(100, 80)
				assertCompositedAlphaNear(t, tc.name+" exit "+absT.String(), centerPx, fg, bg, wantA, 2)
			})
			tt.Advance(50 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s exit left pending frames after settle", tc.name)
			}
		})
	}
}

func TestKeyframeSpringOvershootBounds(t *testing.T) {
	cases := []struct {
		name         string
		tok          motion.Token
		maxOvershoot float64 // fraction above 1.0 (e.g. 0.0152 for zeta=0.8, 0.0948 for zeta=0.6)
		minOvershoot float64 // underdamped spatial springs visibly overshoot slightly
	}{
		{"ExpressiveFastSpatial_z0.6", motion.FastSpatial, 0.11, 0.05},
		{"ExpressiveDefaultSpatial_z0.8", motion.DefaultSpatial, 0.025, 0.005},
		{"ExpressiveFastEffects_z1.0", motion.FastEffects, 0.001, 0},
	}

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Motion: motion.Expressive})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := motion.SpecOf(motion.Expressive, tc.tok)
			anim := th.Animation(tc.tok)
			target := float32(0)
			curVal := float32(0)

			tt := ui.NewTester(func(c *ui.Context) {
				el := ui.Box(c.Key("spring-box")).Size(20, 20)
				curVal = animateValue(el, animChan0, target, anim, false)
			}, 40, 40)
			tt.Frame()

			target = 1
			tt.Frame()
			peak := float64(curVal)
			window := spec.SettleTime() + 100*time.Millisecond
			for elapsed := time.Duration(0); elapsed < window; elapsed += 8 * time.Millisecond {
				tt.Advance(8 * time.Millisecond)
				if float64(curVal) > peak {
					peak = float64(curVal)
				}
			}
			overshoot := peak - 1.0
			if overshoot > tc.maxOvershoot {
				t.Fatalf("%s peak=%.4f overshoot=%.4f exceeds upper bound %.4f", tc.name, peak, overshoot, tc.maxOvershoot)
			}
			if overshoot < tc.minOvershoot {
				t.Fatalf("%s peak=%.4f overshoot=%.4f below expected spatial bounce %.4f", tc.name, peak, overshoot, tc.minOvershoot)
			}
			if absF32(curVal-1) > 0.01 {
				t.Fatalf("%s did not converge to 1.0 (got %.4f)", tc.name, curVal)
			}
			if tt.FramePending() {
				t.Fatalf("%s left FramePending() == true after settle window %v", tc.name, window)
			}
		})
	}
}

func TestKeyframePureHoverZeroRebuildsAndReduceMotionContract(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ThemeScope(c, th, func() {
			ui.Column(c).Size(320, 140).Background(canvasRGB).Padding(24).Gap(12).Children(func() {
				Button(c.Key("hover-btn"), "Hover Me")
			})
		})
	}, 320, 140)
	tt.Advance(300 * time.Millisecond)

	btn := buttonInfo(t, tt, ui.RoleButton, "Hover Me")
	bx, by := center(btn.Bounds)
	assertPureHoverZeroRebuilds(t, tt, &builds, ui.Point{X: bx, Y: by}, ui.Point{X: 2, Y: 2}, 400*time.Millisecond)

	// System-level ReduceMotion: hover enter/leave converges with zero pending frames.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Move(bx, by)
	assertReduceMotionZeroFrames(t, tt, 200*time.Millisecond)
	tt.Move(2, 2)
	assertReduceMotionZeroFrames(t, tt, 200*time.Millisecond)
}

// TestKeyframeRouterMidTransitionCancelBoundary documents and verifies upstream
// ui.Router behavior when switching Transition to TransitionNone and toggling
// DisableAnimations during a route change (phase3-architecture-review.md §4.1).
func TestKeyframeRouterMidTransitionCancelBoundary(t *testing.T) {
	rtr := ui.NewRouter("/a")
	rtr.Transition = ui.TransitionFade
	instant := false

	tt := ui.NewTester(func(c *ui.Context) {
		if instant {
			c.DisableAnimations()
		}
		rtr.View(c, func(r *ui.Route) {
			switch {
			case r.Match("/a"):
				ui.Box(c).Fill().Background(ui.RGB(200, 40, 40)).Children(func() { ui.Text(c, "Page A") })
			case r.Match("/b"):
				ui.Box(c).Fill().Background(ui.RGB(40, 200, 40)).Children(func() { ui.Text(c, "Page B") })
			default:
				ui.Box(c).Fill().Background(ui.RGB(40, 40, 200)).Children(func() { ui.Text(c, "Page C") })
			}
		}).Fill()
	}, 240, 160)
	tt.Frame()

	// Normal TransitionFade starts animating on Push("/b").
	rtr.Push("/b")
	tt.Frame()
	tt.Advance(40 * time.Millisecond)

	// Setting TransitionNone prevents new transitions from starting animations.
	rtr.Transition = ui.TransitionNone
	instant = true
	rtr.Push("/c")
	tt.Frame()
	if !tt.HasText("Page C") {
		t.Fatal("Router did not reach Page C under TransitionNone + DisableAnimations")
	}
	// Advance past any prior fade window and verify zero lingering frames.
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Router left pending frames after TransitionNone settle")
	}
}

func TestKeyframeChoreographyCurvesAndPaintRamp(t *testing.T) {
	// 1. Pure zero-init Bezier helpers match reference cubicBezierY and sanitize non-finite inputs.
	curves := []struct {
		name           string
		fn             ui.Easing
		x1, y1, x2, y2 float64
	}{
		{"O", easeCurveO, 0.20, 0, 0, 1},
		{"I", easeCurveI, 0.40, 0, 1, 1},
		{"S", easeCurveS, 0.20, 0, 0.20, 1},
	}
	for _, tc := range curves {
		for _, f := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
			got := float64(tc.fn(float32(f)))
			want := cubicBezierY(tc.x1, tc.y1, tc.x2, tc.y2, f)
			if math.Abs(got-want) > 1e-4 {
				t.Fatalf("easeCurve%s(%.2f) = %.6f, want %.6f", tc.name, f, got, want)
			}
		}
		if tc.fn(float32(math.NaN())) != 0 || tc.fn(float32(math.Inf(-1))) != 0 || tc.fn(float32(math.Inf(1))) != 1 {
			t.Fatalf("easeCurve%s failed non-finite sanitization", tc.name)
		}
	}

	// 2. paintRamp enter 140ms O, leave 180ms O, and proportional mid-flight reversal.
	var r paintRamp
	t0 := time.Unix(1000, 0)
	v0, rem0 := r.sample(t0, 0.08, false)
	if v0 != 0 || rem0 != 140*time.Millisecond {
		t.Fatalf("ramp start = (%.4f, %v), want (0, 140ms)", v0, rem0)
	}
	for _, f := range []float64{0.25, 0.5, 0.75, 1.0} {
		at := t0.Add(time.Duration(math.Round(float64(140*time.Millisecond) * f)))
		v, rem := r.sample(at, 0.08, false)
		want := 0.08 * cubicBezierY(0.20, 0, 0, 1, f)
		if math.Abs(float64(v)-want) > 1e-4 {
			t.Fatalf("ramp enter f=%.2f got %.5f, want %.5f", f, v, want)
		}
		if f == 1.0 && rem != 0 {
			t.Fatalf("ramp enter at D still has rem=%v", rem)
		}
	}
	// Leave from 0.08 -> 0 over 180ms O.
	tLeave := t0.Add(200 * time.Millisecond)
	vL0, remL0 := r.sample(tLeave, 0, false)
	if math.Abs(float64(vL0)-0.08) > 1e-5 || remL0 != 180*time.Millisecond {
		t.Fatalf("ramp leave start = (%.4f, %v), want (0.08, 180ms)", vL0, remL0)
	}
	for _, f := range []float64{0.25, 0.5, 0.75, 1.0} {
		at := tLeave.Add(time.Duration(math.Round(float64(180*time.Millisecond) * f)))
		v, rem := r.sample(at, 0, false)
		want := 0.08 * (1 - cubicBezierY(0.20, 0, 0, 1, f))
		if math.Abs(float64(v)-want) > 1e-4 {
			t.Fatalf("ramp leave f=%.2f got %.5f, want %.5f", f, v, want)
		}
		if f == 1.0 && rem != 0 {
			t.Fatalf("ramp leave at D still has rem=%v", rem)
		}
	}
	// Mid-flight reversal at 35ms (cur ≈ 0.0486) back to 0: no jump and proportional duration (~109ms).
	tRevStart := t0.Add(500 * time.Millisecond)
	_, _ = r.sample(tRevStart, 0.08, false)
	midVal, _ := r.sample(tRevStart.Add(35*time.Millisecond), 0.08, false)
	revVal, revRem := r.sample(tRevStart.Add(35*time.Millisecond), 0, false)
	if math.Abs(float64(revVal-midVal)) > 1e-5 {
		t.Fatalf("mid-flight reversal jumped from %.5f to %.5f", midVal, revVal)
	}
	if revRem < 95*time.Millisecond || revRem > 120*time.Millisecond {
		t.Fatalf("mid-flight reversal scaled duration = %v, want ~109ms", revRem)
	}
	endVal, endRem := r.sample(tRevStart.Add(35*time.Millisecond+revRem), 0, false)
	if endVal != 0 || endRem != 0 {
		t.Fatalf("mid-flight reversal did not settle at scaled end: val=%.5f rem=%v", endVal, endRem)
	}

	// 3. staggerDelay clamping.
	if staggerDelay(-1) != 0 || staggerDelay(0) != 0 || staggerDelay(3) != 60*time.Millisecond || staggerDelay(10) != 120*time.Millisecond {
		t.Fatalf("unexpected staggerDelay values: %v %v %v %v", staggerDelay(-1), staggerDelay(0), staggerDelay(3), staggerDelay(10))
	}
}

func TestKeyframeL1StateLayerRippleSweepAndMidReduceMotion(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)
	ink := ui.RGB(0, 0, 0)

	// 1. StateLayer 140ms O enter & 180ms O leave quarter-point pixel sampling + mid-reversal.
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ThemeScope(c, th, func() {
			ui.Box(c).Size(220, 120).Background(bg).Padding(20).Children(func() {
				s := Surface(c, SurfaceOptions{Color: bg}).Size(180, 80)
				AttachStateLayer(c, s, StateLayerOptions{Color: ink})
			})
		})
	}, 220, 120)
	tt.Frame()

	tt.Move(110, 60)
	enterBuilds := builds
	sampleKeyframes(tt, 140*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
		wantA := 0.08 * cubicBezierY(0.20, 0, 0, 1, frac)
		assertCompositedAlphaNear(t, "StateLayer enter "+absT.String(), img.RGBAAt(110, 60), ink, bg, wantA, 2)
	})
	if builds != enterBuilds {
		t.Fatalf("StateLayer enter caused %d rebuilds during Advance, want 0", builds-enterBuilds)
	}
	if tt.FramePending() {
		t.Fatal("StateLayer enter did not settle")
	}

	tt.Move(2, 2)
	leaveBuilds := builds
	sampleKeyframes(tt, 180*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
		wantA := 0.08 * (1 - cubicBezierY(0.20, 0, 0, 1, frac))
		assertCompositedAlphaNear(t, "StateLayer leave "+absT.String(), img.RGBAAt(110, 60), ink, bg, wantA, 2)
	})
	if builds != leaveBuilds {
		t.Fatalf("StateLayer leave caused %d rebuilds during Advance, want 0", builds-leaveBuilds)
	}
	if tt.FramePending() {
		t.Fatal("StateLayer leave did not settle")
	}

	// Mid-hover dynamic Preferences.ReduceMotion toggle: snaps immediately with zero lingering frames.
	tt.Move(110, 60)
	tt.Advance(35 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertCompositedAlphaNear(t, "StateLayer mid-toggle ReduceMotion", tt.Image().RGBAAt(110, 60), ink, bg, 0.08, 2)
	assertReduceMotionZeroFrames(t, tt, 250*time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Move(2, 2)
	tt.Advance(220 * time.Millisecond)

	// 2. Ripple 220ms O expand & 120ms I release fade quarter-point sampling.
	ripTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(220, 120).Background(bg).Padding(20).Children(func() {
				s := Surface(c, SurfaceOptions{Color: bg}).Size(180, 80)
				AttachRipple(c, s, StateLayerOptions{Color: ink})
			})
		})
	}, 220, 120)
	ripTT.Frame()
	// Move out of hover before pressing? Press moves pointer onto (40, 60), so hover is 0.08 too.
	// Hold for 240ms so both hover (140ms) and ripple expand (220ms) fully settle.
	ripTT.Press(40, 60)
	ripTT.Advance(240 * time.Millisecond)
	// Interior plateau pixel (110, 60) is within the radial gradient's 0..0.80 full-alpha band,
	// covered by both hover (0.08) and ripple (0.10).
	farHeldAlpha := invertCompositedAlpha(ripTT.Image().RGBAAt(110, 60), ink, bg)
	if farHeldAlpha < 0.16 {
		t.Fatalf("held ripple after 240ms did not cover interior plateau: alpha=%.3f", farHeldAlpha)
	}
	// Release in place (hover stays constant at 0.08 while ripple decays 0.10 -> 0 over 120ms I).
	ripTT.Release(40, 60)
	sampleKeyframes(ripTT, 120*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
		waveA := 0.10 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		// Porter-Duff source-over: 0.08 state layer then waveA ripple on white -> combined = 1 - (1-0.08)*(1-waveA).
		wantA := 1 - (1-0.08)*(1-waveA)
		assertCompositedAlphaNear(t, "Ripple release "+absT.String(), img.RGBAAt(110, 60), ink, bg, wantA, 2)
	})
	if ripTT.FramePending() {
		t.Fatal("Ripple release did not settle at t=120ms")
	}

	// 3. 20-button rapid pointer sweep: 0 view rebuilds during Advance, settles cleanly.
	sweepBuilds := 0
	sweepTT := ui.NewTester(func(c *ui.Context) {
		sweepBuilds++
		ThemeScope(c, th, func() {
			ui.Column(c).Size(240, 900).Background(canvasRGB).Padding(8).Gap(4).Children(func() {
				for i := range 20 {
					Button(c.Key(i), "Item")
				}
			})
		})
	}, 240, 900)
	sweepTT.Advance(200 * time.Millisecond)
	for i := range 20 {
		sweepTT.Move(80, float32(28+i*44))
		afterMove := sweepBuilds
		sweepTT.Advance(16 * time.Millisecond)
		if sweepBuilds != afterMove {
			t.Fatalf("button %d hover Advance triggered %d view rebuilds, want 0", i, sweepBuilds-afterMove)
		}
	}
	sweepTT.Move(2, 2)
	afterSweep := sweepBuilds
	sweepTT.Advance(250 * time.Millisecond)
	if sweepBuilds != afterSweep {
		t.Fatalf("post-sweep decay triggered %d rebuilds, want 0", sweepBuilds-afterSweep)
	}
	if sweepTT.FramePending() {
		t.Fatal("20-button sweep left FramePending() == true")
	}

	// 4. Offscreen scroll-out stops paint-layer ticks cleanly.
	offTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Scroll(c).Size(200, 100).Children(func() {
				ui.Column(c).Gap(8).Children(func() {
					Button(c.Key("top"), "TopBtn")
					ui.Box(c).Size(180, 400).Shrink(0)
				})
			})
		})
	}, 200, 100)
	offTT.Advance(100 * time.Millisecond)
	topBtn := buttonInfo(t, offTT, ui.RoleButton, "TopBtn")
	offTT.Move(center(topBtn.Bounds))
	offTT.Advance(24 * time.Millisecond)
	offTT.Scroll(100, 50, 0, -240)
	offTT.Advance(240 * time.Millisecond)
	if offTT.FramePending() {
		t.Fatal("offscreen hovered button left FramePending() == true")
	}
}

func TestKeyframeL2AnchoredOverlaysEnterExitFlipAndModalEscape(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)

	// Helper: count non-background pixels inside rect.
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

	// 1. PlainTooltip: 180ms O enter + 130ms I non-instant exit + Preferences.ReduceMotion zero frames.
	tipTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(260, 180).Background(bg).Children(func() {
				btn := Button(c.Key("tip-btn"), "Info")
				btn.Absolute().Left(80).Top(100)
				PlainTooltip(c, btn, "Tooltip help")
			})
		})
	}, 260, 180)
	tipTT.Advance(100 * time.Millisecond)
	tipBtn := buttonInfo(t, tipTT, ui.RoleButton, "Info")
	tipTT.Move(center(tipBtn.Bounds))
	tipTT.Advance(650 * time.Millisecond) // past 600ms tooltip delay
	tipTT.Advance(200 * time.Millisecond) // settle 180ms O enter
	tipRect, ok := tipTT.Find("Tooltip help")
	if !ok {
		t.Fatal("PlainTooltip did not open after hover delay")
	}
	if tipTT.FramePending() {
		t.Fatal("PlainTooltip enter did not settle")
	}
	// Dismiss with Escape: must run 130ms I exit (still visually drawn at t=40ms, gone by t=160ms).
	tipTT.Key(0, ui.KeyEscape)
	tipTT.Advance(40 * time.Millisecond)
	if inkInRect(tipTT.Image(), tipRect) == 0 {
		t.Fatal("PlainTooltip vanished at 0ms instead of running 130ms I exit transition")
	}
	tipTT.Advance(140 * time.Millisecond)
	if inkInRect(tipTT.Image(), tipRect) != 0 {
		t.Fatal("PlainTooltip ghost still visible after 130ms exit completed")
	}
	if tipTT.FramePending() {
		t.Fatal("PlainTooltip exit left FramePending() == true")
	}
	// System Preferences.ReduceMotion: instant open & close with 0 frames.
	tipTT.Move(2, 2)
	tipTT.Advance(250 * time.Millisecond)
	tipTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	tipTT.Move(center(tipBtn.Bounds))
	tipTT.Advance(650 * time.Millisecond)
	assertReduceMotionZeroFrames(t, tipTT, 200*time.Millisecond)
	tipTT.Key(0, ui.KeyEscape)
	assertReduceMotionZeroFrames(t, tipTT, 200*time.Millisecond)

	// 2. RichTooltip: 180ms O enter + 130ms I exit + ReduceMotion zero frames.
	richTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(320, 220).Background(bg).Children(func() {
				btn := Button(c.Key("rich-btn"), "Details")
				btn.Absolute().Left(40).Top(140)
				RichTooltip(c, btn, RichTooltipOptions{
					Title: "Rich Title",
					Body:  "Rich body text",
					Delay: -1,
				})
			})
		})
	}, 320, 220)
	richTT.Advance(100 * time.Millisecond)
	richBtn := buttonInfo(t, richTT, ui.RoleButton, "Details")
	richTT.Move(center(richBtn.Bounds))
	richTT.Advance(220 * time.Millisecond)
	richRect, ok := richTT.Find("Rich Title")
	if !ok {
		t.Fatal("RichTooltip did not open")
	}
	if richTT.FramePending() {
		t.Fatal("RichTooltip enter did not settle")
	}
	// Sample inside the tooltip body (excluding the bottom 8 DIP MarginY touching richBtn's top edge).
	richBody := ui.Rect{X: richRect.X + 4, Y: richRect.Y + 4, W: richRect.W - 8, H: max(richRect.H-14, 4)}
	richTT.Key(0, ui.KeyEscape)
	richTT.Advance(40 * time.Millisecond)
	if inkInRect(richTT.Image(), richBody) == 0 {
		t.Fatal("RichTooltip vanished instantly instead of playing 130ms I exit")
	}
	richTT.Advance(140 * time.Millisecond)
	if gotInk, pend, hasTxt := inkInRect(richTT.Image(), richBody), richTT.FramePending(), richTT.HasText("Rich Title"); gotInk != 0 || pend || hasTxt {
		t.Fatalf("RichTooltip did not finish 130ms I exit cleanly: ink=%d pending=%v hasText=%v", gotInk, pend, hasTxt)
	}
	// RichTooltip under Preferences.ReduceMotion: zero pending frames on open and close.
	richTT.Move(2, 2)
	richTT.Advance(220 * time.Millisecond)
	richTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	richTT.Move(center(richBtn.Bounds))
	assertReduceMotionZeroFrames(t, richTT, 200*time.Millisecond)
	richTT.Key(0, ui.KeyEscape)
	assertReduceMotionZeroFrames(t, richTT, 200*time.Millisecond)

	// 3. DropdownMenu: 180ms O enter, 130ms I exit, bottom-edge Flip mirroring, and SplitButton exit.
	menuOpen := false
	flipOpen := false
	splitOpen := false
	menuTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(360, 260).Background(bg).Children(func() {
				top := DropdownMenu(c.Key("top-menu"), "Actions", []MenuItem{
					{Label: "Copy"},
					{Label: "Paste"},
				}, MenuOptions{Open: &menuOpen, Label: "Actions menu"})
				top.Absolute().Left(16).Top(16)

				bottom := DropdownMenu(c.Key("flip-menu"), "Bottom", []MenuItem{
					{Label: "Item One"},
					{Label: "Item Two"},
					{Label: "Item Three"},
				}, MenuOptions{Open: &flipOpen, Label: "Bottom menu"})
				bottom.Absolute().Left(16).Top(206)

				grp, _, _, _ := SplitButton(c.Key("split-btn"), "Save", SplitButtonOptions{
					Open: &splitOpen,
					Menu: func(panel ui.Element) {
						panel.Children(func() {
							ui.Text(c, "Save Copy")
						})
					},
				})
				grp.Absolute().Left(180).Top(16)
			})
		})
	}, 360, 260)
	menuTT.Advance(100 * time.Millisecond)

	// Open top menu and settle 180ms O.
	menuOpen = true
	menuTT.Frame()
	menuTT.Advance(220 * time.Millisecond)
	copyRect, ok := menuTT.Find("Copy")
	if !ok {
		t.Fatal("DropdownMenu did not open")
	}
	if menuTT.FramePending() {
		t.Fatal("DropdownMenu enter did not settle")
	}
	// Close top menu: must still paint ghost at 40ms, vanish and settle by 160ms.
	menuOpen = false
	menuTT.Frame()
	menuTT.Advance(40 * time.Millisecond)
	if inkInRect(menuTT.Image(), copyRect) == 0 {
		t.Fatal("DropdownMenu vanished at 0ms instead of playing 130ms I exit")
	}
	menuTT.Advance(140 * time.Millisecond)
	if inkInRect(menuTT.Image(), copyRect) != 0 || menuTT.FramePending() {
		t.Fatal("DropdownMenu did not finish 130ms I exit cleanly")
	}

	// Open bottom-edge menu: panel must flip ABOVE its trigger (Y < trigger Y) and
	// Flip mirrors Enter Y:-6 to +6 so early top edge starts closer to trigger (larger Y)
	// and glides upward into its resting Y.
	scanStripMinY := func(img *image.RGBA, yMin, yMax int) (int, bool) {
		b := img.Bounds()
		for y := max(yMin, b.Min.Y); y < min(yMax, b.Max.Y); y++ {
			for x := 0; x < 180; x++ {
				px := img.RGBAAt(x, y)
				if keyframeAbsInt(int(px.R)-int(bg.R)) > 4 ||
					keyframeAbsInt(int(px.G)-int(bg.G)) > 4 ||
					keyframeAbsInt(int(px.B)-int(bg.B)) > 4 {
					return y, true
				}
			}
		}
		return 0, false
	}
	flipOpen = true
	menuTT.Frame()
	menuTT.Advance(20 * time.Millisecond)
	earlyMinY, hasEarly := scanStripMinY(menuTT.Image(), 58, 204)
	menuTT.Advance(200 * time.Millisecond)
	finalMinY, hasFinal := scanStripMinY(menuTT.Image(), 58, 204)
	finalItem, ok := menuTT.Find("Item One")
	if !ok || finalItem.Y >= 206 {
		t.Fatalf("bottom-edge DropdownMenu did not flip above trigger: found=%v rect=%+v", ok, finalItem)
	}
	if !hasEarly || !hasFinal || earlyMinY <= finalMinY {
		t.Fatalf("flipped DropdownMenu did not glide upward from anchor: earlyMinY=%d (ok=%v), finalMinY=%d (ok=%v)",
			earlyMinY, hasEarly, finalMinY, hasFinal)
	}
	flipOpen = false
	menuTT.Frame()
	menuTT.Advance(180 * time.Millisecond)
	if menuTT.FramePending() {
		t.Fatal("flipped DropdownMenu left pending frames after exit")
	}

	// SplitButton popover: 180ms O enter + 130ms I exit.
	splitOpen = true
	menuTT.Frame()
	menuTT.Advance(300 * time.Millisecond)
	splitItemRect, ok := menuTT.Find("Save Copy")
	if !ok {
		t.Fatal("SplitButton menu did not open")
	}
	splitOpen = false
	menuTT.Frame()
	menuTT.Advance(40 * time.Millisecond)
	if inkInRect(menuTT.Image(), splitItemRect) == 0 {
		t.Fatal("SplitButton menu vanished instantly instead of playing 130ms I exit")
	}
	menuTT.Advance(140 * time.Millisecond)
	if inkInRect(menuTT.Image(), splitItemRect) != 0 {
		t.Fatal("SplitButton menu ghost still visible after 130ms I exit")
	}
	menuTT.Advance(850 * time.Millisecond)
	if menuTT.FramePending() {
		t.Fatal("SplitButton left pending frames after chevron and pill morph settled")
	}

	// 4. ADR-05 single-layer Escape & programmatic modal close clears nested DropdownMenu.
	dialogOpen := true
	nestedMenuOpen := false
	nestTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(460, 320).Background(bg).Children(func() {
				AlertDialog(c, &dialogOpen, AlertDialogOptions{
					Headline: "Nested Host",
					Content: func() ui.Element {
						return DropdownMenu(c.Key("nested-dd"), "Pick", []MenuItem{
							{Label: "Alpha"},
							{Label: "Beta"},
						}, MenuOptions{Open: &nestedMenuOpen, Label: "Nested menu"})
					},
					Dismiss: &DialogAction{Label: "Close"},
				})
			})
		})
	}, 460, 320)
	nestTT.Advance(400 * time.Millisecond)
	nestedMenuOpen = true
	nestTT.Frame()
	nestTT.Advance(240 * time.Millisecond)
	if !nestTT.HasText("Alpha") {
		t.Fatal("nested DropdownMenu did not open inside AlertDialog")
	}
	// First Escape closes ONLY the menu, keeping AlertDialog open.
	nestTT.Key(0, ui.KeyEscape)
	nestTT.Advance(220 * time.Millisecond)
	if nestedMenuOpen {
		t.Fatal("first Escape did not close nested DropdownMenu")
	}
	if !dialogOpen {
		t.Fatal("first Escape erroneously closed parent AlertDialog along with nested DropdownMenu")
	}
	// Programmatic close of AlertDialog clears nested menu on the same frame.
	nestedMenuOpen = true
	nestTT.Frame()
	nestTT.Advance(240 * time.Millisecond)
	dialogOpen = false
	nestTT.Frame()
	if nestedMenuOpen {
		t.Fatal("closing AlertDialog did not immediately clear nested DropdownMenu open state")
	}
	nestTT.Advance(400 * time.Millisecond)
	if nestTT.FramePending() {
		t.Fatal("nested modal+menu close left pending frames")
	}
}

func TestKeyframeL3ModalsBannerReopenAndMidReduceMotion(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)
	scrimCol := th.Colors.Scrim
	if scrimCol.A == 0 {
		scrimCol = ui.RGB(0, 0, 0)
	}

	// 1. AlertDialog: 160ms I monotonic exit quarter points, immediate focus/A11y/input release,
	// mid-exit reopen epoch protection, and mid-exit dynamic ReduceMotion cancellation.
	alertOpen := false
	behindClicks := 0
	alertTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(460, 320).Background(bg).Children(func() {
				openBtn := Button(c.Key("open-alert"), "Open")
				openBtn.Absolute().Left(20).Top(20)
				if openBtn.Clicked() {
					alertOpen = true
				}
				behindBtn := Button(c.Key("behind-btn"), "Behind")
				behindBtn.Absolute().Left(140).Top(20)
				if behindBtn.Clicked() {
					behindClicks++
				}
				AlertDialog(c.Key("kf-alert"), &alertOpen, AlertDialogOptions{
					Headline:       "Confirm action",
					SupportingText: "Proceed?",
					Dismiss:        &DialogAction{Label: "Cancel"},
					Confirm:        &DialogAction{Label: "Apply"},
				})
			})
		})
	}, 460, 320)
	alertTT.Advance(100 * time.Millisecond)

	if err := alertTT.Click("Open"); err != nil {
		t.Fatalf("click Open: %v", err)
	}
	alertTT.Advance(600 * time.Millisecond)
	if _, ok := alertTT.AccessByRole(ui.RoleAlertDialog, "Confirm action"); !ok {
		t.Fatal("AlertDialog did not open")
	}
	if alertTT.FramePending() {
		t.Fatal("AlertDialog enter did not settle")
	}

	// Trigger Escape close: on t=0, A11y gone and trigger focus restored immediately!
	alertTT.Key(0, ui.KeyEscape)
	if _, ok := alertTT.AccessByRole(ui.RoleAlertDialog, "Confirm action"); ok {
		t.Fatal("AlertDialog stayed in A11y tree on logical close frame")
	}
	if !alertTT.Focused("Open") {
		t.Fatal("AlertDialog did not restore focus to opener immediately on logical close")
	}
	// Sample scrim corner pixel (4, 4) across 160ms I quarter points.
	prevScrimA := 1.0
	sampleKeyframesExact(alertTT, 160*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
		wantA := 0.32 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		px := img.RGBAAt(4, 4)
		assertCompositedAlphaNear(t, "AlertDialog exit scrim "+absT.String(), px, scrimCol, bg, wantA, 2)
		gotA := invertCompositedAlpha(px, scrimCol, bg)
		if gotA > prevScrimA+0.015 {
			t.Fatalf("AlertDialog exit scrim re-darkened at %v: prev=%.3f got=%.3f", absT, prevScrimA, gotA)
		}
		prevScrimA = gotA
	})
	alertTT.Advance(20 * time.Millisecond)
	if alertTT.FramePending() {
		t.Fatal("AlertDialog exit left FramePending() == true after 160ms")
	}

	// Clicking background button works immediately during the 160ms exit window!
	alertOpen = true
	alertTT.Frame()
	alertTT.Advance(600 * time.Millisecond)
	alertOpen = false
	alertTT.Frame()
	alertTT.Advance(40 * time.Millisecond)
	if err := alertTT.Click("Behind"); err != nil {
		t.Fatalf("background button blocked during AlertDialog 160ms exit: %v", err)
	}
	if behindClicks != 1 {
		t.Fatalf("behindClicks=%d, want 1", behindClicks)
	}
	alertTT.Advance(200 * time.Millisecond)

	// Mid-exit reopen (epoch protection): closing then reopening at t=80ms keeps dialog open cleanly.
	alertOpen = true
	alertTT.Frame()
	alertTT.Advance(600 * time.Millisecond)
	alertOpen = false
	alertTT.Frame()
	alertTT.Advance(80 * time.Millisecond)
	alertOpen = true
	alertTT.Frame()
	alertTT.Advance(600 * time.Millisecond)
	if _, ok := alertTT.AccessByRole(ui.RoleAlertDialog, "Confirm action"); !ok {
		t.Fatal("AlertDialog reopened mid-exit was wrongly torn down")
	}
	if alertTT.FramePending() {
		t.Fatal("reopened AlertDialog did not settle")
	}

	// Mid-exit dynamic Preferences.ReduceMotion toggle snaps to hidden with zero frames.
	alertOpen = false
	alertTT.Frame()
	alertTT.Advance(60 * time.Millisecond)
	alertTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertCompositedAlphaNear(t, "AlertDialog mid-exit ReduceMotion", alertTT.Image().RGBAAt(4, 4), scrimCol, bg, 0, 2)
	assertReduceMotionZeroFrames(t, alertTT, 250*time.Millisecond)
	alertTT.SetPreferences(ui.Preferences{ReduceMotion: false})

	// 2. FullScreenDialog: full 160ms I exit (no longer dropped by DialogBase) + immediate focus return.
	fsOpen := false
	fsClosed := 0
	fsTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(460, 320).Background(bg).Children(func() {
				btn := Button(c.Key("open-fs"), "Edit")
				btn.Absolute().Left(20).Top(20)
				if btn.Clicked() {
					fsOpen = true
				}
				FullScreenDialog(c.Key("kf-fs"), &fsOpen, FullScreenDialogOptions{
					Title:     "Editor",
					SaveLabel: "Save",
					OnClose:   func() { fsClosed++ },
					Content:   func() ui.Element { return ui.Text(c, "Body copy") },
				})
			})
		})
	}, 460, 320)
	fsTT.Advance(100 * time.Millisecond)
	if err := fsTT.Click("Edit"); err != nil {
		t.Fatalf("click Edit: %v", err)
	}
	fsTT.Advance(600 * time.Millisecond)
	if _, ok := fsTT.AccessByRole(ui.RoleDialog, "Editor"); !ok {
		t.Fatal("FullScreenDialog did not open")
	}
	fsTT.Key(0, ui.KeyEscape)
	if fsClosed != 1 {
		t.Fatalf("FullScreenDialog OnClose=%d, want 1", fsClosed)
	}
	if !fsTT.Focused("Edit") {
		t.Fatal("FullScreenDialog did not restore focus immediately on close")
	}
	fsTT.Advance(40 * time.Millisecond)
	// Must still visibly render during 160ms I exit (not 0ms cut like DialogBase).
	midFS := fsTT.Image().RGBAAt(230, 160)
	if midFS == (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatal("FullScreenDialog vanished at 0ms instead of running 160ms I exit")
	}
	fsTT.Advance(160 * time.Millisecond)
	if fsTT.FramePending() {
		t.Fatal("FullScreenDialog exit left FramePending() == true")
	}
	if endFS := fsTT.Image().RGBAAt(230, 160); endFS != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("FullScreenDialog left residue after exit: %+v", endFS)
	}

	// 3. DatePickerModal: 160ms I monotonic scrim & panel exit + draft discard.
	dpOpen := false
	picked := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	dpTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(460, 520).Background(bg).Children(func() {
				btn := Button(c.Key("open-dp"), "Pick date")
				btn.Absolute().Left(20).Top(20)
				if btn.Clicked() {
					dpOpen = true
				}
				DatePicker(c.Key("kf-dp"), &picked, DatePickerOptions{
					Mode: DatePickerModal,
					Open: &dpOpen,
				})
			})
		})
	}, 460, 520)
	dpTT.Advance(100 * time.Millisecond)
	if err := dpTT.Click("Pick date"); err != nil {
		t.Fatalf("click Pick date: %v", err)
	}
	dpTT.Advance(600 * time.Millisecond)
	if _, ok := dpTT.AccessByRole(ui.RoleDialog, "Choose date"); !ok {
		t.Fatal("DatePickerModal did not open")
	}
	dpTT.Key(0, ui.KeyEscape)
	if !dpTT.Focused("Pick date") {
		t.Fatal("DatePickerModal did not immediately restore focus on close")
	}
	sampleKeyframesExact(dpTT, 160*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
		wantA := 0.32 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		assertCompositedAlphaNear(t, "DatePickerModal exit scrim "+absT.String(), img.RGBAAt(4, 4), scrimCol, bg, wantA, 2)
	})
	dpTT.Advance(20 * time.Millisecond)
	if dpTT.FramePending() {
		t.Fatal("DatePickerModal exit left FramePending() == true")
	}

	// 4. ModalBottomSheet & StandardBottomSheet: 160ms I monotonic exit + mid-exit ReduceMotion.
	sheetOpen := false
	sheetTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(420, 360).Background(bg).Children(func() {
				BottomSheet(c.Key("kf-sheet"), &sheetOpen, BottomSheetOptions{
					Modal:   true,
					Label:   "Modal Sheet",
					Content: func() ui.Element { return ui.Text(c, "Sheet body") },
				})
			})
		})
	}, 420, 360)
	sheetOpen = true
	sheetTT.Frame()
	sheetTT.Advance(600 * time.Millisecond)
	sheetOpen = false
	sheetTT.Frame()
	sampleKeyframesExact(sheetTT, 160*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, img *image.RGBA) {
		wantA := 0.32 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		assertCompositedAlphaNear(t, "ModalBottomSheet exit scrim "+absT.String(), img.RGBAAt(4, 4), scrimCol, bg, wantA, 2)
	})
	sheetTT.Advance(20 * time.Millisecond)
	if sheetTT.FramePending() {
		t.Fatal("ModalBottomSheet exit left FramePending() == true")
	}

	stdOpen := true
	stdTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(320, 300).Background(bg).Justify(ui.End).Children(func() {
				BottomSheet(c.Key("std-sheet"), &stdOpen, BottomSheetOptions{
					Height:  160,
					Label:   "Std Sheet",
					Content: func() ui.Element { return ui.Text(c, "Inline content") },
				})
			})
		})
	}, 320, 300)
	stdTT.Frame()
	stdOpen = false
	stdTT.Frame()
	if _, ok := stdTT.AccessByRole(ui.RoleRegion, "Std Sheet"); ok {
		t.Fatal("StandardBottomSheet stayed in A11y tree on close frame")
	}
	stdTT.Advance(40 * time.Millisecond)
	stdTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertReduceMotionZeroFrames(t, stdTT, 250*time.Millisecond)

	// 5. NavigationDrawer: Modal 160ms I scrim exit + Inline 160ms I close with focus evacuation.
	drawerOpen := true
	inlineSel := 0
	drawerTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Row(c).Size(480, 300).Background(bg).Children(func() {
				NavigationDrawer(c.Key("inline-drawer"), []NavigationDrawerItem{
					{Label: "Inbox"},
					{Label: "Sent"},
				}, NavigationDrawerOptions{
					Open:     &drawerOpen,
					Selected: &inlineSel,
					Width:    240,
				})
				ui.Column(c).Grow(1).Children(func() {
					Button(c.Key("main-btn"), "Main")
				})
			})
		})
	}, 480, 300)
	drawerTT.Advance(100 * time.Millisecond)
	if err := drawerTT.Click("Inbox"); err != nil {
		t.Fatalf("click Inbox in inline drawer: %v", err)
	}
	drawerOpen = false
	drawerTT.Frame()
	if drawerTT.Focused("Inbox") {
		t.Fatal("closing inline NavigationDrawer did not evacuate focus from collapsed item")
	}
	drawerTT.Advance(200 * time.Millisecond)
	if drawerTT.FramePending() {
		t.Fatal("inline NavigationDrawer 160ms I close left pending frames")
	}

	// 6. Banner: 200ms S expand & 180ms I Collapse exit smoothly moving sibling below + mid-exit ReduceMotion.
	bannerOpen := true
	banTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(440, 220).Background(bg).Padding(16).Gap(8).Children(func() {
				Banner(c.Key("kf-banner"), "Offline mode active.", BannerOptions{
					Tone:        ToneWarning,
					Title:       "Offline",
					Open:        &bannerOpen,
					Dismissible: true,
				})
				ui.Box(c.Key("below-box")).Size(200, 36).Background(ui.RGB(40, 120, 220)).Children(func() {
					ui.Text(c, "Below Banner")
				})
			})
		})
	}, 440, 220)
	banTT.Frame()
	openBelow, ok := banTT.Find("Below Banner")
	if !ok {
		t.Fatal("sibling Below Banner not found when open")
	}
	bannerOpen = false
	banTT.Frame()
	if _, ok := banTT.AccessByRole(ui.RoleAlert, "Offline: Offline mode active."); ok {
		t.Fatal("dismissed Banner stayed in A11y tree on close frame")
	}
	banTT.Advance(45 * time.Millisecond)
	midBelow, ok := banTT.Find("Below Banner")
	if !ok {
		t.Fatal("sibling Below Banner not found mid-collapse")
	}
	banTT.Advance(180 * time.Millisecond)
	closedBelow, ok := banTT.Find("Below Banner")
	if !ok {
		t.Fatal("sibling Below Banner not found after collapse")
	}
	if !(midBelow.Y < openBelow.Y && closedBelow.Y < midBelow.Y) {
		t.Fatalf("Banner 180ms I collapse did not move sibling smoothly upward: open=%.1f mid=%.1f closed=%.1f",
			openBelow.Y, midBelow.Y, closedBelow.Y)
	}
	if banTT.FramePending() {
		t.Fatal("Banner collapse left pending frames")
	}
	// Re-expand and toggle ReduceMotion mid-collapse -> immediate zero frames.
	bannerOpen = true
	banTT.Frame()
	banTT.Advance(240 * time.Millisecond)
	bannerOpen = false
	banTT.Frame()
	banTT.Advance(45 * time.Millisecond)
	banTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertReduceMotionZeroFrames(t, banTT, 250*time.Millisecond)
}

func TestKeyframeL4StructuralAndL5PageTransitions(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)

	// 1. TreeView: 200ms S expand / 180ms I collapse moving siblings smoothly +
	// child focus evacuation back to parent row + mid-collapse ReduceMotion cancel.
	srcOpen := true
	treeTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(320, 260).Background(bg).Padding(12).Children(func() {
				TreeView(c.Key("kf-tree"), []TreeNode{
					{
						Key:   "src",
						Label: "src",
						Open:  &srcOpen,
						Children: []TreeNode{
							{Key: "main.go", Label: "main.go"},
							{Key: "util.go", Label: "util.go"},
						},
					},
					{Key: "go.mod", Label: "go.mod"},
					{Key: "README.md", Label: "README.md"},
				}, TreeViewOptions{Label: "Files"})
			})
		})
	}, 320, 260)
	treeTT.Frame()
	modOpen := treeItemInfo(t, treeTT, "go.mod")

	// Focus child "main.go", then collapse "src": focus must return to "src" row,
	// and sibling "go.mod" must glide smoothly upward over 180ms I.
	if err := treeTT.Click("main.go"); err != nil {
		t.Fatalf("click main.go: %v", err)
	}
	if !treeTT.Focused("main.go") {
		t.Fatal("main.go did not receive focus")
	}
	srcOpen = false
	treeTT.Frame()
	if !treeTT.Focused("src") {
		t.Fatal("collapsing TreeView branch did not return child focus to parent row src")
	}
	treeTT.Advance(60 * time.Millisecond)
	modMid := treeItemInfo(t, treeTT, "go.mod")
	treeTT.Advance(600 * time.Millisecond)
	srcClosed := treeItemInfo(t, treeTT, "src")
	modClosed := treeItemInfo(t, treeTT, "go.mod")
	readmeClosed := treeItemInfo(t, treeTT, "README.md")
	if !(modMid.Bounds.Y < modOpen.Bounds.Y && modClosed.Bounds.Y < modMid.Bounds.Y) {
		t.Fatalf("TreeView sibling go.mod did not glide smoothly up on collapse: open=%.1f mid=%.1f closed=%.1f",
			modOpen.Bounds.Y, modMid.Bounds.Y, modClosed.Bounds.Y)
	}
	branchGap := modClosed.Bounds.Y - (srcClosed.Bounds.Y + srcClosed.Bounds.H)
	leafGap := readmeClosed.Bounds.Y - (modClosed.Bounds.Y + modClosed.Bounds.H)
	if absF32(branchGap-leafGap) > 0.5 {
		t.Fatalf("collapsed TreeView branch added extra vertical gap: branchGap=%.1f leafGap=%.1f", branchGap, leafGap)
	}
	if treeTT.FramePending() {
		t.Fatal("TreeView collapse left pending frames")
	}

	// Re-expand and toggle ReduceMotion mid-collapse -> immediate zero pending frames.
	srcOpen = true
	treeTT.Frame()
	treeTT.Advance(600 * time.Millisecond)
	srcOpen = false
	treeTT.Frame()
	treeTT.Advance(40 * time.Millisecond)
	treeTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertReduceMotionZeroFrames(t, treeTT, 300*time.Millisecond)

	// 2. NavigationRail: DefaultSpatial width strictly clamped to [80, availW] on narrow window.
	railExpanded := false
	railSel := 0
	railTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Row(c).Size(200, 320).Background(bg).Children(func() {
				NavigationRail(c.Key("kf-rail"), []NavigationDestination{
					{Label: "Home"},
					{Label: "Files"},
				}, NavigationRailOptions{
					Selected:      &railSel,
					Expanded:      &railExpanded,
					ExpandedWidth: 256, // wider than 200px narrow window
				})
			})
		})
	}, 200, 320)
	railTT.Frame()
	railExpanded = true
	railTT.Frame()
	for range 35 {
		railTT.Advance(16 * time.Millisecond)
		nav, ok := railTT.AccessByRole(ui.RoleNavigation, "Navigation")
		if !ok {
			t.Fatal("NavigationRail missing during expand")
		}
		if nav.Bounds.W < navRailCollapsedWidth-0.5 || nav.Bounds.W > 200.5 {
			t.Fatalf("NavigationRail width %.1f escaped clamp [80, 200] during expand", nav.Bounds.W)
		}
	}
	railExpanded = false
	railTT.Frame()
	for range 35 {
		railTT.Advance(16 * time.Millisecond)
		nav, ok := railTT.AccessByRole(ui.RoleNavigation, "Navigation")
		if !ok {
			t.Fatal("NavigationRail missing during collapse")
		}
		if nav.Bounds.W < navRailCollapsedWidth-0.5 || nav.Bounds.W > 200.5 {
			t.Fatalf("NavigationRail width %.1f escaped clamp [80, 200] during collapse", nav.Bounds.W)
		}
	}
	railTT.Advance(400 * time.Millisecond)
	if railTT.FramePending() {
		t.Fatal("NavigationRail did not settle after collapse")
	}

	// 3. Non-virtualized List: single-clock Position+Height transition glides rows cleanly.
	listItems := []ListItem{
		{Key: "a", Headline: "First row"},
		{Key: "b", Headline: "Second row"},
		{Key: "c", Headline: "Third row"},
	}
	listSel := 1
	listTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(320, 260).Background(bg).Children(func() {
				List(c.Key("kf-list"), listItems, ListOptions{
					Segmented: true,
					Selected:  &listSel,
					Label:     "Items",
				})
			})
		})
	}, 320, 260)
	listTT.Frame()
	secondBefore, ok := listTT.AccessByRole(ui.RoleListItem, "Second row")
	if !ok {
		t.Fatal("Second row missing before deletion")
	}
	listItems = listItems[1:]
	listSel = 0
	listTT.Frame()
	listTT.Advance(60 * time.Millisecond)
	secondMid, _ := listTT.AccessByRole(ui.RoleListItem, "Second row")
	listTT.Advance(400 * time.Millisecond)
	secondAfter, _ := listTT.AccessByRole(ui.RoleListItem, "Second row")
	if !(secondMid.Bounds.Y < secondBefore.Bounds.Y && secondAfter.Bounds.Y < secondMid.Bounds.Y) {
		t.Fatalf("List row did not glide smoothly after sibling removal: before=%.1f mid=%.1f after=%.1f",
			secondBefore.Bounds.Y, secondMid.Bounds.Y, secondAfter.Bounds.Y)
	}
	if listTT.FramePending() {
		t.Fatal("List row removal left pending frames")
	}

	// 4. PageTransition FadeThrough: sequential 90ms I exit -> 180ms O scale 0.98->1 enter
	// (zero double-page overlap!) + mid-transition dynamic ReduceMotion cancellation.
	colA := ui.RGB(220, 40, 40)
	colB := ui.RGB(30, 80, 220)
	page := "A"
	ptTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(240, 160).Background(bg).Children(func() {
				PageTransition(c.Key("kf-pt"), page, func() {
					col := colA
					if page == "B" {
						col = colB
					}
					ui.Box(c).Fill().Background(col)
				}).Fill()
			})
		})
	}, 240, 160)
	ptTT.Frame()

	page = "B"
	ptTT.Frame()
	// At t=45ms (midpoint of 90ms I exit): only outgoing colA is fading toward white bg (alpha = 1 - I(0.5) = 0.675), colB unseen!
	ptTT.Advance(45 * time.Millisecond)
	ptTT.Frame()
	assertCompositedAlphaNear(t, "FadeThrough exit 45ms", ptTT.Image().RGBAAt(120, 80), colA, bg, 1-cubicBezierY(0.40, 0, 1, 1, 0.5), 2)

	// At t=90ms (exact exit end / enter start): center is pure white bg (zero overlap!).
	ptTT.Advance(45 * time.Millisecond)
	ptTT.Frame()
	assertCompositedAlphaNear(t, "FadeThrough handoff 90ms", ptTT.Image().RGBAAt(120, 80), colB, bg, 0, 2)

	// At t=135ms (45ms = D/4 of 180ms O enter): incoming colB enters at O(0.25) = 0.607!
	ptTT.Advance(45 * time.Millisecond)
	ptTT.Frame()
	assertCompositedAlphaNear(t, "FadeThrough enter 135ms", ptTT.Image().RGBAAt(120, 80), colB, bg, cubicBezierY(0.20, 0, 0, 1, 0.25), 2)

	// Complete 180ms O enter and verify settle.
	ptTT.Advance(180 * time.Millisecond)
	assertCompositedAlphaNear(t, "FadeThrough settled", ptTT.Image().RGBAAt(120, 80), colB, bg, 1, 2)
	if ptTT.FramePending() {
		t.Fatal("PageTransition FadeThrough did not settle after 90ms + 180ms")
	}

	// Mid-transition dynamic Preferences.ReduceMotion toggle kills in-flight ghost on the exact frame.
	page = "A"
	ptTT.Frame()
	ptTT.Advance(40 * time.Millisecond)
	ptTT.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertCompositedAlphaNear(t, "FadeThrough mid-exit ReduceMotion", ptTT.Image().RGBAAt(120, 80), colA, bg, 1, 2)
	assertReduceMotionZeroFrames(t, ptTT, 300*time.Millisecond)

	// 5. PageTransition SharedAxisX: default 24 DIP travel + 120ms I exit.
	axisStep := 0
	axisTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			PageTransition(c.Key("kf-axis-x"), axisStep, func() {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Box(c).Size(40, 40).Role(ui.RoleRegion).Label("AxisBox")
				})
			}, TransitionOptions{Mode: TransitionSharedAxisX}).Fill()
		}).Fill()
	}, 240, 140)
	axisTT.Frame()
	restAxis, _ := axisTT.AccessByRole(ui.RoleRegion, "AxisBox")
	axisStep = 1
	axisTT.Frame()
	// Immediately at t=0 of enter, incoming page starts shifted +24 DIP from rest.
	startAxis, _ := axisTT.AccessByRole(ui.RoleRegion, "AxisBox")
	if absF32((startAxis.Bounds.X-restAxis.Bounds.X)-24) > 1.5 {
		t.Fatalf("SharedAxisX default distance = %.1f, want 24 DIP", startAxis.Bounds.X-restAxis.Bounds.X)
	}
	axisTT.Advance(800 * time.Millisecond)
	if axisTT.FramePending() {
		t.Fatal("SharedAxisX did not settle")
	}
}
