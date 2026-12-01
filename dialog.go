package md3e

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

type overlayChildTracker struct {
	childOpens []*bool
}

func (t *overlayChildTracker) reset() {
	clear(t.childOpens)
	t.childOpens = t.childOpens[:0]
}

func (t *overlayChildTracker) add(open *bool) {
	if open == nil {
		return
	}
	for _, existing := range t.childOpens {
		if existing == open {
			return
		}
	}
	t.childOpens = append(t.childOpens, open)
}

func (t *overlayChildTracker) clearAll() {
	for _, open := range t.childOpens {
		if open != nil && *open {
			*open = false
		}
	}
	t.reset()
}

type exitingOverlaySlot struct {
	srv    ui.Services
	depth  int
	owners []*overlayChildTracker
}

var (
	exitingOverlayMu    sync.Mutex
	exitingOverlaySlots [16]exitingOverlaySlot
)

func adjustExitingOverlayDepth(srv ui.Services, delta int) {
	exitingOverlayMu.Lock()
	defer exitingOverlayMu.Unlock()
	for i := range exitingOverlaySlots {
		if exitingOverlaySlots[i].srv == srv {
			exitingOverlaySlots[i].depth += delta
			if exitingOverlaySlots[i].depth <= 0 && len(exitingOverlaySlots[i].owners) == 0 {
				exitingOverlaySlots[i] = exitingOverlaySlot{}
			} else if exitingOverlaySlots[i].depth < 0 {
				exitingOverlaySlots[i].depth = 0
			}
			return
		}
	}
	if delta <= 0 {
		return
	}
	for i := range exitingOverlaySlots {
		if exitingOverlaySlots[i].srv == (ui.Services{}) {
			exitingOverlaySlots[i] = exitingOverlaySlot{srv: srv, depth: delta}
			return
		}
	}
}

func withOverlayOwner(c *ui.Context, tracker *overlayChildTracker, exiting bool, fn func()) {
	if c == nil {
		fn()
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		fn()
		return
	}
	if exiting {
		withExitingOverlay(c, true, fn)
		return
	}
	if tracker == nil {
		fn()
		return
	}
	tracker.reset()
	exitingOverlayMu.Lock()
	slotIdx := -1
	for i := range exitingOverlaySlots {
		if exitingOverlaySlots[i].srv == srv {
			slotIdx = i
			break
		}
	}
	if slotIdx < 0 {
		for i := range exitingOverlaySlots {
			if exitingOverlaySlots[i].srv == (ui.Services{}) {
				exitingOverlaySlots[i].srv = srv
				slotIdx = i
				break
			}
		}
	}
	if slotIdx >= 0 {
		exitingOverlaySlots[slotIdx].owners = append(exitingOverlaySlots[slotIdx].owners, tracker)
	}
	exitingOverlayMu.Unlock()
	if slotIdx >= 0 {
		defer func() {
			exitingOverlayMu.Lock()
			owners := exitingOverlaySlots[slotIdx].owners
			if n := len(owners); n > 0 {
				owners[n-1] = nil
				exitingOverlaySlots[slotIdx].owners = owners[:n-1]
			}
			if exitingOverlaySlots[slotIdx].depth <= 0 && len(exitingOverlaySlots[slotIdx].owners) == 0 {
				exitingOverlaySlots[slotIdx] = exitingOverlaySlot{}
			}
			exitingOverlayMu.Unlock()
		}()
	}
	fn()
}

func registerChildOverlayOpen(c *ui.Context, open *bool) {
	if c == nil || open == nil {
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		return
	}
	exitingOverlayMu.Lock()
	for i := range exitingOverlaySlots {
		if exitingOverlaySlots[i].srv == srv {
			for _, owner := range exitingOverlaySlots[i].owners {
				if owner != nil {
					owner.add(open)
				}
			}
			break
		}
	}
	exitingOverlayMu.Unlock()
}

func withExitingOverlay(c *ui.Context, exiting bool, fn func()) {
	if !exiting || c == nil {
		fn()
		return
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		fn()
		return
	}
	adjustExitingOverlayDepth(srv, 1)
	defer adjustExitingOverlayDepth(srv, -1)
	fn()
}

