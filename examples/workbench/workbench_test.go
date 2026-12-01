package main

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func newWorkbenchTester(t *testing.T, pause bool) (*appState, *ui.Tester) {
	t.Helper()
	a := newApp()
	t.Cleanup(a.media.close)
	tt := ui.NewTester(a.view, 1160, 760)
	tt.Frame()
	if !tt.HasText("Tunnel Core") {
		t.Fatal("workbench monitor hero card is missing")
	}
	if pause {
		if err := tt.Click("Engine toggle"); err != nil {
			t.Fatalf("pause engine: %v", err)
		}
		tt.Advance(800 * time.Millisecond)
		if a.mon.running {
			t.Fatal("Engine toggle did not pause live telemetry")
		}
	}
	return a, tt
}

func centerOf(r ui.Rect) (float32, float32) {
	return r.X + r.W/2, r.Y + r.H/2
}

func checkNamedControls(t *testing.T, tt *ui.Tester, where string) {
	t.Helper()
	for _, info := range tt.AccessAll() {
		switch info.Role {
		case ui.RoleButton, ui.RoleToggleButton, ui.RoleTab, ui.RoleRadio,
			ui.RoleCheckBox, ui.RoleSwitch, ui.RoleSlider, ui.RoleTextField,
			ui.RoleMeter, ui.RolePopUpButton, ui.RoleStepper, ui.RoleColorWell, ui.RoleTable:
			if info.Role == ui.RoleTable && where == "docs reader" {
				// Read-only GFM tables rendered by upstream ui.Markdown carry no ARIA label.
				continue
			}
			if info.Name == "" {
				t.Fatalf("%s: a %v at %v has no accessible name", where, info.Role, info.Bounds)
			}
		}
	}
}

