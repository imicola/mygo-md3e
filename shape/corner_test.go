package shape_test

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/shape"
)

func TestDrawShapeAndDrawShapeTo(t *testing.T) {
	poly := shape.Cookie9Sided()
	var scratch ui.Path
	img := ui.Render(func(c *ui.Context) {
		ui.Row(c).Size(160, 80).Background(ui.RGB(255, 255, 255)).Children(func() {
			ui.Box(c).Size(80, 80).Draw(func(p *ui.Painter, r ui.Rect) {
				shape.DrawShape(p, poly, ui.Rect{X: r.X + 8, Y: r.Y + 8, W: 64, H: 64}, ui.RGB(220, 40, 40))
			})
			ui.Box(c).Size(80, 80).Draw(func(p *ui.Painter, r ui.Rect) {
				shape.DrawShapeTo(p, &scratch, poly, ui.Rect{X: r.X + 8, Y: r.Y + 8, W: 64, H: 64}, ui.RGB(220, 40, 40))
			})
		})
	}, 160, 80, 1)

	if !isRed(img, 40, 40) {
		t.Fatal("DrawShape did not fill center of Cookie9Sided")
	}
	if !isRed(img, 120, 40) {
		t.Fatal("DrawShapeTo did not fill center of Cookie9Sided")
	}
	if isRed(img, 2, 2) || isRed(img, 82, 2) {
		t.Fatal("DrawShape painted outside destination rect")
	}

	// Edge/nil/non-finite guards should be safe no-ops.
	ui.Render(func(c *ui.Context) {
		ui.Box(c).Size(40, 40).Draw(func(p *ui.Painter, r ui.Rect) {
			shape.DrawShape(nil, poly, r, ui.RGB(255, 0, 0))
			shape.DrawShape(p, nil, r, ui.RGB(255, 0, 0))
			shape.DrawShapeTo(p, nil, poly, r, ui.RGB(255, 0, 0))
			shape.DrawShape(p, poly, r, ui.Color{})
			shape.DrawShape(p, poly, ui.Rect{W: 0, H: 20}, ui.RGB(255, 0, 0))
			shape.DrawShape(p, poly, ui.Rect{W: float32(math.NaN()), H: 20}, ui.RGB(255, 0, 0))
		})
	}, 40, 40, 1)
}

func TestCornerDecorationRectCornersRTLAndGuards(t *testing.T) {
	bounds := ui.Rect{X: 10, Y: 20, W: 200, H: 100}

	// Default: CornerBottomRight, Scale 0.72 -> size 72, Overflow 0.22 -> shift 15.84.
	def := shape.CornerDecorationRect(bounds)
	if math.Abs(float64(def.W-72)) > 1e-4 || math.Abs(float64(def.H-72)) > 1e-4 {
		t.Fatalf("default rect size = %v x %v, want 72 x 72", def.W, def.H)
	}
	wantShift := float32(72 * 0.22)
	if math.Abs(float64(def.X-(10+200-72+wantShift))) > 1e-3 ||
		math.Abs(float64(def.Y-(20+100-72+wantShift))) > 1e-3 {
		t.Fatalf("default BottomRight rect = %+v", def)
	}

	// RTL mirrors CornerBottomRight -> bottom-left and negates OffsetX.
	rtl := shape.CornerDecorationRect(bounds, shape.CornerDecorationOptions{
		Corner:   shape.CornerBottomRight,
		RTL:      true,
		Size:     60,
		Overflow: 0.25,
		OffsetX:  8,
		OffsetY:  -4,
	})
	if math.Abs(float64(rtl.X-(10-15-8))) > 1e-3 || math.Abs(float64(rtl.Y-(20+100-60+15-4))) > 1e-3 {
		t.Fatalf("RTL mirrored BottomRight rect = %+v", rtl)
	}

	// ExactOffset keeps Overflow == 0 flush inside the corner.
	exactTL := shape.CornerDecorationRect(bounds, shape.CornerDecorationOptions{
		Corner:      shape.CornerTopLeft,
		Size:        40,
		ExactOffset: true,
	})
	if exactTL != (ui.Rect{X: 10, Y: 20, W: 40, H: 40}) {
		t.Fatalf("ExactOffset TopLeft rect = %+v, want {10 20 40 40}", exactTL)
	}

	exactTR := shape.CornerDecorationRect(bounds, shape.CornerDecorationOptions{
		Corner:      shape.CornerTopRight,
		Size:        40,
		ExactOffset: true,
	})
	if exactTR != (ui.Rect{X: 170, Y: 20, W: 40, H: 40}) {
		t.Fatalf("ExactOffset TopRight rect = %+v, want {170 20 40 40}", exactTR)
	}

	exactBL := shape.CornerDecorationRect(bounds, shape.CornerDecorationOptions{
		Corner:      shape.CornerBottomLeft,
		Size:        40,
		ExactOffset: true,
	})
	if exactBL != (ui.Rect{X: 10, Y: 80, W: 40, H: 40}) {
		t.Fatalf("ExactOffset BottomLeft rect = %+v, want {10 80 40 40}", exactBL)
	}

	// Non-finite inputs sanitize safely.
	nanRect := shape.CornerDecorationRect(bounds, shape.CornerDecorationOptions{
		Size:     float32(math.NaN()),
		Scale:    float32(math.Inf(1)),
		Overflow: float32(math.NaN()),
		OffsetX:  float32(math.NaN()),
		OffsetY:  float32(math.Inf(-1)),
	})
	if nanRect != def {
		t.Fatalf("non-finite options produced %+v, want default %+v", nanRect, def)
	}
	if empty := shape.CornerDecorationRect(ui.Rect{W: 0, H: 50}); empty != (ui.Rect{}) {
		t.Fatalf("zero-width bounds produced %+v, want empty", empty)
	}
	if nanBounds := shape.CornerDecorationRect(ui.Rect{W: float32(math.NaN()), H: 50}); nanBounds != (ui.Rect{}) {
		t.Fatalf("NaN bounds produced %+v, want empty", nanBounds)
	}
}

