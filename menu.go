package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// MenuItem is one row of a DropdownMenu, MenuButton or ContextMenu.
type MenuItem struct {
	// Label is the visible text and the accessible name.
	Label string
	// Icon draws an optional leading 20 DIP icon.
	Icon IconDraw
	// Shortcut is shown at the row's end, as "⌘C"; it is a hint only.
	Shortcut string
	// ShortcutChord optionally formats a platform-aware shortcut hint at the
	// row's end when Shortcut is empty (display only; never registers hotkeys).
	ShortcutChord KeyChord
	// Separator draws a divider instead of a row.
	Separator bool
	// Checkable makes the row a check box item showing Checked.
	Checkable bool
	// Radio makes the row a radio item showing Checked.
	Radio bool
	// Checked marks a check box or radio item chosen.
	Checked bool
	// Disabled grays the row out and keeps the pointer and the keys off it.
	Disabled bool
	// Submenu turns the row into one opening another menu of these items.
	Submenu []MenuItem
	// OnClick runs when the row is chosen, before the menu closes.
	OnClick func()
}

// MenuOptions configures DropdownMenu, MenuButton and ContextMenu.
type MenuOptions struct {
	// Open lets the caller own the menu's open state; nil keeps it in the
	// control.
	Open *bool
	// Label names the menu for assistive technology.
	Label string
	// Disabled disables the trigger and keeps the menu closed.
	Disabled bool
	// Width fixes the menu panel's width in DIP; its content's when zero.
	Width float32
}

// Menu metrics, in DIP.
const (
	menuRowHeight     = 40
	menuMarkSize      = 18
	menuIconSize      = 20
	menuPanelPadding  = 8
	menuPanelMinWidth = 180
	menuTriggerHeight = 40
	menuTriggerRadius = 20
)

// DropdownMenu builds a Material Design 3 Expressive drop-down menu: a text
// trigger with a chevron that opens a ui.MenuBase panel below it, styled with
// large corners, a SurfaceContainerLow fill, Level2 shadows and
// SecondaryContainer highlighted rows. Items may carry icons, shortcuts,
// check and radio marks, dividers and submenus; Up, Down, Home, End and typing
// move the highlight, Right and Left open and close submenus (mirrored right to
// left), Enter and Space choose, and Escape, Tab or a press outside close the
// menu. A disabled trigger, or one under a disabled ancestor, keeps it closed.
//
//	md3e.DropdownMenu(c, "Sort by", []md3e.MenuItem{
//		{Label: "Name", Checkable: true, Checked: app.byName, OnClick: app.sortByName},
//		{Label: "Date", Checkable: true, Checked: !app.byName, OnClick: app.sortByDate},
//		{Separator: true},
//		{Label: "More", Submenu: []md3e.MenuItem{{Label: "Advanced", OnClick: app.advanced}}},
//	}, md3e.MenuOptions{Label: "Sort"})
func DropdownMenu(c *ui.Context, label string, items []MenuItem, opts ...MenuOptions) ui.Element {
	var o MenuOptions
	if len(opts) > 1 {
		panic("md3e: DropdownMenu takes at most one MenuOptions")
	}
	if len(opts) == 1 {
		o = opts[0]
	}
	th := CurrentTheme(c)
	cs := th.Colors
	buildTrigger := func(open *bool, grow bool) ui.Element {
		if (o.Disabled || inExitingOverlay(c)) && *open {
			*open = false
		}
		m := ui.MenuBase(c, open)
		trigger := m.Trigger.DimDisabled(false).
			Height(menuTriggerHeight).PaddingX(16).Gap(8).
			Radius(menuTriggerRadius).Label(label).Disabled(o.Disabled)
		disabled := o.Disabled || trigger.IsDisabled()
		if (disabled || inExitingOverlay(c)) && *open {
			*open = false
			c.Invalidate()
		} else if !disabled && !inExitingOverlay(c) {
			registerChildOverlayOpen(c, open)
		}
		ink := cs.OnSurface
		chevronInk := cs.OnSurfaceVariant
		if disabled {
			ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
			chevronInk = ink
		}
		trigger.TextColor(ink)
		if grow {
			trigger.Grow(1)
		}
		attachRippleWithContext(c, th, trigger, StateLayerOptions{
			Color:    ink,
			Radius:   menuTriggerRadius,
			Disabled: disabled,
		})
		deg := clampF32(animateEffect(c, trigger, th, animChan0, boolFloat(*open && !disabled), motion.FastEffects), 0, 1) * 180
		trigger.Children(func() {
			txt := ui.Text(c, label).NoWrap()
			applyTypeStyleWithTheme(th, txt, tokens.LabelLarge)
			txt.TextColor(ink)
			ui.Box(c).Size(18, 18).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				if absF32(deg) < 0.05 {
					mdicon.ChevronDown.Draw(p, r, chevronInk)
					return
				}
				p.Transform(ui.Rotation(deg), r.X+r.W/2, r.Y+r.H/2, func() {
					mdicon.ChevronDown.Draw(p, r, chevronInk)
				})
			})
		})
		m.Popup(func(panel ui.Element) {
			styleMenuPanel(c, th, panel, o)
			buildMenuItems(c, th, m, items, 0)
		})
		return trigger
	}
	if o.Open != nil {
		return buildTrigger(o.Open, false)
	}
	wrap := ui.Row(c).Shrink(0).DimDisabled(false)
	open := localBool(wrap, animChan0)
	wrap.Children(func() {
		trigger := buildTrigger(open, true)
		if wrap.Focused() {
			trigger.Focus()
		}
	})
	return wrap
}

