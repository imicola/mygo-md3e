package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/shape"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

type workspaceDragTask struct {
	ID    int
	Title string
}

type workspaceOutlineNode struct {
	id       string
	role     string
	lines    string
	children []string
}

var workspaceOutlineTree = map[string]workspaceOutlineNode{
	"core":   {id: "core", role: "Package", lines: "4,820", children: []string{"theme", "table", "grid"}},
	"theme":  {id: "theme", role: "Tokens & Color", lines: "1,540"},
	"table":  {id: "table", role: "Virtual Table", lines: "1,075"},
	"grid":   {id: "grid", role: "Adaptive Grid", lines: "320"},
	"tokens": {id: "tokens", role: "MD3E Spec", lines: "1,960", children: []string{"hct", "motion"}},
	"hct":    {id: "hct", role: "HCT Palette", lines: "680"},
	"motion": {id: "motion", role: "Springs L1-L5", lines: "490"},
}

var workspaceOutlineRoots = []string{"core", "tokens"}

var workspacePaletteNames = []string{
	"Nebula", "Crimson", "Emerald", "Amber", "Sapphire",
	"Violet", "Teal", "Coral", "Indigo", "Cyan",
	"Lime", "Slate",
}

// workspacePage holds interactive state for the M19-M22 Desktop Shell & Workspace showcase page.
type workspacePage struct {
	ready bool

	sidebarExpanded bool
	navDest         string

	tabs      []md3e.DocumentTab
	activeTab string
	tabSeq    int

	region       string
	country      string
	runtimeName  string
	tags         []string
	tagQuery     string
	searchQuery  string
	workers      float64
	retries      float64
	projectAlias string
	seedColor    ui.Color

	accordionOpen [2]bool
	expandedCard  bool

	gridState    ui.GridState
	gridOrder    []int
	gridSel      int
	outlineState ui.OutlineState[string]
	outlineSel   int

	popoverOpen bool
	sideOpen    bool
	sideWidth   float32
	paletteOpen bool
	recentCmds  []string
	findOpen    bool
	findQuery   string
	findCur     int
	findCase    bool
	findRegex   bool
	confirmOpen bool
	promptOpen  bool
	promptText  string

	droppedTasks []string
	droppedFiles []string
	lastStatus   string
}

func (p *workspacePage) ensure() {
	if p.ready {
		return
	}
	p.ready = true
	p.sidebarExpanded = true
	p.navDest = "inbox"
	p.tabs = []md3e.DocumentTab{
		{ID: "overview", Title: "Overview", Icon: symbols.Home.Draw, Pinned: true},
		{ID: "spec", Title: "Spec.md", Icon: symbols.Article.Draw, Dirty: true},
		{ID: "metrics", Title: "Metrics", Icon: symbols.Speed.Draw},
	}
	p.activeTab = "overview"
	p.tabSeq = 1
	p.region = "us-west"
	p.country = "United States"
	p.runtimeName = "Go 1.27 (pure Go)"
	p.tags = []string{"Go", "MD3E", "Desktop"}
	p.workers = 8
	p.retries = 3
	p.projectAlias = "Workbench Core"
	p.seedColor = md3e.DefaultSeedColor
	p.accordionOpen = [2]bool{true, false}
	p.gridSel = 0
	p.gridOrder = make([]int, len(workspacePaletteNames))
	for i := range workspacePaletteNames {
		p.gridOrder[i] = i
	}
	p.outlineSel = -1
	p.sideWidth = 220
	p.promptText = "Release M22"
	p.lastStatus = "Workspace ready"
}