func inExitingOverlay(c *ui.Context) bool {
	if c == nil {
		return false
	}
	srv := c.Services()
	if srv == (ui.Services{}) {
		return false
	}
	exitingOverlayMu.Lock()
	defer exitingOverlayMu.Unlock()
	for i := range exitingOverlaySlots {
		if exitingOverlaySlots[i].srv == srv && exitingOverlaySlots[i].depth > 0 {
			return true
		}
	}
	return false
}

// DialogAction is one button of an AlertDialog.
type DialogAction struct {
	// Label is the visible text and the accessible name.
	Label string
	// OnClick runs when the button is pressed, before the dialog closes.
	OnClick func()
}

// AlertDialogOptions configures AlertDialog. The zero value is an enabled,
// 360 DIP wide alert that closes with Escape but not with a click on its scrim.
type AlertDialogOptions struct {
	// Icon draws an optional centered icon above the headline.
	Icon IconDraw
	// Headline is the dialog's title and accessible name.
	Headline string
	// SupportingText is the body below the headline.
	SupportingText string
	// Content builds an optional scrollable area between the text and the
	// actions, for a longer message or a form.
	Content func() ui.Element
	// Confirm is the high-emphasis action, drawn last.
	Confirm *DialogAction
	// Dismiss is the low-emphasis action, drawn before Confirm, and run when
	// Escape closes the dialog.
	Dismiss *DialogAction
	// DismissOnScrim closes the dialog when its scrim is pressed; a click on
	// the scrim does nothing unless it is set.
	DismissOnScrim bool
	// Label overrides the accessible name; the headline by default.
	Label string
	// Width is the panel width in DIP; 360 when zero or negative.
	Width float32
}

// Alert dialog metrics, in DIP.
const (
	alertDialogWidth        = 360
	alertDialogPadding      = 24
	alertDialogIconSize     = 24
	alertDialogContentLimit = 260
)

// alertDialogState remembers a dialog through its enter and exit choreography.
type alertDialogState struct {
	pres presence
}

// fullScreenDialogState remembers a full-screen dialog through its enter and
// exit choreography.
type fullScreenDialogState struct {
	pres presence
}

// AlertDialog builds a Material Design 3 Expressive alert over the window while
// *open is true: an optional centered icon, a headline, supporting text, an
// optional scrollable middle area and Confirm and Dismiss buttons, on a large
// cornered SurfaceContainerHigh panel with a Level3 shadow. It scales and
// fades in with DefaultSpatial / DefaultEffects and exits monotonically over
// 160ms Curve I, returning keyboard focus immediately on logical close. Focus
// is locked inside and the window behind is inert; Escape runs Dismiss and
// closes, and a scrim press closes only with DismissOnScrim.
//
//	alert := false
//	md3e.AlertDialog(c, &alert, md3e.AlertDialogOptions{
//		Headline: "Delete “Notes”?", SupportingText: "You can't undo this.",
//		Dismiss: &md3e.DialogAction{Label: "Cancel"},
//		Confirm: &md3e.DialogAction{Label: "Delete", OnClick: app.delete},
//	})
func AlertDialog(c *ui.Context, open *bool, opts ...AlertDialogOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: AlertDialog takes at most one AlertDialogOptions")
	}
	var o AlertDialogOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	anchor := ui.Box(c).Size(0, 0)
	return buildAlertDialogOn(c, anchor, open, o, false, nil, nil)
}

// ConfirmDialogOptions configures ConfirmDialog.
type ConfirmDialogOptions struct {
	// Icon draws an optional centered icon above the headline.
	Icon IconDraw
	// Headline is the dialog's title and accessible name.
	Headline string
	// SupportingText explains what confirmation will do.
	SupportingText string
	// ConfirmLabel labels the primary confirmation button; "Confirm" when empty.
	ConfirmLabel string
	// CancelLabel labels the dismiss button; "Cancel" when empty.
	CancelLabel string
	// Destructive styles the confirmation action using Error / OnError colors
	// for irreversible operations such as permanent deletion.
	Destructive bool
	// DismissOnScrim closes the dialog when the backdrop scrim is pressed.
	DismissOnScrim bool
	// Label overrides the accessible name; Headline by default.
	Label string
	// Width is the panel width in DIP; 360 when zero or negative.
	Width float32
	// OnConfirm runs when the Confirm action is triggered.
	OnConfirm func()
	// OnCancel runs when Cancel, Escape, or (with DismissOnScrim) scrim press
	// dismisses the dialog.
	OnCancel func()
}

