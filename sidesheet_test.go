package md3e

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestSideSheetStandardLayoutLimitsDragRTLAndClosedSafety(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	open := false
	sheetW := float32(300)
	var mainR, detailR ui.Rect
	afterClicks := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Children(func() {
				SideSheet(c.Key("ss"), &open, func() {
					ui.Column(c).Fill().Padding(16).Gap(8).DrawOver(func(_ *ui.Painter, r ui.Rect) {
						mainR = r
					}).Children(func() {
						Button(c.Key("main-btn"), "Main Action")
						Button(c.Key("after-btn"), "Next Control").OnClick(func() { afterClicks++ })
					})
				}, func() {
					ui.Column(c).FillWidth().Gap(8).DrawOver(func(_ *ui.Painter, r ui.Rect) {
						detailR = r
					}).Children(func() {
						Text(c, "Inspector Detail", tokens.TitleMedium)
						if Button(c.Key("close-ss"), "Close Sheet").Clicked() {
							open = false
						}
					})
				}, SideSheetOptions{
					Mode:       SideSheetStandard,
					Label:      "Inspector",
					Width:      &sheetW,
					ContentMin: 400,
					MinWidth:   220,
					MaxWidth:   420,
				})
			})
		}).Fill()
	}, 960, 480)
	_ = afterClicks

	// 1. Closed Standard SideSheet must NOT mount ui.Split, hidden splitter, or resize cursor.
	if tt.HasText("Inspector Detail") {
		t.Fatal("closed SideSheet rendered detail content")
	}
	if _, hasSplit := tt.AccessByRole(ui.RoleSplitter, "Divider"); hasSplit {
		t.Fatal("closed SideSheet exposed hidden RoleSplitter in accessibility tree")
	}
	// Tab goes strictly between Main Action and Next Control with zero hidden splitter stop.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Main Action") {
		t.Fatalf("expected Main Action focused on 1st Tab")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next Control") {
		t.Fatalf("expected Next Control focused on 2nd Tab (hidden splitter stole Tab)")
	}
	// Moving pointer over where the seam would be (x=660) must keep default cursor.
	tt.Move(660, 240)
	if cur := tt.Cursor(); cur == ui.CursorResizeEW {
		t.Fatal("closed SideSheet intercepted pointer with CursorResizeEW")
	}

	// 2. Open Standard SideSheet: takes real layout width (300) at trailing edge (LTR: right).
	open = true
	tt.Frame()
	if !tt.HasText("Inspector Detail") {
		t.Fatal("open Standard SideSheet did not render detail")
	}
	regionInfo := buttonInfo(t, tt, ui.RoleRegion, "Inspector")
	if regionInfo.Bounds.W < 299 || regionInfo.Bounds.W > 301 {
		t.Fatalf("Standard SideSheet width = %.1f, want 300", regionInfo.Bounds.W)
	}
	if regionInfo.Bounds.X <= mainR.X+mainR.W {
		t.Fatalf("LTR Standard SideSheet should sit to the right of main: main=%+v panel=%+v", mainR, regionInfo.Bounds)
	}

	dragSeam := func(x0, x1 float32) {
		tt.Press(x0, 240)
		tt.Move(x1, 240)
		tt.Release(x1, 240)
		tt.Frame()
	}

	// Drag seam leftward in LTR -> widens SideSheet; rightward -> narrows SideSheet, clamped to [220, 420].
	seamX := mainR.X + mainR.W + sideSheetSeamGap*0.5
	dragSeam(seamX, seamX-80)
	if sheetW < 370 || sheetW > 390 {
		t.Fatalf("LTR drag left did not widen SideSheet to ~380: got %.1f", sheetW)
	}
	seamX = mainR.X + mainR.W + sideSheetSeamGap*0.5
	dragSeam(seamX, seamX-200)
	if sheetW > 421 {
		t.Fatalf("LTR drag exceeded MaxWidth 420: got %.1f", sheetW)
	}
	seamX = mainR.X + mainR.W + sideSheetSeamGap*0.5
	dragSeam(seamX, seamX+350)
	if sheetW < 219 || sheetW > 221 {
		t.Fatalf("LTR drag below MinWidth 220 not clamped: got %.1f", sheetW)
	}

	// 3. RTL mirrors SideSheet to physical left edge and mirrors drag sign.
	sheetW = 280
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if detailR.X >= mainR.X {
		t.Fatalf("RTL Standard SideSheet should sit to the left of main: main=%+v detail=%+v", mainR, detailR)
	}
	rtlSeamX := mainR.X - sideSheetSeamGap*0.5
	dragSeam(rtlSeamX, rtlSeamX+60)
	if sheetW < 330 || sheetW > 350 {
		t.Fatalf("RTL drag right did not widen SideSheet to ~340: got %.1f", sheetW)
	}
}

