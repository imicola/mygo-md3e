package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// TestGalleryVisualMatrix exercises both ends of each page. Exported images
// include platform fonts, so they are review artifacts, never pixel goldens.
func TestGalleryVisualMatrix(t *testing.T) {
	for _, v := range []struct {
		name           string
		dark, contrast int
		rtl            bool
	}{
		{"light", 0, 0, false}, {"dark", 1, 1, false}, {"hc-rtl", 1, int(tokens.ContrastHigh), true},
	} {
		t.Run(v.name, func(t *testing.T) {
			a := newApp()
			a.darkIdx, a.contrast, a.rtl, a.reduce = v.dark, v.contrast, v.rtl, true
			tt := ui.NewTester(a.view, 1440, 1000)
			tt.Frame()
			dir := os.Getenv("MD3E_EXPORT_BOARD_DIR")
			if dir != "" {
				dir = filepath.Join(dir, "gallery", v.name)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
			}
			for _, r := range galleryRoutes {
				gotoRoute(t, a, tt, r.path)
				for _, end := range []string{"top", "bottom"} {
					if end == "bottom" {
						wheelPage(tt, a, 1440, 1000, 20000)
					}
					checkHorizontalBounds(t, tt, r.path, 1440)
					checkNamed(t, tt, r.path)
					if dir != "" {
						f, err := os.Create(filepath.Join(dir, r.path[1:]+"-"+end+".png"))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						closeErr := f.Close()
						if err != nil {
							t.Fatal(err)
						}
						if closeErr != nil {
							t.Fatal(closeErr)
						}
					}
				}
			}
		})
	}
}