// ConfirmDialog builds a concise MD3E confirmation modal dialog atop AlertDialog
// with localized "Confirm" / "Cancel" defaults, optional Destructive error
// emphasis, and isolated OnConfirm / OnCancel callbacks.
func ConfirmDialog(c *ui.Context, open *bool, opts ...ConfirmDialogOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: ConfirmDialog takes at most one ConfirmDialogOptions")
	}
	var o ConfirmDialogOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	anchor := ui.Box(c).Size(0, 0)
	alertOpt := AlertDialogOptions{
		Icon:           o.Icon,
		Headline:       o.Headline,
		SupportingText: o.SupportingText,
		Confirm: &DialogAction{
			Label:   labelOr(o.ConfirmLabel, "Confirm"),
			OnClick: o.OnConfirm,
		},
		Dismiss: &DialogAction{
			Label:   labelOr(o.CancelLabel, "Cancel"),
			OnClick: o.OnCancel,
		},
		DismissOnScrim: o.DismissOnScrim,
		Label:          o.Label,
		Width:          o.Width,
	}
	return buildAlertDialogOn(c, anchor, open, alertOpt, o.Destructive, nil, nil)
}

// PromptDialogOptions configures PromptDialog.
type PromptDialogOptions struct {
	// Icon draws an optional centered icon above the headline.
	Icon IconDraw
	// Headline is the dialog's title and accessible name.
	Headline string
	// SupportingText provides optional instructions above the text input.
	SupportingText string
	// FieldLabel names the outlined text field; "Value" when empty.
	FieldLabel string
	// Placeholder shows inside the text field while empty.
	Placeholder string
	// ConfirmLabel labels the primary submit button; "Confirm" when empty.
	ConfirmLabel string
	// CancelLabel labels the dismiss button; "Cancel" when empty.
	CancelLabel string
	// DismissOnScrim closes the dialog when the backdrop scrim is pressed.
	DismissOnScrim bool
	// Label overrides the accessible name; Headline by default.
	Label string
	// Width is the panel width in DIP; 360 when zero or negative.
	Width float32
	// Validate optionally validates the draft string right before confirming.
	// Returning a non-empty error string keeps the dialog open and displays the
	// message on the text field without mutating *value.
	Validate func(draft string) string
	// OnConfirm runs with the committed draft string after *value has been
	// updated atomically.
	OnConfirm func(value string)
	// OnCancel runs when Cancel, Escape, or (with DismissOnScrim) scrim press
	// dismisses the dialog without modifying *value.
	OnCancel func()
}

type (
	promptDialogStateKey   struct{}
	promptFieldSlotKey     struct{}
	destructiveThemeSlotKey struct{}
)

type promptDialogState struct {
	wasOpen         bool
	draft           string
	errMsg          string
	submitRequested bool
}

type destructiveThemeSlot struct {
	src     *Theme
	derived Theme
}