func TestSideSheetAutoDowngradeStatePreservationAndFocusReturn(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	open := false
	sheetW := float32(340)
	selectedRow := 2
	filterQuery := "edge"
	var listState ui.ListState
	var scrollState ui.ScrollState
	var focusField string

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			SideSheet(c.Key("inspector"), &open, func() {
				ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
					TextField(c.Key("draft"), &filterQuery, TextFieldOptions{
						Label: "Query",
					}).FocusBind(&focusField, "query")

					ui.Scroll(c.Key("main-scroll")).Height(120).TrackScroll(&scrollState).Children(func() {
						ui.Box(c).Width(200).Height(600).Children(func() {
							Text(c, "Scrolled Body", tokens.BodyMedium)
						})
					})

					DataTable(c.Key("ledger"), []DataTableColumn{
						{Title: "Host", Width: 220},
					}, 20, func(row, col int) {
						DataTableCellText(c, "host-"+string(rune('A'+row)))
					}, DataTableOptions{
						State:    &listState,
						Selected: &selectedRow,
						Label:    "Connections",
						OnRowSubmit: func(row int) {
							selectedRow = row
							open = true
						},
					}).FillWidth().Height(180)
				})
			}, func() {
				Text(c, "Row Inspector", tokens.TitleMedium)
				if Button(c.Key("close-btn"), "Close Inspector").Clicked() {
					open = false
				}
			}, SideSheetOptions{
				Mode:       SideSheetStandard,
				Label:      "Row Details",
				Width:      &sheetW,
				ContentMin: 420,
				MinWidth:   260,
				MaxWidth:   480,
			})
		}).Fill()
	}, 960, 560)

	// Scroll main body, focus DataTable on row 2, and press Enter to open Standard SideSheet.
	scrollState.Y = 180
	tt.Frame()
	if r, ok := tt.Find("host-C"); ok {
		x, y := center(r)
		tt.ClickAt(x, y)
	} else {
		t.Fatal("host-C row not found in DataTable")
	}
	tt.Key(0, ui.KeyEnter)
	if !open || selectedRow != 2 {
		t.Fatalf("Enter on row 2 did not open SideSheet: open=%v selectedRow=%d", open, selectedRow)
	}
	// Standard mode keeps focus in main (DataTable), and Tabbing into Close Inspector
	// and closing it must return focus immediately to DataTable!
	for range 6 {
		if tt.Focused("Close Inspector") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Close Inspector") {
		t.Fatal("could not Tab to Close Inspector in Standard SideSheet")
	}
	tt.Click("Close Inspector")
	if open {
		t.Fatal("Close Inspector did not close Standard SideSheet")
	}
	// Keyboard focus returned to Connections DataTable row host-C!
	tableInfo := buttonInfo(t, tt, ui.RoleTable, "Connections")
	if !tableInfo.Focused && !tt.Focused("host-C") {
		t.Fatal("closing Standard SideSheet did not return focus to DataTable row")
	}

	// Reopen Standard SideSheet at 960 DIP (threshold 420 + 4 + 260 = 684), verify RoleRegion,
	// then shrink window to 600 DIP (< 684) -> must auto-downgrade to RoleDialog (Modal)
	// while preserving sheetW=340, filterQuery, selectedRow, scrollState.Y, and FocusBind!
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("Enter on returned DataTable focus did not reopen SideSheet")
	}
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Row Details"); !ok {
		t.Fatal("expected RoleRegion in Standard SideSheet at 960 DIP")
	}

	// Shrink below threshold 684 -> auto-downgrade to Modal.
	tt.SetSize(600, 560)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Row Details"); !ok {
		t.Fatal("expected automatic downgrade to Modal RoleDialog at 600 DIP (< 684)")
	}
	if sheetW != 340 {
		t.Fatalf("Modal downgrade overwrote caller sheetW: got %.1f, want 340", sheetW)
	}
	if scrollState.Y != 180 || selectedRow != 2 || filterQuery != "edge" {
		t.Fatalf("downgrade lost main document state: scrollY=%.1f row=%d query=%q", scrollState.Y, selectedRow, filterQuery)
	}

	// Widen back to 960 DIP -> seamlessly restores Standard RoleRegion at sheetW=340 and keeps main state!
	tt.SetSize(960, 560)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRegion, "Row Details"); !ok {
		t.Fatal("widening to 960 DIP did not restore Standard RoleRegion")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Row Details"); ok {
		t.Fatal("stale Modal RoleDialog remained after widening back to Standard")
	}
	if sheetW != 340 || scrollState.Y != 180 || selectedRow != 2 || filterQuery != "edge" {
		t.Fatalf("restoring Standard lost state: sheetW=%.1f scrollY=%.1f row=%d query=%q", sheetW, scrollState.Y, selectedRow, filterQuery)
	}

	// Shrink again to Modal, then close via Escape -> focus returns to DataTable row!
	tt.SetSize(600, 560)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape did not close Modal SideSheet")
	}
	tableInfo = buttonInfo(t, tt, ui.RoleTable, "Connections")
	if !tableInfo.Focused && !tt.Focused("host-C") {
		t.Fatal("closing Modal SideSheet via Escape did not return focus to DataTable")
	}
}

