package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/motion"
)

// elasticIndicatorState drives a bidirectional dual-edge ("worm") indicator
// along a single 1D axis [start, end] (horizontal left..right for tabs,
// vertical top..bottom for rails and sidebars). When moving to a new target
// span, the leading edge advances with the faster FastSpatial spring while the
// trailing edge follows with the softer DefaultSpatial spring, swapping roles
// symmetrically on physical direction reversals (including RTL layouts) and
// converging immediately with zero pending frames under ReduceMotion.
type elasticIndicatorState struct {
	set          bool
	hasTarget    bool
	dir          int8 // +1 forward (+axis), -1 backward (-axis), 0 symmetric/settled
	start, end   float32
	targetStart  float32
	targetEnd    float32
	targetCenter float32
}

func sanitizeInterval(lo, hi float32) (float32, float32) {
	if !isFiniteF32(lo) {
		lo = 0
	}
	if !isFiniteF32(hi) || hi < lo {
		hi = lo
	}
	return lo, hi
}

func (s *elasticIndicatorState) jump(host ui.Element, startKey, endKey any, lo, hi float32) {
	lo, hi = sanitizeInterval(lo, hi)
	s.set = true
	s.hasTarget = true
	s.dir = 0
	s.targetStart = lo
	s.targetEnd = hi
	s.targetCenter = (lo + hi) * 0.5
	s.start = host.Jump(startKey, lo)
	s.end = host.Jump(endKey, hi)
}

func pixelIndicatorAnim(th *Theme, token motion.Token) ui.Animation {
	anim := th.Animation(token)
	if anim.Duration == 0 && anim.Spring.Precision == 0 {
		// Indicator channels animate in DIP coordinates rather than normalized [0, 1],
		// so a 0.05 DIP settle threshold preserves the 350ms/500ms MD3E settle window
		// without sub-millidip asymptotic tail frames.
		anim.Spring.Precision = 0.05
	}
	return anim
}

func (s *elasticIndicatorState) step(
	host ui.Element,
	th *Theme,
	startKey, endKey any,
	lo, hi float32,
	reduce bool,
) (float32, float32) {
	lo, hi = sanitizeInterval(lo, hi)
	if reduce || !s.set || !s.hasTarget {
		s.jump(host, startKey, endKey, lo, hi)
		return s.span()
	}
	if th == nil {
		th = DefaultTheme(nil)
	}
	newCenter := (lo + hi) * 0.5
	delta := newCenter - s.targetCenter
	if absF32(delta) > 0.5 {
		if delta > 0 {
			s.dir = 1
		} else {
			s.dir = -1
		}
	}
	s.targetStart = lo
	s.targetEnd = hi
	s.targetCenter = newCenter

	leadAnim := pixelIndicatorAnim(th, motion.FastSpatial)
	trailAnim := pixelIndicatorAnim(th, motion.DefaultSpatial)
	startAnim, endAnim := leadAnim, leadAnim
	switch {
	case s.dir > 0:
		// Moving forward along +axis: end leads, start trails.
		startAnim = trailAnim
		endAnim = leadAnim
	case s.dir < 0:
		// Moving backward along -axis (including RTL): start leads, end trails.
		startAnim = leadAnim
		endAnim = trailAnim
	}

	s.start = host.AnimateTo(startKey, lo, startAnim)
	s.end = host.AnimateTo(endKey, hi, endAnim)
	if s.dir != 0 && host.Settled(startKey) && host.Settled(endKey) {
		s.dir = 0
	}
	return s.span()
}

func (s *elasticIndicatorState) span() (start, end float32) {
	a, b := s.start, s.end
	if !isFiniteF32(a) {
		a = 0
	}
	if !isFiniteF32(b) {
		b = a
	}
	if b < a {
		a, b = b, a
	}
	return a, b
}
