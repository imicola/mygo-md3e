package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// motionPage holds the progress console's value and L1-L5 choreography lab state.
type motionPage struct {
	value         float64
	ready         bool
	l1Taps        int
	l2PopoverOpen bool
	l3DialogOpen  bool
	l4Expanded    bool
	l5Scene       int
	l5Mode        int // 0=FadeThrough, 1=SharedAxisX
}

func (p *motionPage) ensure() {
	if !p.ready {
		p.ready, p.value = true, 0.4
	}
}

// springTokens are the spring channels the page plots.
var springTokens = []motion.Token{
	motion.FastSpatial, motion.DefaultSpatial, motion.SlowSpatial,
	motion.FastEffects, motion.DefaultEffects, motion.SlowEffects,
}

// motionPageView shows the spring physics, the loading indicators and the
// four progress indicators.
func (a *app) motionPageView(c *ui.Context) {
	th := md3e.CurrentTheme(c)
	p := &a.motionPage
	p.ensure()

	page(c, "Motion & Indicators",
		"MD3E spring physics as ζ → c conversions, the shape-morphing loading indicator, and the linear, wavy and circular progress families.",
		func() {
			section(c, "Spring tokens", func() {
				caption(c, fmt.Sprintf("%s scheme · damping computed as c = 2ζ√k, never a raw damping ratio.",
					a.scheme()))
				ui.Row(c).Wrap().Gap(10).Children(func() {
					for _, token := range springTokens {
						drawSpringCard(c, th, a.scheme(), token)
					}
				})
			})

			section(c, "Timing curves (O / I / S)", func() {
				caption(c, "Canonical cubic Bézier timing tokens with 25% / 50% / 75% quarter-point markers.")
				cs := th.Colors
				ui.Row(c).Wrap().Gap(12).Children(func() {
					drawBezierCurveCard(c, cs, "Curve O · Enter / Shift", "(0.20, 0, 0, 1) · 140–240ms",
						0.20, 0, 0, 1, cs.Primary)
					drawBezierCurveCard(c, cs, "Curve I · Monotonic Exit", "(0.40, 0, 1, 1) · 130–180ms",
						0.40, 0, 1, 1, cs.Tertiary)
					drawBezierCurveCard(c, cs, "Curve S · Symmetric", "(0.20, 0, 0.20, 1) · State & Progress",
						0.20, 0, 0.20, 1, cs.Secondary)
				})
			})

			section(c, "L1–L5 choreography lab", func() {
				caption(c, "Interactive motion tiers from micro-surface ripples (L1) through full scene sequencing (L5).")
				cs := th.Colors
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
						if md3e.Button(c.Key("lab-l1"), fmt.Sprintf("Tap L1 feedback (%d)", p.l1Taps), md3e.ButtonOptions{
							Variant: md3e.ButtonTonal, Size: tokens.SizeS,
						}).Clicked() {
							p.l1Taps++
						}

						l2Btn := md3e.Button(c.Key("lab-l2"), "Preview L2 popover", md3e.ButtonOptions{
							Variant: md3e.ButtonTonal, Size: tokens.SizeS,
						})
						if l2Btn.Clicked() {
							p.l2PopoverOpen = !p.l2PopoverOpen
						}
						md3e.Popover(c.Key("lab-l2-pop"), l2Btn, &p.l2PopoverOpen, func() {
							ui.Column(c).Padding(4).Gap(4).Children(func() {
								md3e.Text(c, "L2 · 180ms O / 130ms I", tokens.LabelLarge, true)
								md3e.Text(c, "Anchored popover with automatic Flip along viewport edges.", tokens.BodySmall)
							})
						}, md3e.PopoverOptions{Label: "L2 choreography popover", MinWidth: 210})

						if md3e.Button(c.Key("lab-l3"), "Preview L3 dialog", md3e.ButtonOptions{
							Variant: md3e.ButtonOutlined, Size: tokens.SizeS,
						}).Clicked() {
							p.l3DialogOpen = true
						}
					})

					md3e.Collapsible(c.Key("lab-l4"), "Toggle L4 details (240ms O / 180ms I)", &p.l4Expanded, func() {
						md3e.Text(c, "L4 structural collapse reveals/hides container height cleanly with ReduceMotion instant jump.", tokens.BodySmall).
							TextColor(cs.OnSurfaceVariant)
					})

					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
							if md3e.Button(c.Key("lab-l5-next"), "Cycle L5 scene", md3e.ButtonOptions{
								Variant: md3e.ButtonFilled, Size: tokens.SizeXS,
							}).Clicked() {
								p.l5Scene = (p.l5Scene + 1) % 3
							}
							md3e.SegmentedTabs(c.Key("lab-l5-mode"), []md3e.TabItem{
								{Label: "FadeThrough"},
								{Label: "SharedAxis"},
							}, md3e.PillTabsOptions{
								Selected: &p.l5Mode,
								Label:    "L5 transition mode",
							})
						})

						mode := md3e.TransitionFadeThrough
						if p.l5Mode == 1 {
							mode = md3e.TransitionSharedAxisX
						}
						sceneTitles := []string{"Scene 1 · Tonal Focus", "Scene 2 · Staggered Chips", "Scene 3 · Restored Baseline"}
						md3e.PageTransition(c.Key("lab-l5-stage"), p.l5Scene, func() {
							md3e.Surface(c, md3e.SurfaceOptions{
								Color:      cs.SurfaceContainerHigh,
								ShapeScale: tokens.ShapeMedium,
							}).FillWidth().Padding(12).Row().Gap(10).Wrap().AlignItems(ui.Center).Children(func() {
								md3e.Text(c, sceneTitles[p.l5Scene], tokens.TitleSmall, true)
								for idx := range 3 {
									md3e.Tag(c, fmt.Sprintf("Step %d.%d", p.l5Scene+1, idx+1), md3e.TagOptions{
										Tone: md3e.TonePrimary,
									})
								}
							})
						}, md3e.TransitionOptions{Mode: mode}).FillWidth()
					})
				})

				md3e.ConfirmDialog(c.Key("lab-l3-dialog"), &p.l3DialogOpen, md3e.ConfirmDialogOptions{
					Headline:       "L3 Spatial Dialog",
					SupportingText: "Enters with DefaultSpatial spring and exits monotonically along 160ms Curve I.",
					ConfirmLabel:   "Close dialog",
					CancelLabel:    "Dismiss",
					DismissOnScrim: true,
				})
			})

			section(c, "Loading indicators", func() {
				caption(c, "Standard and contained styles; they follow ReduceMotion in the header.")
				ui.Row(c).Wrap().Gap(20).AlignItems(ui.Center).Children(func() {
					md3e.LoadingIndicator(c, md3e.LoadingOptions{Style: md3e.LoadingStandard, Size: 32, Label: "Loading standard small"})
					md3e.LoadingIndicator(c, md3e.LoadingOptions{Style: md3e.LoadingStandard, Size: 56, Label: "Loading standard large"})
					md3e.LoadingIndicator(c, md3e.LoadingOptions{Style: md3e.LoadingContained, Size: 40, Label: "Loading contained small"})
					md3e.LoadingIndicator(c, md3e.LoadingOptions{Style: md3e.LoadingContained, Size: 72, Label: "Loading contained large"})
				})
			})

			section(c, "Progress console", func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
					md3e.Text(c, "0%", tokens.LabelSmall).TextColor(th.Colors.OnSurfaceVariant)
					md3e.Slider(c.Key("progress-value"), &p.value, 0, 1, md3e.SliderOptions{
						Label: "Progress value", Step: 0.01,
						FormatLabel: func(v float64) string { return fmt.Sprintf("%.0f%%", v*100) },
					}).Grow(1)
					md3e.Text(c, "100%", tokens.LabelSmall).TextColor(th.Colors.OnSurfaceVariant)
				})
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					md3e.Text(c, "Linear · determinate", tokens.LabelMedium, true)
					md3e.LinearProgress(c, p.value, md3e.ProgressOptions{Label: "Linear progress"})
					md3e.Text(c, "Linear wavy · determinate", tokens.LabelMedium, true)
					md3e.LinearWavyProgress(c, p.value, md3e.ProgressOptions{Label: "Wavy linear progress"})
					md3e.Text(c, "Linear · indeterminate", tokens.LabelMedium, true)
					md3e.LinearProgress(c, -1, md3e.ProgressOptions{Label: "Indeterminate linear progress"})
					md3e.Text(c, "Linear wavy · indeterminate", tokens.LabelMedium, true)
					md3e.LinearWavyProgress(c, -1, md3e.ProgressOptions{Label: "Indeterminate wavy linear progress"})
				})
				ui.Row(c).Wrap().Gap(24).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						md3e.CircularProgress(c, p.value, md3e.ProgressOptions{Label: "Circular progress", Size: 64})
						caption(c, "Circular")
					})
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						md3e.CircularWavyProgress(c, p.value, md3e.ProgressOptions{Label: "Wavy circular progress", Size: 64})
						caption(c, "Wavy circular")
					})
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						md3e.CircularProgress(c, -1, md3e.ProgressOptions{Label: "Indeterminate circular progress", Size: 64})
						caption(c, "Indeterminate")
					})
					ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
						md3e.CircularWavyProgress(c, -1, md3e.ProgressOptions{Label: "Indeterminate wavy circular progress", Size: 64})
						caption(c, "Indeterminate wavy")
					})
				})
			})
		})
}

