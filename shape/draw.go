package shape

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Corner selects which corner of a container bounds rectangle a corner
// decoration anchors to.
type Corner uint8

const (
	// CornerBottomRight anchors to the bottom-right corner (or bottom-left when RTL is true).
	CornerBottomRight Corner = iota
	// CornerBottomLeft anchors to the bottom-left corner (or bottom-right when RTL is true).
	CornerBottomLeft
	// CornerTopRight anchors to the top-right corner (or top-left when RTL is true).
	CornerTopRight
	// CornerTopLeft anchors to the top-left corner (or top-right when RTL is true).
	CornerTopLeft
)

func (c Corner) resolve(rtl bool) Corner {
	switch c {
	case CornerBottomRight, CornerBottomLeft, CornerTopRight, CornerTopLeft:
	default:
		c = CornerBottomRight
	}
	if !rtl {
		return c
	}
	switch c {
	case CornerBottomRight:
		return CornerBottomLeft
	case CornerBottomLeft:
		return CornerBottomRight
	case CornerTopRight:
		return CornerTopLeft
	default:
		return CornerTopRight
	}
}

func finite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func finitePos32(v float32) bool {
	return finite32(v) && v > 0
}

func finiteOrZero32(v float32) float32 {
	if !finite32(v) {
		return 0
	}
	return v
}

// CornerDecorationOptions configures DrawCornerDecoration and
// CornerDecorationRect. The zero value places a bottom-right organic shape
// sized at 0.72 of bounds' shorter side and overflowing 0.22 of its own size
// past the corner edges so the enclosing Card or Surface clip yields a subtle
// half-cropped watermark.
type CornerDecorationOptions struct {
	// Corner chooses which corner of bounds the decoration anchors to
	// (defaults to CornerBottomRight).
	Corner Corner
	// RTL mirrors horizontal corners, OffsetX, and Rotation when true.
	RTL bool
	// Size sets the shape bounding-box side in DIPs. When zero or non-positive,
	// Scale * min(bounds.W, bounds.H) is used instead.
	Size float32
	// Scale sizes the shape relative to min(bounds.W, bounds.H) when Size <= 0
	// (defaults to 0.72 when zero or non-positive).
	Scale float32
	// Overflow shifts the shape outward past the corner edges as a fraction of
	// its rendered side (for example 0.22 crops ~22% past both edges; negative
	// values inset inside bounds). Zero defaults to 0.22 unless ExactOffset is true.
	Overflow float32
	// ExactOffset keeps Overflow == 0 flush with the corner edges instead of
	// applying the 0.22 default crop overflow.
	ExactOffset bool
	// OffsetX and OffsetY apply additional translations in DIPs (OffsetX mirrors under RTL).
	OffsetX float32
	OffsetY float32
	// Rotation rotates the shape around its center in degrees (negated under RTL).
	Rotation float32
	// StrokeWidth strokes the shape outline in DIPs instead of filling it when > 0.
	StrokeWidth float32
	// ClipToBounds clips drawing to bounds (and rounds corners by ClipRadius
	// when > 0). Inside CardOptions.Backdrop or SurfaceOptions.Backdrop the host
	// container already clips to its shape.
	ClipToBounds bool
	ClipRadius   float32
	// Path optionally supplies a caller-owned ui.Path buffer (for example from
	// ui.Local) to reuse path storage across draws.
	Path *ui.Path
}

// DrawShape fills poly mapped onto dst in the color c.
func DrawShape(p *ui.Painter, poly *RoundedPolygon, dst ui.Rect, c ui.Color) {
	DrawShapeTo(p, &ui.Path{}, poly, dst, c)
}

// DrawShapeTo is DrawShape using a caller-owned path buffer to reuse storage
// across repeated paints.
func DrawShapeTo(p *ui.Painter, path *ui.Path, poly *RoundedPolygon, dst ui.Rect, c ui.Color) {
	if p == nil || path == nil || poly == nil || len(poly.cubics) == 0 || !finiteRect(dst) || dst.W <= 0 || dst.H <= 0 || c.A == 0 {
		return
	}
	p.FillPath(poly.WriteTo(path, dst), c)
}

// CornerDecorationRect returns the destination rectangle computed by
// DrawCornerDecoration for bounds and opts, or the zero rect when bounds is
// empty or non-finite.
func CornerDecorationRect(bounds ui.Rect, opts ...CornerDecorationOptions) ui.Rect {
	if len(opts) > 1 {
		panic("shape: CornerDecorationRect takes at most one CornerDecorationOptions")
	}
	var o CornerDecorationOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	return resolveCornerDecorationRect(bounds, o)
}