// PromptDialog builds an MD3E modal text-input prompt dialog atop AlertDialog.
// It clones *value into an isolated ui.Local draft on each open so edits never
// mutate caller state until Confirm (or Enter inside the input) passes
// Validate. Cancelling via Cancel, Escape, or DismissOnScrim leaves *value
// untouched.
func PromptDialog(c *ui.Context, open *bool, value *string, opts ...PromptDialogOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: PromptDialog takes at most one PromptDialogOptions")
	}
	var o PromptDialogOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	anchor := ui.Box(c).Size(0, 0)
	if open == nil {
		return anchor
	}
	pSt := localPtr(anchor, promptDialogStateKey{}, func() *promptDialogState { return &promptDialogState{} })

	if *open && !pSt.wasOpen {
		if value != nil {
			pSt.draft = *value
		} else {
			pSt.draft = ""
		}
		pSt.errMsg = ""
		pSt.submitRequested = false
	}

	alertOpt := AlertDialogOptions{
		Icon:           o.Icon,
		Headline:       o.Headline,
		SupportingText: o.SupportingText,
		Content: func() ui.Element {
			tf := buildTextField(c.Key(promptFieldSlotKey{}), &pSt.draft, false, TextFieldOptions{
				Variant:      TextFieldOutlined,
				Label:        labelOr(o.FieldLabel, "Value"),
				Placeholder:  o.Placeholder,
				Error:        pSt.errMsg != "",
				ErrorMessage: pSt.errMsg,
				OnChanged: func(string) {
					pSt.errMsg = ""
				},
				OnSubmitted: func(string) {
					pSt.submitRequested = true
				},
			}, true)
			return tf
		},
		Confirm: &DialogAction{
			Label: labelOr(o.ConfirmLabel, "Confirm"),
		},
		Dismiss: &DialogAction{
			Label:   labelOr(o.CancelLabel, "Cancel"),
			OnClick: o.OnCancel,
		},
		DismissOnScrim: o.DismissOnScrim,
		Label:          o.Label,
		Width:          o.Width,
	}

	beforeConfirm := func() bool {
		if o.Validate != nil {
			if msg := o.Validate(pSt.draft); msg != "" {
				pSt.errMsg = msg
				return false
			}
		}
		pSt.errMsg = ""
		if value != nil {
			*value = pSt.draft
		}
		if o.OnConfirm != nil {
			o.OnConfirm(pSt.draft)
		}
		return true
	}

	buildAlertDialogOn(c, anchor, open, alertOpt, false, &pSt.submitRequested, beforeConfirm)
	pSt.wasOpen = *open
	return anchor
}

