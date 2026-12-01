package md3e

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestOutlineTableVirtualizationExpandCollapseAndKeyboard(t *testing.T) {
	const rootCount = 5000
	roots := make([]string, rootCount)
	tree := make(map[string][]string, rootCount+4)
	for i := range rootCount {
		id := fmt.Sprintf("pkg/%04d", i)
		roots[i] = id
		if i == 0 {
			tree[id] = []string{"pkg/0000/sub", "pkg/0000/leaf"}
			tree["pkg/0000/sub"] = []string{"pkg/0000/sub/deep"}
		}
	}

	var state ui.OutlineState[string]
	selected := -1
	clickedItem := ""
	submittedItem := ""
	built := 0
	cols := []DataTableColumn{
		{Title: "Module", Width: 240, Sortable: true},
		{Title: "Lines", Width: 100, Numeric: true, Sortable: true},
	}

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			OutlineTable(c.Key("outline"), &state, cols, roots, func(item string) []string {
				return tree[item]
			}, func(item string, col int) {
				if col == 0 {
					built++
					DataTableCellText(c, item)
					return
				}
				DataTableCellText(c, "128", DataTableCellOptions{Numeric: true})
			}, OutlineTableOptions[string]{
				Selected:         &selected,
				RowLabel:         func(item string) string { return item },
				ShowIndentGuides: true,
				OnRowClick:       func(item string) { clickedItem = item },
				OnRowSubmit:      func(item string) { submittedItem = item },
				Label:            "Package outline",
			}).Fill()
		}).Fill()
	}, 440, 320)

	built = 0
	tt.Frame()
	if built == 0 || built > 30 {
		t.Fatalf("virtualized OutlineTable built %d rows of %d, want 1..30", built, rootCount)
	}

	treeInfo, ok := tt.AccessByRole(ui.RoleTree, "Package outline")
	if !ok {
		t.Fatal("OutlineTable RoleTree missing from accessibility tree")
	}
	_ = treeInfo

	// Click first row -> selects without expanding branch; fires OnRowClick.
	row0, ok := tt.AccessByRole(ui.RoleTreeItem, "pkg/0000")
	if !ok {
		t.Fatal("pkg/0000 tree item missing")
	}
	if row0.Expanded {
		t.Fatal("pkg/0000 should start collapsed")
	}
	tt.ClickAt(row0.Bounds.X+row0.Bounds.W*0.6, row0.Bounds.Y+row0.Bounds.H/2)
	tt.Frame()
	if selected != 0 || clickedItem != "pkg/0000" {
		t.Fatalf("row click: selected=%d clickedItem=%q", selected, clickedItem)
	}
	if state.Open.Has("pkg/0000") {
		t.Fatal("clicking row text should not toggle branch open")
	}

	// Keyboard Right opens branch; Right again moves to first child; Enter submits.
	tt.Key(0, ui.KeyRight)
	tt.Advance(500 * time.Millisecond)
	if !state.Open.Has("pkg/0000") || !tt.HasText("pkg/0000/sub") {
		t.Fatal("KeyRight did not expand pkg/0000")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if selected != 1 {
		t.Fatalf("second KeyRight selected row %d, want 1 (pkg/0000/sub)", selected)
	}
	tt.Key(0, ui.KeyEnter)
	if submittedItem != "pkg/0000/sub" {
		t.Fatalf("KeyEnter submitted %q, want pkg/0000/sub", submittedItem)
	}

	// Clicking the disclosure chevron toggles expansion without firing OnRowClick.
	clickedItem = ""
	row0, _ = tt.AccessByRole(ui.RoleTreeItem, "pkg/0000")
	// Arrow box lies right inside cell start padding (pad=10, arrow=20 -> X+16..20).
	tt.ClickAt(row0.Bounds.X+18, row0.Bounds.Y+row0.Bounds.H/2)
	tt.Advance(500 * time.Millisecond)
	if state.Open.Has("pkg/0000") {
		t.Fatal("clicking disclosure chevron did not collapse pkg/0000")
	}
	if clickedItem != "" {
		t.Fatalf("clicking disclosure chevron unexpectedly fired OnRowClick=%q", clickedItem)
	}

	// Empty / shrunk roots settle safely without out-of-range panic.
	roots = nil
	tt.Frame()
	if state.Rows() != 0 {
		t.Fatalf("empty roots left %d rows", state.Rows())
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion OutlineTable left pending frames")
	}
}

