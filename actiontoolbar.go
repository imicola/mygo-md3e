package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// ToolbarAction describes a command button inside an ActionToolbar.
type ToolbarAction struct {
	// ID optionally gives the action a stable key across dynamic reorders.
	ID string
	// Label is the visible button text (and accessible name / overflow item label).
	Label string
	// Icon draws an optional leading icon inside the action button.
	Icon IconDraw
	// Disabled disables clicking, overflow execution, and keyboard focus for this action.
	Disabled bool
	// Run executes when the action is clicked, triggered from the keyboard, or chosen
	// from the toolbar overflow menu.
	Run func()
}

// ToolbarOptions configures ActionToolbar.
type ToolbarOptions struct {
	// Label names the toolbar landmark for assistive technology; "Toolbar" when empty.
	Label string
}

type (
	actionToolbarIDKey  struct{ id string }
	actionToolbarIdxKey struct{ i int }
)

type actionToolbarMetrics struct {
	itemH    float32
	pad      float32
	gap      float32
	itemPadX float32
	iconSize float32
	typeRole tokens.TypeRole
}

func actionToolbarMetricsFor(d tokens.Density) actionToolbarMetrics {
	switch d.Normalize() {
	case tokens.DensityCompact:
		return actionToolbarMetrics{
			itemH:    28,
			pad:      3,
			gap:      2,
			itemPadX: 8,
			iconSize: 16,
			typeRole: tokens.LabelMedium,
		}
	case tokens.DensityDesktop:
		return actionToolbarMetrics{
			itemH:    32,
			pad:      4,
			gap:      4,
			itemPadX: 10,
			iconSize: 18,
			typeRole: tokens.LabelLarge,
		}
	default:
		return actionToolbarMetrics{
			itemH:    38,
			pad:      4,
			gap:      4,
			itemPadX: 12,
			iconSize: 18,
			typeRole: tokens.LabelLarge,
		}
	}
}

// ActionToolbar builds an MD3E desktop command toolbar over upstream ui.Toolbar
// with named buttons, Horizontal roving focus (Left/Right/Home/End), and an
// automatic trailing overflow menu when horizontal space runs out.
//
//	md3e.ActionToolbar(c, []md3e.ToolbarAction{
//		{ID: "new", Label: "New", Icon: addIcon, Run: app.create},
//		{ID: "save", Label: "Save", Icon: saveIcon, Run: app.save},
//	}, md3e.ToolbarOptions{Label: "Document actions"})
func ActionToolbar(c *ui.Context, actions []ToolbarAction, opts ...ToolbarOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: ActionToolbar takes at most one ToolbarOptions")
	}
	var o ToolbarOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	m := actionToolbarMetricsFor(th.Density)
	barRadius := th.Shapes.Radius(tokens.ShapeMedium)
	itemRadius := min(barRadius, m.itemH*0.5)
	bg := SurfaceColorForElevation(th, tokens.Level1)
	if bg.A == 0 {
		bg = cs.SurfaceContainerLow
	}
	if bg.A == 0 {
		bg = cs.Surface
	}

	var clickedRun func()
	tb := ui.Toolbar(c, func() {
		for i := range actions {
			act := &actions[i]
			if act.ID != "" {
				c.Key(actionToolbarIDKey{id: act.ID})
			} else {
				c.Key(actionToolbarIdxKey{i: i})
			}
			label := act.Label
			if label == "" {
				label = act.ID
			}
			if label == "" {
				label = "Action"
			}
			btn := ui.ButtonBase(c).
				DimDisabled(false).
				FocusRing(false).
				Height(m.itemH).
				PaddingX(m.itemPadX).
				Gap(6).
				Radius(itemRadius).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Shrink(0).
				Label(label).
				Disabled(act.Disabled)

			disabled := act.Disabled || btn.IsDisabled()
			ink := cs.OnSurface
			if disabled {
				ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
			}
			attachRippleWithContext(c, th, btn, StateLayerOptions{
				Color:    ink,
				Radius:   itemRadius,
				Disabled: disabled,
			})
			btn.Children(func() {
				if act.Icon != nil {
					drawIconBox(c, act.Icon, m.iconSize, ink)
				}
				if act.Label != "" {
					txt := ui.Text(c, act.Label).SingleLine()
					applyTypeStyleWithTheme(th, txt, m.typeRole)
					txt.TextColor(ink)
				}
			})
			if act.Icon != nil && act.Label == "" {
				PlainTooltip(c, btn, label)
			}
			if btn.Clicked() && !disabled && act.Run != nil {
				clickedRun = act.Run
			}
		}
	}).
		DimDisabled(false).
		Padding(m.pad).
		Gap(m.gap).
		Radius(barRadius).
		Background(bg).
		TextColor(cs.OnSurface).
		AlignItems(ui.Center).
		Label(labelOr(o.Label, "Toolbar"))

	if hcW, hcCol := highContrastBorder(th); hcW > 0 {
		tb.Border(hcW, hcCol)
	}
	if clickedRun != nil {
		clickedRun()
	}
	return tb
}
