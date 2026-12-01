package md3e

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// KeyChord describes a display-only keyboard shortcut chord combining zero or
// more modifier flags with a primary key.
type KeyChord struct {
	Mods ui.Modifiers
	Key  ui.Key
}

// KbdOptions configures Kbd.
type KbdOptions struct {
	// AccessibleLabel overrides the screen-reader label synthesized from the
	// key chord (for example "Command+K" or "Control+K").
	AccessibleLabel string
}

// String formats the key chord using the active platform conventions.
func (k KeyChord) String() string {
	return FormatKeyChord(k)
}

// FormatKeyChord returns the visible shortcut representation of chord for the
// active platform (for example "⌘K" / "⌥⇧⌘F" on macOS/iOS, or "Ctrl+K" /
// "Ctrl+Shift+Z" elsewhere). FormatKeyChord is strictly formatting and never
// registers any keyboard shortcut.
func FormatKeyChord(chord KeyChord) string {
	vis, _ := formatKeyChordWithSpoken(chord)
	return vis
}

func formatKeyChordWithSpoken(chord KeyChord) (visible, spoken string) {
	return formatKeyChordParts(chord, isMacKeyboardPlatform(), runtime.GOOS)
}

func isMacKeyboardPlatform() bool {
	return ui.Cmd == ui.Super || runtime.GOOS == "darwin" || runtime.GOOS == "ios"
}

func formatKeyChordParts(chord KeyChord, macOS bool, goos string) (visible, spoken string) {
	if chord.Mods == 0 && chord.Key == ui.KeyUnknown {
		return "", ""
	}
	var visMods, spokenMods []string
	if chord.Mods&ui.Ctrl != 0 {
		if macOS {
			visMods = append(visMods, "⌃")
		} else {
			visMods = append(visMods, "Ctrl")
		}
		spokenMods = append(spokenMods, "Control")
	}
	if chord.Mods&ui.Alt != 0 {
		if macOS {
			visMods = append(visMods, "⌥")
			spokenMods = append(spokenMods, "Option")
		} else {
			visMods = append(visMods, "Alt")
			spokenMods = append(spokenMods, "Alt")
		}
	}
	if chord.Mods&ui.Shift != 0 {
		if macOS {
			visMods = append(visMods, "⇧")
		} else {
			visMods = append(visMods, "Shift")
		}
		spokenMods = append(spokenMods, "Shift")
	}
	if chord.Mods&ui.Super != 0 {
		switch {
		case macOS:
			visMods = append(visMods, "⌘")
			spokenMods = append(spokenMods, "Command")
		case goos == "windows":
			visMods = append(visMods, "Win")
			spokenMods = append(spokenMods, "Windows")
		default:
			visMods = append(visMods, "Super")
			spokenMods = append(spokenMods, "Super")
		}
	}

	keyVis, keySpoken := formatPrimaryKeyParts(chord.Key, macOS)
	if macOS {
		var b strings.Builder
		for _, m := range visMods {
			b.WriteString(m)
		}
		b.WriteString(keyVis)
		visible = b.String()
	} else {
		if keyVis != "" {
			visMods = append(visMods, keyVis)
		}
		visible = strings.Join(visMods, "+")
	}

	if keySpoken != "" {
		spokenMods = append(spokenMods, keySpoken)
	}
	spoken = strings.Join(spokenMods, "+")
	return visible, spoken
}