func buildAlertDialogOn(
	c *ui.Context,
	anchor ui.Element,
	open *bool,
	o AlertDialogOptions,
	destructiveConfirm bool,
	confirmTrigger *bool,
	beforeConfirm func() bool,
) ui.Element {
	if open == nil {
		return anchor
	}
	if inExitingOverlay(c) && *open {
		*open = false
	} else {
		registerChildOverlayOpen(c, open)
	}
	th := CurrentTheme(c)
	cs := th.Colors
	st := localPtr(anchor, animChan2, func() *alertDialogState { return &alertDialogState{} })
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion

	pf := st.pres.step(
		c, anchor, animChan1, animChan0,
		*open, reduce,
		th.Animation(motion.DefaultSpatial),
		th.Animation(motion.DefaultEffects),
	)
	if !pf.visible {
		return anchor
	}

	exiting := pf.exiting
	scrim := cs.Scrim
	if scrim.A == 0 {
		scrim = ui.RGB(0, 0, 0)
	}
	closeDialog := func() {
		if !*open {
			return
		}
		*open = false
		if o.Dismiss != nil && o.Dismiss.OnClick != nil {
			o.Dismiss.OnClick()
		}
	}

	var errThemeSlot *destructiveThemeSlot
	if destructiveConfirm {
		errThemeSlot = localPtr(anchor, destructiveThemeSlotKey{}, func() *destructiveThemeSlot { return &destructiveThemeSlot{} })
		if errThemeSlot.src != th {
			errThemeSlot.src = th
			errThemeSlot.derived = *th
			if cs.Error.A > 0 {
				errThemeSlot.derived.Colors.Primary = cs.Error
			}
			if cs.OnError.A > 0 {
				errThemeSlot.derived.Colors.OnPrimary = cs.OnError
			}
		}
	}

	ui.Overlay(c, func() {
		back := ui.Row(c.Key(st.pres.overlayKey())).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Justify(ui.Center).AlignItems(ui.Center).
			Background(scrim.Alpha(0.32 * clampF32(pf.scrim, 0, 1)))
		if !exiting {
			back.Modal()
		}
		back.IgnoreInput(exiting).AccessHidden(exiting)
		withOverlayOwner(c, &st.pres.children, exiting, func() {
			back.Children(func() {
				scaleT := clampF32(pf.show, 0, 1.04)
				panelScale := 0.94 + 0.06*scaleT
				panelY := (1 - scaleT) * 8
				panelRadius := th.Shapes.Radius(tokens.ShapeExtraLarge)
				panel := ui.Column(c).
					Width(alertDialogWidth).
					MaxWidthPercent(92).
					Padding(alertDialogPadding).
					Gap(16).
					Radius(panelRadius).
					Background(SurfaceColorForElevation(th, tokens.Level3)).
					TextColor(cs.OnSurface).
					Role(ui.RoleAlertDialog).
					Label(labelOr(o.Label, o.Headline)).
					Opacity(clampF32(pf.scrim, 0, 1)).
					Scale(panelScale, panelScale).
					Translate(0, panelY)
				if hcW, hcCol := highContrastBorder(th); hcW > 0 {
					panel.Border(hcW, hcCol)
				}
				attachTopSpecular(panel, th, tokens.Level3, [4]float32{panelRadius, panelRadius, panelRadius, panelRadius})
				ApplyElevationShadows(th, panel, tokens.Level3)
				// A press on the panel's own surface must not reach the scrim.
				panel.Clicked()
				if isPositiveFiniteF32(o.Width) {
					panel.Width(o.Width)
				}
				panel.Children(func() {
					if o.Icon != nil {
						ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
							drawIconBox(c, o.Icon, alertDialogIconSize, cs.Primary)
						})
					}
					if o.Headline != "" {
						title := ui.Text(c, o.Headline)
						title.TextColor(cs.OnSurface)
						if o.Icon != nil {
							title.FillWidth().TextAlign(ui.Center)
						}
						applyTypeStyleWithTheme(th, title, tokens.HeadlineSmall)
					}
					if o.SupportingText != "" {
						body := ui.Text(c, o.SupportingText)
						body.TextColor(cs.OnSurfaceVariant)
						applyTypeStyleWithTheme(th, body, tokens.BodyMedium)
					}
					if o.Content != nil {
						hl := resolveHairlineColor(th, ui.Color{})
						scrollWrap := ui.Column(c).FillWidth()
						if hl.A > 0 {
							scrollWrap.Border(1, hl).BorderWidth(1, 0, 1, 0).PaddingY(8)
						}
						scrollWrap.Children(func() {
							scroll := ui.Scroll(c).MaxHeight(alertDialogContentLimit).Scrollbars(false)
							scroll.Children(func() {
								if content := o.Content(); content.Valid() {
									content.FillWidth()
								}
							})
						})
					}
					if o.Dismiss != nil || o.Confirm != nil {
						actions := ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Margin(8, 0, 0, 0)
						actions.Children(func() {
							if o.Dismiss != nil && o.Dismiss.Label != "" {
								dismiss := Button(c, o.Dismiss.Label, ButtonOptions{Variant: ButtonText})
								if dismiss.Clicked() {
									closeDialog()
								}
							}
							if o.Confirm != nil && o.Confirm.Label != "" {
								var confirm ui.Element
								if destructiveConfirm && errThemeSlot != nil {
									ThemeScope(c, &errThemeSlot.derived, func() {
										confirm = Button(c, o.Confirm.Label, ButtonOptions{Variant: ButtonFilled})
									}).Shrink(0)
								} else {
									confirm = Button(c, o.Confirm.Label, ButtonOptions{Variant: ButtonFilled})
								}
								triggered := confirm.Clicked() || (confirmTrigger != nil && *confirmTrigger)
								if confirmTrigger != nil {
									*confirmTrigger = false
								}
								if triggered && *open {
									if beforeConfirm != nil && !beforeConfirm() {
										return
									}
									if o.Confirm.OnClick != nil {
										o.Confirm.OnClick()
									}
									*open = false
								}
							}
						})
					}
				})
			})
		})
		if !exiting {
			if back.Clicked() && o.DismissOnScrim {
				closeDialog()
			}
			if back.OverlayShortcut(0, ui.KeyEscape) {
				closeDialog()
			}
		}
	})
	return anchor
}

// FullScreenDialogOptions configures FullScreenDialog.
type FullScreenDialogOptions struct {
	// Title is the top bar's title and the dialog's accessible name.
	Title string
	// Content builds the scrolling body.
	Content func() ui.Element
	// SaveLabel adds a text action at the top bar's end; none when empty.
	SaveLabel string
	// OnSave runs when the save action is chosen, before the dialog closes.
	OnSave func()
	// CloseLabel names the top bar's close button; "Close" when empty.
	CloseLabel string
	// OnClose runs when the dialog closes by its button, Escape or a backdrop
	// press.
	OnClose func()
	// Label overrides the accessible name; the title by default.
	Label string
}