// drawSpringCard plots one spring token's response.
func drawSpringCard(c *ui.Context, th *md3e.Theme, scheme motion.Scheme, token motion.Token) {
	cs := th.Colors
	spec := motion.SpecOf(scheme, token)
	ui.Column(c).Width(232).Height(150).Padding(12).Gap(6).Radius(16).
		Background(cs.SurfaceContainerLowest).Border(1, cs.OutlineVariant.Alpha(0.55)).Children(func() {
		md3e.Text(c, spec.Token.String(), tokens.TitleSmall, true)
		md3e.Text(c, fmt.Sprintf("ζ %.2f · k %.0f · c %.1f", spec.DampingRatio, spec.Stiffness, spec.Damping()),
			tokens.LabelSmall).TextColor(cs.OnSurfaceVariant)
		md3e.Text(c, fmt.Sprintf("settles in %d ms", spec.SettleTime().Milliseconds()),
			tokens.LabelSmall).TextColor(cs.Tertiary)
		ui.Box(c).FillWidth().Grow(1).MinHeight(60).Draw(func(p *ui.Painter, r ui.Rect) {
			drawSpringCurve(p, r, spec, cs)
		})
	})
}

// drawSpringCurve draws progress over a 750 ms window with reference lines at
// 0 and 1.
func drawSpringCurve(p *ui.Painter, r ui.Rect, spec motion.Spec, cs tokens.ColorScheme) {
	pad := float32(6)
	w, h := r.W-2*pad, r.H-2*pad
	if w <= 8 || h <= 8 {
		return
	}
	yOf := func(v float64) float32 {
		return r.Y + pad + h*float32(1-v/1.2)
	}
	p.Line(r.X+pad, yOf(0), r.X+pad+w, yOf(0), 1, cs.OutlineVariant)
	p.Line(r.X+pad, yOf(1), r.X+pad+w, yOf(1), 1, cs.Outline.Alpha(0.6))
	opts := spec.SpringOptions()
	var path ui.Path
	const samples = 72
	for i := 0; i <= samples; i++ {
		frac := float64(i) / samples
		v := opts.Progress(time.Duration(frac*750) * time.Millisecond)
		x := r.X + pad + w*float32(frac)
		if i == 0 {
			path.MoveTo(x, yOf(v))
		} else {
			path.LineTo(x, yOf(v))
		}
	}
	p.StrokePath(&path, 2, cs.Tertiary)
}

