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

func TestSideSheetStickyHeaderFooterAndControllableScroll(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	for _, mode := range []SideSheetMode{SideSheetStandard, SideSheetModal} {
		modeName := "Standard"
		if mode == SideSheetModal {
			modeName = "Modal"
		}
		t.Run(modeName+"_StickyHeaderFooterScroll", func(t *testing.T) {
			open := true
			sheetW := float32(300)
			var headerR, firstItemR, midItemR, lastItemR, footerR ui.Rect

			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					SideSheet(c.Key("sticky"), &open, func() {
						ui.Column(c).Fill().Padding(16).Children(func() {
							Button(c.Key("main-btn"), "Main Button")
						})
					}, func() {
						ui.Box(c).FillWidth().Height(24).DrawOver(func(_ *ui.Painter, r ui.Rect) {
							firstItemR = r
						}).Children(func() {
							Text(c, "Top Item", tokens.BodyMedium)
						})
						ui.Box(c).FillWidth().Height(140)
						ui.Box(c).FillWidth().Height(24).DrawOver(func(_ *ui.Painter, r ui.Rect) {
							midItemR = r
						}).Children(func() {
							Text(c, "Middle Item", tokens.BodyMedium)
						})
						ui.Box(c).FillWidth().Height(360)
						ui.Box(c).FillWidth().Height(24).DrawOver(func(_ *ui.Painter, r ui.Rect) {
							lastItemR = r
						}).Children(func() {
							Text(c, "Bottom Item", tokens.BodyMedium)
						})
					}, SideSheetOptions{
						Mode:  mode,
						Label: "Assistant",
						Width: &sheetW,
						Header: func() {
							ui.Row(c).FillWidth().Height(44).Padding(8, 16).AlignItems(ui.Center).
								DrawOver(func(_ *ui.Painter, r ui.Rect) { headerR = r }).
								Children(func() {
									Text(c, "Sticky Header", tokens.TitleSmall, true)
								})
						},
						Footer: func() {
							ui.Row(c).FillWidth().Height(48).Padding(8, 16).AlignItems(ui.Center).
								DrawOver(func(_ *ui.Painter, r ui.Rect) { footerR = r }).
								Children(func() {
									Button(c.Key("send"), "Send")
								})
						},
					})
				}).Fill()
			}, 960, 360)
			tt.Frame()

			if headerR.H < 43 || headerR.Y > 1 {
				t.Fatalf("%s Header rect = %+v, want pinned at top height 44", modeName, headerR)
			}
			if footerR.H < 47 || absF32((footerR.Y+footerR.H)-360) > 1 {
				t.Fatalf("%s Footer rect = %+v, want pinned at bottom y+h=360", modeName, footerR)
			}
			if absF32(headerR.W-300) > 1 || absF32(footerR.W-300) > 1 {
				t.Fatalf("%s Header/Footer should span full sheet width 300: header=%+v footer=%+v", modeName, headerR, footerR)
			}
			// Default padding of 16 keeps firstItemR inset from sheet edge and below header.
			if absF32((firstItemR.X-headerR.X)-16) > 1 {
				t.Fatalf("%s default body padding = %.1f, want 16", modeName, firstItemR.X-headerR.X)
			}
			if firstItemR.Y < headerR.Y+headerR.H {
				t.Fatalf("%s firstItemR %+v overlaps header %+v", modeName, firstItemR, headerR)
			}

			headerBefore := headerR
			footerBefore := footerR
			midBeforeY := midItemR.Y
			midX := headerR.X + headerR.W*0.5
			midY := headerR.Y + headerR.H + 60
			tt.Scroll(midX, midY, 0, 120)
			tt.Frame()

			if absF32((midBeforeY-midItemR.Y)-120) > 2 {
				t.Fatalf("%s middle scroll did not move body upward by 120: before=%.1f after=%.1f", modeName, midBeforeY, midItemR.Y)
			}
			if headerR != headerBefore || footerR != footerBefore {
				t.Fatalf("%s sticky Header/Footer moved during body scroll: header %+v->%+v, footer %+v->%+v",
					modeName, headerBefore, headerR, footerBefore, footerR)
			}
			tt.Scroll(midX, midY, 0, 400)
			tt.Frame()
			if lastItemR.W <= 0 || lastItemR.Y >= footerR.Y {
				t.Fatalf("%s scrolling to end did not bring Bottom Item into body viewport: last=%+v footer=%+v", modeName, lastItemR, footerR)
			}

			// Escape closes both Standard (when focus inside) and Modal sheets.
			if mode == SideSheetStandard {
				tt.Click("Send")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if open {
				t.Fatalf("%s Escape did not close sheet", modeName)
			}
		})

		t.Run(modeName+"_DisableScrollAndDisablePadding", func(t *testing.T) {
			open := true
			sheetW := float32(280)
			var panelR, bodyR, customScrollR ui.Rect
			var scrollSt ui.ScrollState
			scrollSt.Y = 0

			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					SideSheet(c.Key("custom-scroll"), &open, func() {
						ui.Box(c).Fill()
					}, func() {
						ui.Column(c).Fill().DrawOver(func(_ *ui.Painter, r ui.Rect) {
							bodyR = r
						}).Children(func() {
							ui.Scroll(c.Key("inner-log")).Grow(1).FillWidth().MinWidth(0).MinHeight(0).
								TrackScroll(&scrollSt).
								DrawOver(func(_ *ui.Painter, r ui.Rect) { customScrollR = r }).
								Children(func() {
									ui.Box(c).FillWidth().Height(500).Children(func() {
										Text(c, "Log Line 1", tokens.BodySmall)
									})
								})
						})
					}, SideSheetOptions{
						Mode:           mode,
						Label:          "Logs",
						Width:          &sheetW,
						DisableScroll:  true,
						DisablePadding: true,
						Header: func() {
							ui.Box(c).FillWidth().Height(40).DrawOver(func(_ *ui.Painter, r ui.Rect) {
								panelR = r
							}).Children(func() {
								Text(c, "Log Header", tokens.TitleSmall)
							})
						},
						Footer: func() {
							ui.Box(c).FillWidth().Height(36).Children(func() {
								Text(c, "Log Footer", tokens.LabelSmall)
							})
						},
					})
				}).Fill()
			}, 960, 320)
			tt.Frame()

			// Only the caller's inner-log scroller should exist (one RoleScroll).
			scrollCount := 0
			for _, info := range tt.AccessAll() {
				if info.Role == ui.RoleScroll {
					scrollCount++
				}
			}
			if scrollCount != 1 {
				t.Fatalf("%s expected exactly 1 RoleScroll (caller-owned), got %d", modeName, scrollCount)
			}
			// Edge-to-edge DisablePadding puts bodyR flush at panelR.X and width 280.
			if absF32(bodyR.X-panelR.X) > 0.5 || absF32(bodyR.W-280) > 0.5 {
				t.Fatalf("%s DisablePadding bodyR = %+v, want X=%.1f W=280", modeName, bodyR, panelR.X)
			}
			wantBodyH := float32(320 - 40 - 36)
			if absF32(customScrollR.H-wantBodyH) > 1 {
				t.Fatalf("%s customScrollR height = %.1f, want %.1f between Header(40) and Footer(36)",
					modeName, customScrollR.H, wantBodyH)
			}

			// Scrolling caller's TrackScroll moves independent of sticky Header/Footer.
			tt.Scroll(customScrollR.X+customScrollR.W*0.5, customScrollR.Y+customScrollR.H*0.5, 0, 140)
			tt.Frame()
			if scrollSt.Y <= 0 {
				t.Fatalf("%s caller-owned Scroll did not scroll on wheel: Y=%.1f", modeName, scrollSt.Y)
			}
			if tt.FramePending() {
				t.Fatalf("%s ReduceMotion SideSheet left pending frames", modeName)
			}

			// Verify RTL mirrors panel position cleanly with Header/Footer/DisableScroll.
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			if panelR.X > 1 {
				t.Fatalf("%s RTL SideSheet panelR.X = %.1f, want anchored on left [0..280]", modeName, panelR.X)
			}
		})
	}
}

