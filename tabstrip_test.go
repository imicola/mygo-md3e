package md3e

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/tokens"
)

func TestTabStripBasicPinnedOverflowAndBatchClose(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	tabs := []DocumentTab{
		{ID: "a", Title: "Alpha", Icon: mdicon.Add.Draw},
		{ID: "p1", Title: "Pinned", Icon: mdicon.Pin.Draw, Pinned: true},
		{ID: "b", Title: "Beta", Dirty: true},
		{ID: "c", Title: "Gamma"},
		{ID: "d", Title: "Delta"},
	}
	active := "a"
	var selectedLog []string
	var closeReqs []string
	var pinLog []tabStripPinOp
	newCount := 0
	dirtyBlocked := true

	closeDoc := func(id string) {
		closeReqs = append(closeReqs, id)
		idx := slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == id })
		if idx < 0 {
			return
		}
		if tabs[idx].Dirty && dirtyBlocked {
			// Simulate user cancelling dirty close dialog: record preserved intact.
			return
		}
		// Compute neighbor preference (right then left) in rendered order.
		var rendered []DocumentTab
		for _, dt := range tabs {
			if dt.Pinned {
				rendered = append(rendered, dt)
			}
		}
		for _, dt := range tabs {
			if !dt.Pinned {
				rendered = append(rendered, dt)
			}
		}
		rIdx := slices.IndexFunc(rendered, func(d DocumentTab) bool { return d.ID == id })
		tabs = slices.Delete(tabs, idx, idx+1)
		if active == id {
			if len(tabs) == 0 {
				active = ""
			} else if rIdx+1 < len(rendered) {
				active = rendered[rIdx+1].ID
			} else if rIdx-1 >= 0 {
				active = rendered[rIdx-1].ID
			} else {
				active = ""
			}
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Children(func() {
				TabStrip(c.Key("tabs"), &active, tabs, TabStripOptions{
					Label:          "Documents",
					OnSelect:       func(id string) { selectedLog = append(selectedLog, id) },
					OnRequestClose: closeDoc,
					OnNew:          func() { newCount++ },
					OnPin: func(id string, pinned bool) {
						pinLog = append(pinLog, tabStripPinOp{id: id, pinned: pinned})
						if idx := slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == id }); idx >= 0 {
							tabs[idx].Pinned = pinned
						}
					},
				})
				ui.Box(c).Grow(1)
			})
		}).Fill()
	}, 460, 260)
	tt.Frame()

	// 1. Pinned tab is partitioned first (left of Alpha in LTR) and has no inline close button.
	pinTab, okP := tt.AccessByRole(ui.RoleTab, "Pinned")
	alphaTab, okA := tt.AccessByRole(ui.RoleTab, "Alpha")
	if !okP || !okA || pinTab.Bounds.X >= alphaTab.Bounds.X {
		t.Fatalf("Pinned tab should appear before Alpha: pinned=%+v alpha=%+v", pinTab.Bounds, alphaTab.Bounds)
	}
	if _, hasPinClose := tt.AccessByRole(ui.RoleButton, "Close Pinned"); hasPinClose {
		t.Fatal("Pinned tab must not show an inline close button")
	}

	// 2. Clicking inline close button on Beta ("Close Beta") fires OnRequestClose WITHOUT selecting Beta.
	if err := tt.Click("Close Beta"); err != nil {
		t.Fatalf("click Close Beta: %v", err)
	}
	if !slices.Equal(closeReqs, []string{"b"}) || active != "a" || len(selectedLog) != 0 {
		t.Fatalf("inline close leaked selection or skipped request: closeReqs=%v active=%q selectedLog=%v", closeReqs, active, selectedLog)
	}
	// Dirty Beta was preserved because dirtyBlocked==true.
	if slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == "b" }) < 0 {
		t.Fatal("dirty tab Beta was removed despite cancellation")
	}

	// 3. New tab button and "All open tabs" overflow dropdown work even at narrow width 460.
	if err := tt.Click("New tab"); err != nil {
		t.Fatalf("click New tab: %v", err)
	}
	if newCount != 1 {
		t.Fatalf("newCount = %d, want 1", newCount)
	}
	if err := tt.Click("All open tabs"); err != nil {
		t.Fatalf("click All open tabs: %v", err)
	}
	if err := tt.Click("Delta"); err != nil {
		t.Fatalf("choose Delta from All open tabs popup: %v (texts=%q)", err, tt.Texts())
	}
	if active != "d" || !slices.Equal(selectedLog, []string{"d"}) {
		t.Fatalf("All open tabs selection failed: active=%q selectedLog=%v", active, selectedLog)
	}

	// 4. Right-click "Alpha" -> "Close Tabs to the End" snapshots unpinned IDs after Alpha (Beta, Gamma, Delta).
	dirtyBlocked = false
	closeReqs = nil
	if err := tt.RightClick("Alpha"); err != nil {
		t.Fatalf("right click Alpha: %v", err)
	}
	if err := tt.ChooseMenuItem("Close Tabs to the End"); err != nil {
		t.Fatalf("choose Close Tabs to the End: %v", err)
	}
	if !slices.Equal(closeReqs, []string{"b", "c", "d"}) {
		t.Fatalf("batch Close Tabs to the End snapshot = %v, want [b c d]", closeReqs)
	}
	if len(tabs) != 2 {
		t.Fatalf("expected only Pinned and Alpha remaining, got %+v", tabs)
	}

	// 5. Unpin p1 via context menu, then close remaining tabs until active == "".
	if err := tt.RightClick("Pinned"); err != nil {
		t.Fatalf("right click Pinned: %v", err)
	}
	if err := tt.ChooseMenuItem("Unpin Tab"); err != nil {
		t.Fatalf("choose Unpin Tab: %v", err)
	}
	if len(pinLog) != 1 || pinLog[0] != (tabStripPinOp{id: "p1", pinned: false}) {
		t.Fatalf("pinLog = %+v", pinLog)
	}
	active = "a"
	tt.Frame()
	if err := tt.Click("Close Alpha"); err != nil {
		t.Fatalf("close Alpha: %v", err)
	}
	if active != "p1" {
		t.Fatalf("closing active Alpha should fall back to neighbor p1, got %q", active)
	}
	if err := tt.Click("Close Pinned"); err != nil {
		t.Fatalf("close last tab Pinned: %v", err)
	}
	if active != "" || len(tabs) != 0 {
		t.Fatalf("closing last tab should yield active=\"\" and 0 tabs, got active=%q len=%d", active, len(tabs))
	}
}

