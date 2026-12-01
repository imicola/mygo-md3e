package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

// ToastStackOptions configures ToastStack.
type ToastStackOptions struct {
	// Corner sets the screen corner or edge anchor where notifications stack.
	// When nil, ui.AnchorBottomEnd is used (following RTL layout direction).
	// Explicit physical anchors such as ui.AnchorTopLeft or ui.AnchorBottomLeft
	// stay pinned to that physical side even under RightToLeft.
	Corner *ui.Anchor
	// MaxWidth caps each toast card's width in DIP (default 360, further
	// clamped to winW - 32 on narrow viewports).
	MaxWidth float32
}

type (
	snackbarToastData struct {
		showClose  bool
		doubleLine bool
	}
	toastContainerKey struct {
		atTop bool
		align ui.Align
		rtl   bool
	}
)

// PostSnackbar enqueues a SnackbarOptions notification into the window's shared
// ToastViewportBase stack (rendered by ToastStack), returning its toast ID.
// Duration <= 0 normalizes to the 4s MD3 snackbar default; ShowClose and
// DoubleLine are preserved via Toast.Data. Existing SnackbarHost / SnackbarState
// queues remain unaffected.
func PostSnackbar(c *ui.Context, message SnackbarOptions) string {
	if c == nil {
		return ""
	}
	dur := message.Duration
	if dur <= 0 {
		dur = snackbarDefaultDuration
	}
	return c.AddToast(ui.Toast{
		Title:    message.Message,
		Timeout:  dur,
		Action:   message.ActionLabel,
		OnAction: message.OnAction,
		Data: snackbarToastData{
			showClose:  message.ShowClose,
			doubleLine: message.DoubleLine,
		},
	})
}

