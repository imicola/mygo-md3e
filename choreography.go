package md3e

import (
	"math"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// MD3E Phase 3 choreography timing constants (docs/md3e-spec.md §12.3–12.4).
const (
	// L1 paint-layer ramp durations (StateLayer, hover elevation, drag handles).
	stateLayerEnterDur = 140 * time.Millisecond
	stateLayerLeaveDur = 180 * time.Millisecond
	stateLayerMinDur   = 16 * time.Millisecond
	paintStepCadence   = 8 * time.Millisecond

	// L2 anchored light overlay durations (Tooltip, Menu, SplitButton, Breadcrumb).
	anchoredEnterDur = 180 * time.Millisecond
	anchoredExitDur  = 130 * time.Millisecond

	// L3 heavy modal / sheet / drawer / picker / lightbox monotonic exit duration.
	modalExitDur = 160 * time.Millisecond

	// L4 structural collapse/expand durations (TreeView, Banner, List).
	structuralExpandDur   = 200 * time.Millisecond
	structuralCollapseDur = 180 * time.Millisecond

	// Visible-ordinal stagger step and ceiling (FABMenu / overflow actions).
	staggerStepDur = 20 * time.Millisecond
	staggerMaxDur  = 120 * time.Millisecond
)

// cubicBezierEval evaluates the standard CSS/MD3E cubic Bézier timing function
// P0=(0,0), P1=(x1,y1), P2=(x2,y2), P3=(1,1) at normalized progress t in [0,1].
// Defined as a pure function (no package init or closure allocation) so unused
// curves are completely tree-shaken by the Go linker.
func cubicBezierEval(x1, y1, x2, y2, t float32) float32 {
	tf := float64(t)
	if math.IsNaN(tf) || tf <= 0 {
		return 0
	}
	if math.IsInf(tf, 1) || tf >= 1 {
		return 1
	}
	ax1, ay1, ax2, ay2 := float64(x1), float64(y1), float64(x2), float64(y2)
	// B(u) = ((a*u + b)*u + c)*u where c = 3*p1, b = 3*(p2 - p1) - c, a = 1 - c - b.
	cx := 3 * ax1
	bx := 3*(ax2-ax1) - cx
	ax := 1 - cx - bx

	lo, hi := 0.0, 1.0
	u := tf
	for range 12 {
		x := ((ax*u+bx)*u + cx) * u
		err := x - tf
		if math.Abs(err) < 1e-6 {
			break
		}
		if err < 0 {
			lo = u
		} else {
			hi = u
		}
		dx := (3*ax*u+2*bx)*u + cx
		if dx > 1e-6 {
			next := u - err/dx
			if next > lo && next < hi {
				u = next
				continue
			}
		}
		u = (lo + hi) * 0.5
	}
	cy := 3 * ay1
	by := 3*(ay2-ay1) - cy
	ay := 1 - cy - by
	return float32(((ay*u+by)*u + cy) * u)
}

// easeCurveO is MD3E Curve O — CubicBezier(0.20, 0, 0, 1), emphasized decelerate
// (quarter points: 0.607, 0.878, 0.975). Used for L1 StateLayer ramps, Ripple
// expansion, L2 enters, and FadeThrough enters.
func easeCurveO(t float32) float32 {
	return cubicBezierEval(0.20, 0, 0, 1, t)
}

// easeCurveI is MD3E Curve I — CubicBezier(0.40, 0, 1, 1), emphasized accelerate
// (quarter points: 0.099, 0.325, 0.630). Used for monotonic exits across L1–L5.
func easeCurveI(t float32) float32 {
	return cubicBezierEval(0.40, 0, 1, 1, t)
}

// easeCurveS is MD3E Curve S — CubicBezier(0.20, 0, 0.20, 1), standard curve
// (quarter points: 0.448, 0.814, 0.962). Used for L4 structural expansion.
func easeCurveS(t float32) float32 {
	return cubicBezierEval(0.20, 0, 0.20, 1, t)
}

// paintFrameStep clamps a remaining paint-layer animation duration into the
// repaint timer cadence [1ms, 8ms] so active paint ramps sustain high-refresh
// smoothness while landing exactly on completion without spinning Tester.settle.
func paintFrameStep(rem time.Duration) time.Duration {
	if rem <= time.Millisecond {
		return time.Millisecond
	}
	if rem > paintStepCadence {
		return paintStepCadence
	}
	return rem
}

func requestPaintStep(p *ui.Painter, rem time.Duration) {
	if rem <= 0 {
		return
	}
	p.After(paintFrameStep(rem))
}

func combinePaintRem(a, b time.Duration) time.Duration {
	switch {
	case a <= 0:
		return b
	case b <= 0:
		return a
	case b < a:
		return b
	default:
		return a
	}
}

// paintRamp drives monotonic curve-based L1 paint-layer transitions strictly
// inside Draw/DrawOver without triggering view rebuilds. Increasing targets
// follow 140ms easeCurveO; decreasing targets follow 180ms easeCurveO.
// Mid-flight reversals re-anchor from the exact current sampled value and scale
// duration proportionally to the remaining span (clamped to [16ms, baseDur]).
type paintRamp struct {
	cur    float32
	from   float32
	target float32
	start  time.Time
	dur    time.Duration
	moving bool
}

func (r *paintRamp) reset() {
	r.cur = 0
	r.from = 0
	r.target = 0
	r.start = time.Time{}
	r.dur = 0
	r.moving = false
}

func (r *paintRamp) sample(now time.Time, target float32, reduce bool) (val float32, rem time.Duration) {
	return r.sampleSpan(now, target, float32(tokens.StateHoverOpacity), reduce)
}

func (r *paintRamp) sampleSpan(now time.Time, target, refSpan float32, reduce bool) (val float32, rem time.Duration) {
	if math.IsNaN(float64(target)) || math.IsInf(float64(target), 0) {
		target = 0
	}
	if reduce {
		r.cur = target
		r.from = target
		r.target = target
		r.dur = 0
		r.moving = false
		return target, 0
	}
	if now.IsZero() {
		now = time.Unix(0, 1)
	}
	if r.moving {
		elapsed := max(now.Sub(r.start), 0)
		if r.dur <= 0 || elapsed >= r.dur {
			r.cur = r.target
			r.moving = false
		} else {
			u := float32(elapsed) / float32(r.dur)
			r.cur = r.from + (r.target-r.from)*easeCurveO(u)
		}
	}
	if target != r.target || (!r.moving && target != r.cur) {
		delta := absF32(target - r.cur)
		if delta <= 1e-5 {
			r.cur = target
			r.from = target
			r.target = target
			r.dur = 0
			r.moving = false
			return r.cur, 0
		}
		baseDur := stateLayerLeaveDur
		if target > r.cur {
			baseDur = stateLayerEnterDur
		}
		dur := baseDur
		if refSpan > 0 {
			ratio := clampF32(delta/refSpan, 0, 1)
			scaled := time.Duration(math.Round(float64(baseDur) * float64(ratio)))
			if scaled < stateLayerMinDur {
				scaled = stateLayerMinDur
			}
			if scaled > baseDur {
				scaled = baseDur
			}
			dur = scaled
		}
		r.from = r.cur
		r.target = target
		r.start = now
		r.dur = dur
		r.moving = true
	}
	if !r.moving {
		return r.cur, 0
	}
	rem = r.dur - max(now.Sub(r.start), 0)
	if rem <= 0 {
		r.cur = r.target
		r.moving = false
		return r.cur, 0
	}
	return r.cur, rem
}

// l3ExitAnimation returns the standard monotonic L3 exit curve (160ms Curve I)
// used when dismissing modals, sheets, drawers, pickers, and lightboxes.
func l3ExitAnimation() ui.Animation {
	return ui.Animation{
		Duration: modalExitDur,
		Ease:     easeCurveI,
	}
}

// staggerDelay computes the visible-ordinal stagger delay min(20ms * ordinal, 120ms).
func staggerDelay(visibleOrdinal int) time.Duration {
	if visibleOrdinal <= 0 {
		return 0
	}
	d := time.Duration(visibleOrdinal) * staggerStepDur
	if d > staggerMaxDur {
		return staggerMaxDur
	}
	return d
}

// instantElementTransition disables both enter and exit animations in upstream
// ui.ElementTransition, preventing Preferences.ReduceMotion from keeping
// opacity fades alive.
func instantElementTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     -1,
		ExitDuration: -1,
	}
}

