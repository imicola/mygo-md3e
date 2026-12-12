package charts

import (
	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

// Fill the widest remaining hue interval. Anchors and fallback colors share
// one sequence so a missing Tertiary never consumes a later slot twice.
func seriesHue(anchors [10]float64, n, index int) float64 {
	if index >= len(anchors) {
		return tokens.SanitizeDegrees(anchors[0] + float64(index-9)*137.50776405003785)
	}
	for n <= index {
		gap, start := 0.0, 0.0
		for _, a := range anchors[:n] {
			nearest := 360.0
			for _, b := range anchors[:n] {
				if d := tokens.SanitizeDegrees(b - a); d > 0 && d < nearest {
					nearest = d
				}
			}
			if nearest > gap {
				gap, start = nearest, a
			}
		}
		anchors[n] = tokens.SanitizeDegrees(start + gap/2)
		n++
	}
	return anchors[index]
}

func seriesRatio(th *md3e.Theme) float64 {
	if th.Contrast >= tokens.ContrastHigh {
		return 4.5
	}
	if th.Contrast >= tokens.ContrastMedium {
		return 3.5
	}
	return 3
}

// Keep contextual data legible when another series is selected. Preserve
// caller colors if they have no contrast headroom for additional fading.
func contextualInk(th *md3e.Theme, col ui.Color) ui.Color {
	if th.Contrast >= tokens.ContrastHigh {
		return col
	}
	bg := md3e.SurfaceColorForElevation(th, tokens.Level1)
	for _, alpha := range [...]float32{0.7, 0.8, 0.9} {
		faded := col.Alpha(alpha)
		if tokens.ContrastRatio(faded.Over(bg), bg) >= seriesRatio(th) {
			return faded
		}
	}
	return col
}

// SeriesColor returns an HCT-harmonized color for series index under th.
//
// Slots 0..2 prefer distinct hues from Primary, Tertiary, and Secondary so single-
// and dual-series charts blend naturally with the active MD3E theme. Higher
// slots rotate cleanly around the HCT hue wheel while enforcing WCAG 2.1
// graphical contrast (>= 3.0:1 standard, >= 3.5:1 medium, >= 4.5:1 in high
// contrast) against the card surface. Monochrome themes preserve neutral tonal
// separation instead of injecting synthetic chroma.
//
// SeriesColor performs no heap allocations.
func SeriesColor(th *md3e.Theme, index int) ui.Color {
	if th == nil {
		th = md3e.DefaultTheme(nil)
	}
	if index < 0 {
		index = 0
	}

	cs := th.Colors
	bg := md3e.SurfaceColorForElevation(th, tokens.Level1)
	if bg.A == 0 {
		bg = cs.Surface
	}
	if bg.A == 0 {
		if th.Dark {
			bg = ui.RGB(0x14, 0x12, 0x18)
		} else {
			bg = ui.RGB(0xF7, 0xF2, 0xFA)
		}
	}

	minRatio := seriesRatio(th)
	primary := cs.Primary
	if primary.A == 0 {
		primary = md3e.DefaultSeedColor
	}
	primaryHCT := tokens.HCTFromColor(primary)
	monochrome := primaryHCT.Chroma < 4.0

	if monochrome {
		return monochromeSeriesColor(th.Dark, bg, minRatio, index)
	}

	if index == 0 {
		return ensureSeriesContrast(primary, bg, th.Dark, minRatio)
	}
	anchors := [10]float64{primaryHCT.Hue}
	n := 1
	for i, col := range [...]ui.Color{cs.Tertiary, cs.Secondary} {
		if index < i+1 {
			break
		}
		h := tokens.HCTFromColor(col)
		usable := col.A > 0 && h.Chroma >= 4
		for _, a := range anchors[:n] {
			usable = usable && hueDelta(h.Hue, a) >= 28
		}
		if usable {
			anchors[n] = h.Hue
			if index == n {
				if i == 1 && h.Chroma < 28 {
					h.Chroma = 38
					col = h.ToColor()
				}
				return ensureSeriesContrast(col, bg, th.Dark, minRatio)
			}
		} else {
			anchors[n] = seriesHue(anchors, n, n)
		}
		n++
	}
	hue := seriesHue(anchors, n, index)
	chroma := 52.0
	tone := 44.0
	if th.Dark {
		chroma = 48.0
		tone = 78.0
		if th.Contrast >= tokens.ContrastHigh {
			chroma = 56.0
			tone = 86.0
		}
	} else if th.Contrast >= tokens.ContrastHigh {
		chroma = 60.0
		tone = 30.0
	}
	// Gently stagger tone on wrap-around slots (> 10 series) so even huge
	// charts stay separable.
	if cycle := index / 10; cycle > 0 {
		delta := float64((cycle%3)-1) * 8.0
		if th.Dark {
			tone = clampF64(tone+delta, 66, 92)
		} else {
			tone = clampF64(tone+delta, 24, 52)
		}
	}

	col := tokens.HCT{Hue: hue, Chroma: chroma, Tone: tone}.ToColor()
	return ensureSeriesContrast(col, bg, th.Dark, minRatio)
}

// SeriesPalette returns n HCT-harmonized series colors derived from th.
func SeriesPalette(th *md3e.Theme, n int) []ui.Color {
	if n <= 0 {
		return nil
	}
	out := make([]ui.Color, n)
	for i := range n {
		out[i] = SeriesColor(th, i)
	}
	return out
}

func monochromeSeriesColor(dark bool, bg ui.Color, minRatio float64, index int) ui.Color {
	var tones [8]float64
	if dark {
		tones = [8]float64{92, 78, 66, 85, 72, 98, 81, 89}
	} else {
		tones = [8]float64{18, 34, 46, 26, 40, 10, 30, 22}
	}
	t := tones[index%len(tones)]
	col := tokens.HCT{Hue: 0, Chroma: 0, Tone: t}.ToColor()
	return ensureSeriesContrast(col, bg, dark, minRatio)
}

func hueDelta(a, b float64) float64 {
	d := tokens.SanitizeDegrees(a - b)
	if d > 180 {
		d = 360 - d
	}
	return d
}

// ensureSeriesContrast nudges col's HCT Tone away from bg until its WCAG
// contrast ratio meets minRatio.
func ensureSeriesContrast(col, bg ui.Color, dark bool, minRatio float64) ui.Color {
	if tokens.ContrastRatio(col, bg) >= minRatio {
		return col
	}
	h := tokens.HCTFromColor(col)
	step := -4.0
	if dark {
		step = 4.0
	}
	for range 20 {
		h.Tone = clampF64(h.Tone+step, 2, 98)
		candidate := h.ToColor()
		if tokens.ContrastRatio(candidate, bg) >= minRatio {
			return candidate
		}
		if (dark && h.Tone >= 98) || (!dark && h.Tone <= 2) {
			return candidate
		}
	}
	return h.ToColor()
}