func (a *app) workspacePageView(c *ui.Context) {
	p := &a.workspace
	p.ensure()

	th := md3e.CurrentTheme(c)
	cs := th.Colors

	page(c, "Desktop Shell & Workspace",
		"Complete desktop architecture from M19-M22: WindowTitleBar, NavigationSidebar, TabStrip, StatusBar, Form controls, virtual GridView & OutlineTable, Overlays, FindBar, ColorPicker, and DropZones.",
		func() {
			section(c, "Shell, tabs & toolbar", func() {
				caption(c, "TabStrip with pinned partition, ActionToolbar, compact NavigationSidebar preview, Kbd shortcut caps, and StatusBar.")

				md3e.TabStrip(c.Key("ws-tabstrip"), &p.activeTab, p.tabs, md3e.TabStripOptions{
					Label: "Workspace demo tabs",
					OnSelect: func(id string) {
						p.lastStatus = "Switched tab: " + id
					},
					OnNew: func() {
						p.tabSeq++
						id := fmt.Sprintf("tab-%d", p.tabSeq)
						p.tabs = append(p.tabs, md3e.DocumentTab{
							ID:    id,
							Title: fmt.Sprintf("Note %d", p.tabSeq),
							Icon:  symbols.Article.Draw,
						})
						p.activeTab = id
						p.lastStatus = "Created " + id
					},
					OnRequestClose: func(id string) {
						if len(p.tabs) <= 1 {
							return
						}
						for i, t := range p.tabs {
							if t.ID == id {
								p.tabs = append(p.tabs[:i], p.tabs[i+1:]...)
								if p.activeTab == id {
									p.activeTab = p.tabs[min(i, len(p.tabs)-1)].ID
								}
								p.lastStatus = "Closed tab: " + id
								break
							}
						}
					},
					OnPin: func(id string, pinned bool) {
						for i := range p.tabs {
							if p.tabs[i].ID == id {
								p.tabs[i].Pinned = pinned
								break
							}
						}
					},
				}).FillWidth()

				ui.Row(c).FillWidth().Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
					md3e.ActionToolbar(c.Key("ws-toolbar"), []md3e.ToolbarAction{
						{ID: "save", Label: "Save", Icon: symbols.Save.Draw, Run: func() { p.lastStatus = "Toolbar: Save" }},
						{ID: "copy", Label: "Copy", Icon: symbols.ContentCopy.Draw, Run: func() { p.lastStatus = "Toolbar: Copy" }},
						{ID: "tune", Label: "Tune", Icon: symbols.Tune.Draw, Run: func() { p.lastStatus = "Toolbar: Tune" }},
					}, md3e.ToolbarOptions{Label: "Workspace actions"})

					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						md3e.Kbd(c, md3e.KeyChord{Mods: ui.Cmd, Key: ui.KeyK})
						md3e.Kbd(c, md3e.KeyChord{Mods: ui.Cmd, Key: ui.KeyF})
						md3e.Kbd(c, md3e.KeyChord{Mods: ui.Shift, Key: ui.KeyTab})
					})
				})

				ui.Row(c).FillWidth().Gap(12).Wrap().AlignItems(ui.Start).Children(func() {
					ui.Box(c.Key("ws-nav-preview")).Width(220).Height(196).Radius(16).Clip().Children(func() {
						md3e.NavigationSidebar(c.Key("ws-sidebar"), &p.navDest, []md3e.NavGroup{
							{
								ID:    "mail",
								Label: "Workspace",
								Items: []md3e.NavItem{
									{ID: "inbox", Label: "Inbox", Icon: symbols.Home.Draw, Badge: "4"},
									{ID: "drafts", Label: "Drafts", Icon: symbols.Edit.Draw},
									{ID: "prefs", Label: "Prefs", Icon: symbols.Settings.Draw},
								},
							},
						}, md3e.SidebarOptions{
							Label:         "Preview sidebar",
							Expanded:      &p.sidebarExpanded,
							IconOnlyWidth: 56,
							OnSelected: func(id string) {
								p.lastStatus = "Sidebar: " + id
							},
							Footer: func() {
								if md3e.IconButton(c.Key("ws-nav-toggle"), "Toggle preview sidebar", symbols.MenuOpen.Draw, md3e.IconButtonOptions{
									Variant: md3e.IconButtonStandard,
									Size:    tokens.SizeXS,
								}).Clicked() {
									p.sidebarExpanded = !p.sidebarExpanded
								}
							},
						})
					})

					ui.Column(c).Grow(1).MinWidth(240).Gap(10).Children(func() {
						md3e.StatusBar(c.Key("ws-statusbar"), func() {
							ui.Text(c, p.lastStatus).Role(ui.RoleStatus).TextColor(cs.OnSurfaceVariant)
						}, md3e.StatusBarOptions{
							Label: "Preview status bar",
							Trailing: func() {
								md3e.Text(c, "Active tab: "+p.activeTab, tokens.LabelSmall).
									TextColor(cs.OnSurfaceVariant)
							},
						})

						md3e.Collapsible(c.Key("ws-collapsible"), "Collapsible runtime summary", &p.expandedCard, func() {
							md3e.Text(c, "Adaptive desktop containers preserve focus and scroll offsets across breakpoint projections.", tokens.BodySmall).
								TextColor(cs.OnSurfaceVariant)
						})

						md3e.Accordion(c.Key("ws-accordion"), []md3e.AccordionSection{
							{
								ID:    "acc-1",
								Title: "Section A · Tonal Layers",
								Open:  &p.accordionOpen[0],
								Body: func() {
									md3e.Text(c, "Neutral tonal surfaces establish crisp hierarchy without hairlines.", tokens.BodySmall)
								},
							},
							{
								ID:    "acc-2",
								Title: "Section B · Zero-Bloat DCE",
								Open:  &p.accordionOpen[1],
								Body: func() {
									md3e.Text(c, "Unused root widgets link zero symbols into minimal binaries.", tokens.BodySmall)
								},
							},
						})
					})
				})
			})

			section(c, "Forms, selection & numeric controls", func() {
				caption(c, "Form, SettingsGroup, FormField, Select, Combobox, Autocomplete, TokenField, SearchField, NumberInput, Stepper, EditableText, and ColorWell.")

				md3e.Form(c.Key("ws-form"), func() {
					md3e.SettingsGroup(c.Key("ws-grp-1"), "Configuration", func() {
						md3e.FormField(c.Key("ws-ff-search"), "Filter query", func() {
							md3e.SearchField(c.Key("ws-search"), &p.searchQuery, md3e.SearchOptions{
								Placeholder: "Search workspace items",
								Suggestions: []string{"Monitor", "Settings", "GridView", "OutlineTable"},
								OnChanged:   func(q string) { p.lastStatus = "Search: " + q },
							})
						})

						md3e.FormField(c.Key("ws-ff-select"), "Region & Country", func() {
							ui.Row(c).Gap(10).Wrap().Children(func() {
								md3e.Select(c.Key("ws-select"), &p.region, []md3e.SelectChoice[string]{
									{Value: "us-west", Label: "US West"},
									{Value: "eu-central", Label: "EU Central"},
									{Value: "ap-east", Label: "AP East"},
								}, md3e.SelectOptions[string]{
									Label: "Region",
								})
								md3e.Combobox(c.Key("ws-combo"), &p.country, []string{
									"United States", "Germany", "Japan", "Singapore",
								}, md3e.CompletionOptions{
									Label: "Country",
								})
							})
						})

						md3e.FormField(c.Key("ws-ff-auto"), "Target runtime", func() {
							md3e.Autocomplete(c.Key("ws-autocomplete"), &p.runtimeName, []string{
								"Go 1.27 (pure Go)", "Wasm (js/wasm)", "Darwin arm64", "Windows amd64",
							}, md3e.CompletionOptions{
								Placeholder: "Pick runtime",
							})
						})

						md3e.FormField(c.Key("ws-ff-tokens"), "Tags", func() {
							md3e.TokenField(c.Key("ws-tokens"), &p.tags, []string{"Go", "MD3E", "Desktop", "Wasm", "GPU"}, md3e.TokenFieldOptions{
								Label: "Workspace tags",
								Query: &p.tagQuery,
							})
						})

						md3e.FormField(c.Key("ws-ff-num"), "Workers & Retries", func() {
							ui.Row(c).Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
								md3e.NumberInput(c.Key("ws-num"), &p.workers, 1, 64, 1, md3e.NumberInputOptions{
									Label:  "Workers",
									Suffix: "threads",
								})
								md3e.Stepper(c.Key("ws-step"), &p.retries, 0, 10, 1, md3e.StepperOptions{
									Label:     "Retries",
									ShowValue: true,
								})
							})
						})

						md3e.FormField(c.Key("ws-ff-edit-color"), "Alias & Seed color", func() {
							ui.Row(c).Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
								md3e.EditableText(c.Key("ws-editable"), &p.projectAlias, md3e.EditableTextOptions{
									Role:       tokens.TitleSmall,
									HasRole:    true,
									Emphasized: true,
									Label:      "Project alias",
									OnChanged:  func(v string) { p.lastStatus = "Renamed alias: " + v },
								})
								md3e.ColorWell(c.Key("ws-colorwell"), &p.seedColor, md3e.ColorWellOptions{
									Label:     "Seed color well",
									ShowHex:   true,
									OnChanged: func(col ui.Color) { p.lastStatus = "Seed color: " + hexOf(col) },
								})
							})
						})
					})
				})
			})

			section(c, "Virtual collections (GridView & OutlineTable)", func() {
				caption(c, "2D GridView with drag reorder & selection alongside hierarchical OutlineTable[K] with indent guides.")

				ui.Row(c).FillWidth().Gap(16).Wrap().Children(func() {
					ui.Column(c).Grow(1).MinWidth(260).Gap(6).Children(func() {
						md3e.Text(c, "GridView palette tiles", tokens.LabelLarge, true)
						md3e.GridView(c.Key("ws-gridview"), len(p.gridOrder), 120, 68, func(i int) {
							idx := p.gridOrder[i]
							col := cs.PrimaryContainer
							if idx%2 == 1 {
								col = cs.SecondaryContainer
							}
							ui.Column(c).Fill().Padding(8).Justify(ui.Center).Radius(12).Background(col).Children(func() {
								md3e.Text(c, workspacePaletteNames[idx], tokens.LabelMedium, true)
								md3e.Text(c, fmt.Sprintf("Slot #%d", i+1), tokens.LabelSmall).TextColor(cs.OnSurfaceVariant)
							})
						}, md3e.GridViewOptions{
							State:     &p.gridState,
							Selected:  &p.gridSel,
							Container: true,
							Label:     "Workspace asset grid",
							ItemKey:   func(i int) any { return workspacePaletteNames[p.gridOrder[i]] },
							ItemLabel: func(i int) string { return workspacePaletteNames[p.gridOrder[i]] },
							OnChanged: func(i int) {
								if i >= 0 && i < len(p.gridOrder) {
									p.lastStatus = "Grid clicked: " + workspacePaletteNames[p.gridOrder[i]]
								}
							},
						}).FillWidth().Height(196)
					})

					ui.Column(c).Grow(1).MinWidth(280).Gap(6).Children(func() {
						md3e.Text(c, "OutlineTable modules", tokens.LabelLarge, true)
						cols := []md3e.DataTableColumn{
							{ID: "name", Title: "Module", Width: 160, MinWidth: 120},
							{ID: "role", Title: "Layer", Width: 120, MinWidth: 90},
							{ID: "lines", Title: "Lines", Width: 80, MinWidth: 64, Numeric: true, Align: ui.End},
						}
						md3e.OutlineTable(c.Key("ws-outline"), &p.outlineState, cols, workspaceOutlineRoots,
							func(id string) []string { return workspaceOutlineTree[id].children },
							func(id string, col int) {
								node := workspaceOutlineTree[id]
								switch col {
								case 0:
									md3e.DataTableCellText(c, id, md3e.DataTableCellOptions{Mono: true, Emphasized: true})
								case 1:
									md3e.DataTableCellText(c, node.role)
								default:
									md3e.DataTableCellText(c, node.lines, md3e.DataTableCellOptions{Numeric: true})
								}
							},
							md3e.OutlineTableOptions[string]{
								Selected:         &p.outlineSel,
								ShowIndentGuides: true,
								RoundRows:        true,
								Label:            "Workspace outline tree",
								RowLabel:         func(id string) string { return id },
								OnRowClick:       func(id string) { p.lastStatus = "Outline node: " + id },
							}).FillWidth().Height(196)
					})
				})
			})

			section(c, "Overlays, FindBar, Toasts & DropZones", func() {
				caption(c, "Anchored Popover, SideSheet, CommandPalette, FindBar, ToastStack, Confirm/Prompt dialogs, DropZone[T], and FileDropZone.")

				ui.Row(c).FillWidth().Gap(8).Wrap().Children(func() {
					popBtn := md3e.Button(c.Key("ws-pop-btn"), "Open workspace popover", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeXS})
					if popBtn.Clicked() {
						p.popoverOpen = !p.popoverOpen
					}
					md3e.Popover(c.Key("ws-popover"), popBtn, &p.popoverOpen, func() {
						ui.Column(c).Padding(4).Gap(6).Children(func() {
							md3e.Text(c, "L2 Anchored Popover", tokens.LabelLarge, true)
							md3e.Text(c, "Dismisses on outside click or Escape without stealing focus.", tokens.BodySmall)
						})
					}, md3e.PopoverOptions{Label: "Workspace options popover", MinWidth: 220})

					if md3e.Button(c.Key("ws-side-btn"), "Toggle side sheet", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeXS}).Clicked() {
						p.sideOpen = !p.sideOpen
					}
					if md3e.Button(c.Key("ws-pal-btn"), "Open workspace palette", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeXS}).Clicked() {
						p.paletteOpen = true
					}
					if md3e.Button(c.Key("ws-find-btn"), "Toggle workspace find", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeXS}).Clicked() {
						p.findOpen = !p.findOpen
					}
					if md3e.Button(c.Key("ws-toast-btn"), "Send toast", md3e.ButtonOptions{Variant: md3e.ButtonFilled, Size: tokens.SizeXS}).Clicked() {
						md3e.PostSnackbar(c, md3e.SnackbarOptions{
							Message:     "Workspace notification ready",
							ActionLabel: "Ack",
							OnAction:    func() { p.lastStatus = "Toast acknowledged" },
						})
					}
					if md3e.Button(c.Key("ws-confirm-btn"), "Open workspace confirm", md3e.ButtonOptions{Variant: md3e.ButtonOutlined, Size: tokens.SizeXS}).Clicked() {
						p.confirmOpen = true
					}
					if md3e.Button(c.Key("ws-prompt-btn"), "Open workspace prompt", md3e.ButtonOptions{Variant: md3e.ButtonOutlined, Size: tokens.SizeXS}).Clicked() {
						p.promptOpen = true
					}
				})

				if p.findOpen {
					md3e.FindBar(c.Key("ws-findbar"), &p.findOpen, &p.findQuery, len(workspacePaletteNames), &p.findCur, md3e.FindOptions{
						CaseSensitive: &p.findCase,
						Regex:         &p.findRegex,
					})
				}

				md3e.SideSheet(c.Key("ws-sidesheet"), &p.sideOpen, func() {
					ui.Row(c).FillWidth().Gap(12).Wrap().Children(func() {
						ui.Column(c).Grow(1).MinWidth(220).Gap(8).Children(func() {
							dragSource := ui.Box(c.Key("ws-drag-item")).Padding(8, 12).Radius(12).
								Background(cs.SecondaryContainer).
								Label("Drag task token").
								Drag(workspaceDragTask{ID: 1, Title: "Sync Docs"})
							dragSource.Children(func() {
								md3e.Text(c, "Drag me into DropZone[T]", tokens.LabelMedium, true).TextColor(cs.OnSecondaryContainer)
							})

							md3e.DropZone(c.Key("ws-dropzone"), func(active bool) {
								msg := "Drop workspaceDragTask here"
								if active {
									msg = "Release to enqueue task"
								} else if len(p.droppedTasks) > 0 {
									msg = "Accepted: " + strings.Join(p.droppedTasks, ", ")
								}
								md3e.Text(c, msg, tokens.BodySmall)
							}, md3e.DropZoneOptions[workspaceDragTask]{
								Label: "Task queue drop zone",
								OnDrop: func(v workspaceDragTask) {
									p.droppedTasks = append(p.droppedTasks, v.Title)
									p.lastStatus = "Dropped task: " + v.Title
								},
							}).FillWidth().Height(76)
						})

						md3e.FileDropZone(c.Key("ws-file-drop"), func(active bool) {
							msg := "Drop OS files (.md, .png)"
							if active {
								msg = "Release files to import"
							} else if len(p.droppedFiles) > 0 {
								msg = fmt.Sprintf("%d file(s) ready", len(p.droppedFiles))
							}
							ui.Column(c).Gap(6).Children(func() {
								md3e.Text(c, msg, tokens.BodySmall)
								ui.Box(c).Size(120, 6).Draw(func(paint *ui.Painter, r ui.Rect) {
									md3e.PaintDropInsertionLine(paint, r, th, false)
								})
							})
						}, md3e.FileDropZoneOptions{
							Label:      "External file drop target",
							Extensions: []string{".md", ".png"},
							OnDropFiles: func(paths []string) {
								p.droppedFiles = append([]string(nil), paths...)
								p.lastStatus = fmt.Sprintf("Imported %d files", len(paths))
							},
						}).Grow(1).MinWidth(220).Height(118)
					})
				}, func() {
					ui.Column(c).Gap(8).Children(func() {
						md3e.Text(c, "SideSheet Inspector", tokens.TitleSmall, true)
						md3e.Text(c, "Prompt value: "+p.promptText, tokens.BodySmall).TextColor(cs.OnSurfaceVariant)
						md3e.ColorPicker(c.Key("ws-inline-cp"), &p.seedColor, md3e.ColorPickerOptions{
							Label: "SideSheet ColorPicker",
						})
					})
				}, md3e.SideSheetOptions{
					Label:      "Workspace details sheet",
					Width:      &p.sideWidth,
					ContentMin: 260,
					MinWidth:   180,
					MaxWidth:   280,
				}).FillWidth()

				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Children(func() {
					statusLine(c, "Workspace state: ", p.lastStatus)
					if md3e.Button(c.Key("ws-reset"), "Workspace reset", md3e.ButtonOptions{
						Variant:     md3e.ButtonTonal,
						Size:        tokens.SizeS,
						LeadingIcon: symbols.Refresh.Draw,
						Shape:       md3e.ButtonShapeSquare,
					}).Clicked() {
						p.droppedTasks = nil
						p.droppedFiles = nil
						p.searchQuery = ""
						p.lastStatus = "Workspace reset"
					}
				})

				md3e.IconBadge(c, symbols.Palette.Draw, md3e.IconBadgeOptions{
					Size:  tokens.SizeXS,
					Shape: shape.Cookie6Sided(),
					Label: "Workspace seal",
				})
			})
		})

	md3e.CommandPalette(c.Key("ws-palette"), &p.paletteOpen, []md3e.Command{
		{ID: "ws.toast", Label: "Post status toast", Group: "Workspace", Run: func() {
			md3e.PostSnackbar(c, md3e.SnackbarOptions{Message: "Executed from CommandPalette"})
		}},
		{ID: "ws.find", Label: "Open FindBar", Group: "Edit", Shortcut: md3e.KeyChord{Mods: ui.Cmd, Key: ui.KeyF}, Run: func() {
			p.findOpen = true
		}},
	}, md3e.PaletteOptions{Label: "Workspace command palette", Recent: &p.recentCmds})

	md3e.ConfirmDialog(c.Key("ws-confirm"), &p.confirmOpen, md3e.ConfirmDialogOptions{
		Headline:       "Confirm workspace reset",
		SupportingText: "This dialog uses DefaultSpatial enter and 160ms Curve I monotonic exit.",
		ConfirmLabel:   "Proceed",
		CancelLabel:    "Cancel",
		OnConfirm:      func() { p.lastStatus = "Confirmed workspace action" },
	})

	md3e.PromptDialog(c.Key("ws-prompt"), &p.promptOpen, &p.promptText, md3e.PromptDialogOptions{
		Headline: "Update release label",
		Label:    "Release name",
		OnConfirm: func(v string) {
			p.lastStatus = "Label: " + v
		},
	})
}
