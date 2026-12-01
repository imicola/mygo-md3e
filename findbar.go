package md3e

import (
	"regexp"
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

// FindOptions configures optional search flags and inline replacement controls
// for FindBar.
type FindOptions struct {
	// CaseSensitive optionally binds the case-sensitivity ("Aa") toggle state.
	CaseSensitive *bool
	// Regex optionally binds the regular-expression (".*") toggle state. When
	// enabled, non-empty queries are compiled via regexp.Compile; invalid
	// patterns clear effective matches to zero, clamp *current to 0, show a
	// RoleAlert validation error, and disable Replace actions.
	Regex *bool
	// Replacement optionally enables a second compact replacement row bound to
	// this string alongside "Replace" and "Replace All" actions.
	Replacement *string
	// OnReplace runs when the user triggers single replacement (all=false via
	// Replace button or Enter in the replacement input) or replace-all
	// (all=true via Replace All button or Cmd/Ctrl+Enter).
	OnReplace func(all bool)
}

type (
	findBarStateKey        struct{}
	findBarUpstreamKey     struct{}
	findBarCaseToggleKey   struct{}
	findBarRegexToggleKey  struct{}
	findBarReplaceInputKey struct{}
	findBarReplaceOneKey   struct{}
	findBarReplaceAllKey   struct{}
)

type findBarState struct {
	wasOpen        bool
	wasFocusWithin bool
	opener         weak.Pointer[ui.Handle]
	pendingReplace int // 0=none, 1=one, 2=all
	srv            ui.Services
}

// FindBar builds an inline Material Design 3 Expressive find-and-replace bar
// while *open is true, bridging upstream ui.FindBar inside an isolated parent
// container with optional CaseSensitive ("Aa"), Regex (".*"), and Replacement
// controls.
//
// When closed, FindBar mounts no ui.FindBar, shortcuts, or focus stops so
// inactive documents never contend for Cmd+G / F3. Callers with multiple
// documents should install FindBar only for the active document (or ensure
// at most one document has *open == true at a time). Closing via Escape, Done,
// or setting *open = false restores keyboard focus to the triggering editor or
// control if focus lived inside the bar.
func FindBar(c *ui.Context, open *bool, query *string, matches int, current *int, opts ...FindOptions) ui.Element {
	if len(opts) > 1 {
		panic("md3e: FindBar takes at most one FindOptions")
	}
	var o FindOptions
	if len(opts) == 1 {
		o = opts[0]
	}

	isOpen := open != nil && *open && query != nil
	if !isOpen {
		host := ui.Box(c).Size(0, 0).MinWidth(0).MinHeight(0)
		st := localPtr(host, findBarStateKey{}, func() *findBarState { return &findBarState{} })
		if st.wasOpen && st.wasFocusWithin {
			restoreOverlayFocus(c, &st.opener)
		}
		st.wasOpen = false
		st.wasFocusWithin = false
		st.pendingReplace = 0
		st.opener = weak.Pointer[ui.Handle]{}
		return host
	}

	th := CurrentTheme(c)
	cs := th.Colors
	origUI := c.Theme()
	if origUI == nil {
		origUI = th.ToUITheme()
	}

	host := ui.Column(c).
		FillWidth().
		MinWidth(0).
		Role(ui.RoleSearch).
		Label("Find")
	st := localPtr(host, findBarStateKey{}, func() *findBarState { return &findBarState{} })
	st.srv = c.Services()
	if !st.wasOpen {
		st.opener = captureOverlayOpener(c)
		st.wasFocusWithin = false
		st.pendingReplace = 0
	}

	var regexErr string
	if o.Regex != nil && *o.Regex && *query != "" {
		if _, err := regexp.Compile(*query); err != nil {
			regexErr = err.Error()
		}
	}

	effectiveMatches := max(0, matches)
	if regexErr != "" {
		effectiveMatches = 0
		if current != nil {
			*current = 0
		}
	} else if current != nil {
		if effectiveMatches == 0 {
			*current = 0
		} else {
			*current = max(0, min(*current, effectiveMatches-1))
		}
	}

	panelBg := SurfaceColorForElevation(th, tokens.Level3)
	radius := th.Shapes.Radius(tokens.ShapeMedium)
	radii := [4]float32{radius, radius, radius, radius}
	borderW := float32(1)
	borderCol := resolveHairlineColor(th, panelBg)
	if hcW, hcCol := highContrastBorder(th); hcW > 0 && hcCol.A > 0 {
		borderW = hcW
		borderCol = hcCol
	}
	if regexErr != "" && cs.Error.A > 0 {
		borderW = 1.5
		borderCol = cs.Error
	}

	findTheme := *origUI
	findTheme.Background = ui.Transparent
	findTheme.Surface = panelBg
	findTheme.SurfaceHover = cs.OnSurface.Alpha(float32(tokens.StateHoverOpacity)).Over(panelBg)
	findTheme.SurfacePressed = cs.OnSurface.Alpha(float32(tokens.StatePressedOpacity)).Over(panelBg)
	findTheme.Text = cs.OnSurface
	findTheme.TextMuted = cs.OnSurfaceVariant
	findTheme.Border = resolveHairlineColor(th, panelBg)
	findTheme.Accent = cs.Primary
	findTheme.AccentText = cs.OnPrimary
	if regexErr != "" && cs.Error.A > 0 {
		findTheme.Accent = cs.Error
	}
	findTheme.Radius = 8
	registerThemeAlias(&findTheme, th)

	replaceDisabled := effectiveMatches <= 0 || regexErr != "" || o.OnReplace == nil
	if st.pendingReplace != 0 {
		mode := st.pendingReplace
		st.pendingReplace = 0
		if !replaceDisabled && o.OnReplace != nil {
			o.OnReplace(mode == 2)
		}
	}

	card := ui.Column(c).
		FillWidth().
		MinWidth(0).
		Padding(8, 12).
		Gap(6).
		Radius(radius).
		Background(panelBg).
		TextColor(cs.OnSurface)
	if borderW > 0 && borderCol.A > 0 {
		card.Border(borderW, borderCol)
	}
	attachTopSpecular(card, th, tokens.Level2, radii)
	ApplyElevationShadows(th, card, tokens.Level2)

	var barChanged bool
	var replaceAllRequested bool
	var replaceOneRequested bool

	host.Children(func() {
		card.Children(func() {
			// Primary Find row: upstream ui.FindBar + optional Aa / .* option toggles.
			findRow := ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center)
			findRow.Children(func() {
				ui.Themed(c, &findTheme).Grow(1).MinWidth(0).Children(func() {
					bar := ui.FindBar(c.Key(findBarUpstreamKey{}), open, query, effectiveMatches, current).
						FillWidth().
						MinWidth(0)
					barChanged = bar.Changed()
				})

				if o.CaseSensitive != nil {
					if buildFindTogglePill(c.Key(findBarCaseToggleKey{}), th, "Aa", "Match case", *o.CaseSensitive).Clicked() {
						*o.CaseSensitive = !*o.CaseSensitive
					}
				}
				if o.Regex != nil {
					if buildFindTogglePill(c.Key(findBarRegexToggleKey{}), th, ".*", "Regular expression", *o.Regex).Clicked() {
						*o.Regex = !*o.Regex
					}
				}
			})

			// Regex validation feedback (ARIA RoleAlert).
			if regexErr != "" {
				errCol := cs.Error
				if errCol.A == 0 {
					errCol = ui.RGB(0xB3, 0x26, 0x1E)
				}
				errTxt := ui.Text(c, "Invalid regular expression: "+regexErr).
					Role(ui.RoleAlert).
					TextColor(errCol)
				applyTypeStyleWithTheme(th, errTxt, tokens.LabelSmall)
			}

			// Optional compact Replacement row.
			if o.Replacement != nil {
				repRow := ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center)
				repRow.Children(func() {
					inpBg := cs.SurfaceContainerHighest
					if inpBg.A == 0 {
						inpBg = SurfaceColorForElevation(th, tokens.Level1)
					}
					inpBorder := resolveHairlineColor(th, inpBg)
					if inpBorder.A == 0 {
						inpBorder = cs.OutlineVariant
					}
					inpBox := ui.Row(c).
						Grow(1).
						MinWidth(0).
						MinHeight(32).
						Padding(4, 10).
						Radius(8).
						AlignItems(ui.Center).
						Background(inpBg).
						Border(1, inpBorder)
					var repInput ui.Element
					inpBox.Children(func() {
						repInput = ui.TextInputBase(c.Key(findBarReplaceInputKey{}), o.Replacement).
							Placeholder("Replace with...").
							Label("Replace").
							DimDisabled(false).
							FocusRing(false).
							Grow(1).
							MinWidth(0).
							TextColor(cs.OnSurface).
							PlaceholderColor(cs.OnSurfaceVariant).
							CaretColor(cs.Primary)
						applyTypeStyleWithTheme(th, repInput, tokens.BodyMedium)
						repInput.OnTextKey(func(k ui.TextKey) bool {
							if k.Key != ui.KeyEnter {
								return false
							}
							if k.Mods == ui.Cmd || k.Mods == ui.Ctrl {
								st.pendingReplace = 2
								st.srv.Invalidate()
								return true
							}
							if k.Mods == 0 {
								st.pendingReplace = 1
								st.srv.Invalidate()
								return true
							}
							return false
						})
					})
					if !replaceDisabled && repInput.Valid() && repInput.Submitted() {
						replaceOneRequested = true
					}

					if Button(c.Key(findBarReplaceOneKey{}), "Replace", ButtonOptions{
						Variant:  ButtonTonal,
						Size:     tokens.SizeXS,
						Disabled: replaceDisabled,
					}).Clicked() {
						replaceOneRequested = true
					}
					if Button(c.Key(findBarReplaceAllKey{}), "Replace All", ButtonOptions{
						Variant:  ButtonTonal,
						Size:     tokens.SizeXS,
						Disabled: replaceDisabled,
					}).Clicked() {
						replaceAllRequested = true
					}
				})
			}
		})
	})

	if barChanged {
		host.SetChanged()
	}

	// Execute queued or clicked replacement actions outside child layout builders.
	if !replaceDisabled && o.OnReplace != nil {
		if replaceAllRequested {
			st.pendingReplace = 0
			o.OnReplace(true)
		} else if replaceOneRequested {
			st.pendingReplace = 0
			o.OnReplace(false)
		}
	}

	// Allow Escape anywhere in the expanded card (including toggles / replace box)
	// to close the FindBar cleanly when *open was still true.
	if *open && card.Shortcut(0, ui.KeyEscape) {
		*open = false
	}

	focusWithinNow := card.Valid() && card.FocusWithin()
	if !*open {
		if st.wasFocusWithin || focusWithinNow {
			restoreOverlayFocus(c, &st.opener)
		}
		st.wasOpen = false
		st.wasFocusWithin = false
		st.opener = weak.Pointer[ui.Handle]{}
	} else {
		st.wasOpen = true
		st.wasFocusWithin = focusWithinNow
	}

	return host
}

