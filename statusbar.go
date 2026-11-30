package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// StatusBarOptions configures StatusBar.
type StatusBarOptions struct {
	// Label names the status bar landmark for assistive technology; "Status bar"
	// when empty.
	Label string
	// Trailing builds optional right-aligned status items (RTL-mirrored).
	Trailing func()
}

type (
	statusBarLeadingKey  struct{}
	statusBarTrailingKey struct{}
)

func statusBarHeightFor(d tokens.Density) float32 {
	switch d.Normalize() {
	case tokens.DensityCompact:
		return 24
	case tokens.DensityDesktop:
		return 26
	default:
		return 28
	}
}

// StatusBar builds a compact desktop bottom status bar with leading and optional
// trailing regions. The bar uses RoleRegion rather than RoleStatus so frequent
// live-metric updates do not flood screen readers; callers should place
// Role(ui.RoleStatus) selectively on discrete status text nodes inside it.
//
//	md3e.StatusBar(c, func() {
//		ui.Text(c, app.status).Role(ui.RoleStatus)
//	}, md3e.StatusBarOptions{
//		Trailing: func() { ui.Text(c, app.cursorPos) },
//	})
func StatusBar(c *ui.Context, leading func(), opts ...StatusBarOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: StatusBar takes at most one StatusBarOptions")
	}
	var o StatusBarOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	h := statusBarHeightFor(th.Density)
	bg := cs.SurfaceContainerLowest
	if bg.A == 0 {
		bg = cs.Surface
	}
	fg := cs.OnSurfaceVariant
	if fg.A == 0 {
		fg = th.ContentColorFor(bg)
	}

	bar := ui.Row(c).
		FillWidth().
		Height(h).
		PaddingX(12).
		Gap(12).
		AlignItems(ui.Center).
		Shrink(0).
		Background(bg).
		TextColor(fg).
		Role(ui.RoleRegion).
		Label(labelOr(o.Label, "Status bar"))
	applyTypeStyleWithTheme(th, bar, tokens.BodySmall)

	if hcW, hcCol := highContrastBorder(th); hcW > 0 {
		bar.Border(hcW, hcCol).BorderWidth(hcW, 0, 0, 0)
	}

	bar.Children(func() {
		if leading != nil {
			ui.Row(c.Key(statusBarLeadingKey{})).
				AlignItems(ui.Center).
				Gap(8).
				MinWidth(0).
				Shrink(1).
				Children(leading)
		}
		ui.Spacer(c)
		if o.Trailing != nil {
			ui.Row(c.Key(statusBarTrailingKey{})).
				AlignItems(ui.Center).
				Gap(8).
				Shrink(0).
				Children(o.Trailing)
		}
	})
	return bar
}
