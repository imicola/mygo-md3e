package md3e

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

type dropZoneVisualKey struct{}

type dropZoneVisualState struct {
	ramp       paintRamp
	lastActive float32
}

// DropZoneOptions configures an in-process typed [DropZone] target.
type DropZoneOptions[T any] struct {
	// Label sets the accessible landmark name for the drop region.
	Label string
	// Hint is rendered when content is nil. Defaults to "Drop item here".
	Hint string
	// ShapeScale overrides the container corner radius token. Zero defaults
	// to tokens.ShapeLarge.
	ShapeScale tokens.ShapeScale
	// CanAccept filters dragged payloads of type T before activating the
	// zone or accepting drops. Nil accepts all payloads of type T.
	CanAccept func(T) bool
	// OnDrop is invoked once when an accepted payload of type T is dropped.
	OnDrop func(T)
	// Disabled prevents drag acceptance, visual activation, and drops.
	Disabled bool
}

// DropZone builds an MD3E drop target for in-process dragged values of type T
// (from Element.Drag), bridging upstream ui.DragOver[T] and ui.Drop[T].
//
// Hover/active transitions animate smoothly in the DrawOver paint layer via
// the standard 140ms O / 180ms O ramp and snap immediately under ReduceMotion.
func DropZone[T any](c *ui.Context, content func(active bool), opts ...DropZoneOptions[T]) ui.Element {
	var o DropZoneOptions[T]
	if len(opts) > 0 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	label := labelOr(o.Label, "Drop zone")
	zone := newDropZoneContainer(c, label, o.Disabled)

	var active bool
	var droppedVal T
	var hasDropped bool
	if !o.Disabled {
		if v, ok := ui.DragOver[T](zone); ok && (o.CanAccept == nil || o.CanAccept(v)) {
			active = true
		}
		if v, ok := ui.Drop[T](zone); ok && (o.CanAccept == nil || o.CanAccept(v)) {
			droppedVal = v
			hasDropped = true
		}
	}

	finishDropZoneShell(c, th, zone, dropZoneShellConfig{
		shapeScale:  o.ShapeScale,
		active:      active,
		disabled:    o.Disabled,
		defaultHint: labelOr(o.Hint, "Drop item here"),
		content:     content,
	})

	if hasDropped && o.OnDrop != nil {
		o.OnDrop(droppedVal)
	}
	return zone
}

// FileDropZoneOptions configures an OS file drop target built by [FileDropZone].
type FileDropZoneOptions struct {
	// Label sets the accessible landmark name for the file drop region.
	Label string
	// Hint is rendered when content is nil. Defaults to "Drop files here".
	Hint string
	// ShapeScale overrides the container corner radius token. Zero defaults
	// to tokens.ShapeLarge.
	ShapeScale tokens.ShapeScale
	// Extensions optionally filters dropped file paths by case-insensitive
	// suffix (for example ".md" or "png"). Empty accepts all files.
	Extensions []string
	// OnDropFiles is invoked when at least one matching file is dropped.
	OnDropFiles func([]string)
	// Disabled prevents OS file drag highlight and drop delivery.
	Disabled bool
}

// FileDropZone builds an MD3E drop target for files dragged from the OS
// (bridging Element.FileDragOver and Element.DroppedFiles) with optional
// case-insensitive extension filtering.
func FileDropZone(c *ui.Context, content func(active bool), opts ...FileDropZoneOptions) ui.Element {
	var o FileDropZoneOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	label := labelOr(o.Label, "File drop zone")
	zone := newDropZoneContainer(c, label, o.Disabled)

	var active bool
	var matchedFiles []string
	if !o.Disabled {
		active = zone.FileDragOver()
		if dropped := zone.DroppedFiles(); len(dropped) > 0 {
			matchedFiles = filterDroppedFiles(dropped, o.Extensions)
		}
	}

	subHint := ""
	if exts := normalizeDropExtensions(o.Extensions); len(exts) > 0 {
		subHint = strings.Join(exts, ", ")
	}
	finishDropZoneShell(c, th, zone, dropZoneShellConfig{
		shapeScale:  o.ShapeScale,
		active:      active,
		disabled:    o.Disabled,
		defaultHint: labelOr(o.Hint, "Drop files here"),
		subHint:     subHint,
		content:     content,
	})

	if len(matchedFiles) > 0 && o.OnDropFiles != nil {
		o.OnDropFiles(matchedFiles)
	}
	return zone
}

// PaintDropInsertionLine paints an MD3E 2 DIP Primary drop insertion indicator
// with 4 DIP circular end caps along r (horizontal when vertical is false,
// vertical when vertical is true). Non-finite or zero-span bounds are ignored.
func PaintDropInsertionLine(p *ui.Painter, r ui.Rect, th *Theme, vertical bool) {
	if p == nil || !isFiniteF32(r.X) || !isFiniteF32(r.Y) || !isFiniteNonNegativeF32(r.W) || !isFiniteNonNegativeF32(r.H) {
		return
	}
	if (!vertical && r.W <= 0) || (vertical && r.H <= 0) {
		return
	}
	if th == nil {
		th = DefaultTheme(nil)
	}
	col := th.Colors.Primary
	if col.A == 0 {
		return
	}

	const capDiam = float32(4)
	const capRad = float32(2)
	const barThick = float32(2)

	if vertical {
		cx := r.X + r.W*0.5
		barY := r.Y
		barH := r.H
		if r.H >= capDiam {
			barY = r.Y + 1
			barH = r.H - 2
		}
		p.Fill(ui.Rect{X: cx - barThick*0.5, Y: barY, W: barThick, H: barH}, col, 1)
		p.Fill(ui.Rect{X: cx - capRad, Y: r.Y, W: capDiam, H: capDiam}, col, capRad)
		if r.H >= capDiam {
			p.Fill(ui.Rect{X: cx - capRad, Y: r.Y + r.H - capDiam, W: capDiam, H: capDiam}, col, capRad)
		}
		return
	}

	cy := r.Y + r.H*0.5
	barX := r.X
	barW := r.W
	if r.W >= capDiam {
		barX = r.X + 1
		barW = r.W - 2
	}
	p.Fill(ui.Rect{X: barX, Y: cy - barThick*0.5, W: barW, H: barThick}, col, 1)
	p.Fill(ui.Rect{X: r.X, Y: cy - capRad, W: capDiam, H: capDiam}, col, capRad)
	if r.W >= capDiam {
		p.Fill(ui.Rect{X: r.X + r.W - capDiam, Y: cy - capRad, W: capDiam, H: capDiam}, col, capRad)
	}
}