func buildFindTogglePill(c *ui.Context, th *Theme, glyph, label string, checked bool) ui.Element {
	cs := th.Colors
	bg := ui.Transparent
	ink := cs.OnSurfaceVariant
	borderCol := resolveHairlineColor(th, cs.SurfaceContainerHigh)
	if borderCol.A == 0 {
		borderCol = cs.OutlineVariant
	}
	if checked {
		bg = cs.SecondaryContainer
		if bg.A == 0 {
			bg = cs.Primary.Alpha(0.16)
		}
		ink = cs.OnSecondaryContainer
		if ink.A == 0 {
			ink = cs.Primary
		}
		if cs.Primary.A > 0 {
			borderCol = cs.Primary.Alpha(0.5)
		}
	}
	if hcW, hcCol := highContrastBorder(th); hcW > 0 && hcCol.A > 0 {
		borderCol = hcCol
	}

	mono := th.MonoFont
	if mono == "" {
		mono = "monospace"
	}

	btn := ui.ButtonBase(c).
		MinWidth(32).
		Height(32).
		Padding(0, 8).
		Radius(8).
		Shrink(0).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Background(bg).
		Border(1, borderCol).
		FocusRing(false).
		Role(ui.RoleToggleButton).
		Label(label).
		Checked(checked)
	attachRippleWithContext(c, th, btn, StateLayerOptions{
		Color:  ink,
		Radius: 8,
	})
	btn.Children(func() {
		tEl := ui.Text(c, glyph).
			NoWrap().
			Font(mono).
			TextColor(ink).
			AccessHidden(true)
		applyTypeStyleWithTheme(th, tEl, tokens.LabelMedium)
	})
	return btn
}
