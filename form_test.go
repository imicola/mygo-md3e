package md3e

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormDesktopAlignmentSettingsGroupAndResponsiveResize(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	host := ""
	port := "8443"
	tls := true
	proto := "tcp"

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Fill().Padding(20).Background(canvasRGB).Children(func() {
				Form(c.Key("settings"), func() {
					SettingsGroup(c.Key("grp1"), "Connection", func() {
						FormField(c.Key("fHost"), "Primary Endpoint Host", func() {
							TextField(c.Key("tfHost"), &host, TextFieldOptions{Placeholder: "host.example"})
						})
						FormField(c.Key("fPort"), "Port", func() {
							TextField(c.Key("tfPort"), &port, TextFieldOptions{Placeholder: "443"})
						})
					}, SettingsGroupOptions{Description: "Server address settings"})

					SettingsGroup(c.Key("grp2"), "Transport", func() {
						FormField(c.Key("fTLS"), "Encryption", func() {
							Switch(c.Key("swTLS"), &tls, SwitchOptions{Label: "Require TLS"})
						})
						FormField(c.Key("fProto"), "Protocol", func() {
							TextField(c.Key("tfProto"), &proto, TextFieldOptions{Placeholder: "tcp"})
						})
					})
				})
			})
		})
	}, 800, 620)

	// 1. Verify desktop SettingsGroup groups and unified right-aligned label column.
	if _, ok := tt.AccessByRole(ui.RoleForm, ""); !ok {
		// RoleForm with empty Label behaves as group/form depending on platform, check RoleForm or RoleGroup exists.
		if len(selectAccessList(tt, ui.RoleForm)) == 0 {
			t.Fatal("expected RoleForm container")
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Connection"); !ok {
		t.Fatal("expected SettingsGroup RoleGroup Connection")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Transport"); !ok {
		t.Fatal("expected SettingsGroup RoleGroup Transport")
	}

	rLong, ok1 := tt.Find("Primary Endpoint Host")
	rShort, ok2 := tt.Find("Port")
	rProto, ok3 := tt.Find("Protocol")
	ctrlHost := buttonInfo(t, tt, ui.RoleTextField, "Primary Endpoint Host").Bounds
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing form labels: ok=(%v,%v,%v)", ok1, ok2, ok3)
	}
	// Desktop >= 600: labels sit beside controls (right-aligned along the same right edge X+W).
	if rLong.X+rLong.W >= ctrlHost.X {
		t.Fatalf("expected desktop label right edge (%v) left of control X (%v)", rLong.X+rLong.W, ctrlHost.X)
	}
	if diff := absF32((rShort.X + rShort.W) - (rLong.X + rLong.W)); diff > 2 {
		t.Fatalf("desktop labels not right-aligned across fields: shortRight=%v longRight=%v", rShort.X+rShort.W, rLong.X+rLong.W)
	}
	if diff := absF32((rProto.X + rProto.W) - (rLong.X + rLong.W)); diff > 2 {
		t.Fatalf("desktop labels not aligned across SettingsGroup boundary: protoRight=%v longRight=%v", rProto.X+rProto.W, rLong.X+rLong.W)
	}

	// 2. Focus Host editor, type text and start IME composition before resizing narrow -> wide.
	hx, hy := center(ctrlHost)
	tt.ClickAt(hx, hy)
	tt.Type("prod")
	tt.Compose("ni", 2)
	if !tt.Focused("Primary Endpoint Host") || host != "prod" {
		t.Fatalf("pre-resize editor state unexpected: focused=%v host=%q", tt.Focused("Primary Endpoint Host"), host)
	}

	// Resize below 600 DIP (420): labels stack above controls, SAME editor keeps focus, text & IME composition.
	tt.SetSize(420, 620)
	ctrlNarrow := buttonInfo(t, tt, ui.RoleTextField, "Primary Endpoint Host").Bounds
	lblNarrow, ok := tt.Find("Primary Endpoint Host")
	if !ok {
		t.Fatal("label missing after narrow resize")
	}
	if lblNarrow.Y >= ctrlNarrow.Y {
		t.Fatalf("expected stacked label above control at width 420: lbl=%+v ctrl=%+v", lblNarrow, ctrlNarrow)
	}
	if !tt.Focused("Primary Endpoint Host") {
		t.Fatal("editor lost focus when resizing 800 -> 420")
	}
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("editor lost active text input / IME session across 800 -> 420 resize")
	}
	// Type/commit IME right after narrow resize and verify text appends to the same editor cleanly.
	tt.Compose("", 0)
	tt.Type("-eu")
	if host != "prod-eu" {
		t.Fatalf("editor failed to preserve buffer across 800 -> 420 resize: host=%q", host)
	}

	// Resize back to 800 DIP: side-by-side layout restores and editor STILL keeps focus and content.
	tt.SetSize(800, 620)
	ctrlWideAgain := buttonInfo(t, tt, ui.RoleTextField, "Primary Endpoint Host").Bounds
	lblWideAgain, ok := tt.Find("Primary Endpoint Host")
	if !ok || lblWideAgain.X+lblWideAgain.W >= ctrlWideAgain.X {
		t.Fatalf("expected side-by-side layout restored at width 800: lbl=%+v ctrl=%+v", lblWideAgain, ctrlWideAgain)
	}
	if !tt.Focused("Primary Endpoint Host") {
		t.Fatal("editor lost focus when resizing 420 -> 800")
	}
	tt.Type("-1")
	if host != "prod-eu-1" {
		t.Fatalf("editor failed after 420 -> 800 resize: host=%q", host)
	}
}

