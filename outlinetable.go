package md3e

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/internal/mdicon"
	"github.com/imicola/mygo-md3e/motion"
	"github.com/imicola/mygo-md3e/tokens"
)

// OutlineTableOptions configures a Material Design 3 Expressive OutlineTable.
// The zero value builds a density-aware hierarchical table over ui.OutlineTable
// with animated MD3E disclosure chevrons, tonal container surfaces, and full
// RoleTree keyboard and assistive-technology semantics.
type OutlineTableOptions[K comparable] struct {
	// Selected binds single-row selection (flattened row index or -1 for none).
	Selected *int
	// Selection binds multi-row key selection (*ui.Selection[K]).
	Selection *ui.Selection[K]
	// RowLabel returns the accessible and type-select label for item.
	RowLabel func(item K) string
	// Sort binds single-column sort state.
	Sort *ui.SortOrder
	// SortBy binds multi-column sort state (kept synchronized with Sort if both
	// are provided).
	SortBy *[]ui.SortOrder
	// Layout binds column order and user-resized widths (bidirectional sync
	// with state.List.Columns).
	Layout *ui.TableLayout
	// RoundRows rounds hovered and selected row corners using the MD3E small
	// corner token.
	RoundRows bool
	// CellSelect enables spreadsheet-style block cell selection when Selection
	// is also set.
	CellSelect bool
	// CellsStyle customizes cell selection and striped row colors.
	CellsStyle ui.CellsStyle
	// Hairline draws a subtle 1 DIP MD3E hairline border around the table shell.
	Hairline bool
	// Elevation selects the MD3E tonal surface tier and shadows for the table
	// container. Zero defaults to tonal Level1 (SurfaceContainerLow) without
	// drop shadows.
	Elevation tokens.ElevationLevel
	// ShapeScale selects the outer container corner token. Zero defaults to
	// tokens.ShapeLarge (16 DIP).
	ShapeScale tokens.ShapeScale
	// RowHeight fixes row height in DIP when positive and finite. When <= 0 or
	// non-finite, automatically follows Theme.Density (Comfortable: 48,
	// Desktop: 38, Compact: 32).
	RowHeight float32
	// ShowIndentGuides draws subtle vertical OutlineVariant connector lines
	// aligned beneath ancestor disclosure chevrons.
	ShowIndentGuides bool
	// Indent overrides per-level indentation width in DIP when positive and
	// finite. Zero uses a density-aware default (16 Compact / 18 Desktop / 20
	// Comfortable).
	Indent float32
	// HeaderMenu builds a context menu when right-clicking a column header
	// (col == -1 for the header area past the last column).
	HeaderMenu func(m *ui.Menu, col int)
	// HeaderCell appends custom trailing badges or tooltips inside each column
	// header cell.
	HeaderCell func(cell ui.Element, col int)
	// CellMenu builds a context menu when right-clicking a data cell.
	CellMenu func(m *ui.Menu, item K, col int)
	// OnRowClick runs when a row is primary-clicked.
	OnRowClick func(item K)
	// OnRowSubmit runs when a row is double-clicked or activated with Enter.
	OnRowSubmit func(item K)
	// OnSortChanged runs when Sort or SortBy changes after a header click.
	OnSortChanged func(sort ui.SortOrder, sortBy []ui.SortOrder)
	// OnLayoutChanged runs once a column drag, resize, or double-click fit
	// commits a new TableLayout.
	OnLayoutChanged func(layout ui.TableLayout)
	// Label names the tree table for assistive technology.
	Label string
	// Disabled disables interaction across the entire outline table.
	Disabled bool
}

type (
	outlineLocalStateKey struct{}
	outlineTrackKey      struct{}
	outlineLeadKey       struct{}
	outlineArrowInitKey  struct{}
	outlineArrowProgKey  struct{}
	outlineArrowHoverKey struct{}
)

type outlineArrowInit struct {
	set bool
}

