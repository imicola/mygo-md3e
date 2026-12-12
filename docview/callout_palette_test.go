package docview

import (
	"testing"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

func TestCalloutContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, level := range []tokens.Contrast{tokens.ContrastStandard, tokens.ContrastMedium, tokens.ContrastHigh} {
			th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{Dark: dark, Contrast: level})
			for kind := CalloutNote; kind <= CalloutCaution; kind++ {
				p := calloutPaletteFor(th, kind)
				text, icon := 4.5, 3.0
				if level == tokens.ContrastHigh {
					text, icon = 7, 4.5
				}
				if (p.border.A > 0) != (level == tokens.ContrastHigh) || tokens.ContrastRatio(p.headerInk, p.container) < text || tokens.ContrastRatio(p.onContainer, p.container) < text || tokens.ContrastRatio(p.accent, p.container) < icon {
					t.Errorf("%v dark=%t tier=%v body %.2f title %.2f icon %.2f", kind, dark, level, tokens.ContrastRatio(p.onContainer, p.container), tokens.ContrastRatio(p.headerInk, p.container), tokens.ContrastRatio(p.accent, p.container))
				}
			}
		}
	}
}