func meanLuma(img *image.RGBA) float64 {
	b := img.Bounds()
	var sum float64
	var count int
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			c := img.RGBAAt(x, y)
			sum += 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func TestWorkbenchMonitorLiveTelemetryAndPause(t *testing.T) {
	a, tt := newWorkbenchTester(t, false)

	// Verify Nebula dark Desktop defaults (TonalSpot + SurfaceNeutral).
	th := a.currentTheme()
	if !th.Dark || th.Density != tokens.DensityDesktop || seedPresets[a.seedIdx].name != "Nebula" ||
		a.surfaceStyle() != tokens.SurfaceNeutral || variantPresets[a.variantIdx].variant != tokens.TonalSpot {
		t.Fatalf("unexpected defaults: dark=%v density=%v seed=%q surface=%v variant=%v",
			th.Dark, th.Density, seedPresets[a.seedIdx].name, a.surfaceStyle(), variantPresets[a.variantIdx].variant)
	}
	if _, ok := tt.AccessByRole(ui.RoleMeter, "Process memory breakdown"); !ok {
		t.Fatal("process memory StackedProgress meter is missing")
	}

	startTicks := a.mon.tickCount
	startSeq := a.mon.downRing.Sequence()

	// Advance virtual clock across two 500ms telemetry ticks.
	tt.Advance(1100 * time.Millisecond)
	if a.mon.tickCount <= startTicks {
		t.Fatalf("live telemetry did not advance: start=%d now=%d", startTicks, a.mon.tickCount)
	}
	if a.mon.downRing.Sequence() <= startSeq {
		t.Fatalf("downRing sequence did not advance: start=%d now=%d", startSeq, a.mon.downRing.Sequence())
	}

	// Pause via cookie MorphIconButton and verify zero pending frames once settled.
	if err := tt.Click("Engine toggle"); err != nil {
		t.Fatalf("pause engine: %v", err)
	}
	tt.Advance(800 * time.Millisecond)
	if a.mon.running {
		t.Fatal("Engine toggle did not pause monitor")
	}
	if !tt.HasText("Engine Paused") {
		t.Fatal("paused status text is missing")
	}
	if tt.FramePending() {
		t.Fatal("paused workbench monitor still requests animation frames")
	}

	frozenTicks := a.mon.tickCount
	tt.Advance(1500 * time.Millisecond)
	if a.mon.tickCount != frozenTicks {
		t.Fatalf("paused telemetry kept ticking: before=%d after=%d", frozenTicks, a.mon.tickCount)
	}

	// Resume playback.
	if err := tt.Click("Engine toggle"); err != nil {
		t.Fatalf("resume engine: %v", err)
	}
	tt.Advance(600 * time.Millisecond)
	if !a.mon.running || a.mon.tickCount <= frozenTicks {
		t.Fatalf("resumed telemetry did not advance: running=%v ticks=%d->%d", a.mon.running, frozenTicks, a.mon.tickCount)
	}
}

func TestWorkbenchDataTable10KAnd100K(t *testing.T) {
	a, tt := newWorkbenchTester(t, true)

	if len(a.mon.filtered) != scale10K {
		t.Fatalf("initial connection count = %d, want %d", len(a.mon.filtered), scale10K)
	}
	if _, ok := tt.AccessByRole(ui.RoleTable, "Connections virtual table"); !ok {
		t.Fatal("Connections DataTable is missing")
	}

	// Switch dataset scale to 100,000 rows and verify deep virtual scrolling.
	if err := tt.Click("100K rows"); err != nil {
		t.Fatalf("switch to 100K rows: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	if len(a.mon.filtered) != scale100K {
		t.Fatalf("100K filtered count = %d, want %d", len(a.mon.filtered), scale100K)
	}

	// Scroll page down via outer margin so DataTable does not capture the wheel,
	// then scroll DataTable itself to row 50,000.
	tt.Wheel(205, 120, 0, 500)
	tt.Advance(400 * time.Millisecond)
	a.mon.connTableState.ScrollTo(50_000, ui.Start)
	tt.Frame()
	wantHost := a.mon.hostAt(50_000)
	if wantHost == "" || !tt.HasText(wantHost) {
		t.Fatalf("scrolled 100K row 50,000 host %q is not rendered", wantHost)
	}

	// Sort by Latency ascending, then descending.
	latHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Latency")
	if !ok {
		t.Fatal("Latency column header missing")
	}
	tt.ClickAt(centerOf(latHdr.Bounds))
	tt.Advance(200 * time.Millisecond)
	if a.mon.connSort.Column != "Latency" || a.mon.connSort.Descending {
		t.Fatalf("first Latency click sort = %+v, want ascending Latency", a.mon.connSort)
	}
	lat0 := a.mon.conns[a.mon.filtered[0]].latency10
	lat1 := a.mon.conns[a.mon.filtered[1]].latency10
	if lat0 > lat1 {
		t.Fatalf("ascending Latency sort invalid: %d > %d", lat0, lat1)
	}

	latHdr, _ = tt.AccessByRole(ui.RoleColumnHeader, "Latency")
	tt.ClickAt(centerOf(latHdr.Bounds))
	tt.Advance(200 * time.Millisecond)
	if a.mon.connSort.Column != "Latency" || !a.mon.connSort.Descending {
		t.Fatalf("second Latency click sort = %+v, want descending Latency", a.mon.connSort)
	}
	d0 := a.mon.conns[a.mon.filtered[0]].latency10
	d1 := a.mon.conns[a.mon.filtered[1]].latency10
	if d0 < d1 {
		t.Fatalf("descending Latency sort invalid: %d < %d", d0, d1)
	}

	// Filter via TextField and FilterChip, then Reset.
	searchField, ok := tt.AccessByRole(ui.RoleTextField, "Filter host, process, or rule")
	if !ok {
		t.Fatal("ledger search field missing")
	}
	tt.ClickAt(centerOf(searchField.Bounds))
	tt.Type("github")
	tt.Advance(300 * time.Millisecond)
	if len(a.mon.filtered) == 0 || len(a.mon.filtered) >= scale100K {
		t.Fatalf("search 'github' yielded %d rows, want subset of 100K", len(a.mon.filtered))
	}
	for i := range min(20, len(a.mon.filtered)) {
		rec := &a.mon.conns[a.mon.filtered[i]]
		rowText := strings.ToLower(a.mon.hostPool[rec.hostIdx] + " " + ruleLabels[rec.ruleIdx])
		if !strings.Contains(rowText, "github") {
			t.Fatalf("filtered row %d (%q) does not match 'github'", i, rowText)
		}
	}

	if err := tt.Click("Proxy"); err != nil {
		t.Fatalf("click Proxy filter chip: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !a.mon.filterRoute[routeProxy] {
		t.Fatal("Proxy filter chip did not toggle on")
	}

	if err := tt.Click("Reset"); err != nil {
		t.Fatalf("click Reset filters: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if a.mon.query != "" || len(a.mon.filtered) != scale100K {
		t.Fatalf("Reset left query=%q count=%d, want empty & %d", a.mon.query, len(a.mon.filtered), scale100K)
	}

	// Select first visible row, scroll outer page to bottom so inspector strip is
	// inside the viewport, and verify Copy host writes the clipboard.
	a.mon.connTableState.ScrollTo(0, ui.Start)
	tt.Frame()
	firstHost := a.mon.hostAt(0)
	rowInfo, ok := tt.AccessByRole(ui.RoleRow, firstHost)
	if !ok {
		t.Fatalf("first connection row %q missing from accessibility tree", firstHost)
	}
	tt.ClickAt(centerOf(rowInfo.Bounds))
	tt.Advance(200 * time.Millisecond)
	if a.mon.selectedRow != 0 {
		t.Fatalf("selectedRow = %d after clicking first row, want 0", a.mon.selectedRow)
	}
	tt.Wheel(205, 120, 0, 20000)
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Copy host"); err != nil {
		t.Fatalf("click Copy host: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if got := tt.Clipboard(); got != firstHost {
		t.Fatalf("clipboard = %q, want %q", got, firstHost)
	}

	// Switch to DNS Queries mode and verify 100K DNS table.
	if err := tt.Click("DNS Queries"); err != nil {
		t.Fatalf("switch to DNS Queries: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	if a.mon.tableMode != modeDNS || len(a.mon.filtered) != scale100K {
		t.Fatalf("DNS mode=%d count=%d, want mode=%d count=%d", a.mon.tableMode, len(a.mon.filtered), modeDNS, scale100K)
	}
	if _, ok := tt.AccessByRole(ui.RoleTable, "DNS queries virtual table"); !ok {
		t.Fatal("DNS DataTable is missing")
	}

	// Scroll back to top and trigger Run GC button.
	tt.Wheel(205, 120, 0, -20000)
	tt.Advance(400 * time.Millisecond)
	beforeGC := a.mon.mem.numGC
	if err := tt.Click("Run GC"); err != nil {
		t.Fatalf("click Run GC: %v", err)
	}
	if a.mon.mem.numGC <= beforeGC {
		t.Fatalf("Run GC did not advance numGC: before=%d after=%d", beforeGC, a.mon.mem.numGC)
	}
	// ToastStack renders concurrently, so GC toast appears immediately alongside earlier toasts.
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("GC complete") {
		t.Fatal("Run GC did not trigger confirmation toast")
	}
	tt.Advance(4500 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("toast dismissal left pending frames")
	}
}

func TestWorkbenchBreakpointsThemeAndRTL(t *testing.T) {
	a, tt := newWorkbenchTester(t, true)

	// 1. Expanded (1160x760): AppShell TopBarAcross defaults to collapsed 56 DIP icon-only Rail and borderless TitleBar.
	nav, ok := tt.AccessByRole(ui.RoleNavigation, "Workbench sections")
	if !ok || nav.Bounds.W < 52 || nav.Bounds.W > 68 {
		t.Fatalf("default collapsed nav = (%v, %+v), want ~56 DIP icon-only rail", ok, nav.Bounds)
	}
	if !tt.HasText("MyGo MD3E Workbench — Monitor") {
		t.Fatal("expanded title bar missing page title")
	}
	if err := tt.Click("Expand sidebar"); err != nil {
		t.Fatalf("expand sidebar: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	nav, _ = tt.AccessByRole(ui.RoleNavigation, "Workbench sections")
	if nav.Bounds.W < 150 {
		t.Fatalf("expanded nav width = %.1f, want expanded tree >= 150 DIP", nav.Bounds.W)
	}

	// 2. Medium (720x760): collapsed rail after clicking Collapse sidebar or narrowing.
	if err := tt.Click("Collapse sidebar"); err != nil {
		t.Fatalf("collapse sidebar: %v", err)
	}
	tt.SetSize(720, 760)
	tt.Advance(500 * time.Millisecond)
	nav, _ = tt.AccessByRole(ui.RoleNavigation, "Workbench sections")
	if nav.Bounds.W > 120 {
		t.Fatalf("medium nav width = %.1f, want collapsed rail", nav.Bounds.W)
	}

	// 3. Compact (480x760): bottom NavigationBar + collapsed title + Filters Popover.
	tt.SetSize(480, 760)
	tt.Advance(500 * time.Millisecond)
	nav, _ = tt.AccessByRole(ui.RoleNavigation, "Workbench sections")
	if nav.Bounds.W < 400 || nav.Bounds.H < 50 {
		t.Fatalf("compact nav bounds = %+v, want bottom NavigationBar", nav.Bounds)
	}
	if tt.HasText("MyGo MD3E Workbench — Monitor") {
		t.Fatal("compact 480 DIP window should collapse centered title")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Filters"); !ok {
		t.Fatal("compact 480 DIP monitor should fold ledger filters into Filters Popover button")
	}

	// 4. Open Settings via Sidebar at Expanded width, update Density/Variant/ReduceMotion/RTL/Dark, and Save.
	tt.SetSize(1160, 760)
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("open Settings via sidebar: %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	checkNamedControls(t, tt, "settings page")

	densitySel, ok := tt.AccessByRole(ui.RolePopUpButton, "Density")
	if !ok {
		t.Fatal("Settings Density Select missing")
	}
	tt.ClickAt(centerOf(densitySel.Bounds))
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Compact"); err != nil {
		t.Fatalf("select Compact density: %v", err)
	}
	tt.Advance(200 * time.Millisecond)

	varSel, ok := tt.AccessByRole(ui.RolePopUpButton, "Scheme variant")
	if !ok {
		t.Fatal("Settings Scheme variant Select missing")
	}
	tt.ClickAt(centerOf(varSel.Bounds))
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Fidelity"); err != nil {
		t.Fatalf("select Fidelity variant: %v", err)
	}
	tt.Advance(200 * time.Millisecond)

	if err := tt.Click("Reduce motion"); err != nil {
		t.Fatalf("enable Reduce motion: %v", err)
	}
	if err := tt.Click("Right-to-left (RTL)"); err != nil {
		t.Fatalf("enable RTL: %v", err)
	}
	darkLuma := meanLuma(tt.Image())
	if err := tt.Click("Dark mode"); err != nil {
		t.Fatalf("toggle Light mode: %v", err)
	}
	tt.Advance(100 * time.Millisecond)
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("Save Settings Form: %v", err)
	}
	tt.Advance(300 * time.Millisecond)

	if a.densityIdx != 2 || a.variantIdx != 2 || !a.reduce || !a.rtl || a.dark {
		t.Fatalf("committed settings mismatch: density=%d variant=%d reduce=%v rtl=%v dark=%v",
			a.densityIdx, a.variantIdx, a.reduce, a.rtl, a.dark)
	}
	lightLuma := meanLuma(tt.Image())
	if lightLuma <= darkLuma+30 {
		t.Fatalf("light mode luma (%.1f) did not increase meaningfully over dark mode (%.1f)", lightLuma, darkLuma)
	}

	bar, ok := tt.AccessByRole(ui.RoleBanner, "Title bar")
	if !ok || bar.Bounds.H < 33.5 || bar.Bounds.H > 42.5 {
		t.Fatalf("Title bar height = %+v, want ~34..40 DIP", bar.Bounds)
	}

	// Verify RTL NavigationSidebar sits on the right side.
	nav, ok = tt.AccessByRole(ui.RoleNavigation, "Workbench sections")
	if !ok || nav.Bounds.X < 700 {
		t.Fatalf("RTL sidebar at X=%.1f, want right edge", nav.Bounds.X)
	}
	if err := tt.Click("Monitor"); err != nil {
		t.Fatalf("return to Monitor: %v", err)
	}
	tt.Advance(200 * time.Millisecond)

	// ReduceMotion + paused monitor leaves zero pending frames.
	if tt.FramePending() {
		t.Fatal("ReduceMotion + paused workbench left pending frames")
	}
}

func TestWorkbenchAccessibility(t *testing.T) {
	a, tt := newWorkbenchTester(t, true)
	checkNamedControls(t, tt, "monitor connections")

	if err := tt.Click("DNS Queries"); err != nil {
		t.Fatalf("switch to DNS Queries: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	checkNamedControls(t, tt, "monitor dns")

	// Verify ReduceMotion on non-paused transitions settles cleanly on mode switch.
	a.reduce = true
	if err := tt.Click("Connections"); err != nil {
		t.Fatalf("switch back to Connections: %v", err)
	}
	tt.Advance(100 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("ReduceMotion left pending frames after tab switch")
	}
}

func TestWorkbenchMonitorCellMenuSafeAcrossPageSwitchAndSort(t *testing.T) {
	a, tt := newWorkbenchTester(t, true)

	// Leave Monitor page for Media, then return to Monitor.
	if err := tt.Click("Media"); err != nil {
		t.Fatalf("switch to Media: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click("Monitor"); err != nil {
		t.Fatalf("return to Monitor: %v", err)
	}
	tt.Advance(500 * time.Millisecond)

	// Scroll to ledger, sort by Latency, and right-click copy the first row via CellMenu.
	tt.Wheel(205, 120, 0, 600)
	tt.Advance(400 * time.Millisecond)
	latHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Latency")
	if !ok {
		t.Fatal("Latency column header missing after returning to Monitor")
	}
	tt.ClickAt(centerOf(latHdr.Bounds))
	tt.Advance(200 * time.Millisecond)

	wantHost := a.mon.hostAt(0)
	rowInfo, ok := tt.AccessByRole(ui.RoleRow, wantHost)
	if !ok {
		t.Fatalf("first sorted row %q missing", wantHost)
	}
	tt.RightClickAt(centerOf(rowInfo.Bounds))
	if err := tt.ChooseMenuItem("Copy " + wantHost); err != nil {
		t.Fatalf("choose Copy menu item: %v (menu=%v)", err, tt.Menu())
	}
	tt.Advance(100 * time.Millisecond)
	if got := tt.Clipboard(); got != wantHost {
		t.Fatalf("CellMenu copy wrote %q, want %q", got, wantHost)
	}
}

func TestWorkbenchM22EndToEndDesktopWorkflow(t *testing.T) {
	a, tt := newWorkbenchTester(t, true)

	// 1. Monitor row inspect -> SideSheet opens -> Archive row -> ToastStack Undo restores row.
	firstHost := a.mon.hostAt(0)
	firstID := a.mon.recordIDAt(0)
	beforeCount := len(a.mon.filtered)
	rowInfo, ok := tt.AccessByRole(ui.RoleRow, firstHost)
	if !ok {
		t.Fatalf("first row %q missing", firstHost)
	}
	tt.ClickAt(centerOf(rowInfo.Bounds))
	tt.Advance(300 * time.Millisecond)
	if !a.mon.inspectorOpen || !tt.HasText("Archive row") {
		t.Fatal("clicking ledger row did not open SideSheet Connection details")
	}
	if err := tt.Click("Archive row"); err != nil {
		t.Fatalf("click Archive row: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if len(a.mon.filtered) != beforeCount-1 {
		t.Fatalf("archived row count = %d, want %d", len(a.mon.filtered), beforeCount-1)
	}
	if !tt.HasText("Archived " + firstHost) {
		t.Fatalf("expected Toast 'Archived %s'", firstHost)
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("click Toast Undo for archive: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if len(a.mon.filtered) != beforeCount || a.mon.archivedConns[firstID] {
		t.Fatalf("Undo did not restore archived row count=%d archived=%v", len(a.mon.filtered), a.mon.archivedConns[firstID])
	}

	// Open SideSheet again and verify Escape closes SideSheet cleanly.
	a.mon.connTableState.ScrollTo(0, ui.Start)
	tt.Frame()
	rowInfo, ok = tt.AccessByRole(ui.RoleRow, firstHost)
	if !ok {
		t.Fatalf("restored row %q missing after Undo", firstHost)
	}
	tt.ClickAt(centerOf(rowInfo.Bounds))
	tt.Advance(250 * time.Millisecond)
	if !a.mon.inspectorOpen {
		t.Fatalf("expected SideSheet inspector reopened after clicking %+v (offscreen=%v)", rowInfo.Bounds, rowInfo.Offscreen)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	if a.mon.inspectorOpen {
		t.Fatal("Escape did not dismiss SideSheet inspector")
	}

	// 2. Cmd/Ctrl+F opens FindBar, finds matches, and Escape dismisses.
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Advance(200 * time.Millisecond)
	if !a.findOpen {
		t.Fatal("Cmd+F did not open FindBar")
	}
	tt.Type("github")
	tt.Advance(200 * time.Millisecond)
	if len(a.mon.findMatches) == 0 {
		t.Fatal("FindBar 'github' yielded 0 matches on Monitor ledger")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)

	// 3. Cmd/Ctrl+K opens CommandPalette -> navigate to Open Settings.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Advance(250 * time.Millisecond)
	if !a.paletteOpen {
		t.Fatal("Cmd+K did not open CommandPalette")
	}
	if err := tt.Click("Open Settings"); err != nil {
		t.Fatalf("click Open Settings in CommandPalette: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if a.activeTab().kind != "settings" {
		t.Fatalf("CommandPalette did not open Settings tab, got %q", a.activeTab().kind)
	}

	// Toggle Reduce motion -> Form Save -> Toast Undo restores baseline cleanly.
	if err := tt.Click("Reduce motion"); err != nil {
		t.Fatalf("toggle Reduce motion in Settings: %v", err)
	}
	tt.Advance(150 * time.Millisecond)
	if !a.activeTab().dirty {
		t.Fatal("expected Settings tab Dirty indicator while form has unsaved edits")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("save Settings Form: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !a.reduce {
		t.Fatal("Save did not commit Reduce motion")
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("Undo Settings Save: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if a.reduce {
		t.Fatal("Undo did not revert committed Settings Reduce motion")
	}

	// 4. Dirty tab closure ConfirmDialog guard + TabStrip cross-page return to Monitor.
	if err := tt.Click("Reduce motion"); err != nil {
		t.Fatalf("re-dirty Settings Form: %v", err)
	}
	tt.Advance(150 * time.Millisecond)
	if err := tt.Click("Close Settings"); err != nil {
		t.Fatalf("click Close Settings on TabStrip: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !a.closeConfirmOpen {
		t.Fatal("closing dirty Settings tab did not open ConfirmDialog")
	}
	if err := tt.Click("Close anyway"); err != nil {
		t.Fatalf("confirm discarding dirty Settings tab: %v", err)
	}
	tt.Advance(300 * time.Millisecond)

	// Switch across Media -> Docs -> back to Monitor cleanly.
	if err := tt.Click("Media"); err != nil {
		t.Fatalf("switch to Media: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	checkNamedControls(t, tt, "media studio")
	if err := tt.Click("Docs"); err != nil {
		t.Fatalf("switch to Docs: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	checkNamedControls(t, tt, "docs reader")
	if err := tt.Click("Monitor"); err != nil {
		t.Fatalf("return to Monitor: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if a.page != pageMonitor {
		t.Fatalf("expected Monitor after cross-page return, got %d", a.page)
	}
}