func TestTabStripMiddleClickDragReorderPartitionAndDetach(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	tabs := []DocumentTab{
		{ID: "p1", Title: "Pin1", Pinned: true},
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}
	active := "a"
	var closed []string
	var moved []tabStripMoveOp
	var detached []tabStripDetachOp
	detachAccepts := false // Simulate failed window handoff first!

	moveTab := func(id, beforeID string) {
		moved = append(moved, tabStripMoveOp{id: id, beforeID: beforeID})
		from := slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == id })
		if from < 0 {
			return
		}
		item := tabs[from]
		tabs = slices.Delete(tabs, from, from+1)
		if beforeID == "" {
			// End of partition.
			if item.Pinned {
				insertAt := 0
				for insertAt < len(tabs) && tabs[insertAt].Pinned {
					insertAt++
				}
				tabs = slices.Insert(tabs, insertAt, item)
			} else {
				tabs = append(tabs, item)
			}
			return
		}
		to := slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == beforeID })
		if to < 0 {
			tabs = append(tabs, item)
			return
		}
		tabs = slices.Insert(tabs, to, item)
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Children(func() {
				TabStrip(c.Key("strip"), &active, tabs, TabStripOptions{
					OnRequestClose: func(id string) { closed = append(closed, id) },
					OnMove:         moveTab,
					OnDetach: func(id string, at ui.Point) {
						detached = append(detached, tabStripDetachOp{id: id, at: at})
						if detachAccepts {
							if idx := slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == id }); idx >= 0 {
								tabs = slices.Delete(tabs, idx, idx+1)
							}
						}
					},
				})
				ui.Box(c).Grow(1).FillWidth()
			})
		}).Fill()
	}, 720, 320)
	tt.Frame()

	// 1. Middle-click move beyond 4 DIP drag threshold does NOT close.
	beta, _ := tt.AccessByRole(ui.RoleTab, "Beta")
	bx, by := beta.Bounds.X+beta.Bounds.W/2, beta.Bounds.Y+beta.Bounds.H/2
	tt.PressButton(2, bx, by)
	tt.Move(bx+12, by)
	tt.ReleaseButton(2, bx+12, by)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("middle-click moved >4 DIP should not close, closed=%v", closed)
	}
	// Clean middle-click on Beta closes Beta request.
	tt.PressButton(2, bx, by)
	tt.ReleaseButton(2, bx, by)
	tt.Frame()
	if !slices.Equal(closed, []string{"b"}) {
		t.Fatalf("clean middle-click closed=%v, want [b]", closed)
	}

	// 2. Drag Alpha onto Gamma (end of partition -> beforeID == "").
	alpha, _ := tt.AccessByRole(ui.RoleTab, "Alpha")
	gamma, _ := tt.AccessByRole(ui.RoleTab, "Gamma")
	ax, ay := alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2
	gx, gy := gamma.Bounds.X+gamma.Bounds.W/2, gamma.Bounds.Y+gamma.Bounds.H/2
	tt.Press(ax, ay)
	tt.Move(ax+12, ay)
	tt.Move(gx, gy)
	tt.Release(gx, gy)
	tt.Frame()
	if len(moved) != 1 || moved[0] != (tabStripMoveOp{id: "a", beforeID: ""}) {
		t.Fatalf("drag Alpha onto Gamma moved = %+v, want {id:a beforeID:\"\"}", moved)
	}
	if tabs[1].ID != "b" || tabs[2].ID != "c" || tabs[3].ID != "a" {
		t.Fatalf("unexpected order after move: %+v", tabs)
	}

	// 3. Dragging unpinned tab "a" onto pinned tab "p1" MUST NOT enter pinned partition.
	moved = nil
	alpha, _ = tt.AccessByRole(ui.RoleTab, "Alpha")
	pin1, _ := tt.AccessByRole(ui.RoleTab, "Pin1")
	tt.Press(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Move(alpha.Bounds.X+alpha.Bounds.W/2-12, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Move(pin1.Bounds.X+pin1.Bounds.W/2, pin1.Bounds.Y+pin1.Bounds.H/2)
	tt.Release(pin1.Bounds.X+pin1.Bounds.W/2, pin1.Bounds.Y+pin1.Bounds.H/2)
	tt.Frame()
	if len(moved) != 0 || !tabs[0].Pinned || tabs[0].ID != "p1" {
		t.Fatalf("unpinned tab entered pinned partition: moved=%+v tabs=%+v", moved, tabs)
	}

	// 4. Dragging and dropping inside window blank content area does NOT trigger OnDetach;
	//    Escape during outside-window drag cancels without OnDetach.
	alpha, _ = tt.AccessByRole(ui.RoleTab, "Alpha")
	tt.Press(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Move(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2+12)
	tt.Move(360, 220)
	tt.Release(360, 220)
	tt.Frame()
	if len(detached) != 0 {
		t.Fatalf("releasing inside window triggered OnDetach: %+v", detached)
	}

	tt.Press(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Move(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2+12)
	tt.Move(800, 120)
	tt.Key(0, ui.KeyEscape)
	tt.Release(800, 120)
	tt.Frame()
	if len(detached) != 0 {
		t.Fatalf("Escape-canceled drag triggered OnDetach: %+v", detached)
	}

	// 5. Release outside window: OnDetach fires; if handoff fails (detachAccepts=false),
	//    source tab stays intact in place; when handoff succeeds, app removes it.
	tt.Press(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Move(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2+12)
	tt.Move(780, -24)
	tt.Release(780, -24)
	tt.Frame()
	if len(detached) != 1 || detached[0].id != "a" {
		t.Fatalf("outside-window release detached=%+v, want id=a", detached)
	}
	if slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == "a" }) < 0 {
		t.Fatal("failed window handoff must keep source tab intact")
	}

	detachAccepts = true
	tt.SetZoom(1.5) // Verify Zoom=1.5 window-bounds comparison in content DIP space (720/1.5 = 480 DIP).
	tt.Frame()
	alpha, _ = tt.AccessByRole(ui.RoleTab, "Alpha")
	tt.Press(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Move(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2+12)
	tt.Move(820, 100) // outside 720px window
	tt.Release(820, 100)
	tt.Frame()
	if len(detached) != 2 || slices.IndexFunc(tabs, func(d DocumentTab) bool { return d.ID == "a" }) >= 0 {
		t.Fatalf("zoomed detach handoff failed: detached=%+v tabs=%+v", detached, tabs)
	}
}

// TestM19MultiDocWorkspaceAtoBtoARoundTrip verifies the flagship M19 acceptance
// scenario from ROADMAP.md & phase3-architecture-review.md:
// "A 文档输入草稿 + 选区 + 滚至第 800 行 → 切 B (含 > 10 页历史跳转与脏确认取消) → 关 B → 回 A 无损恢复"
func TestM19MultiDocWorkspaceAtoBtoARoundTrip(t *testing.T) {
	type docModel struct {
		id         string
		title      string
		router     *ui.Router
		draft      string
		selStart   int
		selEnd     int
		restoreSel bool
		dirty      bool
		listState  ui.ListState
		focusSlot  ui.Handle
		wantFocus  bool
	}

	makeDoc := func(id, title, initialDraft string) *docModel {
		return &docModel{
			id:     id,
			title:  title,
			router: ui.NewRouter("/editor"),
			draft:  initialDraft,
		}
	}

	docA := makeDoc("doc-a", "Doc A", "Alpha ")
	docB := makeDoc("doc-b", "Doc B", "Beta ")
	docs := map[string]*docModel{
		"doc-a": docA,
		"doc-b": docB,
	}
	tabs := []DocumentTab{
		{ID: "doc-a", Title: "Doc A"},
		{ID: "doc-b", Title: "Doc B"},
	}
	activeID := "doc-a"
	navDest := "editor"
	confirmCancel := true

	switchToDoc := func(nextID string) {
		if cur := docs[activeID]; cur != nil && cur.router.Path() == "/editor" {
			cur.wantFocus = true
		}
		activeID = nextID
		if next := docs[nextID]; next != nil && next.router.Path() == "/editor" {
			next.restoreSel = true
			next.wantFocus = true
		}
	}

	closeDoc := func(id string) {
		d := docs[id]
		if d != nil && d.dirty && confirmCancel {
			return
		}
		idx := slices.IndexFunc(tabs, func(dt DocumentTab) bool { return dt.ID == id })
		if idx < 0 {
			return
		}
		tabs = slices.Delete(tabs, idx, idx+1)
		delete(docs, id)
		if activeID == id {
			if len(tabs) > 0 {
				nextIdx := min(idx, len(tabs)-1)
				switchToDoc(tabs[nextIdx].ID)
			} else {
				activeID = ""
			}
		}
	}

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	groups := []NavGroup{
		{
			ID:    "workspace",
			Label: "Workspace",
			Items: []NavItem{
				{ID: "editor", Label: "Editor", Icon: mdicon.Edit.Draw},
				{ID: "preview", Label: "Preview", Icon: mdicon.Search.Draw},
			},
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			AppShell(c.Key("workspace"), func() {
				ui.Column(c).Fill().Children(func() {
					TabStrip(c.Key("tabs"), &activeID, tabs, TabStripOptions{
						Label:          "Documents",
						OnSelect:       switchToDoc,
						OnRequestClose: closeDoc,
					})
					if d := docs[activeID]; d != nil {
						ActionToolbar(c.Key("toolbar"), []ToolbarAction{
							{ID: "push-rev", Label: "Revision", Icon: mdicon.Add.Draw, Run: func() {
								d.router.Push("/revision/1")
							}},
						})
						ui.Row(c).Padding(4, 12, 4, 12).Gap(8).AlignItems(ui.Center).Children(func() {
							HistoryButtons(c.Key("hist-"+d.id), d.router)
							Text(c, fmt.Sprintf("%s · %s", d.title, d.router.Path()), tokens.LabelMedium)
						})
						RouterView(c.Key("rv-"+d.id), d.router, func(rt *ui.Route) {
							switch {
							case rt.Match("/editor"):
								rt.Title(d.title)
								ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
									in := ui.TextInputBase(c.Key("draft-input"), &d.draft).
										Bind(&d.focusSlot).
										Padding(8, 12, 8, 12).
										Background(th.Colors.SurfaceContainerHighest).
										TextColor(th.Colors.OnSurface).
										Radius(8).
										Label("EditorDraft")
									if d.restoreSel {
										in.SetTextSelection(d.selStart, d.selEnd)
										d.restoreSel = false
									}
									if d.wantFocus {
										in.Focus()
										d.wantFocus = false
									}
									s0, s1 := in.TextSelection()
									d.selStart, d.selEnd = s0, s1
									if d.draft != "Alpha " && d.id == "doc-a" {
										d.dirty = true
									}
									if idx := slices.IndexFunc(tabs, func(dt DocumentTab) bool { return dt.ID == d.id }); idx >= 0 {
										tabs[idx].Dirty = d.dirty
									}

									VirtualList(c.Key("rows"), 1200, func(r ui.ListRow) {
										ui.Row(r.Context).Height(24).PaddingX(8).AlignItems(ui.Center).Children(func() {
											Text(r.Context, fmt.Sprintf("%s Line %d", d.id, r.Index), tokens.BodySmall)
										})
									}, VirtualListOptions{
										State: &d.listState,
									}).FillWidth().Grow(1)
								})
							default:
								rt.Title("Route " + rt.Path())
								Text(c, d.id+":"+rt.Path(), tokens.BodyMedium)
							}
						}).Fill()
					}
				})
			}, AppShellOptions{
				Layout: SidebarToTop,
				TitleBar: func() {
					WindowTitleBar(c, WindowTitleBarOptions{Title: "Workspace"})
				},
				Navigation: func() {
					NavigationSidebar(c.Key("nav"), &navDest, groups, SidebarOptions{
						OnSelected: func(id string) {
							if d := docs[activeID]; d != nil {
								d.router.Push("/" + id)
							}
						},
					})
				},
				Status: func() {
					StatusBar(c.Key("status"), func() {
						Text(c, "Active: "+activeID, tokens.LabelSmall)
					})
				},
			})
		}).Fill()
	}, 960, 640)
	tt.Frame()

	// 1. In Doc A: focus draft, type text, move caret/selection, scroll VirtualList to row 800.
	if err := tt.Click("EditorDraft"); err != nil {
		t.Fatalf("focus Doc A draft: %v", err)
	}
	tt.Type("draft line")
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	if docA.draft != "Alpha draft line" {
		t.Fatalf("docA.draft = %q, want %q", docA.draft, "Alpha draft line")
	}
	savedSelA := [2]int{docA.selStart, docA.selEnd}
	if savedSelA[0] == savedSelA[1] {
		t.Fatalf("expected non-empty selection in Doc A, got %v", savedSelA)
	}

	docA.listState.ScrollTo(800, ui.Start)
	tt.Frame()
	if !tt.HasText("doc-a Line 800") {
		t.Fatalf("Doc A VirtualList did not scroll to Line 800, texts=%q", tt.Texts())
	}
	savedFirstA, savedLastA := docA.listState.Visible()

	// 2. Switch to Doc B, edit B (making B dirty), and push > 10 routes on B's independent Router.
	if err := tt.Click("Doc B"); err != nil {
		t.Fatalf("switch to Doc B: %v", err)
	}
	if activeID != "doc-b" {
		t.Fatalf("activeID = %q, want doc-b", activeID)
	}
	if err := tt.Click("EditorDraft"); err != nil {
		t.Fatalf("focus Doc B draft: %v", err)
	}
	tt.Type("dirty edit")
	docB.dirty = true
	tabs[1].Dirty = true
	for i := 1; i <= 12; i++ {
		docB.router.Push(fmt.Sprintf("/rev/%d", i))
		tt.Frame()
	}
	// Calling docB.Back() leaves docA at "/editor".
	docB.router.Back()
	tt.Frame()
	if docB.router.Path() != "/rev/11" || docA.router.Path() != "/editor" {
		t.Fatalf("router isolation failed: docB=%q docA=%q", docB.router.Path(), docA.router.Path())
	}

	// 3. Try closing dirty Doc B with confirmCancel=true -> Doc B stays open!
	if err := tt.Click("Close Doc B"); err != nil {
		t.Fatalf("click Close Doc B (dirty cancel): %v", err)
	}
	if activeID != "doc-b" || len(tabs) != 2 {
		t.Fatalf("dirty cancel failed: activeID=%q tabs=%+v", activeID, tabs)
	}

	// 4. Confirm close Doc B -> returns to Doc A with draft, selection, row 800 scroll, and focus intact!
	confirmCancel = false
	if err := tt.Click("Close Doc B"); err != nil {
		t.Fatalf("click Close Doc B (confirm): %v", err)
	}
	if activeID != "doc-a" || len(tabs) != 1 {
		t.Fatalf("after closing B: activeID=%q tabs=%+v", activeID, tabs)
	}
	if docA.draft != "Alpha draft line" {
		t.Fatalf("Doc A draft lost: %q", docA.draft)
	}
	if docA.selStart != savedSelA[0] || docA.selEnd != savedSelA[1] {
		t.Fatalf("Doc A selection = (%d,%d), want %v", docA.selStart, docA.selEnd, savedSelA)
	}
	gotFirstA, gotLastA := docA.listState.Visible()
	if gotFirstA != savedFirstA || gotLastA != savedLastA {
		t.Fatalf("Doc A visible row range = (%d,%d), want (%d,%d)", gotFirstA, gotLastA, savedFirstA, savedLastA)
	}
	if !tt.HasText("doc-a Line 800") {
		t.Fatalf("Doc A Line 800 not restored after closing B, texts=%q", tt.Texts())
	}
	// Typing replaces the preserved selection ("line" -> "X") confirming focus & selection restoration!
	tt.Type("X")
	if docA.draft != "Alpha draft X" {
		t.Fatalf("focus+selection restoration check failed: got draft %q, want %q", docA.draft, "Alpha draft X")
	}
}