func TestFormFieldControlNamingDescriptionErrorAndReset(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	tfVal := "bad"
	tfReadOnly := true
	sfVal := ""
	selVal := "r1"
	cbVal := "Paris"
	acVal := "custom"
	tags := []string{"go"}
	swOn := true
	chkOn := false
	radVal := "fast"

	errHost := "Invalid host"
	errSearch := "Required filter"
	errSelect := "Choose mode"
	errCombo := "Choose city"
	errAuto := "Invalid route"
	errToken := "Need 2 tags"
	errSw := "Must enable"
	errChk := "Must accept"
	errRad := "Invalid tier"

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			scroll := ui.Scroll(c).Size(680, 960).Background(canvasRGB)
			scroll.Children(func() {
				Form(c.Key("all"), func() {
					FormField(c.Key("f1"), "Field Host", func() {
						TextField(c.Key("c1"), &tfVal, TextFieldOptions{
							Placeholder: "placeholder-ignored",
							ReadOnly:    tfReadOnly,
						})
					}, FieldOptions{Description: "Primary hostname", Error: errHost})

					FormField(c.Key("f2"), "Field Search", func() {
						SearchField(c.Key("c2"), &sfVal, SearchOptions{
							Placeholder: "filter-ignored",
							Suggestions: []string{"Alpha", "Beta"},
						})
					}, FieldOptions{Description: "Filter rule", Error: errSearch})

					FormField(c.Key("f3"), "Field Select", func() {
						Select(c.Key("c3"), &selVal, []SelectChoice[string]{
							{Value: "r1", Label: "Rule"},
							{Value: "r2", Label: "Direct"},
						})
					}, FieldOptions{Description: "Routing mode", Error: errSelect})

					FormField(c.Key("f4"), "Field Combo", func() {
						Combobox(c.Key("c4"), &cbVal, []string{"Paris", "Lyon"}, CompletionOptions{
							Placeholder: "combo-ignored",
						})
					}, FieldOptions{Description: "Region city", Error: errCombo})

					FormField(c.Key("f5"), "Field Auto", func() {
						Autocomplete(c.Key("c5"), &acVal, []string{"edge", "core"}, CompletionOptions{
							Placeholder: "auto-ignored",
						})
					}, FieldOptions{Description: "Edge route", Error: errAuto})

					FormField(c.Key("f6"), "Field Tags", func() {
						TokenField(c.Key("c6"), &tags, []string{"go", "ui"})
					}, FieldOptions{Description: "Resource tags", Error: errToken})

					FormField(c.Key("f7"), "Field Switch", func() {
						Switch(c.Key("c7"), &swOn)
					}, FieldOptions{Description: "Switch helper", Error: errSw})

					FormField(c.Key("f8"), "Field Check", func() {
						Checkbox(c.Key("c8"), &chkOn)
					}, FieldOptions{Description: "Check helper", Error: errChk})

					FormField(c.Key("f9"), "Field Radio", func() {
						RadioGroup(c.Key("c9"), func() {
							Radio(c.Key("r1"), &radVal, "fast", "Fast")
							Radio(c.Key("r2"), &radVal, "safe", "Safe")
						})
					}, FieldOptions{Description: "Tier helper", Error: errRad})
				})
			})
		})
	}, 680, 960)

	// Verify all 9 controls inherit FormField Label (never Placeholder), Description, and Error/Invalid.
	cases := []struct {
		role ui.Role
		name string
		desc string
		err  string
	}{
		{ui.RoleTextField, "Field Host", "Primary hostname", errHost},
		{ui.RoleComboBox, "Field Search", "Filter rule", errSearch},
		{ui.RolePopUpButton, "Field Select", "Routing mode", errSelect},
		{ui.RoleComboBox, "Field Combo", "Region city", errCombo},
		{ui.RoleComboBox, "Field Auto", "Edge route", errAuto},
		{ui.RoleComboBox, "Field Tags", "Resource tags", errToken},
		{ui.RoleSwitch, "Field Switch", "Switch helper", errSw},
		{ui.RoleCheckBox, "Field Check", "Check helper", errChk},
		{ui.RoleRadioGroup, "Field Radio", "Tier helper", errRad},
	}
	for _, tc := range cases {
		info := buttonInfo(t, tt, tc.role, tc.name)
		if !info.Invalid {
			t.Errorf("%s: expected Invalid=true while Error=%q (info=%+v)", tc.name, tc.err, info)
		}
		wantDesc := tc.err + "\n" + tc.desc
		if info.Description != wantDesc && !(slices.Contains(info.ErrorMessage, tc.err) && info.Description == tc.desc) {
			t.Errorf("%s: Description = %q ErrorMessage=%v, want %q or ErrorMessage[%q]", tc.name, info.Description, info.ErrorMessage, wantDesc, tc.err)
		}
	}

	// Placeholder must NOT override FormField's label.
	if _, leaked := tt.AccessByRole(ui.RoleTextField, "placeholder-ignored"); leaked {
		t.Fatal("TextField Placeholder leaked into accessible Name inside FormField")
	}
	if _, leaked := tt.AccessByRole(ui.RoleComboBox, "combo-ignored"); leaked {
		t.Fatal("Combobox Placeholder leaked into accessible Name inside FormField")
	}

	// Visual error borders: Select bottom indicator & SearchField border reflect cs.Error while invalid.
	selInfo := buttonInfo(t, tt, ui.RolePopUpButton, "Field Select")
	selBottom := tt.Image().RGBAAt(int(selInfo.Bounds.X+selInfo.Bounds.W/2), int(selInfo.Bounds.Y+selInfo.Bounds.H-1))
	if absColorDiff(selBottom, rgbOf(th.Colors.Error)) > 36 {
		t.Fatalf("Select error bottom border = %v, want near Error %v", selBottom, rgbOf(th.Colors.Error))
	}

	// ReadOnly -> writable transition on TextField inside FormField:
	hostInfo := buttonInfo(t, tt, ui.RoleTextField, "Field Host")
	if !hostInfo.ReadOnly {
		t.Fatal("expected initial ReadOnly=true")
	}
	hx, hy := center(hostInfo.Bounds)
	tt.ClickAt(hx, hy)
	tt.Type("xyz")
	if tfVal != "bad" {
		t.Fatalf("ReadOnly TextField accepted input: %q", tfVal)
	}
	tfReadOnly = false
	tt.Frame()
	if hostInfo = buttonInfo(t, tt, ui.RoleTextField, "Field Host"); hostInfo.ReadOnly {
		t.Fatal("expected ReadOnly=false after transition back to writable")
	}
	tt.Type("-ok")
	if tfVal != "bad-ok" {
		t.Fatalf("TextField failed to become writable after ReadOnly->false: %q", tfVal)
	}

	// Clearing Error -> "" removes Invalid, clears ErrorMessage, restores valid border, keeps Description.
	errHost, errSearch, errSelect, errCombo, errAuto, errToken, errSw, errChk, errRad = "", "", "", "", "", "", "", "", ""
	tt.Frame()
	for _, tc := range cases {
		info := buttonInfo(t, tt, tc.role, tc.name)
		if info.Invalid || len(info.ErrorMessage) != 0 {
			t.Errorf("%s after clearing Error: Invalid=%v ErrorMessage=%v", tc.name, info.Invalid, info.ErrorMessage)
		}
		if info.Description != tc.desc {
			t.Errorf("%s after clearing Error: Description = %q, want %q", tc.name, info.Description, tc.desc)
		}
	}
	if tt.HasText("Invalid host") || tt.HasText("Choose mode") {
		t.Fatal("cleared error text remained visible")
	}

	// Clicking a FormField label toggles Checkbox / focuses Combobox cleanly.
	if lblChk, ok := tt.Find("Field Check"); ok {
		lx, ly := center(lblChk)
		tt.ClickAt(lx, ly)
		if !chkOn {
			t.Fatal("clicking FormField label did not toggle inner Checkbox")
		}
	}
	if lblCombo, ok := tt.Find("Field Combo"); ok {
		lx, ly := center(lblCombo)
		tt.ClickAt(lx, ly)
		if !tt.Focused("Field Combo") {
			t.Fatal("clicking FormField label did not focus inner Combobox")
		}
	}
}