func TestSideSheetStandardPushSpringAnimationInterruptDragAndReduceMotion(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	open := false
	sheetW := float32(300)
	selectedRow := 0
	var listState ui.ListState
	var listFocused bool
	var mainR, detailInnerR, paraR ui.Rect

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			SideSheet(c.Key("anim-ss"), &open, func() {
				ui.Column(c).Fill().Padding(16).Gap(8).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { mainR = r }).
					Children(func() {
						vl := VirtualList(c.Key("vl"), 5, func(r ui.ListRow) {
							Text(r.Context, "Item "+string(rune('A'+r.Index)), tokens.BodyMedium)
						}, VirtualListOptions{
							State:    &listState,
							Selected: &selectedRow,
							Label:    "Items",
							RowLabel: func(row int) string { return "Item " + string(rune('A'+row)) },
							OnSubmit: func(row int) {
								selectedRow = row
								open = true
							},
						}).FillWidth().Height(220)
						listFocused = listState.Handle.Focused(c) || vl.Focused()
					})
			}, func() {
				ui.Column(c).FillWidth().Gap(8).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { detailInnerR = r }).
					Children(func() {
						Text(c, "Standard Push Sheet", tokens.TitleSmall, true)
						Text(c, "This descriptive paragraph wraps cleanly at a stable width during push open and close transitions without jumping lines.", tokens.BodySmall).
							DrawOver(func(_ *ui.Painter, r ui.Rect) { paraR = r })
						if Button(c.Key("close-ss"), "Close").Clicked() {
							open = false
						}
					})
			}, SideSheetOptions{
				Mode:       SideSheetStandard,
				Label:      "Animated Inspector",
				Width:      &sheetW,
				ContentMin: 400,
				MinWidth:   220,
				MaxWidth:   440,
			})
		}).Fill()
	}, 960, 400)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("initial closed Standard SideSheet left pending frames")
	}
	if absF32(mainR.W-960) > 1 {
		t.Fatalf("closed main width = %.1f, want 960", mainR.W)
	}

	// 1. Focus VirtualList row Item A and press Enter (captures persistent listState.Handle) -> smooth DefaultSpatial push from 0 -> 300.
	if err := tt.Click("Item A"); err != nil {
		t.Fatalf("click Item A: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if !open || !tt.FramePending() {
		t.Fatalf("opening Standard SideSheet did not start spring animation: open=%v pending=%v", open, tt.FramePending())
	}

	tt.Advance(40 * time.Millisecond)
	w40 := mainR.W
	paraH40 := paraR.H
	detailW40 := detailInnerR.W

	tt.Advance(40 * time.Millisecond)
	w80 := mainR.W
	paraH80 := paraR.H
	detailW80 := detailInnerR.W

	if !(w40 < 955 && w80 < w40 && w80 > 656) {
		t.Fatalf("Standard SideSheet push width did not animate smoothly: w40=%.1f w80=%.1f", w40, w80)
	}
	if detailW40 < 267 || detailW80 < 267 || absF32(paraH40-paraH80) > 0.5 || paraH40 <= 0 {
		t.Fatalf("Standard SideSheet detail reflowed during open animation: w40=%.1f w80=%.1f paraH40=%.1f paraH80=%.1f",
			detailW40, detailW80, paraH40, paraH80)
	}

	// Settle open -> seamless handoff to ui.Split with drag handle.
	tt.Advance(650 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Standard SideSheet open animation did not settle")
	}
	if absF32(mainR.W-(960-sideSheetSeamGap-300)) > 1.5 {
		t.Fatalf("settled main width = %.1f, want %.1f", mainR.W, 960-sideSheetSeamGap-300)
	}
	if absF32(paraR.H-paraH40) > 0.5 {
		t.Fatalf("settled paragraph height changed from animating %.1f to settled %.1f", paraH40, paraR.H)
	}
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Divider"); !ok {
		t.Fatal("settled Standard SideSheet did not mount RoleSplitter drag handle")
	}

	// 2. Drag seam leftward to widen sheet from 300 -> ~380.
	seamX := mainR.X + mainR.W + sideSheetSeamGap*0.5
	tt.Press(seamX, 200)
	tt.Move(seamX-80, 200)
	tt.Release(seamX-80, 200)
	tt.Frame()
	if sheetW < 370 || sheetW > 390 {
		t.Fatalf("dragging settled Standard SideSheet did not widen sheetW to ~380: got %.1f", sheetW)
	}
	draggedW := sheetW

	// 3. Focus Close button inside detail and click it -> immediate A11y exit + focus return + monotonic close.
	tt.Click("Close")
	if open {
		t.Fatal("clicking Close did not set open=false")
	}
	if _, stillRegion := tt.AccessByRole(ui.RoleRegion, "Animated Inspector"); stillRegion {
		t.Fatal("closing Standard SideSheet stayed in A11y tree on logical close")
	}
	if _, stillSplit := tt.AccessByRole(ui.RoleSplitter, "Divider"); stillSplit {
		t.Fatal("closing Standard SideSheet kept RoleSplitter in A11y tree on logical close")
	}
	if !listFocused && !tt.Focused("Items") {
		t.Fatal("closing Standard SideSheet did not return focus immediately to VirtualList")
	}
	if !tt.FramePending() {
		t.Fatal("closing Standard SideSheet did not start exit animation")
	}

	tt.Advance(60 * time.Millisecond)
	closeMidW := mainR.W
	if !(closeMidW > 960-sideSheetSeamGap-draggedW+10 && closeMidW < 955) {
		t.Fatalf("Standard SideSheet exit mid main width = %.1f, expected between %.1f and 955",
			closeMidW, 960-sideSheetSeamGap-draggedW)
	}
	if absF32(paraR.H-paraH40) > 0.5 {
		t.Fatalf("Standard SideSheet detail reflowed during close animation: paraH=%.1f want %.1f", paraR.H, paraH40)
	}

	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Standard SideSheet exit did not settle after 260ms")
	}
	if absF32(mainR.W-960) > 1 {
		t.Fatalf("settled closed main width = %.1f, want 960", mainR.W)
	}
	if absF32(sheetW-draggedW) > 0.5 {
		t.Fatalf("closing Standard SideSheet overwrote dragged sheetW: got %.1f want %.1f", sheetW, draggedW)
	}

	// 4. Interruptibility: mid-enter -> close, and mid-exit -> reopen smoothly without snapping.
	open = true
	tt.Frame()
	tt.Advance(67 * time.Millisecond)
	midEnterMainW := mainR.W
	if midEnterMainW <= 960-draggedW+40 || midEnterMainW >= 950 {
		t.Fatalf("mid-enter mainW = %.1f, expected intermediate push width", midEnterMainW)
	}
	open = false
	tt.Frame()
	retargetMainW := mainR.W
	if absF32(retargetMainW-midEnterMainW) > 5 || retargetMainW > 955 {
		t.Fatalf("interrupting enter jumped abruptly: before=%.1f after=%.1f", midEnterMainW, retargetMainW)
	}
	tt.Advance(40 * time.Millisecond)
	midExitMainW := mainR.W
	if midExitMainW <= retargetMainW {
		t.Fatalf("interrupted exit did not move back toward closed: retarget=%.1f midExit=%.1f", retargetMainW, midExitMainW)
	}
	// Reopen mid-exit: should pick up from current midExitMainW instead of snapping back to 960.
	open = true
	tt.Frame()
	if mainR.W > 955 {
		t.Fatalf("reopening mid-exit snapped mainW back to 960 (got %.1f)", mainR.W)
	}
	tt.Advance(700 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("interrupted reopen did not settle")
	}
	if absF32(mainR.W-(960-sideSheetSeamGap-draggedW)) > 1.5 {
		t.Fatalf("reopened settled mainW = %.1f, want %.1f", mainR.W, 960-sideSheetSeamGap-draggedW)
	}

	// 5. RTL push animation mirrors to physical left edge.
	open = false
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	open = true
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	if mainR.X <= 40 {
		t.Fatalf("RTL Standard SideSheet enter did not push main rightward from left edge: mainR=%+v", mainR)
	}
	tt.Advance(700 * time.Millisecond)
	if absF32(mainR.X-(draggedW+sideSheetSeamGap)) > 2 {
		t.Fatalf("RTL settled mainR.X = %.1f, want %.1f", mainR.X, draggedW+sideSheetSeamGap)
	}

	// 6. Dynamic ReduceMotion mid-close settles immediately with zero pending frames.
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	open = false
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if tt.FramePending() {
		t.Fatal("ReduceMotion mid-exit Standard SideSheet left pending frames")
	}
	if absF32(mainR.W-960) > 1 {
		t.Fatalf("ReduceMotion mid-exit did not snap closed: mainW=%.1f", mainR.W)
	}
	open = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion open Standard SideSheet left pending frames")
	}
	if _, ok := tt.AccessByRole(ui.RoleSplitter, "Divider"); !ok {
		t.Fatal("ReduceMotion open Standard SideSheet did not mount RoleSplitter immediately")
	}
}
