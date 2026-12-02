package md3e

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/motion"
)

// ElasticIndicatorMotion configures the leading and trailing springs of a
// bidirectional elastic ("worm") indicator used across NavigationSidebar,
// NavigationRail, PrimaryTabs, SecondaryTabs, PillTabs, and SegmentedTabs.
//
// The zero value inherits Theme.IndicatorMotion, which defaults to
// DefaultElasticIndicatorMotion (motion.DefaultSpatial leading and
// motion.SlowSpatial trailing, arriving in roughly 200-350ms under Expressive
// motion). Use ElasticIndicatorSprings for MD3E token pairs (including
// motion.FastSpatial == 0) or ElasticIndicatorSpringOptions for explicit
// ui.SpringOptions (such as custom Duration/Bounce or Stiffness/Damping).
type ElasticIndicatorMotion struct {
	// Lead and Trail select MD3E spring tokens when Configured is true.
	// Use ElasticIndicatorSprings(lead, trail) so FastSpatial (zero value) is
	// recognized as explicitly configured.
	Lead       motion.Token
	Trail      motion.Token
	Configured bool

	// LeadSpring and TrailSpring optionally override the leading and trailing
	// physical springs directly when non-zero (for example
	// ui.SpringOptions{Duration: 220*time.Millisecond, Bounce: 0.2}).
	// Non-zero SpringOptions take precedence over Lead / Trail.
	LeadSpring  ui.SpringOptions
	TrailSpring ui.SpringOptions
}

// DefaultElasticIndicatorMotion returns the default elastic indicator pacing:
// motion.DefaultSpatial on the leading edge and motion.SlowSpatial on the
// trailing edge (~200-350ms visual travel under Expressive motion).
func DefaultElasticIndicatorMotion() ElasticIndicatorMotion {
	return ElasticIndicatorSprings(motion.DefaultSpatial, motion.SlowSpatial)
}

// ElasticIndicatorSprings returns an ElasticIndicatorMotion driven by the
// given MD3E leading and trailing spring tokens.
func ElasticIndicatorSprings(lead, trail motion.Token) ElasticIndicatorMotion {
	return ElasticIndicatorMotion{
		Lead:       sanitizeIndicatorToken(lead, motion.DefaultSpatial),
		Trail:      sanitizeIndicatorToken(trail, motion.SlowSpatial),
		Configured: true,
	}
}

// ElasticIndicatorSpringOptions returns an ElasticIndicatorMotion using
// explicit leading and trailing ui.SpringOptions (for example custom Duration
// and Bounce, or Stiffness and Damping). Any zero edge falls back to the
// active theme or default pacing.
func ElasticIndicatorSpringOptions(lead, trail ui.SpringOptions) ElasticIndicatorMotion {
	return sanitizeElasticIndicatorMotion(ElasticIndicatorMotion{
		LeadSpring:  lead,
		TrailSpring: trail,
	})
}

func (m ElasticIndicatorMotion) isZero() bool {
	return !m.Configured && m.LeadSpring == (ui.SpringOptions{}) && m.TrailSpring == (ui.SpringOptions{})
}

func sanitizeIndicatorToken(tok, fallback motion.Token) motion.Token {
	if tok < motion.FastSpatial || tok > motion.SlowEffects {
		return fallback
	}
	return tok
}