// anchoredTransition returns the L2 MD3E ElementTransition for panels anchored
// below their trigger (DropdownMenu, MenuButton, ContextMenu, Submenu,
// SplitButton, Breadcrumb overflow): 180ms Curve O enter + 130ms Curve I exit
// with automatic Flip mirroring when constrained against the viewport edge.
func anchoredTransition(enter, exit time.Duration, reduce bool) ui.ElementTransition {
	if reduce {
		return instantElementTransition()
	}
	return ui.ElementTransition{
		Duration:     enter,
		Ease:         easeCurveO,
		ExitDuration: exit,
		ExitEase:     easeCurveI,
		Enter:        &ui.Motion{Opacity: 0, Scale: 0.95, Y: -6, Flip: true},
		Exit:         &ui.Motion{Opacity: 0, Scale: 0.97, Y: -3, Flip: true},
	}
}

// anchoredAboveTransition mirrors anchoredTransition's Y offsets for panels
// anchored above their trigger by default (PlainTooltip, RichTooltip): +6 DIP
// enter and +3 DIP exit, automatically flipped to -6/-3 via Flip when pushed
// below the trigger.
func anchoredAboveTransition(enter, exit time.Duration, reduce bool) ui.ElementTransition {
	if reduce {
		return instantElementTransition()
	}
	return ui.ElementTransition{
		Duration:     enter,
		Ease:         easeCurveO,
		ExitDuration: exit,
		ExitEase:     easeCurveI,
		Enter:        &ui.Motion{Opacity: 0, Scale: 0.95, Y: 6, Flip: true},
		Exit:         &ui.Motion{Opacity: 0, Scale: 0.97, Y: 3, Flip: true},
	}
}

