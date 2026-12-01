package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

type workbenchSettings struct {
	seedIdx           int
	customSeedActive  bool
	customSeedColor   ui.Color
	variantIdx        int
	surfaceIdx        int
	densityIdx        int
	darkMode          bool
	reduceMotion      bool
	rtlMode           bool
	sampleIntervalMs  float64
	workerConcurrency float64
	dohResolver       string
	bypassDomains     []string
}

func defaultWorkbenchSettings() workbenchSettings {
	return workbenchSettings{
		seedIdx:           0, // Nebula (#6750A4)
		customSeedActive:  false,
		customSeedColor:   seedPresets[0].color,
		variantIdx:        0, // TonalSpot
		surfaceIdx:        0, // SurfaceNeutral
		densityIdx:        1, // Desktop
		darkMode:          true,
		reduceMotion:      false,
		rtlMode:           false,
		sampleIntervalMs:  float64(sampleInterval.Milliseconds()),
		workerConcurrency: 4,
		dohResolver:       "https://cloudflare-dns.com/dns-query",
		bypassDomains:     []string{"localhost", "*.local", "10.0.0.0/8"},
	}
}

func (s workbenchSettings) clone() workbenchSettings {
	cp := s
	cp.bypassDomains = slices.Clone(s.bypassDomains)
	return cp
}

func (s workbenchSettings) equal(other workbenchSettings) bool {
	if s.seedIdx != other.seedIdx ||
		s.customSeedActive != other.customSeedActive ||
		s.customSeedColor != other.customSeedColor ||
		s.variantIdx != other.variantIdx ||
		s.surfaceIdx != other.surfaceIdx ||
		s.densityIdx != other.densityIdx ||
		s.darkMode != other.darkMode ||
		s.reduceMotion != other.reduceMotion ||
		s.rtlMode != other.rtlMode ||
		s.sampleIntervalMs != other.sampleIntervalMs ||
		s.workerConcurrency != other.workerConcurrency ||
		s.dohResolver != other.dohResolver {
		return false
	}
	return slices.Equal(s.bypassDomains, other.bypassDomains)
}

var (
	dohResolverChoices = []string{
		"https://cloudflare-dns.com/dns-query",
		"https://dns.google/dns-query",
		"https://dns.quad9.net/dns-query",
		"https://doh.opendns.com/dns-query",
	}
	bypassDomainSuggestions = []string{
		"localhost",
		"*.local",
		"*.internal",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}
)

func (a *appState) settingsDirty() bool {
	return !a.settingsDraft.equal(a.settingsCommitted)
}

func (a *appState) syncCommittedSettingsToApp() {
	s := &a.settingsCommitted
	a.seedIdx = clampIndex(s.seedIdx, len(seedPresets))
	a.variantIdx = clampIndex(s.variantIdx, len(variantPresets))
	a.surfaceStyleIdx = clampIndex(s.surfaceIdx, len(surfaceStyleNames))
	a.densityIdx = clampIndex(s.densityIdx, len(densityNames))
	a.dark = s.darkMode
	a.reduce = s.reduceMotion
	a.rtl = s.rtlMode
	a.syncTabDirtyState()
}

func (a *appState) commitSettingsDraft() {
	prev := a.settingsCommitted.clone()
	a.settingsCommitted = a.settingsDraft.clone()
	a.media.followCoverTheme = false
	a.syncCommittedSettingsToApp()
	a.dirty = true
	a.enqueueToast(md3e.SnackbarOptions{
		Message:     "Settings saved",
		ActionLabel: "Undo",
		OnAction: func() {
			a.settingsCommitted = prev.clone()
			a.settingsDraft = prev.clone()
			a.syncCommittedSettingsToApp()
			a.dirty = true
		},
	})
}

func (a *appState) discardSettingsDraft() {
	a.settingsDraft = a.settingsCommitted.clone()
	a.syncTabDirtyState()
	a.dirty = true
	a.enqueueToast(md3e.SnackbarOptions{Message: "Reverted unsaved settings"})
}

