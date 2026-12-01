package md3e

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestEditableTextStandaloneCommitCancelAndDisabled(t *testing.T) {
	title := "report.md"
	changes := 0
	lastVal := ""
	disabled := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Gap(8).Children(func() {
			EditableText(c.Key("title"), &title, EditableTextOptions{
				Role:       tokens.TitleMedium,
				Emphasized: true,
				Label:      "File name",
				Disabled:   disabled,
				OnChanged: func(v string) {
					changes++
					lastVal = v
				},
			})
			Button(c.Key("other"), "Other")
		})
	}, 360, 180)
	tt.Frame()

	// Double-click enters edit mode with pre-extension text ("report") selected.
	r, ok := tt.Find("report.md")
	if !ok {
		t.Fatal("initial EditableText not rendered")
	}
	tt.ClickAt(r.X+4, r.Y+4)
	tt.ClickAt(r.X+4, r.Y+4)
	tt.Type("summary")
	tt.Key(0, ui.KeyEnter)
	if title != "summary.md" || changes != 1 || lastVal != "summary.md" {
		t.Fatalf("after Enter rename: title=%q changes=%d lastVal=%q", title, changes, lastVal)
	}

	// Escape reverts uncommitted draft without changing *value or firing OnChanged.
	tt.Key(0, ui.KeyEnter)
	tt.Type("discarded")
	tt.Key(0, ui.KeyEscape)
	if title != "summary.md" || changes != 1 {
		t.Fatalf("after Escape: title=%q changes=%d", title, changes)
	}

	// Disabled blocks double-click and Enter editing completely.
	disabled = true
	tt.Frame()
	r, _ = tt.Find("summary.md")
	tt.ClickAt(r.X+4, r.Y+4)
	tt.ClickAt(r.X+4, r.Y+4)
	tt.Type("blocked")
	tt.Key(0, ui.KeyEnter)
	if title != "summary.md" || changes != 1 {
		t.Fatalf("disabled EditableText mutated title to %q", title)
	}
	if tt.FramePending() {
		t.Fatal("settled EditableText left pending frames")
	}
}

func TestEditableTextInsideDataTableF2AndBlurCommit(t *testing.T) {
	names := []string{"alpha.txt", "beta.json"}
	selected := -1
	renames := 0
	cols := []DataTableColumn{
		{Title: "Name", Width: 200},
		{Title: "Kind", Width: 100},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		DataTable(c.Key("tbl"), cols, len(names), func(row, col int) {
			if col == 0 {
				EditableText(c.Key(row), &names[row], EditableTextOptions{
					Mono:      true,
					OnChanged: func(string) { renames++ },
				})
				return
			}
			DataTableCellText(c, "File")
		}, DataTableOptions{
			Selected: &selected,
			Label:    "Files table",
		}).Fill()
	}, 360, 200)
	tt.Frame()

	tt.Click("beta.json")
	tt.Key(0, ui.KeyF2)
	tt.Type("config")
	tt.Click("alpha.txt")
	tt.Advance(600 * time.Millisecond)

	if names[1] != "config.json" || renames != 1 || selected != 0 {
		t.Fatalf("table rename result: names=%v renames=%d selected=%d", names, renames, selected)
	}
}