func sanitizeIndicatorSpring(sp ui.SpringOptions) (ui.SpringOptions, bool) {
	if sp == (ui.SpringOptions{}) {
		return ui.SpringOptions{}, false
	}
	for _, f := range []float64{sp.Bounce, sp.Mass, sp.Stiffness, sp.Damping, sp.Precision, float64(sp.Velocity)} {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return ui.SpringOptions{}, false
		}
	}
	if sp.Duration < 0 || sp.Mass < 0 || sp.Stiffness < 0 || sp.Damping < 0 || sp.Precision < 0 {
		return ui.SpringOptions{}, false
	}
	if sp.Stiffness != 0 || sp.Damping != 0 {
		if sp.Duration != 0 || sp.Bounce != 0 {
			return ui.SpringOptions{}, false
		}
		m := sp.Mass
		if m == 0 {
			m = 1
		}
		k := sp.Stiffness
		if k == 0 {
			k = 170
		}
		c := sp.Damping
		if c == 0 {
			c = 26
		}
		w, a := k/m, c/m
		if math.IsInf(w, 0) || math.IsInf(a, 0) || w == 0 || a == 0 {
			return ui.SpringOptions{}, false
		}
	} else if sp.Bounce <= -1 || sp.Bounce >= 1 {
		return ui.SpringOptions{}, false
	}
	if sp.Precision == 0 {
		sp.Precision = 0.05
	}
	return sp, true
}

func sanitizeElasticIndicatorMotion(m ElasticIndicatorMotion) ElasticIndicatorMotion {
	if m.Configured {
		m.Lead = sanitizeIndicatorToken(m.Lead, motion.DefaultSpatial)
		m.Trail = sanitizeIndicatorToken(m.Trail, motion.SlowSpatial)
	} else {
		m.Lead = 0
		m.Trail = 0
	}
	if sp, ok := sanitizeIndicatorSpring(m.LeadSpring); ok {
		m.LeadSpring = sp
	} else {
		m.LeadSpring = ui.SpringOptions{}
	}
	if sp, ok := sanitizeIndicatorSpring(m.TrailSpring); ok {
		m.TrailSpring = sp
	} else {
		m.TrailSpring = ui.SpringOptions{}
	}
	return m
}

func mergeElasticIndicatorMotion(dst *ElasticIndicatorMotion, src ElasticIndicatorMotion) {
	src = sanitizeElasticIndicatorMotion(src)
	if src.isZero() {
		return
	}
	if src.Configured {
		dst.Lead = src.Lead
		dst.Trail = src.Trail
		dst.Configured = true
		dst.LeadSpring = ui.SpringOptions{}
		dst.TrailSpring = ui.SpringOptions{}
	}
	if src.LeadSpring != (ui.SpringOptions{}) {
		dst.LeadSpring = src.LeadSpring
	}
	if src.TrailSpring != (ui.SpringOptions{}) {
		dst.TrailSpring = src.TrailSpring
	}
}

func resolveIndicatorAnims(th *Theme, override ElasticIndicatorMotion) (leadAnim, trailAnim ui.Animation) {
	eff := DefaultElasticIndicatorMotion()
	if th != nil {
		mergeElasticIndicatorMotion(&eff, th.IndicatorMotion)
	}
	mergeElasticIndicatorMotion(&eff, override)
	leadAnim = pixelIndicatorAnim(th, eff.Lead)
	if eff.LeadSpring != (ui.SpringOptions{}) {
		leadAnim = ui.Animation{Spring: eff.LeadSpring}
	}
	trailAnim = pixelIndicatorAnim(th, eff.Trail)
	if eff.TrailSpring != (ui.SpringOptions{}) {
		trailAnim = ui.Animation{Spring: eff.TrailSpring}
	}
	return leadAnim, trailAnim
}

// elasticIndicatorState drives a bidirectional dual-edge ("worm") indicator
// along a single 1D axis [start, end] (horizontal left..right for tabs,
// vertical top..bottom for rails and sidebars). When moving to a new target
// span, the leading edge advances with the faster spring (default
// motion.DefaultSpatial) while the trailing edge follows with the softer spring
// (default motion.SlowSpatial), swapping roles symmetrically on physical
// direction reversals (including RTL layouts) and converging immediately with
// zero pending frames under ReduceMotion.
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
		// so a 0.05 DIP settle threshold preserves the MD3E settle window without
		// sub-millidip asymptotic tail frames.
		anim.Spring.Precision = 0.05
	}
	return anim
}

func (s *elasticIndicatorState) step(
	host ui.Element,
	th *Theme,
	cfg ElasticIndicatorMotion,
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

	leadAnim, trailAnim := resolveIndicatorAnims(th, cfg)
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