func TestTabStripOverflowAutoScrollAndRTLReorder(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	tabs := make([]DocumentTab, 10)
	for i := range tabs {
		tabs[i] = DocumentTab{
			ID:    fmt.Sprintf("t%d", i),
			Title: fmt.Sprintf("Doc %d", i),
		}
	}
	active := "t0"
	var moved []tabStripMoveOp

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Children(func() {
				TabStrip(c.Key("strip"), &active, tabs, TabStripOptions{
					OnNew: func() {},
					OnMove: func(id, beforeID string) {
						moved = append(moved, tabStripMoveOp{id: id, beforeID: beforeID})
					},
				})
				ui.Box(c).Grow(1)
			})
		}).Fill()
	}, 460, 520)
	tt.Frame()

	// Fixed "All open tabs" and "New tab" buttons remain visible on the right edge despite 10 tabs overflowing.
	allBtn, okAll := tt.AccessByRole(ui.RoleMenuButton, "All open tabs")
	newBtn, okNew := tt.AccessByRole(ui.RoleButton, "New tab")
	if !okAll || !okNew || newBtn.Bounds.X+newBtn.Bounds.W > 460 || allBtn.Bounds.X >= newBtn.Bounds.X {
		t.Fatalf("fixed overflow/new buttons misplaced at 460w: all=%+v new=%+v", allBtn.Bounds, newBtn.Bounds)
	}

	// Selecting off-screen Doc 9 via All open tabs auto-scrolls Doc 9 into the visible strip bounds.
	if err := tt.Click("All open tabs"); err != nil {
		t.Fatalf("click All open tabs: %v", err)
	}
	doc9Item, okItem := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Doc 9")
	if !okItem {
		t.Fatalf("expected Doc 9 in All open tabs menu, texts=%q", tt.Texts())
	}
	tt.ClickAt(doc9Item.Bounds.X+doc9Item.Bounds.W/2, doc9Item.Bounds.Y+doc9Item.Bounds.H/2)
	if active != "t9" {
		t.Fatalf("active = %q, want t9", active)
	}
	doc9, ok9 := tt.AccessByRole(ui.RoleTab, "Doc 9")
	if !ok9 || doc9.Bounds.X+doc9.Bounds.W > allBtn.Bounds.X+1 {
		t.Fatalf("Doc 9 did not auto-scroll into view before All open tabs (%+v vs all=%+v)", doc9.Bounds, allBtn.Bounds)
	}

	// Switch to RTL: Doc 0 sits on the right of Doc 1, and dragging Doc 0 onto Doc 1 moves t0 before t2.
	active = "t0"
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	doc0, ok0 := tt.AccessByRole(ui.RoleTab, "Doc 0")
	doc1, ok1 := tt.AccessByRole(ui.RoleTab, "Doc 1")
	if !ok0 || !ok1 || doc0.Bounds.X <= doc1.Bounds.X {
		t.Fatalf("RTL TabStrip did not mirror tabs: doc0=%+v doc1=%+v", doc0.Bounds, doc1.Bounds)
	}
	tt.Press(doc0.Bounds.X+doc0.Bounds.W/2, doc0.Bounds.Y+doc0.Bounds.H/2)
	tt.Move(doc0.Bounds.X+doc0.Bounds.W/2-12, doc0.Bounds.Y+doc0.Bounds.H/2)
	tt.Move(doc1.Bounds.X+doc1.Bounds.W/2, doc1.Bounds.Y+doc1.Bounds.H/2)
	tt.Release(doc1.Bounds.X+doc1.Bounds.W/2, doc1.Bounds.Y+doc1.Bounds.H/2)
	tt.Frame()
	if len(moved) != 1 || moved[0] != (tabStripMoveOp{id: "t0", beforeID: "t2"}) {
		t.Fatalf("RTL drag Doc 0 (%+v) onto Doc 1 (%+v) moved=%+v, want {id:t0 beforeID:t2}", doc0.Bounds, doc1.Bounds, moved)
	}
}