// overlayHostKey uniquely keys a modal overlay's direct child inside ui.Overlay
// by its persistent host pointer so concurrent or back-to-back modals never
// collide on positional overlay indices.
type overlayHostKey struct {
	host any
}

type presencePhase uint8

const (
	presenceHidden presencePhase = iota
	presenceEntering
	presenceOpen
	presenceExiting
)

// presenceFrame is one frame's evaluated state from presence.step.
type presenceFrame struct {
	show    float32
	scrim   float32
	visible bool
	exiting bool
	epoch   uint64
}

type overlayChildTracker struct {
	childOpens []*bool
}

func (t *overlayChildTracker) reset() {
	clear(t.childOpens)
	t.childOpens = t.childOpens[:0]
}

func (t *overlayChildTracker) add(open *bool) {
	if open == nil {
		return
	}
	for _, existing := range t.childOpens {
		if existing == open {
			return
		}
	}
	t.childOpens = append(t.childOpens, open)
}

func (t *overlayChildTracker) clearAll() {
	for _, open := range t.childOpens {
		if open != nil && *open {
			*open = false
		}
	}
	t.reset()
}

type overlayBuildScope struct {
	owner   *overlayChildTracker
	exiting bool
}

var overlayScopes windowBuildScopes[overlayBuildScope]

func withOverlayOwner(c *ui.Context, tracker *overlayChildTracker, exiting bool, fn func()) {
	if c == nil {
		fn()
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		fn()
		return
	}
	if exiting {
		withExitingOverlay(c, true, fn)
		return
	}
	if tracker == nil {
		fn()
		return
	}
	tracker.reset()
	overlayScopes.push(srv, overlayBuildScope{owner: tracker})
	defer overlayScopes.pop(srv)
	fn()
}

func registerChildOverlayOpen(c *ui.Context, open *bool) {
	if c == nil || open == nil {
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		return
	}
	overlayScopes.mu.Lock()
	defer overlayScopes.mu.Unlock()
	for _, entry := range overlayScopes.entries {
		if entry.services == srv && entry.value.owner != nil {
			entry.value.owner.add(open)
		}
	}
}

func withExitingOverlay(c *ui.Context, exiting bool, fn func()) {
	if !exiting || c == nil {
		fn()
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		fn()
		return
	}
	overlayScopes.push(srv, overlayBuildScope{exiting: true})
	defer overlayScopes.pop(srv)
	fn()
}

func inExitingOverlay(c *ui.Context) bool {
	if c == nil {
		return false
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		return false
	}
	overlayScopes.mu.Lock()
	defer overlayScopes.mu.Unlock()
	for _, entry := range overlayScopes.entries {
		if entry.services == srv && entry.value.exiting {
			return true
		}
	}
	return false
}

// presence manages the four-phase lifecycle (hidden, entering, open, exiting)
// of an L3 modal overlay with an epoch counter for mid-exit reopen protection,
// immediate child-overlay cleanup, immediate trigger focus restoration via
// weak.Pointer[ui.Handle], and zero-frame ReduceMotion convergence.
type presence struct {
	phase     presencePhase
	epoch     uint64
	lastShow  float32
	lastScrim float32
	opener    weak.Pointer[ui.Handle]
	children  overlayChildTracker
}

func (p *presence) overlayKey() overlayHostKey {
	return overlayHostKey{host: p}
}

func (p *presence) isVisible() bool {
	return p.phase != presenceHidden
}

func captureOverlayOpener(c *ui.Context) weak.Pointer[ui.Handle] {
	if h := focusedTriggerHandle(c); h != nil {
		return weak.Make(h)
	}
	return weak.Pointer[ui.Handle]{}
}

func restoreOverlayFocus(c *ui.Context, opener *weak.Pointer[ui.Handle]) {
	if opener == nil {
		return
	}
	h := opener.Value()
	*opener = weak.Pointer[ui.Handle]{}
	if h == nil || c == nil {
		return
	}
	if el := c.Resolve(*h); !el.Valid() || !el.IsDisabled() {
		h.Focus(c)
	}
}