func TestDrawCornerDecorationClipRTLAndStroke(t *testing.T) {
	poly := shape.Circle()
	var scratch ui.Path
	bg := ui.RGB(245, 246, 250)

	// 1. Filled BottomRight watermark clipped to card rounded rect.
	img := ui.Render(func(c *ui.Context) {
		ui.Box(c).Size(200, 120).Background(bg).Draw(func(p *ui.Painter, r ui.Rect) {
			shape.DrawCornerDecoration(p, r, poly, ui.RGB(220, 40, 40), shape.CornerDecorationOptions{
				ClipToBounds: true,
				ClipRadius:   20,
				Rotation:     15,
				Path:         &scratch,
			})
		})
	}, 200, 120, 1)

	// Inside bottom-right area (well within 20 DIP corner arc): red watermark.
	if !isRed(img, 175, 95) {
		t.Fatal("bottom-right corner decoration did not paint inside card bounds")
	}
	// Very bottom-right rounded corner pixel (198, 118) outside 20 DIP arc: stays bg.
	if isRed(img, 198, 118) {
		t.Fatal("corner decoration bled outside ClipRadius")
	}
	// Top-left area stays clear background.
	if isRed(img, 30, 30) {
		t.Fatal("bottom-right corner decoration spilled into top-left content area")
	}

	// 2. RTL mirrors BottomRight -> BottomLeft.
	rtlImg := ui.Render(func(c *ui.Context) {
		ui.Box(c).Size(200, 120).Background(bg).Draw(func(p *ui.Painter, r ui.Rect) {
			shape.DrawCornerDecoration(p, r, poly, ui.RGB(220, 40, 40), shape.CornerDecorationOptions{
				RTL:          true,
				ClipToBounds: true,
				ClipRadius:   20,
				Path:         &scratch,
			})
		})
	}, 200, 120, 1)
	if !isRed(rtlImg, 25, 95) {
		t.Fatal("RTL corner decoration did not mirror to bottom-left")
	}
	if isRed(rtlImg, 175, 95) {
		t.Fatal("RTL corner decoration stayed on bottom-right")
	}

	// 3. StrokeWidth draws outline only, leaving the circle center bg.
	strokeImg := ui.Render(func(c *ui.Context) {
		ui.Box(c).Size(120, 120).Background(bg).Draw(func(p *ui.Painter, r ui.Rect) {
			shape.DrawCornerDecoration(p, r, poly, ui.RGB(220, 40, 40), shape.CornerDecorationOptions{
				Corner:       shape.CornerTopLeft,
				Size:         60,
				ExactOffset:  true,
				StrokeWidth:  3,
				ClipToBounds: true,
			})
		})
	}, 120, 120, 1)
	if isRed(strokeImg, 30, 30) {
		t.Fatal("stroked corner decoration filled its interior center")
	}
	if !pixelNearRed(strokeImg, 30, 1) {
		t.Fatal("stroked corner decoration did not paint circle top outline")
	}

	// Panic on > 1 CornerDecorationOptions.
	defer func() {
		if recover() == nil {
			t.Fatal("DrawCornerDecoration with 2 options did not panic")
		}
	}()
	ui.Render(func(c *ui.Context) {
		ui.Box(c).Size(40, 40).Draw(func(p *ui.Painter, r ui.Rect) {
			shape.DrawCornerDecoration(p, r, poly, ui.RGB(255, 0, 0),
				shape.CornerDecorationOptions{}, shape.CornerDecorationOptions{})
		})
	}, 40, 40, 1)
}

func pixelNearRed(img *image.RGBA, x, y int) bool {
	c := img.RGBAAt(x, y)
	return c.R > 180 && c.G < 140 && c.B < 140
}
