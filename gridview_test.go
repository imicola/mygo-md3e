package md3e

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestGridViewVirtualizationSelectionAndShrink(t *testing.T) {
	items := make([]string, 100_000)
	for i := range items {
		items[i] = fmt.Sprintf("Asset %d", i)
	}
	selected := -1
	changedTo := -1
	submitted := -1
	built := 0

	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
		Density:      tokens.DensityDesktop,
		ReduceMotion: true,
	})
	var state ui.GridState
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			GridView(c.Key("assets"), len(items), 100, 80, func(i int) {
				built++
				Text(c, items[i], tokens.BodyMedium)
			}, GridViewOptions{
				State:     &state,
				Selected:  &selected,
				ItemKey:   func(i int) any { return items[i] },
				ItemLabel: func(i int) string { return items[i] },
				OnChanged: func(i int) { changedTo = i },
				OnSubmit:  func(i int) { submitted = i },
				Container: true,
				Label:     "Assets grid",
			}).Fill()
		}).Fill()
	}, 448, 400)

	built = 0
	tt.Frame()
	if built == 0 || built > 40 {
		t.Fatalf("100K virtualized GridView built %d items, want 1..40", built)
	}

	gridInfo, ok := tt.AccessByRole(ui.RoleList, "Assets grid")
	if !ok {
		t.Fatal("GridView RoleList missing from accessibility tree")
	}
	if gridInfo.SetSize != len(items) {
		t.Fatalf("GridView SetSize = %d, want %d", gridInfo.SetSize, len(items))
	}

	r, ok := tt.Find("Asset 5")
	if !ok {
		t.Fatal("Asset 5 not visible in initial viewport")
	}
	tt.ClickAt(r.X, r.Y)
	if selected != 5 || changedTo != 5 {
		t.Fatalf("after click: selected=%d changedTo=%d, want 5", selected, changedTo)
	}

	// 2D keyboard navigation and Enter submission.
	tt.Key(0, ui.KeyRight)
	if selected != 6 {
		t.Fatalf("after KeyRight: selected=%d, want 6", selected)
	}
	tt.Key(0, ui.KeyDown)
	if selected != 10 {
		t.Fatalf("after KeyDown (4 cols): selected=%d, want 10", selected)
	}
	tt.Key(0, ui.KeyEnter)
	if submitted != 10 {
		t.Fatalf("after KeyEnter: submitted=%d, want 10", submitted)
	}

	// Filter shrink: drop items below selected index and verify no panic or out-of-range key lookup.
	items = []string{"Asset A", "Asset B", "Asset C"}
	tt.Frame()
	if selected != -1 {
		t.Fatalf("shrunken GridView left selected=%d, want -1", selected)
	}
	tt.Key(0, ui.KeyA)
	if selected != 0 {
		t.Fatalf("after shrink + type-ahead 'A': selected=%d, want 0", selected)
	}

	// Empty collection clears selection safely and settles with zero pending frames.
	items = nil
	tt.Frame()
	if selected != -1 {
		t.Fatalf("empty GridView left selected=%d, want -1", selected)
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion GridView left pending frames")
	}
}

func TestGridViewExternalStateImplicitCursorSurvivesRebuild(t *testing.T) {
	items := []string{"Alpha", "Beta", "Gamma"}
	var state ui.GridState
	submitted := -1
	interactive := true
	tt := ui.NewTester(func(c *ui.Context) {
		opts := GridViewOptions{
			State:     &state,
			ItemLabel: func(i int) string { return items[i] },
			Label:     "Items",
		}
		if interactive {
			opts.OnSubmit = func(i int) { submitted = i }
		}
		GridView(c.Key("grid"), len(items), 92, 64, func(i int) {
			ui.Text(c, items[i])
		}, opts).Fill()
	}, 320, 160)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	cursor := state.Selected
	if cursor == nil {
		t.Fatal("external GridState is missing its implicit selection cursor")
	}
	for range 3 {
		tt.Frame()
		if state.Selected != cursor {
			t.Fatal("a steady rebuild replaced the implicit selection cursor")
		}
	}
	item, ok := tt.AccessByRole(ui.RoleListItem, "Beta")
	if !ok {
		t.Fatal("Beta is missing from the accessibility tree")
	}
	tt.ClickAt(center(item.Bounds))
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if *cursor != 2 || submitted != 2 {
		t.Fatalf("implicit cursor=%d submitted=%d, want Gamma (2)", *cursor, submitted)
	}
	interactive = false
	tt.Frame()
	if state.Selected != nil {
		t.Fatal("removing OnSubmit did not restore the caller's selection binding")
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion GridView has a pending frame")
	}
}