func outlineTableIndentStep(th *Theme, override float32) float32 {
	if isPositiveFiniteF32(override) {
		return override
	}
	switch th.Density.Normalize() {
	case tokens.DensityCompact:
		return 16
	case tokens.DensityDesktop:
		return 18
	default:
		return 20
	}
}

func outlineTableArrowSize(th *Theme) (boxSize, chevronSize float32) {
	switch th.Density.Normalize() {
	case tokens.DensityCompact:
		return 18, 14
	case tokens.DensityDesktop:
		return 20, 16
	default:
		return 22, 18
	}
}

// OutlineTable builds a generic Material Design 3 Expressive hierarchical
// multi-column table over ui.OutlineTable, pairing virtualized tree rows with
// sortable/resizable columns, animated MD3E disclosure chevrons, optional
// vertical indent guides, and RoleTree / RoleTreeItem keyboard navigation.
//
//	md3e.OutlineTable(c.Key("files"), &app.files, cols, roots, childrenOf, func(path string, col int) {
//		switch col {
//		case 0:
//			md3e.DataTableCellText(c, filepath.Base(path))
//		case 1:
//			md3e.DataTableCellText(c, sizeOf(path), md3e.DataTableCellOptions{Numeric: true})
//		}
//	}, md3e.OutlineTableOptions[string]{
//		Selected:         &app.selectedRow,
//		ShowIndentGuides: true,
//		Label:            "Workspace files",
//	}).Fill()
func OutlineTable[K comparable](
	c *ui.Context,
	state *ui.OutlineState[K],
	columns []DataTableColumn,
	roots []K,
	children func(K) []K,
	cell func(item K, col int),
	opts ...OutlineTableOptions[K],
) ui.Element {
	if len(opts) > 1 {
		panic("md3e: OutlineTable takes at most one OutlineTableOptions")
	}
	var o OutlineTableOptions[K]
	if len(opts) == 1 {
		o = opts[0]
	}

	th := CurrentTheme(c)
	origUI := c.Theme()
	if origUI == nil {
		origUI = th.ToUITheme()
	}

	root, disabled, containerBg := buildTableContainer(c, th, o.ShapeScale, o.Elevation, o.Hairline, o.Disabled)

	hasExternalState := state != nil
	if state == nil {
		state = ui.Local(root, outlineLocalStateKey{}, func() ui.OutlineState[K] { return ui.OutlineState[K]{} })
	}
	if children == nil {
		children = func(K) []K { return nil }
	}

	var selFace ui.Selector
	if o.Selection != nil {
		selFace = o.Selection
	}
	var rowLabelFn func(int) string
	if o.RowLabel != nil {
		userLabel := o.RowLabel
		rowLabelFn = func(row int) string {
			if row < 0 || row >= state.Rows() {
				return ""
			}
			return userLabel(state.Item(row))
		}
	}
	var cellMenuFn func(*ui.Menu, int, int)
	if o.CellMenu != nil {
		userCellMenu := o.CellMenu
		cellMenuFn = func(m *ui.Menu, row, col int) {
			if row < 0 || row >= state.Rows() {
				return
			}
			userCellMenu(m, state.Item(row), col)
		}
	}

	spec := tableStateOverrideSpec{
		Selected:         o.Selected,
		Selection:        selFace,
		RowLabel:         rowLabelFn,
		Sort:             o.Sort,
		SortBy:           o.SortBy,
		RoundRows:        o.RoundRows,
		CellSelect:       o.CellSelect,
		CellsStyle:       o.CellsStyle,
		HeaderMenu:       o.HeaderMenu,
		HeaderCell:       o.HeaderCell,
		CellMenu:         cellMenuFn,
		RowHeight:        o.RowHeight,
		SkipKeyAndHeader: true,
	}

	lead := ui.Local(root, outlineLeadKey{}, func() int { return -1 })
	if hasExternalState {
		applyTableListStateOverrides(root, &state.List, th, lead, spec)
	} else {
		ov := ui.Local(root, dataTableOverrideKey{}, func() dataTableStateOverrides { return dataTableStateOverrides{} })
		if ov.target != nil {
			ov.restore()
		}
		applyTableListStateValues(&state.List, th, lead, spec)
	}

	track := ui.Local(root, outlineTrackKey{}, func() dataTableTrack { return dataTableTrack{} })
	tableTheme := buildDataTableUITheme(root, track, origUI, th, containerBg, disabled)
	registerThemeAlias(tableTheme, th)
	syncTableLayoutIn(&state.List, o.Layout, track)
	uiCols := track.updateColumns(columns)

	prevHeaderCell := installTableHeaderCellOverlay(track, &state.List, th, uiCols, o.Elevation, o.HeaderCell, hasExternalState, disabled)
	if hasExternalState {
		defer func() { state.List.HeaderCell = prevHeaderCell }()
	}

	prevPrefix := state.Prefix
	prevIndent := state.Indent
	if hasExternalState {
		defer func() {
			state.Prefix = prevPrefix
			state.Indent = prevIndent
		}()
	}

	indentStep := outlineTableIndentStep(th, o.Indent)
	arrowBoxSz, chevronSz := outlineTableArrowSize(th)
	rtl := c.Direction() == ui.RightToLeft
	if prevPrefix == nil {
		state.Indent = indentStep
		guideCol := th.Colors.OutlineVariant
		if th.Contrast >= tokens.ContrastHigh && th.Colors.Outline.A > 0 {
			guideCol = th.Colors.Outline
		}
		arrowInk := th.Colors.OnSurfaceVariant
		if disabled {
			arrowInk = th.Colors.OnSurface.Alpha(float32(tokens.DisabledContentOpacity))
		}
		chevronDraw := mdicon.ChevronRight.Draw
		if rtl {
			chevronDraw = mdicon.ChevronLeft.Draw
		}
		thReduce := th.ReduceMotion

		state.Prefix = func(r ui.OutlineRow) {
			if r.Depth > 0 {
				indentBox := ui.Box(c).Width(float32(r.Depth) * indentStep).FillHeight().Shrink(0)
				if o.ShowIndentGuides && guideCol.A > 0 {
					depth := r.Depth
					indentBox.Draw(func(p *ui.Painter, rect ui.Rect) {
						if !isPositiveFiniteF32(rect.W) || !isPositiveFiniteF32(rect.H) {
							return
						}
						for lvl := range depth {
							cx := rect.X + float32(lvl)*indentStep + arrowBoxSz/2
							if rtl {
								cx = rect.X + rect.W - (float32(lvl)*indentStep + arrowBoxSz/2)
							}
							p.Fill(ui.Rect{X: cx - 0.5, Y: rect.Y, W: 1, H: rect.H}, guideCol, 0)
						}
					})
				}
			}

			arrow := r.Arrow().Size(arrowBoxSz, arrowBoxSz).Radius(arrowBoxSz / 2).Shrink(0)
			if disabled {
				arrow.Disabled(true)
			}
			if !r.Branch {
				return
			}

			targetProg := float32(0)
			if r.Open {
				targetProg = 1
			}
			init := ui.Local(arrow, outlineArrowInitKey{}, func() outlineArrowInit { return outlineArrowInit{} })
			var prog float32
			if !init.set {
				init.set = true
				prog = arrow.Jump(outlineArrowProgKey{}, targetProg)
			} else {
				prog = animateWithTheme(arrow, th, outlineArrowProgKey{}, targetProg, motion.FastSpatial)
			}
			deg := prog * 90
			if rtl {
				deg = -deg
			}
			hoverHalo := ui.Local(arrow, outlineArrowHoverKey{}, func() haloFadeState { return haloFadeState{} })
			arrow.Draw(func(p *ui.Painter, rect ui.Rect) {
				if !isPositiveFiniteF32(rect.W) || !isPositiveFiniteF32(rect.H) {
					return
				}
				if arrow.Valid() && !disabled {
					reduce := thReduce || p.Preferences().ReduceMotion
					targetA := float32(0)
					if arrow.Hovered() {
						targetA = float32(tokens.StateHoverOpacity)
					}
					alpha, rem := hoverHalo.step(targetA, p.Now(), reduce)
					if rem > 0 && rectIntersects(rect, p.Visible()) {
						requestPaintStep(p, rem)
					}
					if alpha > 0.001 {
						p.Fill(rect, arrowInk.Alpha(alpha), min(rect.W, rect.H)/2)
					}
				}
				iconR := ui.Rect{
					X: rect.X + (rect.W-chevronSz)/2,
					Y: rect.Y + (rect.H-chevronSz)/2,
					W: chevronSz,
					H: chevronSz,
				}
				if absF32(deg) < 0.05 {
					chevronDraw(p, iconR, arrowInk)
					return
				}
				p.Transform(ui.Rotation(deg), rect.X+rect.W/2, rect.Y+rect.H/2, func() {
					chevronDraw(p, iconR, arrowInk)
				})
			})
		}
	} else if !isPositiveFiniteF32(state.Indent) && state.Indent < 0 {
		state.Indent = 0
	}

	onRowClick := !disabled && o.OnRowClick != nil
	onRowSubmit := !disabled && o.OnRowSubmit != nil
	monoFont := th.MonoFont
	if monoFont == "" {
		monoFont = "monospace"
	}
	prevSort := track.snapshotSort(&state.List, !disabled && o.OnSortChanged != nil)
	track.clickedRow, track.doubleClickedRow = -1, -1

	root.Children(func() {
		ui.Themed(c, tableTheme).
			Background(ui.Transparent).
			Grow(1).FillWidth().MinWidth(0).MinHeight(0).
			Children(func() {
				var clickedItem K
				hasClickedItem := false
				var doubleClickedItem K
				hasDoubleItem := false

				rowCell := func(item K, col int) {
					if cell == nil {
						return
					}
					clicked, dbl := buildWrappedTableCell(c, track, uiCols, monoFont, onRowClick, onRowSubmit, col, func() {
						cell(item, col)
					})
					if clicked {
						clickedItem = item
						hasClickedItem = true
					}
					if dbl {
						doubleClickedItem = item
						hasDoubleItem = true
					}
				}

				tableEl := ui.OutlineTable(c, state, uiCols, roots, children, rowCell).
					Grow(1).FillWidth().MinWidth(0).MinHeight(0).
					Disabled(disabled)
				if o.Label != "" {
					tableEl.Label(o.Label)
				}
				if !disabled && tableEl.Focused() {
					recordFocusTrigger(c.Services(), &state.List.Handle)
				}

				tableChanged := tableEl.Changed()
				var rowClickDispatch func(int)
				if hasClickedItem && o.OnRowClick != nil {
					item := clickedItem
					rowClickDispatch = func(int) { o.OnRowClick(item) }
					track.clickedRow = 0
				}
				var rowSubmitDispatch func(int)
				if o.OnRowSubmit != nil {
					userSubmit := o.OnRowSubmit
					rowSubmitDispatch = func(row int) {
						switch {
						case row >= 0 && row < state.Rows():
							userSubmit(state.Item(row))
						case hasDoubleItem:
							userSubmit(doubleClickedItem)
						}
					}
					if hasDoubleItem {
						track.doubleClickedRow = 0
					}
				}
				dispatchTablePostBuild(
					&state.List, tableEl, tableChanged, state.Rows(),
					o.Layout, o.OnSortChanged, o.OnLayoutChanged, rowClickDispatch, rowSubmitDispatch,
					track, prevSort, disabled,
				)
			})
	})

	return root
}
