package md3e

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

const formDesktopBreakpoint float32 = 600

// FormOptions configures Form transaction state and responsive form submission.
type FormOptions struct {
	Dirty     *bool
	CanSubmit func() bool
	OnSubmit  func()
	OnDiscard func()
}

// FieldOptions configures FormField helper description and validation error.
type FieldOptions struct {
	Description string
	Error       string
}

// SettingsGroupOptions configures SettingsGroup.
type SettingsGroupOptions struct {
	Description string
}

type (
	formFieldsKey   struct{}
	formDirtyBarKey struct{}
	formDiscardKey  struct{}
	formSaveKey     struct{}
)

type formFieldScopeSlot struct {
	srv    ui.Services
	stack  []bool
}

var (
	formScopeMu    sync.Mutex
	formScopeSlots [16]formFieldScopeSlot
)

func withFormFieldScope(c *ui.Context, hasErr bool, fn func()) {
	if fn == nil {
		return
	}
	if c == nil {
		fn()
		return
	}
	srv := c.Services()
	pushFormFieldScope(srv, hasErr)
	defer popFormFieldScope(srv)
	fn()
}

func pushFormFieldScope(srv ui.Services, hasErr bool) {
	formScopeMu.Lock()
	defer formScopeMu.Unlock()
	for i := range formScopeSlots {
		if formScopeSlots[i].srv == srv {
			formScopeSlots[i].stack = append(formScopeSlots[i].stack, hasErr)
			return
		}
	}
	for i := range formScopeSlots {
		if formScopeSlots[i].srv == (ui.Services{}) {
			formScopeSlots[i] = formFieldScopeSlot{
				srv:   srv,
				stack: []bool{hasErr},
			}
			return
		}
	}
}

func popFormFieldScope(srv ui.Services) {
	formScopeMu.Lock()
	defer formScopeMu.Unlock()
	for i := range formScopeSlots {
		if formScopeSlots[i].srv == srv {
			n := len(formScopeSlots[i].stack)
			if n <= 1 {
				formScopeSlots[i] = formFieldScopeSlot{}
			} else {
				formScopeSlots[i].stack = formScopeSlots[i].stack[:n-1]
			}
			return
		}
	}
}

func inFormFieldScope(c *ui.Context) (inField, hasErr bool) {
	if c == nil {
		return false, false
	}
	srv := c.Services()
	formScopeMu.Lock()
	defer formScopeMu.Unlock()
	for i := range formScopeSlots {
		if formScopeSlots[i].srv == srv {
			n := len(formScopeSlots[i].stack)
			if n > 0 {
				return true, formScopeSlots[i].stack[n-1]
			}
			return false, false
		}
	}
	return false, false
}