func formatPrimaryKeyParts(k ui.Key, macOS bool) (vis, spoken string) {
	if k >= ui.KeyA && k <= ui.KeyZ {
		s := string(rune('A' + (k - ui.KeyA)))
		return s, s
	}
	if k >= ui.Key0 && k <= ui.Key9 {
		s := string(rune('0' + (k - ui.Key0)))
		return s, s
	}
	if k >= ui.KeyF1 && k <= ui.KeyF12 {
		s := fKeyLabel(int(k-ui.KeyF1) + 1)
		return s, s
	}
	switch k {
	case ui.KeyUnknown:
		return "", ""
	case ui.KeyEnter:
		if macOS {
			return "↩", "Enter"
		}
		return "Enter", "Enter"
	case ui.KeyEscape:
		if macOS {
			return "⎋", "Escape"
		}
		return "Esc", "Escape"
	case ui.KeyBackspace:
		if macOS {
			return "⌫", "Backspace"
		}
		return "Backspace", "Backspace"
	case ui.KeyDelete:
		if macOS {
			return "⌦", "Delete"
		}
		return "Del", "Delete"
	case ui.KeyTab:
		if macOS {
			return "⇥", "Tab"
		}
		return "Tab", "Tab"
	case ui.KeySpace:
		return "Space", "Space"
	case ui.KeyInsert:
		return "Ins", "Insert"
	case ui.KeyHome:
		return "Home", "Home"
	case ui.KeyEnd:
		return "End", "End"
	case ui.KeyPageUp:
		return "PgUp", "Page Up"
	case ui.KeyPageDown:
		return "PgDn", "Page Down"
	case ui.KeyLeft:
		if macOS {
			return "←", "Arrow Left"
		}
		return "Left", "Arrow Left"
	case ui.KeyRight:
		if macOS {
			return "→", "Arrow Right"
		}
		return "Right", "Arrow Right"
	case ui.KeyUp:
		if macOS {
			return "↑", "Arrow Up"
		}
		return "Up", "Arrow Up"
	case ui.KeyDown:
		if macOS {
			return "↓", "Arrow Down"
		}
		return "Down", "Arrow Down"
	case ui.KeyMinus:
		return "-", "Minus"
	case ui.KeyEqual:
		return "=", "Equal"
	case ui.KeyComma:
		return ",", "Comma"
	case ui.KeyPeriod:
		return ".", "Period"
	case ui.KeySlash:
		return "/", "Slash"
	case ui.KeySemicolon:
		return ";", "Semicolon"
	case ui.KeyQuote:
		return "'", "Quote"
	case ui.KeyBracketLeft:
		return "[", "Left Bracket"
	case ui.KeyBracketRight:
		return "]", "Right Bracket"
	case ui.KeyBackslash:
		return "\\", "Backslash"
	case ui.KeyBackquote:
		return "`", "Backquote"
	case ui.KeyContextMenu:
		return "Menu", "Context Menu"
	case ui.KeyBack:
		return "Back", "Back"
	case ui.KeyForward:
		return "Forward", "Forward"
	default:
		return "", ""
	}
}

func fKeyLabel(n int) string {
	switch n {
	case 1:
		return "F1"
	case 2:
		return "F2"
	case 3:
		return "F3"
	case 4:
		return "F4"
	case 5:
		return "F5"
	case 6:
		return "F6"
	case 7:
		return "F7"
	case 8:
		return "F8"
	case 9:
		return "F9"
	case 10:
		return "F10"
	case 11:
		return "F11"
	case 12:
		return "F12"
	default:
		return "F"
	}
}

// Kbd builds a compact non-interactive keyboard shortcut cap (RoleText) using
// SurfaceContainerHighest, an OutlineVariant border, and monospace tabular
// numerals. It never registers shortcuts or accepts keyboard focus.
func Kbd(c *ui.Context, chord KeyChord, opts ...KbdOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: Kbd takes at most one KbdOptions")
	}
	var o KbdOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	vis, spoken := formatKeyChordParts(chord, isMacKeyboardPlatform(), runtime.GOOS)
	if vis == "" {
		return ui.Box(c).Size(0, 0).AccessHidden(true)
	}

	th := CurrentTheme(c)
	cs := th.Colors
	bg := cs.SurfaceContainerHighest
	if bg.A == 0 {
		bg = SurfaceColorForElevation(th, tokens.Level3)
	}
	ink := cs.OnSurfaceVariant
	if ink.A == 0 {
		ink = cs.OnSurface
	}
	borderCol := cs.OutlineVariant
	if borderCol.A == 0 {
		borderCol = cs.Outline.Alpha(0.45)
	}
	borderW := float32(1)
	if hcW, hcCol := highContrastBorder(th); hcW > 0 && hcCol.A > 0 {
		borderW = hcW
		borderCol = hcCol
	}
	rad := th.Shapes.Radius(tokens.ShapeExtraSmall)
	if rad <= 0 {
		rad = 4
	}
	a11yLabel := o.AccessibleLabel
	if a11yLabel == "" {
		a11yLabel = spoken
	}
	monoFont := th.MonoFont
	if monoFont == "" {
		monoFont = "monospace"
	}

	capEl := ui.Row(c).
		MinHeight(20).
		Padding(2, 6).
		Radius(rad).
		Border(borderW, borderCol).
		Background(bg).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Shrink(0).
		Role(ui.RoleText).
		Label(a11yLabel)
	capEl.Children(func() {
		lbl := ui.Text(c, vis).
			NoWrap().
			Font(monoFont).
			TextColor(ink).
			AccessHidden(true)
		applyTypeStyleWithTheme(th, lbl, tokens.LabelSmall)
		TabularNums(lbl)
	})
	return capEl
}
