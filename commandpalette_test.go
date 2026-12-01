package md3e

import (
	"image"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func TestKbdFormattingA11yAndWidgetIntegrations(t *testing.T) {
	// Darwin / macOS compact glyphs & spoken accessible labels.
	vis, spoken := formatKeyChordParts(KeyChord{Mods: ui.Super, Key: ui.KeyK}, true, "darwin")
	if vis != "⌘K" || spoken != "Command+K" {
		t.Fatalf("mac Cmd+K = (%q, %q), want (\"⌘K\", \"Command+K\")", vis, spoken)
	}
	vis, spoken = formatKeyChordParts(KeyChord{Mods: ui.Alt | ui.Shift | ui.Super, Key: ui.KeyF}, true, "darwin")
	if vis != "⌥⇧⌘F" || spoken != "Option+Shift+Command+F" {
		t.Fatalf("mac Opt+Shift+Cmd+F = (%q, %q)", vis, spoken)
	}
	vis, spoken = formatKeyChordParts(KeyChord{Mods: ui.Ctrl | ui.Alt, Key: ui.KeyLeft}, true, "darwin")
	if vis != "⌃⌥←" || spoken != "Control+Option+Arrow Left" {
		t.Fatalf("mac Ctrl+Alt+Left = (%q, %q)", vis, spoken)
	}
	for _, tc := range []struct {
		k   ui.Key
		vis string
	}{
		{ui.KeyEnter, "↩"},
		{ui.KeyEscape, "⎋"},
		{ui.KeyBackspace, "⌫"},
		{ui.KeyDelete, "⌦"},
		{ui.KeyTab, "⇥"},
	} {
		if g, _ := formatKeyChordParts(KeyChord{Key: tc.k}, true, "darwin"); g != tc.vis {
			t.Fatalf("mac key %v = %q, want %q", tc.k, g, tc.vis)
		}
	}

	// Linux / Windows "+" joined format & full spoken names.
	vis, spoken = formatKeyChordParts(KeyChord{Mods: ui.Ctrl, Key: ui.KeyK}, false, "linux")
	if vis != "Ctrl+K" || spoken != "Control+K" {
		t.Fatalf("linux Ctrl+K = (%q, %q)", vis, spoken)
	}
	vis, spoken = formatKeyChordParts(KeyChord{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyZ}, false, "linux")
	if vis != "Ctrl+Shift+Z" || spoken != "Control+Shift+Z" {
		t.Fatalf("linux Ctrl+Shift+Z = (%q, %q)", vis, spoken)
	}
	vis, spoken = formatKeyChordParts(KeyChord{Mods: ui.Ctrl | ui.Alt, Key: ui.KeyLeft}, false, "linux")
	if vis != "Ctrl+Alt+Left" || spoken != "Control+Alt+Arrow Left" {
		t.Fatalf("linux Ctrl+Alt+Left = (%q, %q)", vis, spoken)
	}
	vis, spoken = formatKeyChordParts(KeyChord{Mods: ui.Super, Key: ui.KeySpace}, false, "windows")
	if vis != "Win+Space" || spoken != "Windows+Space" {
		t.Fatalf("win Super+Space = (%q, %q)", vis, spoken)
	}

	// Kbd widget + MenuItem / SearchField / PlainTooltip integrations:
	// - RoleText, spoken screen-reader name, non-focusable on Tab, never registers hotkeys.
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	chord := KeyChord{Mods: ui.Ctrl, Key: ui.KeyK}
	wantVis := FormatKeyChord(chord)
	_, wantSpoken := formatKeyChordWithSpoken(chord)
	menuOpen := true
	query := ""
	nextClicked := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Gap(10).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					b1 := Button(c.Key("b1"), "First")
					PlainTooltip(c, b1, "Command center", PlainTooltipOptions{ShortcutChord: chord})
					Kbd(c, chord)
					Kbd(c, KeyChord{Mods: ui.Shift, Key: ui.KeyEnter}, KbdOptions{AccessibleLabel: "Custom Submit Shortcut"})
					Button(c.Key("b2"), "Second").OnClick(func() { nextClicked++ })
				})
				SearchField(c.Key("search"), &query, SearchOptions{
					Label:         "Quick Search",
					ShortcutChord: chord,
				})
				DropdownMenu(c.Key("menu"), "Actions", []MenuItem{
					{Label: "Find", ShortcutChord: chord},
					{Label: "Legacy", Shortcut: "CUSTOM+X"},
				}, MenuOptions{Open: &menuOpen})
			})
		}).Fill()
	}, 640, 400)

	// Accessible RoleText + spoken labels + custom override.
	if _, ok := tt.AccessByRole(ui.RoleText, wantSpoken); !ok {
		t.Fatalf("expected RoleText with spoken label %q", wantSpoken)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "Custom Submit Shortcut"); !ok {
		t.Fatal("expected RoleText with overridden AccessibleLabel")
	}

	// Tooltip description integrates spoken shortcut chord cleanly.
	b1Info := buttonInfo(t, tt, ui.RoleButton, "First")
	if b1Info.Description != "Command center ("+wantSpoken+")" {
		t.Fatalf("PlainTooltip description = %q, want %q", b1Info.Description, "Command center ("+wantSpoken+")")
	}

	// MenuItem supports ShortcutChord alongside legacy string Shortcut.
	if !tt.HasText(wantVis) {
		t.Fatalf("expected visible shortcut %q rendered", wantVis)
	}
	if !tt.HasText("CUSTOM+X") {
		t.Fatal("MenuItem legacy Shortcut string regression")
	}

	// Kbd must NOT steal Tab focus.
	menuOpen = false
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatalf("1st Tab did not focus First")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Second") {
		t.Fatalf("Tab did not skip Kbd to Second")
	}

	// Pressing Ctrl+K when only Kbd/Menu/Search/Tooltip display the chord must NOT trigger navigation/click.
	tt.Key(ui.Ctrl, ui.KeyK)
	if nextClicked != 0 || query != "" || menuOpen {
		t.Fatal("display-only Kbd/ShortcutChord unexpectedly intercepted Ctrl+K")
	}
}