// MenuButton builds a Material Design 3 Expressive icon menu button: a round
// tonal trigger holding icon, named by label, which opens the same menu as
// DropdownMenu. It takes a width-sized icon button's look and the same keys.
func MenuButton(c *ui.Context, label string, icon IconDraw, items []MenuItem, opts ...MenuOptions) ui.Element {
	var o MenuOptions
	if len(opts) > 1 {
		panic("md3e: MenuButton takes at most one MenuOptions")
	}
	if len(opts) == 1 {
		o = opts[0]
	}
	if label == "" {
		panic("md3e: MenuButton requires an accessibility label")
	}
	th := CurrentTheme(c)
	cs := th.Colors
	buildTrigger := func(open *bool) ui.Element {
		if (o.Disabled || inExitingOverlay(c)) && *open {
			*open = false
		}
		m := ui.MenuBase(c, open)
		trigger := m.Trigger.DimDisabled(false).
			Size(menuTriggerHeight, menuTriggerHeight).
			Label(label).Disabled(o.Disabled)
		disabled := o.Disabled || trigger.IsDisabled()
		if (disabled || inExitingOverlay(c)) && *open {
			*open = false
			c.Invalidate()
		} else if !disabled && !inExitingOverlay(c) {
			registerChildOverlayOpen(c, open)
		}
		openActive := *open && !disabled
		openT := clampF32(animateEffect(c, trigger, th, animChan0, boolFloat(openActive), motion.FastEffects), 0, 1)
		pressTarget := float32(0)
		if !disabled && trigger.Pressed() {
			pressTarget = 1
		}
		pressT := clampF32(animateEffect(c, trigger, th, animChan1, pressTarget, motion.FastEffects), 0, 1)
		morphT := max(openT, pressT)
		radius := float32(menuTriggerHeight/2) - (float32(menuTriggerHeight/2)-12)*morphT
		trigger.Radius(radius)

		restBg := cs.SurfaceContainerHighest
		restInk := cs.OnSurfaceVariant
		openBg := cs.SecondaryContainer
		openInk := cs.OnSecondaryContainer
		if openBg.A == 0 {
			openBg = cs.PrimaryContainer
			openInk = cs.OnPrimaryContainer
		}
		bg := restBg.MixOklab(openBg, openT)
		ink := restInk.MixOklab(openInk, openT)
		if disabled {
			bg = cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity))
			ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		}
		trigger.Background(bg).TextColor(ink)
		attachRippleWithContext(c, th, trigger, StateLayerOptions{
			Color:    ink,
			Radius:   radius,
			Disabled: disabled,
		})
		trigger.Children(func() {
			drawIconBox(c, icon, 24, ink)
		})
		m.Popup(func(panel ui.Element) {
			styleMenuPanel(c, th, panel, o)
			buildMenuItems(c, th, m, items, 0)
		})
		return trigger
	}
	if o.Open != nil {
		return buildTrigger(o.Open)
	}
	wrap := ui.Row(c).Shrink(0).DimDisabled(false)
	open := localBool(wrap, animChan0)
	wrap.Children(func() {
		trigger := buildTrigger(open)
		if wrap.Focused() {
			trigger.Focus()
		}
	})
	return wrap
}