func resolveCornerDecorationRect(bounds ui.Rect, o CornerDecorationOptions) ui.Rect {
	if !finiteRect(bounds) || bounds.W <= 0 || bounds.H <= 0 {
		return ui.Rect{}
	}
	size := o.Size
	if !finitePos32(size) {
		scale := o.Scale
		if !finitePos32(scale) {
			scale = 0.72
		}
		shortSide := bounds.W
		if bounds.H < shortSide {
			shortSide = bounds.H
		}
		size = shortSide * scale
	}
	if !finitePos32(size) {
		return ui.Rect{}
	}
	overflow := o.Overflow
	if !finite32(overflow) || (overflow == 0 && !o.ExactOffset) {
		overflow = 0.22
	}
	shift := size * overflow
	dx := finiteOrZero32(o.OffsetX)
	dy := finiteOrZero32(o.OffsetY)
	if o.RTL {
		dx = -dx
	}

	var x, y float32
	switch o.Corner.resolve(o.RTL) {
	case CornerTopLeft:
		x = bounds.X - shift + dx
		y = bounds.Y - shift + dy
	case CornerTopRight:
		x = bounds.X + bounds.W - size + shift + dx
		y = bounds.Y - shift + dy
	case CornerBottomLeft:
		x = bounds.X - shift + dx
		y = bounds.Y + bounds.H - size + shift + dy
	default: // CornerBottomRight
		x = bounds.X + bounds.W - size + shift + dx
		y = bounds.Y + bounds.H - size + shift + dy
	}
	return ui.Rect{X: x, Y: y, W: size, H: size}
}

// DrawCornerDecoration paints poly anchored to a corner of bounds in color c,
// ideal for Expressive Bento card watermarks inside CardOptions.Backdrop or
// SurfaceOptions.Backdrop. It is pure and ghost-draw safe (reads no element
// state and requests no animation frames).
func DrawCornerDecoration(p *ui.Painter, bounds ui.Rect, poly *RoundedPolygon, c ui.Color, opts ...CornerDecorationOptions) {
	if len(opts) > 1 {
		panic("shape: DrawCornerDecoration takes at most one CornerDecorationOptions")
	}
	var o CornerDecorationOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	if p == nil || poly == nil || len(poly.cubics) == 0 || c.A == 0 {
		return
	}
	dst := resolveCornerDecorationRect(bounds, o)
	if dst.W <= 0 || dst.H <= 0 {
		return
	}
	path := o.Path
	if path == nil {
		path = &ui.Path{}
	}
	rot := finiteOrZero32(o.Rotation)
	if o.RTL {
		rot = -rot
	}
	strokeW := finiteOrZero32(o.StrokeWidth)
	if strokeW < 0 {
		strokeW = 0
	}
	clipR := finiteOrZero32(o.ClipRadius)
	if clipR < 0 {
		clipR = 0
	}

	drawShape := func() {
		out := poly.WriteTo(path, dst)
		if strokeW > 0 {
			p.StrokePath(out, strokeW, c)
			return
		}
		p.FillPath(out, c)
	}
	drawRotated := drawShape
	if rot != 0 {
		cx, cy := dst.X+dst.W*0.5, dst.Y+dst.H*0.5
		drawRotated = func() {
			p.Transform(ui.Rotation(rot), cx, cy, drawShape)
		}
	}
	if o.ClipToBounds || clipR > 0 {
		p.Clip(bounds, clipR, drawRotated)
		return
	}
	drawRotated()
}

// DrawMorph fills the morph between two shapes at progress, from 0 to 1, in
// dst, in the color c.
func DrawMorph(p *ui.Painter, m *Morph, progress float32, dst ui.Rect, c ui.Color) {
	if p == nil || m == nil || len(m.a) == 0 || !finiteRect(dst) || dst.W <= 0 || dst.H <= 0 {
		return
	}
	p.FillPath(m.AsPath(progress, dst), c)
}

// ClipShape runs fn with the painter clipped to the polygon drawn into dst.
// The polygon is normalized, as the built-in shapes are.
func ClipShape(p *ui.Painter, poly *RoundedPolygon, dst ui.Rect, fn func()) {
	ClipShapeTo(p, &ui.Path{}, poly, dst, fn)
}

// ClipShapeTo is ClipShape with a caller-owned path for repeated draws.
// The painter consumes the path before running fn, so fn can reuse the scratch
// path for a nested draw.
func ClipShapeTo(p *ui.Painter, path *ui.Path, poly *RoundedPolygon, dst ui.Rect, fn func()) {
	if p == nil || path == nil || poly == nil || len(poly.cubics) == 0 || !finiteRect(dst) || dst.W <= 0 || dst.H <= 0 || fn == nil {
		return
	}
	p.ClipPath(poly.WriteTo(path, dst), fn)
}