func TestSideSheetModalRadiiRTLAndL3Keyframes(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	bg := ui.RGB(255, 255, 255)
	scrimCol := th.Colors.Scrim
	if scrimCol.A == 0 {
		scrimCol = ui.RGB(0, 0, 0)
	}
	open := false
	w := float32(240)

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			SideSheet(c.Key("modal-ss"), &open, func() {
				ui.Column(c).Fill().Padding(24).AlignItems(ui.Start).Background(bg).Children(func() {
					if Button(c.Key("open-ss"), "Open Modal Sheet").Clicked() {
						open = true
					}
				})
			}, func() {
				ui.Box(c).Size(120, 40).Label("Sheet Body")
			}, SideSheetOptions{
				Mode:  SideSheetModal,
				Label: "Modal Inspector",
				Width: &w,
			})
		})
	}, 480, 320)
	tt.Advance(100 * time.Millisecond)

	// Open via keyboard Tab + Enter.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(600 * time.Millisecond)
	if !open {
		t.Fatal("Modal SideSheet did not open")
	}
	if tt.FramePending() {
		t.Fatal("Modal SideSheet enter did not settle")
	}

	// Verify LTR placement (trailing = right edge) and inner-top corner radius (20 DIP) vs outer-top corner (0 DIP).
	panelInfo := buttonInfo(t, tt, ui.RoleDialog, "Modal Inspector")
	if panelInfo.Bounds.X < 239 || panelInfo.Bounds.X+panelInfo.Bounds.W > 481 {
		t.Fatalf("LTR Modal SideSheet bounds = %+v, want anchored at right edge [240..480]", panelInfo.Bounds)
	}
	img := tt.Image()
	// Outer top-right pixel (479, 0) belongs to the panel (radius 0 -> SurfaceContainerHigh), whereas inner top-left (panelX+1, 0) is rounded away (radius 20 -> scrim over bg).
	outerTopRight := img.RGBAAt(479, 0)
	innerTopLeft := img.RGBAAt(int(panelInfo.Bounds.X)+1, 0)
	panelBg := SurfaceColorForElevation(th, tokens.Level3)
	if !colorMatches(outerTopRight, panelBg, 6) {
		t.Fatalf("LTR outer top-right pixel = %v, want square panel corner near %v", outerTopRight, panelBg)
	}
	assertCompositedAlphaNear(t, "LTR inner top-left rounded corner outside radius", innerTopLeft, scrimCol, bg, 0.32, 3)
	assertCompositedAlphaNear(t, "LTR scrim corner", img.RGBAAt(4, 4), scrimCol, bg, 0.32, 2)

	// Verify RTL mirroring: anchors on left [0..240] and outer top-left (0, 0) is square while inner top-right (238, 0) is rounded.
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	rtlInfo := buttonInfo(t, tt, ui.RoleDialog, "Modal Inspector")
	if rtlInfo.Bounds.X > 1 || rtlInfo.Bounds.W < 239 {
		t.Fatalf("RTL Modal SideSheet bounds = %+v, want anchored at left edge [0..240]", rtlInfo.Bounds)
	}
	rtlOuterTopLeft := tt.Image().RGBAAt(0, 0)
	if !colorMatches(rtlOuterTopLeft, panelBg, 6) {
		t.Fatalf("RTL outer top-left pixel = %v, want square panel corner near %v", rtlOuterTopLeft, panelBg)
	}
	rtlInnerTopRight := tt.Image().RGBAAt(int(rtlInfo.Bounds.X+rtlInfo.Bounds.W)-2, 0)
	assertCompositedAlphaNear(t, "RTL inner top-right rounded corner outside radius", rtlInnerTopRight, scrimCol, bg, 0.32, 3)

	// Close with Escape -> immediate A11y exit, immediate focus return, and monotonic 160ms Curve I scrim fade.
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Fatal("Escape did not close Modal SideSheet")
	}
	if _, still := tt.AccessByRole(ui.RoleDialog, "Modal Inspector"); still {
		t.Fatal("Modal SideSheet stayed in A11y tree on logical close")
	}
	if !tt.Focused("Open Modal Sheet") {
		t.Fatal("Modal SideSheet did not return focus to opener immediately on logical close")
	}

	prevA := 1.0
	sampleKeyframesExact(tt, 160*time.Millisecond, keyframeQuarterFracs, func(absT time.Duration, frac float64, frame *image.RGBA) {
		wantA := 0.32 * (1 - cubicBezierY(0.40, 0, 1, 1, frac))
		px := frame.RGBAAt(4, 4)
		assertCompositedAlphaNear(t, "Modal SideSheet exit scrim "+absT.String(), px, scrimCol, bg, wantA, 2)
		gotA := invertCompositedAlpha(px, scrimCol, bg)
		if gotA > prevA+0.015 {
			t.Fatalf("Modal SideSheet exit scrim bounced at %v: prev=%.3f got=%.3f", absT, prevA, gotA)
		}
		prevA = gotA
	})
	tt.Advance(20 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Modal SideSheet exit left pending frames")
	}

	// Verify ReduceMotion settles with zero pending frames.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	open = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion Modal SideSheet open left pending frames")
	}
	open = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion Modal SideSheet close left pending frames")
	}
}