func (a *appState) settingsView(c *ui.Context) {
	cs := a.currentTheme().Colors

	seedChoices := make([]md3e.SelectChoice[int], len(seedPresets))
	for i, sp := range seedPresets {
		seedChoices[i] = md3e.SelectChoice[int]{Value: i, Label: sp.name}
	}
	variantChoices := make([]md3e.SelectChoice[int], len(variantPresets))
	for i, vp := range variantPresets {
		variantChoices[i] = md3e.SelectChoice[int]{Value: i, Label: vp.label}
	}
	surfaceChoices := make([]md3e.SelectChoice[int], len(surfaceStyleNames))
	for i, name := range surfaceStyleNames {
		surfaceChoices[i] = md3e.SelectChoice[int]{Value: i, Label: name}
	}
	densityChoices := make([]md3e.SelectChoice[int], len(densityNames))
	for i, name := range densityNames {
		densityChoices[i] = md3e.SelectChoice[int]{Value: i, Label: name}
	}

	dirty := a.settingsDirty()
	scroll := ui.Scroll(c.Key("settings-scroll")).Fill()
	scroll.Children(func() {
		ui.Column(c).FillWidth().Padding(16, 22).Gap(12).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				md3e.Text(c, "Workbench Settings", tokens.HeadlineSmall, true)
				md3e.Text(c, "Appearance palette, tonal surfaces, desktop density, and traffic engine defaults.", tokens.BodySmall).
					TextColor(cs.OnSurfaceVariant)
			})

			md3e.Surface(c, md3e.SurfaceOptions{
				Color:      cs.SurfaceContainerLow,
				ShapeScale: tokens.ShapeLargeIncreased,
			}).FillWidth().Padding(16).Column().Children(func() {
				md3e.Form(c.Key("settings-form"), func() {
					md3e.SettingsGroup(c.Key("grp-appearance"), "Appearance & Theme", func() {
						md3e.FormField(c.Key("ff-seed"), "Theme seed", func() {
							ui.Row(c).AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
								md3e.Select(c.Key("set-seed"), &a.settingsDraft.seedIdx, seedChoices, md3e.SelectOptions[int]{
									Label:   "Color preset",
									Variant: md3e.TextFieldFilled,
									OnChanged: func(idx int) {
										a.settingsDraft.customSeedActive = false
										a.settingsDraft.customSeedColor = seedPresets[clampIndex(idx, len(seedPresets))].color
										a.syncTabDirtyState()
										a.dirty = true
									},
								})
								md3e.ColorWell(c.Key("set-colorwell"), &a.settingsDraft.customSeedColor, md3e.ColorWellOptions{
									Label:   "Custom seed",
									ShowHex: true,
									OnChanged: func(ui.Color) {
										a.settingsDraft.customSeedActive = true
										a.syncTabDirtyState()
										a.dirty = true
									},
								})
							})
						})

						md3e.FormField(c.Key("ff-variant"), "Scheme & surface", func() {
							ui.Row(c).AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
								md3e.Select(c.Key("set-variant"), &a.settingsDraft.variantIdx, variantChoices, md3e.SelectOptions[int]{
									Label:   "Scheme variant",
									Variant: md3e.TextFieldFilled,
									OnChanged: func(int) {
										a.syncTabDirtyState()
										a.dirty = true
									},
								})
								md3e.Select(c.Key("set-surface"), &a.settingsDraft.surfaceIdx, surfaceChoices, md3e.SelectOptions[int]{
									Label:   "Surface style",
									Variant: md3e.TextFieldFilled,
									OnChanged: func(int) {
										a.syncTabDirtyState()
										a.dirty = true
									},
								})
							})
						})

						md3e.FormField(c.Key("ff-density"), "Density", func() {
							md3e.Select(c.Key("set-density"), &a.settingsDraft.densityIdx, densityChoices, md3e.SelectOptions[int]{
								Variant: md3e.TextFieldFilled,
								OnChanged: func(int) {
									a.syncTabDirtyState()
									a.dirty = true
								},
							})
						})

						md3e.FormField(c.Key("ff-behavior"), "Behavior", func() {
							ui.Row(c).AlignItems(ui.Center).Gap(16).Wrap().Children(func() {
								if md3e.Switch(c.Key("set-dark"), &a.settingsDraft.darkMode, md3e.SwitchOptions{
									Label: "Dark mode",
								}).Changed() {
									a.syncTabDirtyState()
									a.dirty = true
								}
								if md3e.Switch(c.Key("set-reduce"), &a.settingsDraft.reduceMotion, md3e.SwitchOptions{
									Label: "Reduce motion",
								}).Changed() {
									a.syncTabDirtyState()
									a.dirty = true
								}
								if md3e.Switch(c.Key("set-rtl"), &a.settingsDraft.rtlMode, md3e.SwitchOptions{
									Label: "Right-to-left (RTL)",
								}).Changed() {
									a.syncTabDirtyState()
									a.dirty = true
								}
							})
						})
					}, md3e.SettingsGroupOptions{
						Description: "All color, motion, and typography tokens apply upon Save.",
					})

					md3e.SettingsGroup(c.Key("grp-engine"), "Engine & Routing", func() {
						md3e.FormField(c.Key("ff-interval"), "Sampling & workers", func() {
							ui.Row(c).AlignItems(ui.Center).Gap(12).Wrap().Children(func() {
								md3e.NumberInput(c.Key("set-interval"), &a.settingsDraft.sampleIntervalMs, 100, 5000, 100, md3e.NumberInputOptions{
									Label:  "Sample interval",
									Suffix: "ms",
									OnChanged: func(float64) {
										a.syncTabDirtyState()
										a.dirty = true
									},
								})
								md3e.Stepper(c.Key("set-workers"), &a.settingsDraft.workerConcurrency, 1, 16, 1, md3e.StepperOptions{
									Label:     "Worker threads",
									ShowValue: true,
									OnChanged: func(float64) {
										a.syncTabDirtyState()
										a.dirty = true
									},
								})
							})
						})

						md3e.FormField(c.Key("ff-doh"), "Default DoH resolver", func() {
							md3e.Autocomplete(c.Key("set-doh"), &a.settingsDraft.dohResolver, dohResolverChoices, md3e.CompletionOptions{
								Placeholder: "https://cloudflare-dns.com/dns-query",
								OnChanged: func(string) {
									a.syncTabDirtyState()
									a.dirty = true
								},
							})
						})

						md3e.FormField(c.Key("ff-bypass"), "Bypass domains", func() {
							md3e.TokenField(c.Key("set-bypass"), &a.settingsDraft.bypassDomains, bypassDomainSuggestions, md3e.TokenFieldOptions{
								Label: "Bypass domains",
								OnChanged: func([]string) {
									a.syncTabDirtyState()
									a.dirty = true
								},
							})
						})
					}, md3e.SettingsGroupOptions{
						Description: fmt.Sprintf("Active seed %s · %d worker threads.", formatHexRGB(a.settingsDraft.customSeedColor), int(a.settingsDraft.workerConcurrency)),
					})
				}, md3e.FormOptions{
					Dirty:     &dirty,
					OnSubmit:  a.commitSettingsDraft,
					OnDiscard: a.discardSettingsDraft,
				})
			})
		})
	})
}

func clampIndex(idx, n int) int {
	if n <= 0 {
		return 0
	}
	if idx < 0 {
		return 0
	}
	if idx >= n {
		return n - 1
	}
	return idx
}