// step advances the modal presence state machine for the current frame.
// spatialAnim and scrimAnim govern entrance; exit always uses l3ExitAnimation
// (160ms Curve I monotonic). Under reduce == true (including mid-exit toggles),
// step settles immediately without scheduling extra invalidation frames.
func (p *presence) step(
	c *ui.Context,
	anchor ui.Element,
	spatialKey, scrimKey any,
	open, reduce bool,
	spatialAnim, scrimAnim ui.Animation,
) presenceFrame {
	if !open && p.phase == presenceHidden {
		p.children.clearAll()
		return presenceFrame{epoch: p.epoch}
	}

	if open {
		switch p.phase {
		case presenceHidden, presenceExiting:
			reopening := p.phase == presenceExiting
			p.epoch++
			if !reopening || p.opener.Value() == nil {
				p.opener = captureOverlayOpener(c)
			}
			if reduce {
				p.phase = presenceOpen
				show := anchor.Jump(spatialKey, 1)
				scrim := anchor.Jump(scrimKey, 1)
				p.lastShow, p.lastScrim = show, scrim
				return presenceFrame{show: show, scrim: scrim, visible: true, epoch: p.epoch}
			}
			p.phase = presenceEntering
			if !reopening {
				anchor.Jump(spatialKey, 0)
				anchor.Jump(scrimKey, 0)
			}
			show := anchor.AnimateTo(spatialKey, 1, spatialAnim)
			scrim := anchor.AnimateTo(scrimKey, 1, scrimAnim)
			p.lastShow, p.lastScrim = show, scrim
			return presenceFrame{show: show, scrim: scrim, visible: true, epoch: p.epoch}

		default: // presenceEntering, presenceOpen
			if reduce {
				p.phase = presenceOpen
				show := anchor.Jump(spatialKey, 1)
				scrim := anchor.Jump(scrimKey, 1)
				p.lastShow, p.lastScrim = show, scrim
				return presenceFrame{show: show, scrim: scrim, visible: true, epoch: p.epoch}
			}
			show := anchor.AnimateTo(spatialKey, 1, spatialAnim)
			scrim := anchor.AnimateTo(scrimKey, 1, scrimAnim)
			if anchor.Settled(spatialKey) && anchor.Settled(scrimKey) {
				p.phase = presenceOpen
			}
			p.lastShow, p.lastScrim = show, scrim
			return presenceFrame{show: show, scrim: scrim, visible: true, epoch: p.epoch}
		}
	}

	// Logical close edge or ongoing exit (!open && p.phase != presenceHidden).
	p.children.clearAll()
	wasExiting := p.phase == presenceExiting
	if !wasExiting {
		// Release focus back to the trigger immediately on the close edge.
		restoreOverlayFocus(c, &p.opener)
	}
	if reduce || (!wasExiting && p.lastShow <= 0.001 && p.lastScrim <= 0.001) {
		p.phase = presenceHidden
		p.lastShow, p.lastScrim = 0, 0
		anchor.Jump(spatialKey, 0)
		anchor.Jump(scrimKey, 0)
		restoreOverlayFocus(c, &p.opener)
		return presenceFrame{epoch: p.epoch}
	}

	p.phase = presenceExiting
	exitAnim := l3ExitAnimation()
	show := anchor.AnimateTo(spatialKey, 0, exitAnim)
	scrim := anchor.AnimateTo(scrimKey, 0, exitAnim)
	if anchor.Settled(spatialKey) && anchor.Settled(scrimKey) {
		p.phase = presenceHidden
		p.lastShow, p.lastScrim = 0, 0
		return presenceFrame{epoch: p.epoch}
	}
	p.lastShow, p.lastScrim = show, scrim
	return presenceFrame{show: show, scrim: scrim, visible: true, exiting: true, epoch: p.epoch}
}

type stageGenKey struct {
	gen uint64
}

// ghostCancelBoolState tracks an ElementTransition host's active exit window
// for a boolean open/expanded state so toggling ReduceMotion mid-transition
// increments a stage generation key once, dropping in-flight exit ghosts on
// the exact frame without disturbing steady-state element IDs or focus.
type ghostCancelBoolState struct {
	initialized bool
	lastOpen    bool
	wasReduce   bool
	activeUntil time.Time
	gen         uint64
}

func (g *ghostCancelBoolState) step(now time.Time, open, reduce bool, window time.Duration) uint64 {
	if !g.initialized {
		g.initialized = true
		g.lastOpen = open
		g.wasReduce = reduce
		return g.gen
	}
	if open != g.lastOpen {
		g.lastOpen = open
		if !reduce && window > 0 {
			g.activeUntil = now.Add(window)
		} else {
			g.activeUntil = time.Time{}
		}
	}
	if !g.wasReduce && reduce && !g.activeUntil.IsZero() && now.Before(g.activeUntil) {
		g.gen++
		g.activeUntil = time.Time{}
	}
	g.wasReduce = reduce
	return g.gen
}