// ToastStack mounts the window's Material Design 3 Expressive concurrent toast
// notification viewport via ui.ToastViewportBase. Call once per view (including
// when zero toasts are active so the final toast finishes its exit transition).
//
// ToastStack enforces a 3-visible cap while older overflow toasts continue
// counting down, supports hover/focus timer pause, same-ID replacement, click
// pass-through on surrounding empty space, non-focus-stealing coexistence with
// modals/editors, L2 180ms Curve O / 130ms Curve I motion (0 frames under
// ReduceMotion), and both logical RTL and explicit physical corner anchoring.
func ToastStack(c *ui.Context, opts ...ToastStackOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: ToastStack takes at most one ToastStackOptions")
	}
	var o ToastStackOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	corner := ui.AnchorBottomEnd
	if o.Corner != nil {
		corner = *o.Corner
	}

	th := CurrentTheme(c)
	cs := th.Colors
	rtl := c.Direction() == ui.RightToLeft
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	atTop, align := resolveToastCorner(corner, rtl)

	winW, _ := c.Size()
	cfgMaxW := o.MaxWidth
	if !isPositiveFiniteF32(cfgMaxW) {
		cfgMaxW = 360
	}
	maxW := cfgMaxW
	if isPositiveFiniteF32(winW) {
		avail := max(float32(160), winW-32)
		if maxW > avail {
			maxW = avail
		}
	}

	var trans ui.ElementTransition
	if reduce {
		trans = instantElementTransition()
	} else {
		enterY := float32(14)
		exitY := float32(8)
		if atTop {
			enterY = -14
			exitY = -8
		}
		trans = ui.ElementTransition{
			Duration:     anchoredEnterDur,
			Ease:         easeCurveO,
			ExitDuration: anchoredExitDur,
			ExitEase:     easeCurveI,
			Enter:        &ui.Motion{Opacity: 0, Scale: 0.96, Y: enterY},
			Exit:         &ui.Motion{Opacity: 0, Scale: 0.98, Y: exitY},
		}
	}

	rad := th.Shapes.Radius(tokens.ShapeMedium)
	if rad <= 0 {
		rad = 12
	}
	radii := [4]float32{rad, rad, rad, rad}
	hcW, hcCol := highContrastBorder(th)

	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(0).Gap(0)
		container := ui.Column(c.Key(toastContainerKey{atTop: atTop, align: align, rtl: rtl})).
			Fill().
			Direction(ui.LeftToRight).
			Padding(16).
			Gap(8).
			AlignItems(align)
		if atTop {
			container.Justify(ui.Start)
		} else {
			container.Justify(ui.End)
		}
		container.PassThrough().Children(func() {
			for _, t := range toasts {
				toast := ui.ToastBase(c, t)
				bg, ink, subInk, actionInk := resolveToastColors(th, cs, t.Type)

				var showClose, doubleLine bool
				if sbData, ok := t.Data.(snackbarToastData); ok {
					showClose = sbData.showClose
					doubleLine = sbData.doubleLine
				} else {
					// Direct c.AddToast notifications always offer a dismiss icon button so
					// persistent (Timeout < 0) or non-action toasts remain dismissible.
					showClose = true
					doubleLine = t.Description != ""
				}

				minW := min(maxW, float32(240))
				root := toast.Root.Direction(c.Direction())
				if doubleLine {
					root.Column().Gap(8)
				} else {
					root.Row().AlignItems(ui.Center).Gap(10)
				}
				root.MinWidth(minW).
					MaxWidth(maxW).
					MinHeight(48).
					Padding(10, 14).
					Radius(rad).
					Background(bg).
					TextColor(ink).
					Transition(trans)

				if hcW > 0 && hcCol.A > 0 {
					root.Border(hcW, hcCol)
				} else if th.Dark {
					root.Border(1, ui.RGBA(255, 255, 255, 32))
				}
				attachTopSpecular(root, th, tokens.Level3, radii)
				ApplyElevationShadows(th, root, tokens.Level3)

				hasActions := t.Action != "" || showClose
				buildActions := func() {
					if t.Action != "" {
						actBtn := toast.ActionButton().
							MinHeight(32).
							Padding(6, 10).
							Radius(8).
							Shrink(0).
							AlignItems(ui.Center).
							Justify(ui.Center).
							FocusRing(false)
						attachRippleWithContext(c, th, actBtn, StateLayerOptions{
							Color:  actionInk,
							Radius: 8,
						})
						actBtn.Children(func() {
							lbl := ui.Text(c, t.Action).NoWrap().TextColor(actionInk)
							applyTypeStyleWithTheme(th, lbl, tokens.LabelLarge)
						})
					}
					if showClose {
						clsBtn := toast.CloseButton().
							Size(32, 32).
							Radius(16).
							Shrink(0).
							AlignItems(ui.Center).
							Justify(ui.Center).
							FocusRing(false).
							Label("Close")
						attachRippleWithContext(c, th, clsBtn, StateLayerOptions{
							Color:  ink,
							Radius: 16,
						})
						clsBtn.Children(func() {
							drawIconBox(c, mdicon.Close.Draw, 18, ink)
						})
					}
				}

				root.Children(func() {
					textBlock := ui.Column(c).MinWidth(0).Gap(2)
					if !doubleLine {
						textBlock.Grow(1)
					} else {
						textBlock.FillWidth()
					}
					textBlock.Children(func() {
						if t.Title != "" {
							title := ui.Text(c, t.Title).TextColor(ink)
							applyTypeStyleWithTheme(th, title, tokens.BodyMedium)
						}
						if t.Description != "" {
							desc := ui.Text(c, t.Description).TextColor(subInk)
							applyTypeStyleWithTheme(th, desc, tokens.BodySmall)
						}
					})

					if hasActions {
						if doubleLine {
							actRow := ui.Row(c).FillWidth().Justify(ui.End).AlignItems(ui.Center).Gap(6)
							actRow.Children(buildActions)
						} else {
							actRow := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4)
							actRow.Children(buildActions)
						}
					}
				})
			}
		})
	})
}