func TestFormDirtyTransactionDiscardAndFailedSave(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	baselineHost := "localhost"
	baselineRole := "viewer"

	draftHost := baselineHost
	draftRole := baselineRole
	dirty := false
	hostErr := ""
	saveCalls := 0
	discardCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Fill().Padding(20).Background(canvasRGB).Children(func() {
				Form(c.Key("tx"), func() {
					FormField(c.Key("fHost"), "Host", func() {
						TextField(c.Key("inHost"), &draftHost, TextFieldOptions{
							Placeholder: "Enter host",
							OnChanged: func(string) {
								dirty = draftHost != baselineHost || draftRole != baselineRole
								hostErr = ""
							},
						})
					}, FieldOptions{Error: hostErr})

					FormField(c.Key("fRole"), "Role", func() {
						Select(c.Key("selRole"), &draftRole, []SelectChoice[string]{
							{Value: "viewer", Label: "Viewer"},
							{Value: "admin", Label: "Admin"},
						}, SelectOptions[string]{
							OnChanged: func(string) {
								dirty = draftHost != baselineHost || draftRole != baselineRole
							},
						})
					})
				}, FormOptions{
					Dirty:     &dirty,
					CanSubmit: func() bool { return strings.TrimSpace(draftHost) != "" },
					OnSubmit: func() {
						saveCalls++
						if strings.Contains(draftHost, " ") {
							hostErr = "Hostname cannot contain spaces"
							return // keep dirty = true & draft intact
						}
						baselineHost = draftHost
						baselineRole = draftRole
						dirty = false
						hostErr = ""
					},
					OnDiscard: func() {
						discardCalls++
						draftHost = baselineHost
						draftRole = baselineRole
						dirty = false
						hostErr = ""
					},
				})
			})
		})
	}, 640, 420)

	// 1. Initially clean: Dirty Bar hidden.
	if tt.HasText("Unsaved changes") {
		t.Fatal("Dirty Bar must not render while Dirty=false")
	}

	// 2. Empty draftHost -> dirty=true, Dirty Bar appears, Save is Disabled (CanSubmit=false).
	hostIn := buttonInfo(t, tt, ui.RoleTextField, "Host")
	hx, hy := center(hostIn.Bounds)
	tt.ClickAt(hx, hy)
	tt.Command("selectAll")
	tt.Key(0, ui.KeyBackspace)
	if !dirty || !tt.HasText("Unsaved changes") {
		t.Fatalf("expected Dirty Bar after edit: dirty=%v texts=%v", dirty, tt.Texts())
	}
	saveBtn := buttonInfo(t, tt, ui.RoleButton, "Save")
	if !saveBtn.Disabled {
		t.Fatal("expected Save disabled while CanSubmit returns false")
	}
	sx, sy := center(saveBtn.Bounds)
	tt.ClickAt(sx, sy)
	if saveCalls != 0 {
		t.Fatalf("disabled Save triggered OnSubmit (%d)", saveCalls)
	}

	// 3. Refocus Host and enter invalid host with space ("bad host"): Save is enabled, fails validation:
	// - saves nothing to baselineHost
	// - keeps dirty=true, keeps draftHost="bad host", shows error
	// - form remains editable cleanly afterwards!
	tt.ClickAt(hx, hy)
	tt.Type("bad host")
	saveBtn = buttonInfo(t, tt, ui.RoleButton, "Save")
	if saveBtn.Disabled {
		t.Fatal("expected Save enabled for non-empty draft")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save failed: %v", err)
	}
	if saveCalls != 1 || baselineHost != "localhost" || draftHost != "bad host" || !dirty {
		t.Fatalf("failed Save state corrupted: calls=%d base=%q draft=%q dirty=%v",
			saveCalls, baselineHost, draftHost, dirty)
	}
	if hostErr != "Hostname cannot contain spaces" || !buttonInfo(t, tt, ui.RoleTextField, "Host").Invalid {
		t.Fatalf("expected validation error displayed on Host: hostErr=%q", hostErr)
	}
	// Editing remains enabled immediately after failed Save.
	tt.ClickAt(hx, hy)
	tt.Type("1")
	if draftHost != "bad host1" {
		t.Fatalf("Host field not editable after failed Save: %q", draftHost)
	}

	// 4. Discard reverts draft & clears error/dirty without modifying baseline.
	if err := tt.Click("Discard"); err != nil {
		t.Fatalf("click Discard failed: %v", err)
	}
	if discardCalls != 1 || baselineHost != "localhost" || draftHost != "localhost" || dirty || hostErr != "" {
		t.Fatalf("Discard state corrupted: calls=%d base=%q draft=%q dirty=%v err=%q",
			discardCalls, baselineHost, draftHost, dirty, hostErr)
	}
	if tt.HasText("Unsaved changes") || buttonInfo(t, tt, ui.RoleTextField, "Host").Invalid {
		t.Fatal("expected Dirty Bar and Invalid cleared after Discard")
	}

	// 5. Valid edit + Save commits to baseline and clears Dirty Bar.
	tt.ClickAt(hx, hy)
	tt.Command("selectAll")
	tt.Type("api.prod")
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save (valid) failed: %v", err)
	}
	if baselineHost != "api.prod" || dirty || tt.HasText("Unsaved changes") {
		t.Fatalf("valid Save did not commit: base=%q dirty=%v texts=%v", baselineHost, dirty, tt.Texts())
	}
}