func TestCommandPaletteSortOrderAndUnicodeHighlightSpans(t *testing.T) {
	// 1. 4-key stable sort:
	//    (1) Label startsWith > (2) Contiguity (contiguous > fewer gaps > word boundary > earlier start)
	//    > (3) Recent MRU index > (4) ID lexicographical order.
	recent := []string{"cmd-recent-tie", "cmd-older-tie"}
	cmds := []Command{
		{ID: "cmd-keyword", Label: "Workbench Inspector", Keywords: []string{"open"}},
		{ID: "cmd-fuzzy", Label: "Overlay Preferences Notify", Group: "Misc"},
		{ID: "cmd-substr-late", Label: "Show Reopen Log"},
		{ID: "cmd-substr-word", Label: "File Open Now"},
		{ID: "cmd-prefix-older", Label: "Open Window"},
		{ID: "cmd-recent-tie", Label: "Save Buffer"},
		{ID: "cmd-older-tie", Label: "Save All"},
		{ID: "cmd-tie-b", Label: "Save Draft"},
		{ID: "cmd-tie-a", Label: "Save Copy"},
	}

	openRes := buildPaletteEntries(cmds, false, "open", nil)
	gotOpenIDs := make([]string, len(openRes))
	for i, e := range openRes {
		gotOpenIDs[i] = e.cmd.ID
	}
	wantOpenOrder := []string{
		"cmd-prefix-older", // startsWith("open")
		"cmd-substr-word",  // contiguous "Open" at word boundary idx 5 (beats idx 7 and keyword)
		"cmd-substr-late",  // contiguous "open" inside word at idx 7
		"cmd-keyword",      // contiguous keyword "open" at idx 0
		"cmd-fuzzy",        // non-contiguous o..p..e..n
	}
	if !slices.Equal(gotOpenIDs, wantOpenOrder) {
		t.Fatalf("sort for query \"open\" = %v, want %v", gotOpenIDs, wantOpenOrder)
	}

	// Check Recent & ID tie-breakers on query "save": all 4 match startsWith("save") + contiguous + firstIdx=0.
	saveRes := buildPaletteEntries(cmds, false, "save", &recent)
	gotSaveIDs := make([]string, len(saveRes))
	for i, e := range saveRes {
		gotSaveIDs[i] = e.cmd.ID
	}
	wantSaveOrder := []string{
		"cmd-recent-tie", // Recent[0]
		"cmd-older-tie",  // Recent[1]
		"cmd-tie-a",      // not recent, ID "cmd-tie-a" < "cmd-tie-b"
		"cmd-tie-b",
	}
	if !slices.Equal(gotSaveIDs, wantSaveOrder) {
		t.Fatalf("sort for query \"save\" = %v, want %v", gotSaveIDs, wantSaveOrder)
	}

	// 2. Unicode/CJK rune-level match intervals (1:1 rune indexing, zero UTF-8 corruption).
	cjkCmd := []Command{{ID: "cjk", Label: "打开命令面板 (Command)"}}
	cjkEntries := buildPaletteEntries(cjkCmd, false, "命令c", nil)
	if len(cjkEntries) != 1 {
		t.Fatalf("expected 1 CJK match, got %d", len(cjkEntries))
	}
	spans := buildPaletteHighlightSpans(cjkCmd[0].Label, cjkEntries[0].labelRanges, ui.RGB(10, 20, 30), ui.RGB(200, 210, 250))
	if len(spans) != 5 {
		t.Fatalf("CJK spans count = %d, want 5: %+v", len(spans), spans)
	}
	if spans[0].Text != "打开" || spans[0].Weight != 0 ||
		spans[1].Text != "命令" || spans[1].Weight != 700 ||
		spans[2].Text != "面板 (" || spans[2].Weight != 0 ||
		spans[3].Text != "C" || spans[3].Weight != 700 ||
		spans[4].Text != "ommand)" || spans[4].Weight != 0 {
		t.Fatalf("unexpected CJK highlight spans: %+v", spans)
	}
	var joined string
	for _, sp := range spans {
		if !utf8.ValidString(sp.Text) {
			t.Fatalf("invalid UTF-8 in span %q", sp.Text)
		}
		joined += sp.Text
	}
	if joined != cjkCmd[0].Label {
		t.Fatalf("joined spans = %q, want %q", joined, cjkCmd[0].Label)
	}
}

