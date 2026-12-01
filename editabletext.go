package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// EditableTextOptions configures a Material Design 3 Expressive EditableText.
// The zero value renders single-line BodyMedium text that switches to an inline
// editor on double-click, Enter (when standalone), or F2 / delayed click inside
// DataTable, VirtualList, and OutlineTable rows.
type EditableTextOptions struct {
	// Role selects the MD3E typography role when HasRole is true (or Role != 0).
	// Zero with HasRole=false uses BodyMedium.
	Role        tokens.TypeRole
	HasRole     bool
	Emphasized  bool
	Mono        bool
	TabularNums bool
	// Label names the editable text control for assistive technology.
	Label string
	// Disabled prevents entering inline edit mode and renders disabled MD3E
	// foreground opacity.
	Disabled bool
	// OnChanged runs once whenever an inline edit is committed (Enter or blur)
	// with a new string value.
	OnChanged func(string)
}

type (
	editableTextThemeKey struct{}
	editableTextInnerKey struct{}
)

// EditableText builds a Material Design 3 Expressive inline-editable text
// control over ui.EditableText bound to *value.
//
// Standalone instances enter edit mode on double-click or Enter with focus,
// pre-selecting the base name before the last '.' extension, committing on Enter
// or blur, and canceling on Escape. Inside VirtualList, DataTable, or
// OutlineTable rows, F2 (or Enter on macOS) and delayed single-click on an
// already-chosen row initiate rename and restore table focus on completion.
//
//	md3e.EditableText(c.Key("doc-title"), &doc.Title, md3e.EditableTextOptions{
//		Role:       tokens.TitleMedium,
//		Emphasized: true,
//		Label:      "Document title",
//	})
func EditableText(c *ui.Context, value *string, opts ...EditableTextOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: EditableText takes at most one EditableTextOptions")
	}
	if value == nil {
		panic("md3e: EditableText requires a non-nil *string")
	}
	var o EditableTextOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	origUI := c.Theme()
	if origUI == nil {
		origUI = th.ToUITheme()
	}

	role := tokens.BodyMedium
	if o.HasRole || o.Role != 0 {
		role = o.Role
		if role < 0 || role >= tokens.TypeRoleCount {
			role = tokens.BodyMedium
		}
	}

	root := ui.Row(c).AlignItems(ui.Center).MinWidth(0).DimDisabled(false)
	if o.Disabled {
		root.Disabled(true)
	}
	disabled := o.Disabled || root.IsDisabled()
	_, fieldErr := inFormFieldScope(c)

	applyTypeStyleWithTheme(th, root, role, o.Emphasized)
	if o.Mono {
		if th.MonoFont != "" {
			root.Font(th.MonoFont)
		} else {
			root.Font("monospace")
		}
	}
	if o.TabularNums {
		TabularNums(root)
	}

	if disabled {
		ink := cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		root.TextColor(ink)
		root.Children(func() {
			txt := ui.Text(c, *value).SingleLine().MinWidth(0).TextColor(ink)
			applyTypeStyleWithTheme(th, txt, role, o.Emphasized)
			if o.Label != "" {
				txt.Label(o.Label)
			}
		})
		return root
	}

	accentCol := cs.Primary
	if fieldErr {
		accentCol = cs.Error
	}
	editTheme := ui.Local(root, editableTextThemeKey{}, func() ui.Theme { return ui.Theme{} })
	next := *origUI
	next.Background = cs.SurfaceContainerHighest
	next.Accent = accentCol
	next.Text = cs.OnSurface
	next.Selection = cs.Primary.Alpha(0.24)
	next.Spacing = float32(th.Density.SpacingUnit())
	if *editTheme != next {
		*editTheme = next
	}
	registerThemeAlias(editTheme, th)

	var ed ui.Element
	root.Children(func() {
		ui.Themed(c, editTheme).MinWidth(0).Children(func() {
			ed = ui.EditableText(c.Key(editableTextInnerKey{}), value).MinWidth(0)
			applyTypeStyleWithTheme(th, ed, role, o.Emphasized)
			if o.Label != "" {
				ed.Label(o.Label)
			}
		})
	})

	if ed.Valid() && ed.Changed() {
		root.SetChanged()
		if o.OnChanged != nil {
			o.OnChanged(*value)
		}
	}
	return root
}