func TestGridViewMultiSelectReorderCancelAndStateRestore(t *testing.T) {
	items := []string{"Alpha", "Beta", "Gamma", "Delta"}
	var selection ui.Selection[string]
	selected := -1
	var state ui.GridState
	baseReorderCalled := false
	state.Reorder = func([]int, int) { baseReorderCalled = true }

	useOptReorder := true
	disabled := false
	rtl := false

	tt := ui.NewTester(func(c *ui.Context) {
		dir := ui.LeftToRight
		if rtl {
			dir = ui.RightToLeft
		}
		ui.Box(c).Fill().Direction(dir).Children(func() {
			opts := GridViewOptions{
				State:     &state,
				Selected:  &selected,
				Selection: &selection,
				ItemKey:   func(i int) any { return items[i] },
				ItemLabel: func(i int) string { return items[i] },
				Disabled:  disabled,
				Label:     "Reorder grid",
			}
			if useOptReorder {
				opts.Reorder = func(dragged []int, to int) {
					var moved []string
					skip := make(map[int]bool, len(dragged))
					for _, idx := range dragged {
						moved = append(moved, items[idx])
						skip[idx] = true
					}
					var next []string
					inserted := false
					for i, v := range items {
						if i == to {
							next = append(next, moved...)
							inserted = true
						}
						if !skip[i] {
							next = append(next, v)
						}
					}
					if !inserted {
						next = append(next, moved...)
					}
					items = next
				}
			}
			GridView(c.Key("grid"), len(items), 100, 72, func(i int) {
				Text(c, items[i], tokens.BodyMedium)
			}, opts).Fill()
		})
	}, 448, 240)
	tt.Frame()

	// Multi-select with Cmd/Ctrl+A.
	r, _ := tt.Find("Alpha")
	tt.ClickAt(r.X, r.Y)
	tt.Key(ui.Cmd, ui.KeyA)
	if selection.Len() != len(items) {
		t.Fatalf("Cmd+A selected %d items, want %d", selection.Len(), len(items))
	}

	// Single selection + drag reorder from Alpha (0) past Gamma (right half -> index 3).
	aCell, _ := tt.AccessByRole(ui.RoleListItem, "Alpha")
	tt.ClickAt(aCell.Bounds.X+aCell.Bounds.W/2, aCell.Bounds.Y+aCell.Bounds.H/2)
	gCell, _ := tt.AccessByRole(ui.RoleListItem, "Gamma")
	ax, ay := aCell.Bounds.X+aCell.Bounds.W/2, aCell.Bounds.Y+aCell.Bounds.H/2
	gx, gy := gCell.Bounds.X+gCell.Bounds.W*0.8, gCell.Bounds.Y+gCell.Bounds.H/2
	tt.Press(ax, ay)
	tt.Move(ax+8, ay)
	tt.Move(gx, gy)
	tt.Release(gx, gy)
	tt.Frame()
	if !slices.Equal(items, []string{"Beta", "Gamma", "Alpha", "Delta"}) {
		t.Fatalf("reordered items = %v, want [Beta Gamma Alpha Delta]", items)
	}

	// Drag then press Escape cancels reorder without mutating items.
	bCell, _ := tt.AccessByRole(ui.RoleListItem, "Beta")
	dCell, _ := tt.AccessByRole(ui.RoleListItem, "Delta")
	bx, by := bCell.Bounds.X+bCell.Bounds.W/2, bCell.Bounds.Y+bCell.Bounds.H/2
	dx, dy := dCell.Bounds.X+dCell.Bounds.W*0.8, dCell.Bounds.Y+dCell.Bounds.H/2
	tt.Press(bx, by)
	tt.Move(bx+8, by)
	tt.Move(dx, dy)
	tt.Key(0, ui.KeyEscape)
	tt.Release(dx, dy)
	tt.Frame()
	if !slices.Equal(items, []string{"Beta", "Gamma", "Alpha", "Delta"}) {
		t.Fatalf("Escape-canceled drag mutated items to %v", items)
	}

	// RTL arrow navigation mirrors horizontal direction.
	rtl = true
	tt.Frame()
	rC, _ := tt.Find("Gamma")
	tt.ClickAt(rC.X, rC.Y)
	cur := selected
	tt.Key(0, ui.KeyLeft)
	if selected != cur+1 {
		t.Fatalf("RTL KeyLeft moved selected from %d to %d, want %d", cur, selected, cur+1)
	}
	rtl = false
	tt.Frame()

	// Removing option Reorder restores caller's base Reorder callback instead of leaking.
	useOptReorder = false
	tt.Frame()
	bCell, _ = tt.AccessByRole(ui.RoleListItem, "Beta")
	dCell, _ = tt.AccessByRole(ui.RoleListItem, "Delta")
	bx, by = bCell.Bounds.X+bCell.Bounds.W/2, bCell.Bounds.Y+bCell.Bounds.H/2
	dx, dy = dCell.Bounds.X+dCell.Bounds.W*0.8, dCell.Bounds.Y+dCell.Bounds.H/2
	tt.Press(bx, by)
	tt.Move(bx+8, by)
	tt.Move(dx, dy)
	tt.Release(dx, dy)
	tt.Frame()
	if !baseReorderCalled {
		t.Fatal("removing GridViewOptions.Reorder did not restore caller's base GridState.Reorder")
	}

	// Disabled blocks clicks, keyboard, and reorder.
	disabled = true
	baseReorderCalled = false
	tt.Frame()
	prev := selected
	aCell, _ = tt.AccessByRole(ui.RoleListItem, "Alpha")
	tt.ClickAt(aCell.Bounds.X+aCell.Bounds.W/2, aCell.Bounds.Y+aCell.Bounds.H/2)
	tt.Key(0, ui.KeyRight)
	if selected != prev || baseReorderCalled {
		t.Fatalf("disabled GridView changed state: selected %d->%d baseReorder=%v", prev, selected, baseReorderCalled)
	}
}

func TestGridViewSanitizesInvalidDimensions(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		GridView(c.Key("bad-dims"), 4, float32(math.NaN()), -20, func(i int) {
			Text(c, fmt.Sprintf("Card %d", i), tokens.BodySmall)
		}, GridViewOptions{
			Padding: float32(math.Inf(1)),
			Label:   "Sanitized grid",
		}).Fill()
	}, 360, 260)
	tt.Advance(50 * time.Millisecond)
	if !tt.HasText("Card 0") || !tt.HasText("Card 3") {
		t.Fatal("GridView with NaN/negative dimensions failed to render cards")
	}
}