func drawBezierCurveCard(
	c *ui.Context,
	cs tokens.ColorScheme,
	title, subtitle string,
	x1, y1, x2, y2 float64,
	stroke ui.Color,
) {
	ui.Column(c).Width(210).Padding(12).Gap(8).Radius(16).
		Background(cs.SurfaceContainer).Border(1, cs.OutlineVariant.Alpha(0.45)).
		Children(func() {
			md3e.Text(c, title, tokens.TitleSmall, true)
			md3e.Text(c, subtitle, tokens.LabelSmall).TextColor(cs.OnSurfaceVariant)
			ui.Box(c).FillWidth().Height(84).Radius(10).
				Background(cs.SurfaceContainerLowest).
				Draw(func(p *ui.Painter, r ui.Rect) {
					pad := float32(8)
					w, h := r.W-2*pad, r.H-2*pad
					if w <= 8 || h <= 8 {
						return
					}
					p.Line(r.X+pad, r.Y+pad+h, r.X+pad+w, r.Y+pad+h, 1, cs.OutlineVariant)
					p.Line(r.X+pad, r.Y+pad, r.X+pad+w, r.Y+pad, 1, cs.Outline.Alpha(0.5))

					var path ui.Path
					const samples = 48
					for i := 0; i <= samples; i++ {
						u := float64(i) / samples
						bx, by := cubicBezierXY(x1, y1, x2, y2, u)
						px := r.X + pad + w*float32(bx)
						py := r.Y + pad + h*float32(1-by)
						if i == 0 {
							path.MoveTo(px, py)
						} else {
							path.LineTo(px, py)
						}
					}
					p.StrokePath(&path, 2, stroke)

					for _, q := range []float64{0.25, 0.50, 0.75} {
						bx, by := cubicBezierXY(x1, y1, x2, y2, q)
						px := r.X + pad + w*float32(bx)
						py := r.Y + pad + h*float32(1-by)
						p.Fill(ui.Rect{X: px - 2.5, Y: py - 2.5, W: 5, H: 5}, stroke, 2.5)
					}
				})
		})
}

func cubicBezierXY(x1, y1, x2, y2, t float64) (float64, float64) {
	u := 1 - t
	tt := t * t
	uu := u * u
	ttt := tt * t
	b1 := 3 * uu * t
	b2 := 3 * u * tt
	return b1*x1 + b2*x2 + ttt, b1*y1 + b2*y2 + ttt
}