type dropZoneShellConfig struct {
	shapeScale  tokens.ShapeScale
	active      bool
	disabled    bool
	defaultHint string
	subHint     string
	content     func(active bool)
}

func newDropZoneContainer(c *ui.Context, label string, disabled bool) ui.Element {
	zone := ui.Column(c).
		Role(ui.RoleRegion).
		Label(label)
	if disabled {
		zone.AccessDisabled(true)
	}
	return zone
}

func finishDropZoneShell(c *ui.Context, th *Theme, zone ui.Element, cfg dropZoneShellConfig) {
	cs := th.Colors
	scale := cfg.shapeScale
	if scale == tokens.ShapeNone {
		scale = tokens.ShapeLarge
	}
	radius := th.Shapes.Radius(scale)

	bg := cs.SurfaceContainerLow
	if cfg.disabled {
		bg = cs.SurfaceContainerLow.Alpha(0.6)
	}
	zone.Padding(12).Radius(radius).Background(bg)

	visual := ui.Local(zone, dropZoneVisualKey{}, func() dropZoneVisualState {
		return dropZoneVisualState{}
	})
	target := float32(0)
	if cfg.active && !cfg.disabled {
		target = 1
	}

	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	hc := th.Contrast >= tokens.ContrastHigh || c.Preferences().HighContrast
	disabled := cfg.disabled
	restBorder := cs.OutlineVariant
	if hc {
		restBorder = cs.Outline
	}
	if disabled {
		restBorder = cs.OutlineVariant.Alpha(0.38)
	}
	activeTint := cs.PrimaryContainer
	activeBorder := cs.Primary

	zone.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !isFiniteF32(r.X) || !isFiniteF32(r.Y) || r.W <= 0 || r.H <= 0 {
			return
		}
		mix := visual.lastActive
		if zone.Valid() {
			val, rem := visual.ramp.sample(p.Now(), target, reduce)
			visual.lastActive = val
			mix = val
			if rem > 0 {
				requestPaintStep(p, rem)
			}
		}
		if disabled {
			mix = 0
		}

		if mix > 0.005 {
			washAlpha := float32(0.24) * mix
			if hc {
				washAlpha = 0.34 * mix
			}
			p.Fill(r, activeTint.Alpha(washAlpha), radius)
		}

		borderRect := dropZoneInsetRect(r, 0.75)
		borderRad := max(0, radius-0.75)
		if mix < 0.995 && restBorder.A > 0 {
			p.StrokeDashed(borderRect, restBorder.Alpha(1-mix), borderRad, 1.5)
		}
		if mix > 0.005 && activeBorder.A > 0 {
			activeRect := dropZoneInsetRect(r, 1)
			activeRad := max(0, radius-1)
			p.Stroke(activeRect, activeBorder.Alpha(mix), activeRad, 2)
		}
	})

	zone.Children(func() {
		if cfg.content != nil {
			cfg.content(cfg.active && !cfg.disabled)
			return
		}
		hintInk := cs.OnSurfaceVariant
		if cfg.active && !cfg.disabled {
			hintInk = cs.Primary
		} else if cfg.disabled {
			hintInk = cs.OnSurface.Alpha(0.38)
		}
		ui.Column(c).
			Fill().
			Gap(6).
			Padding(8).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Children(func() {
				drawIconBox(c, mdicon.Add.Draw, 22, hintInk)
				hintTxt := ui.Text(c, cfg.defaultHint).TextColor(hintInk)
				applyTypeStyleWithTheme(th, hintTxt, tokens.BodyMedium)
				if cfg.subHint != "" {
					sub := ui.Text(c, cfg.subHint).TextColor(hintInk.Alpha(0.85))
					applyTypeStyleWithTheme(th, sub, tokens.LabelMedium)
				}
			})
	})
}

func dropZoneInsetRect(r ui.Rect, inset float32) ui.Rect {
	w := max(0, r.W-2*inset)
	h := max(0, r.H-2*inset)
	return ui.Rect{
		X: r.X + inset,
		Y: r.Y + inset,
		W: w,
		H: h,
	}
}

func normalizeDropExtensions(exts []string) []string {
	if len(exts) == 0 {
		return nil
	}
	out := make([]string, 0, len(exts))
	for _, ext := range exts {
		ext = strings.TrimSpace(strings.ToLower(ext))
		if ext == "" {
			continue
		}
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		out = append(out, ext)
	}
	return out
}

func filterDroppedFiles(paths, exts []string) []string {
	norm := normalizeDropExtensions(exts)
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		if p == "" {
			continue
		}
		if len(norm) == 0 {
			out = append(out, p)
			continue
		}
		lp := strings.ToLower(p)
		for _, ext := range norm {
			if strings.HasSuffix(lp, ext) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

func isFiniteF32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}