func TestOutlineTableSortMenuRestoreRTLAndDisabled(t *testing.T) {
	roots := []string{"alpha", "beta"}
	children := map[string][]string{
		"alpha": {"alpha/one"},
	}
	var state ui.OutlineState[string]
	state.Open.Add("alpha")
	var selection ui.Selection[string]
	selected := -1
	var sortOrder ui.SortOrder
	sortChanges := 0
	baseMenuCalled := false
	state.List.CellMenu = func(*ui.Menu, int, int) { baseMenuCalled = true }

	useOptMenu := true
	disabled := false
	rtl := false
	cols := []DataTableColumn{
		{Title: "Name", Width: 200, Sortable: true},
		{Title: "Size", Width: 100, Numeric: true},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		dir := ui.LeftToRight
		if rtl {
			dir = ui.RightToLeft
		}
		ui.Box(c).Fill().Direction(dir).Children(func() {
			o := OutlineTableOptions[string]{
				Selected:      &selected,
				Selection:     &selection,
				RowLabel:      func(item string) string { return item },
				Sort:          &sortOrder,
				Indent:        float32(math.NaN()),
				OnSortChanged: func(ui.SortOrder, []ui.SortOrder) { sortChanges++ },
				Disabled:      disabled,
				Label:         "Outline files",
			}
			if useOptMenu {
				o.CellMenu = func(m *ui.Menu, item string, col int) {
					m.Item("Inspect " + item)
				}
			}
			OutlineTable(c.Key("ot"), &state, cols, roots, func(k string) []string {
				return children[k]
			}, func(item string, col int) {
				DataTableCellText(c, item)
			}, o).Fill()
		})
	}, 360, 220)
	tt.Frame()

	// Sort header click fires OnSortChanged.
	hdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
	if !ok {
		t.Fatal("Name column header missing")
	}
	tt.ClickAt(hdr.Bounds.X+hdr.Bounds.W/2, hdr.Bounds.Y+hdr.Bounds.H/2)
	tt.Frame()
	if sortOrder.Column != "Name" || sortChanges == 0 {
		t.Fatalf("sortOrder=%+v sortChanges=%d, want Name sorted", sortOrder, sortChanges)
	}

	// Context menu uses option CellMenu, then restores caller's base CellMenu when removed.
	row, _ := tt.AccessByRole(ui.RoleTreeItem, "alpha")
	tt.RightClickAt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
	if len(tt.Menu()) == 0 || tt.Menu()[0] != "Inspect alpha" {
		t.Fatalf("CellMenu items = %v, want [Inspect alpha]", tt.Menu())
	}
	tt.CloseMenu()

	useOptMenu = false
	tt.Frame()
	row, _ = tt.AccessByRole(ui.RoleTreeItem, "alpha")
	tt.RightClickAt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
	if !baseMenuCalled {
		t.Fatal("removing CellMenu option did not restore base OutlineState.List.CellMenu")
	}

	// RTL: KeyLeft expands an unexpanded or collapses with KeyRight.
	state.Open.Clear()
	rtl = true
	tt.Frame()
	row, _ = tt.AccessByRole(ui.RoleTreeItem, "alpha")
	tt.ClickAt(row.Bounds.X+row.Bounds.W*0.3, row.Bounds.Y+row.Bounds.H/2)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(500 * time.Millisecond)
	if !state.Open.Has("alpha") {
		t.Fatal("RTL KeyLeft did not expand alpha branch")
	}
	rtl = false
	tt.Frame()

	// Disabled blocks arrow collapse and keyboard selection.
	disabled = true
	tt.Frame()
	prev := selected
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if selected != prev || !state.Open.Has("alpha") {
		t.Fatalf("disabled OutlineTable mutated state: selected %d->%d open=%v", prev, selected, state.Open.Has("alpha"))
	}
}

func TestOutlineTableNilStateAndNilChildrenSafe(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		OutlineTable(c.Key("nil-outline"), nil, []DataTableColumn{{Title: "Item", Width: 180}}, []string{"Root"}, nil, func(item string, col int) {
			DataTableCellText(c, item)
		}, OutlineTableOptions[string]{
			Label: "Nil state outline",
		}).Fill()
	}, 260, 140)
	tt.Frame()
	if !tt.HasText("Root") {
		t.Fatal("OutlineTable with nil state/children did not render Root")
	}
}