// FullScreenDialog build metrics, in DIP.
const (
	fullScreenBarHeight = 64
)

// FullScreenDialog builds a Material Design 3 Expressive full-screen dialog: a
// ui.DialogBase whose panel fills the window, with a top bar holding a close
// button, the title and an optional save action, and a scrolling body below it.
// It keeps the keyboard inside, closes with Escape or its close button, and
// gives the focus back to the element that opened it.
//
//	md3e.FullScreenDialog(c, &app.editing, md3e.FullScreenDialogOptions{
//		Title: "New note", SaveLabel: "Save", OnSave: app.save, Content: app.editor,
//	})
func FullScreenDialog(c *ui.Context, open *bool, opts ...FullScreenDialogOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: FullScreenDialog takes at most one FullScreenDialogOptions")
	}
	var o FullScreenDialogOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	anchor := ui.Box(c).Size(0, 0)
	if open == nil {
		return anchor
	}
	if inExitingOverlay(c) && *open {
		*open = false
	} else {
		registerChildOverlayOpen(c, open)
	}
	th := CurrentTheme(c)
	cs := th.Colors
	st := localPtr(anchor, animChan2, func() *fullScreenDialogState { return &fullScreenDialogState{} })
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion

	pf := st.pres.step(
		c, anchor, animChan1, animChan0,
		*open, reduce,
		th.Animation(motion.DefaultSpatial),
		th.Animation(motion.DefaultEffects),
	)
	if !pf.visible {
		return anchor
	}

	exiting := pf.exiting
	closeLabel := o.CloseLabel
	if closeLabel == "" {
		closeLabel = "Close"
	}
	scrim := cs.Scrim
	if scrim.A == 0 {
		scrim = ui.RGB(0, 0, 0)
	}
	closeDialog := func() {
		if !*open {
			return
		}
		*open = false
		if o.OnClose != nil {
			o.OnClose()
		}
	}

	ui.Overlay(c, func() {
		back := ui.Box(c.Key(st.pres.overlayKey())).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(scrim.Alpha(0.32 * clampF32(pf.scrim, 0, 1)))
		if !exiting {
			back.Modal()
		}
		back.IgnoreInput(exiting).AccessHidden(exiting)
		withOverlayOwner(c, &st.pres.children, exiting, func() {
			back.Children(func() {
				slideY := (1 - clampF32(pf.show, 0, 1.04)) * 24
				panel := ui.Column(c).FillWidth().FillHeight().
					Background(cs.Surface).TextColor(cs.OnSurface).
					Role(ui.RoleDialog).
					Label(labelOr(o.Label, o.Title)).
					Opacity(clampF32(pf.scrim, 0, 1)).
					Translate(0, slideY)
				panel.Clicked()
				panel.Children(func() {
					bar := ui.Row(c).Height(fullScreenBarHeight).FillWidth().
						PaddingStart(4).PaddingEnd(12).AlignItems(ui.Center).Gap(4)
					bar.Children(func() {
						closeBtn := IconButton(c, closeLabel, mdicon.Close.Draw, IconButtonOptions{Size: tokens.SizeS})
						if !exiting && closeBtn.Clicked() {
							closeDialog()
						}
						if o.Title != "" {
							title := ui.Text(c, o.Title).Grow(1)
							title.TextColor(cs.OnSurface)
							applyTypeStyleWithTheme(th, title, tokens.TitleLarge)
						} else {
							ui.Box(c).Grow(1)
						}
						if o.SaveLabel != "" {
							save := Button(c, o.SaveLabel, ButtonOptions{Variant: ButtonText})
							if !exiting && save.Clicked() && *open {
								if o.OnSave != nil {
									o.OnSave()
								}
								*open = false
							}
						}
					})
					Divider(c)
					scroll := ui.Scroll(c).Grow(1).Scrollbars(false)
					scroll.Children(func() {
						if o.Content != nil {
							if content := o.Content(); content.Valid() {
								content.FillWidth()
							}
						}
					})
				})
			})
		})
		if !exiting {
			if back.Clicked() || back.OverlayShortcut(0, ui.KeyEscape) {
				closeDialog()
			}
		}
	})
	return anchor
}