// Form builds a responsive Material Design 3 Expressive settings/editor form.
//
// At desktop window widths (>= 600 DIP), Form lays out fields via ui.Form so
// right-aligned labels align in a unified column across SettingsGroup sections.
// Below 600 DIP it switches to a single stacked column while keeping the same
// keyed container slot so child editors preserve focus, selection, and IME state.
//
// When Dirty is true (or action callbacks are provided without Dirty), Form
// renders a transaction bar with Discard and Save actions. Save obeys CanSubmit
// and never clears *Dirty automatically so failed validation preserves edits.
//
//	md3e.Form(c.Key("settings"), func() {
//		md3e.SettingsGroup(c.Key("net"), "Network", func() {
//			md3e.FormField(c.Key("host"), "Host", func() {
//				md3e.TextField(c.Key("hostIn"), &app.host, md3e.TextFieldOptions{Placeholder: "localhost"})
//			})
//		})
//	}, md3e.FormOptions{Dirty: &app.dirty, OnSubmit: app.save, OnDiscard: app.discard})
func Form(c *ui.Context, body func(), opts ...FormOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Form takes at most one FormOptions")
	}
	var o FormOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	cs := th.Colors
	winW, _ := c.Size()
	desktop := winW == 0 || winW >= formDesktopBreakpoint

	root := ui.Column(c).
		Role(ui.RoleForm).
		FillWidth().
		Gap(16)

	root.Children(func() {
		if desktop {
			c.Key(formFieldsKey{})
			ui.Form(c, func() {
				if body != nil {
					body()
				}
			}).FillWidth()
		} else {
			col := ui.Column(c.Key(formFieldsKey{})).FillWidth().Gap(12)
			col.Children(func() {
				if body != nil {
					body()
				}
			})
		}

		dirty := o.Dirty != nil && *o.Dirty
		showActions := dirty || (o.Dirty == nil && (o.OnSubmit != nil || o.OnDiscard != nil))
		if showActions {
			bar := ui.Row(c.Key(formDirtyBarKey{})).
				FillWidth().
				Padding(10, 16).
				Gap(8).
				AlignItems(ui.Center).
				Radius(th.Shapes.Radius(tokens.ShapeMedium)).
				Background(SurfaceColorForElevation(th, tokens.Level2))
			if hcW, hcCol := highContrastBorder(th); hcW > 0 && hcCol.A > 0 {
				bar.Border(hcW, hcCol)
			} else if bv := cs.OutlineVariant; bv.A > 0 {
				bar.Border(1, bv)
			}
			ApplyElevationShadows(th, bar, tokens.Level1)

			canSubmit := o.CanSubmit == nil || o.CanSubmit()
			bar.Children(func() {
				if dirty {
					msg := ui.Text(c, "Unsaved changes").SingleLine().Grow(1).MinWidth(0)
					applyTypeStyleWithTheme(th, msg, tokens.LabelLarge, false)
					msg.TextColor(cs.OnSurfaceVariant)
				} else {
					ui.Box(c).Grow(1)
				}
				if o.OnDiscard != nil {
					if Button(c.Key(formDiscardKey{}), "Discard", ButtonOptions{Variant: ButtonText}).Clicked() {
						o.OnDiscard()
					}
				}
				if o.OnSubmit != nil {
					if Button(c.Key(formSaveKey{}), "Save", ButtonOptions{
						Variant:  ButtonFilled,
						Disabled: !canSubmit,
					}).Clicked() && canSubmit {
						o.OnSubmit()
					}
				}
			})
		}
	})

	return root
}

// FormField builds a labeled form field around control using ui.Field,
// supplying accessible label association, helper Description, and Error
// messaging while exposing field error context to child MD3E controls.
//
// Inner text/selection controls with an empty Label inherit label as their
// accessible name, and draw Error borders/indicators without duplicating the
// error message rendered beneath the field.
//
//	md3e.FormField(c.Key("hostField"), "Host", func() {
//		md3e.TextField(c.Key("host"), &app.host, md3e.TextFieldOptions{Placeholder: "example.com"})
//	}, md3e.FieldOptions{Description: "Primary hostname", Error: app.hostErr})
func FormField(c *ui.Context, label string, control func(), opts ...FieldOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: FormField takes at most one FieldOptions")
	}
	var o FieldOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	return ui.Field(c, label, func() {
		withFormFieldScope(c, o.Error != "", func() {
			if control != nil {
				control()
			}
		})
	}).Description(o.Description).
		Error(o.Error).
		FillWidth()
}

// SettingsGroup groups related FormField rows under title using ui.Fieldset,
// preserving unified label-column alignment when placed inside Form.
//
//	md3e.SettingsGroup(c.Key("security"), "Security", func() {
//		md3e.FormField(c.Key("tlsField"), "Encryption", func() {
//			md3e.Switch(c.Key("tls"), "Require TLS", &app.tls)
//		})
//	}, md3e.SettingsGroupOptions{Description: "Transport authentication"})
func SettingsGroup(c *ui.Context, title string, body func(), opts ...SettingsGroupOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: SettingsGroup takes at most one SettingsGroupOptions")
	}
	var o SettingsGroupOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	return ui.Fieldset(c, title, func() {
		if body != nil {
			body()
		}
	}).Description(o.Description).
		FillWidth()
}