// ContextMenu gives target a Material Design 3 Expressive context menu, opened
// where target is right-clicked or below it for the menu key or Shift+F10, with
// the same panel and items as DropdownMenu. It returns target:
//
//	row := md3e.ContextMenu(c, row, []md3e.MenuItem{
//		{Label: "Rename", Shortcut: "F2", OnClick: app.rename},
//		{Label: "Delete", OnClick: app.delete, Disabled: note.locked},
//	}, md3e.MenuOptions{Label: "Row actions"})
func ContextMenu(c *ui.Context, target ui.Element, items []MenuItem, opts ...MenuOptions) ui.Element {
	var o MenuOptions
	if len(opts) > 1 {
		panic("md3e: ContextMenu takes at most one MenuOptions")
	}
	if len(opts) == 1 {
		o = opts[0]
	}
	th := CurrentTheme(c)
	open := o.Open
	if open == nil {
		open = localBool(target, animChan6)
	}
	if o.Disabled || target.IsDisabled() || inExitingOverlay(c) {
		*open = false
		return target
	}
	registerChildOverlayOpen(c, open)
	m := ui.ContextMenuBase(c, target, open)
	m.Popup(func(panel ui.Element) {
		styleMenuPanel(c, th, panel, o)
		buildMenuItems(c, th, m, items, 0)
	})
	return target
}

// styleMenuPanel paints the layered, medium-cornered floating menu surface.
func styleMenuPanel(c *ui.Context, th *Theme, panel ui.Element, o MenuOptions) {
	if isPositiveFiniteF32(o.Width) {
		panel.Width(o.Width)
	} else {
		panel.MinWidth(menuPanelMinWidth)
	}
	panelRadius := th.Shapes.Radius(tokens.ShapeMedium)
	panel.Padding(menuPanelPadding).
		Gap(2).
		Radius(panelRadius).
		Background(SurfaceColorForElevation(th, tokens.Level3)).
		TextColor(th.Colors.OnSurface).
		AttachedOrigin()
	if hcW, hcCol := highContrastBorder(th); hcW > 0 {
		panel.Border(hcW, hcCol)
	}
	attachTopSpecular(panel, th, tokens.Level2, [4]float32{panelRadius, panelRadius, panelRadius, panelRadius})
	ApplyElevationShadows(th, panel, tokens.Level2)
	reduce := th.ReduceMotion || c.Preferences().ReduceMotion
	panel.Transition(anchoredTransition(anchoredEnterDur, anchoredExitDur, reduce))
	if o.Label != "" {
		panel.Label(o.Label)
	}
}