func resolveToastCorner(corner ui.Anchor, rtl bool) (atTop bool, align ui.Align) {
	switch corner {
	case ui.AnchorTopLeft, ui.AnchorTop, ui.AnchorTopRight, ui.AnchorTopStart, ui.AnchorTopEnd:
		atTop = true
	default:
		atTop = false
	}

	// Note: Column.AlignItems places Start at physical left and End at physical
	// right regardless of Direction(), so logical Start/End anchors mirror by
	// rtl while explicit Left/Right anchors remain physically locked.
	switch corner {
	case ui.AnchorTopStart, ui.AnchorStart, ui.AnchorBottomStart:
		if rtl {
			align = ui.End
		} else {
			align = ui.Start
		}
	case ui.AnchorTopEnd, ui.AnchorEnd, ui.AnchorBottomEnd:
		if rtl {
			align = ui.Start
		} else {
			align = ui.End
		}
	case ui.AnchorTop, ui.AnchorCenter, ui.AnchorBottom:
		align = ui.Center
	case ui.AnchorTopLeft, ui.AnchorLeft, ui.AnchorBottomLeft:
		align = ui.Start
	case ui.AnchorTopRight, ui.AnchorRight, ui.AnchorBottomRight:
		align = ui.End
	default:
		if rtl {
			align = ui.Start
		} else {
			align = ui.End
		}
	}
	return atTop, align
}

func resolveToastColors(th *Theme, cs tokens.ColorScheme, kind string) (bg, ink, subInk, actionInk ui.Color) {
	hc := th.Contrast == tokens.ContrastHigh
	switch kind {
	case "error":
		bg = cs.ErrorContainer
		ink = cs.OnErrorContainer
		actionInk = cs.Error
		if bg.A == 0 {
			bg = ui.RGB(0xF9, 0xDE, 0xDC)
			ink = ui.RGB(0x41, 0x0E, 0x0B)
			actionInk = ui.RGB(0xB3, 0x26, 0x1E)
		}
	case "success":
		switch {
		case th.Dark && hc:
			bg = ui.RGB(0xC2, 0xF0, 0xCC)
			ink = ui.RGB(0x05, 0x26, 0x10)
			actionInk = ink
		case th.Dark:
			bg = ui.RGB(0x1B, 0x3A, 0x26)
			ink = ui.RGB(0xCE, 0xEA, 0xD6)
			actionInk = ui.RGB(0x81, 0xC9, 0x95)
		case hc:
			bg = ui.RGB(0x0E, 0x52, 0x27)
			ink = ui.RGB(0xFF, 0xFF, 0xFF)
			actionInk = ink
		default:
			bg = ui.RGB(0xE6, 0xF4, 0xEA)
			ink = ui.RGB(0x0D, 0x5B, 0x29)
			actionInk = ui.RGB(0x13, 0x73, 0x33)
		}
	case "warning":
		switch {
		case th.Dark && hc:
			bg = ui.RGB(0xFF, 0xE5, 0x99)
			ink = ui.RGB(0x28, 0x17, 0x00)
			actionInk = ink
		case th.Dark:
			bg = ui.RGB(0x3E, 0x2D, 0x12)
			ink = ui.RGB(0xFD, 0xE2, 0x93)
			actionInk = ui.RGB(0xFC, 0xC9, 0x34)
		case hc:
			bg = ui.RGB(0x66, 0x3C, 0x00)
			ink = ui.RGB(0xFF, 0xFF, 0xFF)
			actionInk = ink
		default:
			bg = ui.RGB(0xFE, 0xF3, 0xC7)
			ink = ui.RGB(0x5A, 0x38, 0x00)
			actionInk = ui.RGB(0x8A, 0x53, 0x00)
		}
	default:
		bg = cs.InverseSurface
		ink = cs.InverseOnSurface
		actionInk = cs.InversePrimary
		if bg.A == 0 {
			if th.Dark {
				bg = ui.RGB(0xE6, 0xE0, 0xE9)
				ink = ui.RGB(0x31, 0x30, 0x36)
				actionInk = ui.RGB(0x67, 0x50, 0xA4)
			} else {
				bg = ui.RGB(0x31, 0x30, 0x36)
				ink = ui.RGB(0xF5, 0xEF, 0xF7)
				actionInk = ui.RGB(0xD0, 0xBC, 0xFF)
			}
		}
	}
	minRatio := 4.5
	if hc {
		minRatio = 7.0
	}
	if actionInk.A == 0 || tokens.ContrastRatio(actionInk, bg) < minRatio {
		actionInk = ink
	}
	subInk = ink.Alpha(0.84)
	if hc {
		subInk = ink
	}
	return bg, ink, subInk, actionInk
}