func TestCommandPaletteHierarchyShortcutsRecentAndMultiWindow(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)

	type winModel struct {
		open       bool
		recent     []string
		runLog     []string
		execLog    []string
		disabledGo int
		openWhen   bool
	}
	m1 := &winModel{}
	m2 := &winModel{}

	buildPaletteWindow := func(m *winModel) func(c *ui.Context) {
		cmds := []Command{
			{
				ID:       "rename",
				Label:    "Rename Symbol",
				Group:    "Refactor",
				Shortcut: KeyChord{Mods: ui.Ctrl, Key: ui.KeyK},
				Run: func() {
					m.execLog = append(m.execLog, "rename")
					m.openWhen = m.open
				},
			},
			{
				ID:       "locked",
				Label:    "Locked Action",
				Group:    "Refactor",
				Disabled: true,
				Run:      func() { m.disabledGo++ },
			},
			{
				ID:    "workspace",
				Label: "Workspace",
				Group: "Navigation",
				Children: []Command{
					{
						ID:       "ws-open",
						Label:    "Open Workspace",
						Keywords: []string{"folder", "命令"},
						Run:      func() { m.execLog = append(m.execLog, "ws-open") },
					},
					{
						ID:       "ws-settings",
						Label:    "Workspace Settings",
						Run:      func() { m.execLog = append(m.execLog, "ws-settings") },
					},
				},
			},
			{
				ID:       "disabled-group",
				Label:    "Restricted Group",
				Disabled: true,
				Children: []Command{
					{
						ID:    "restricted-leaf",
						Label: "Restricted Leaf",
						Run:   func() { m.disabledGo++ },
					},
				},
			},
		}
		return func(c *ui.Context) {
			ThemeScope(c, th, func() {
				box := ui.Column(c).Fill().Padding(20).Gap(12).Background(ui.RGB(255, 255, 255))
				if box.Shortcut(ui.Cmd, ui.KeyK) {
					m.open = true
				}
				box.Children(func() {
					Button(c.Key("launch"), "Open Palette").OnClick(func() {
						m.open = true
					})
					CommandPalette(c.Key("pal"), &m.open, cmds, PaletteOptions{
						Label:  "App Commands",
						Recent: &m.recent,
						OnRun:  func(id string) { m.runLog = append(m.runLog, id) },
					})
				})
			}).Fill()
		}
	}

	tt1 := ui.NewTester(buildPaletteWindow(m1), 720, 520)
	tt2 := ui.NewTester(buildPaletteWindow(m2), 720, 520)

	// Open tt1 via keyboard Shortcut Cmd/Ctrl+K from focused button; tt2 stays untouched.
	tt1.Key(0, ui.KeyTab)
	if !tt1.Focused("Open Palette") {
		t.Fatal("Tab did not focus Open Palette opener")
	}
	tt1.Key(ui.Cmd, ui.KeyK)
	tt1.Advance(300 * time.Millisecond)
	if !m1.open || m2.open {
		t.Fatalf("multi-window open state leaked: m1.open=%v m2.open=%v", m1.open, m2.open)
	}
	if _, ok := tt1.AccessByRole(ui.RoleDialog, "App Commands"); !ok {
		t.Fatal("CommandPalette did not mount RoleDialog")
	}

	// Verify Home / End wrap & disabled skip, then type parent query "work" before entering submenu "Workspace".
	tt1.Key(0, ui.KeyEnd) // jumps to last enabled ("Workspace")
	tt1.Key(0, ui.KeyHome) // jumps back to first enabled ("Rename Symbol")
	tt1.Key(0, ui.KeyDown) // skips Locked Action -> highlights Workspace
	tt1.Type("work")
	tt1.Frame()
	tt1.Key(0, ui.KeyEnter)
	tt1.Frame()
	if !m1.open {
		t.Fatal("entering submenu should NOT close CommandPalette")
	}
	if len(m1.runLog) != 0 || len(m1.execLog) != 0 {
		t.Fatalf("entering submenu ran callbacks unexpectedly: run=%v exec=%v", m1.runLog, m1.execLog)
	}
	if !tt1.HasText("Open Workspace") {
		t.Fatal("CommandPalette did not drill into Workspace children")
	}

	// Type filter inside submenu, then press Escape -> pops level back to root and restores parent query "work" + active item, without closing!
	tt1.Type("set")
	tt1.Frame()
	if !tt1.HasText("Workspace Settings") || tt1.HasText("Open Workspace") {
		t.Fatal("submenu query filter failed")
	}
	tt1.Key(0, ui.KeyEscape)
	tt1.Frame()
	if !m1.open {
		t.Fatal("Escape inside submenu should step back, not close palette")
	}
	if tt1.HasText("Rename Symbol") || !tt1.HasText("Workspace") {
		t.Fatal("Escape step-back did not restore parent query \"work\"")
	}
	palItem, hasPalItem := tt1.AccessByRole(ui.RoleOption, "Workspace")
	if !hasPalItem || (!palItem.Selected && !palItem.Checked) {
		t.Fatalf("Escape step-back did not restore active selection on Workspace: %+v (%v)", palItem, hasPalItem)
	}

	// Pressing Escape at root closes palette and restores focus immediately to Open Palette.
	tt1.Key(0, ui.KeyEscape)
	if m1.open {
		t.Fatal("root Escape did not close CommandPalette")
	}
	if !tt1.Focused("Open Palette") {
		t.Fatal("closing CommandPalette via Escape did not restore focus to opener")
	}
	tt1.Advance(250 * time.Millisecond)
	if tt1.FramePending() {
		t.Fatal("CommandPalette exit left pending frames")
	}

	// Reopen tt1, verify disabled leaf & disabled-parent descendant never run on click/search.
	tt1.Key(ui.Cmd, ui.KeyK)
	tt1.Advance(300 * time.Millisecond)
	tt1.Type("restricted")
	tt1.Frame()
	if r, ok := tt1.Find("Restricted Leaf"); ok {
		tt1.ClickAt(center(r))
	}
	tt1.Frame()
	if m1.disabledGo != 0 || !m1.open {
		t.Fatalf("clicking disabled descendant triggered run or closed: disabledGo=%d open=%v", m1.disabledGo, m1.open)
	}

	// Clear query cleanly and run "Rename Symbol" leaf -> closes FIRST, updates Recent, calls OnRun once, then Run once.
	tt1.Key(0, ui.KeyEscape) // closes palette cleanly
	tt1.Advance(250 * time.Millisecond)
	tt1.Key(ui.Cmd, ui.KeyK)
	tt1.Advance(300 * time.Millisecond)
	tt1.Key(0, ui.KeyEnter) // Rename Symbol is first enabled item
	tt1.Advance(250 * time.Millisecond)

	if m1.open || m1.openWhen {
		t.Fatalf("leaf Run saw open=true (must close before Run): open=%v openWhen=%v", m1.open, m1.openWhen)
	}
	if !slices.Equal(m1.runLog, []string{"rename"}) || !slices.Equal(m1.execLog, []string{"rename"}) {
		t.Fatalf("leaf execution log = (onRun=%v, run=%v), want single rename", m1.runLog, m1.execLog)
	}
	if !slices.Equal(m1.recent, []string{"rename"}) || len(m2.recent) != 0 {
		t.Fatalf("recent state invalid or leaked: m1.recent=%v m2.recent=%v", m1.recent, m2.recent)
	}
	// Verify tt2 remained completely isolated.
	if len(m2.execLog) != 0 || m2.open || tt2.HasText("Rename Symbol") {
		t.Fatalf("window 2 state mutated by window 1: %+v", m2)
	}

	// Verify 160ms Curve I exit scrim keyframes + ReduceMotion 0 pending frames.
	bg := ui.RGB(255, 255, 255)
	scrimCol := th.Colors.Scrim
	if scrimCol.A == 0 {
		scrimCol = ui.RGB(0, 0, 0)
	}
	tt1.Key(ui.Cmd, ui.KeyK)
	tt1.Advance(300 * time.Millisecond)
	tt1.Key(0, ui.KeyEscape)
	prevA := 1.0
	sampleKeyframesExact(tt1, 160*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, frame *image.RGBA) {
		wantA := 0.32 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		px := frame.RGBAAt(4, 4)
		assertCompositedAlphaNear(t, "CommandPalette exit scrim "+absT.String(), px, scrimCol, bg, wantA, 2)
		gotA := invertCompositedAlpha(px, scrimCol, bg)
		if gotA > prevA+0.015 {
			t.Fatalf("CommandPalette exit scrim bounced at %v: prev=%.3f got=%.3f", absT, prevA, gotA)
		}
		prevA = gotA
	})
	tt1.Advance(30 * time.Millisecond)
	if tt1.FramePending() {
		t.Fatal("CommandPalette L3 exit left pending frames")
	}

	tt1.SetPreferences(ui.Preferences{ReduceMotion: true})
	m1.open = true
	tt1.Frame()
	if tt1.FramePending() {
		t.Fatal("ReduceMotion open left pending frames")
	}
	m1.open = false
	tt1.Frame()
	if tt1.FramePending() {
		t.Fatal("ReduceMotion close left pending frames")
	}
}