// buildMenuItems adds items to the menu being built, recursing into submenus.
func buildMenuItems(c *ui.Context, th *Theme, m ui.MenuParts, items []MenuItem, level int) {
	for i := range items {
		item := &items[i]
		if item.Separator {
			Divider(c, DividerOptions{Inset: menuPanelPadding}).MarginY(4)
			continue
		}
		c.Key(i)
		slot := ui.Column(c).FillWidth().DimDisabled(false).Disabled(item.Disabled)
		slot.Children(func() {
			if len(item.Submenu) > 0 {
				row := m.SubmenuItem()
				styleMenuRow(c, th, row, item, true, false)
				m.Submenu(row, func(panel ui.Element) {
					styleMenuPanel(c, th, panel, MenuOptions{})
					buildMenuItems(c, th, m, item.Submenu, level+1)
				})
				return
			}
			var row ui.Element
			if item.Radio {
				row = m.RadioItem(item.Checked)
			} else if item.Checkable {
				row = m.CheckItem(item.Checked)
			} else {
				row = m.Item()
			}
			styleMenuRow(c, th, row, item, false, item.Radio)
			if row.Clicked() && !item.Disabled && item.OnClick != nil {
				item.OnClick()
			}
		})
	}
}

// styleMenuRow gives a menu row its MD3E padding, corner, highlight, marks,
// icon, label and shortcut. marked draws the check or radio indicator in the
// leading slot, and chevron its submenu arrow at the end.
func styleMenuRow(c *ui.Context, th *Theme, row ui.Element, item *MenuItem, chevron, radio bool) {
	cs := th.Colors
	disabled := item.Disabled || row.IsDisabled()
	highlighted := row.Highlighted()

	bg := ui.Transparent
	ink := cs.OnSurface
	subInk := cs.OnSurfaceVariant
	if highlighted {
		bg = cs.SecondaryContainer
		if bg.A == 0 {
			bg = cs.PrimaryContainer
		}
		ink = cs.OnSecondaryContainer
		subInk = ink.Alpha(0.8)
	}
	if disabled {
		ink = cs.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		subInk = ink
	}

	rowRadius := th.Shapes.Radius(tokens.ShapeMedium)
	row.DimDisabled(false).
		Height(menuRowHeight).
		PaddingY(8).PaddingX(12).
		Radius(rowRadius).
		Gap(12).
		AlignItems(ui.Center).
		Disabled(item.Disabled).
		Background(bg).
		TextColor(ink)
	attachRippleWithContext(c, th, row, StateLayerOptions{
		Color:     ink,
		Radius:    rowRadius,
		FocusRing: FocusRingNone,
		Disabled:  disabled,
	})
	marked := radio || item.Checkable
	row.Children(func() {
		if marked {
			drawMenuMark(c, item.Checked, radio, menuMarkSize, ink)
		}
		if item.Icon != nil {
			drawIconBox(c, item.Icon, menuIconSize, ink)
		}
		txt := ui.Text(c, item.Label).NoWrap().Grow(1)
		applyTypeStyleWithTheme(th, txt, tokens.LabelLarge)
		txt.TextColor(ink)
		shortcutText := item.Shortcut
		if shortcutText == "" && item.ShortcutChord.Key != ui.KeyUnknown {
			shortcutText = FormatKeyChord(item.ShortcutChord)
		}
		if shortcutText != "" {
			short := ui.Text(c, shortcutText).NoWrap().Shrink(0)
			applyTypeStyleWithTheme(th, short, tokens.LabelSmall)
			short.TextColor(subInk)
		}
		if chevron {
			icon := mdicon.ChevronRight.Draw
			if c.Direction() == ui.RightToLeft {
				icon = mdicon.ChevronLeft.Draw
			}
			drawIconBox(c, icon, 18, subInk)
		}
	})
}

// drawMenuMark paints a checked or unchecked check box or radio indicator in
// the leading slot of an item, keeping the slot the same width either way.
func drawMenuMark(c *ui.Context, checked, radio bool, size float32, ink ui.Color) {
	ui.Box(c).Size(size, size).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if radio {
			center := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			p.Stroke(ui.Rect{X: center.X - 7, Y: center.Y - 7, W: 14, H: 14}, ink, 7, 1.5)
			if checked {
				p.Fill(ui.Rect{X: center.X - 3.5, Y: center.Y - 3.5, W: 7, H: 7}, ink, 3.5)
			}
			return
		}
		if checked {
			mdicon.Check.Draw(p, r, ink)
		}
	})
}
