package md3e

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/tokens"
)

func TestM21VisualBoardsRenderAndExport(t *testing.T) {
	outDir := os.Getenv("MD3E_EXPORT_BOARD_DIR")
	if outDir == "" {
		t.Skip("MD3E_EXPORT_BOARD_DIR not set; set it to export headless M21 visual boards")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	variants := []struct {
		name string
		opts ThemeOptions
	}{
		{name: "light", opts: ThemeOptions{ReduceMotion: true}},
		{name: "dark", opts: ThemeOptions{Dark: true, ReduceMotion: true}},
		{name: "hc", opts: ThemeOptions{Contrast: tokens.ContrastHigh, ReduceMotion: true}},
	}

	for _, v := range variants {
		th := ThemeFromSeed(DefaultSeedColor, v.opts)
		bg := th.Colors.Background
		if bg.A == 0 {
			bg = ui.RGB(255, 255, 255)
		}

		// Board 1: Inline Showcase (Standard SideSheet + FindBar with Replacement & Regex Error + Kbd + ToastStack 3-stack).
		{
			ssOpen := true
			ssW := float32(280)
			fbOpen := true
			query := "[unclosed"
			caseSens := true
			regex := true
			cur := 0
			repl := "v2"
			toastsEnqueued := false
			tt := ui.NewTester(func(c *ui.Context) {
				if !toastsEnqueued {
					toastsEnqueued = true
					c.AddToast(ui.Toast{ID: "t1", Title: "Build succeeded", Description: "42 packages verified", Type: "success", Timeout: -1})
					c.AddToast(ui.Toast{ID: "t2", Title: "Rate limit warning", Type: "warning", Action: "Retry", Timeout: -1})
					PostSnackbar(c, SnackbarOptions{Message: "Upload failed", ActionLabel: "Inspect", ShowClose: true, DoubleLine: true})
				}
				ThemeScope(c, th, func() {
					ui.Column(c).Fill().Background(bg).Children(func() {
						SideSheet(c.Key("board-ss"), &ssOpen, func() {
							ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
								ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
									Text(c, "M21 Workspace", tokens.TitleLarge)
									Kbd(c, KeyChord{Mods: ui.Cmd, Key: ui.KeyK})
									Kbd(c, KeyChord{Mods: ui.Ctrl | ui.Shift, Key: ui.KeyF})
								})
								FindBar(c.Key("board-fb"), &fbOpen, &query, 0, &cur, FindOptions{
									CaseSensitive: &caseSens,
									Regex:         &regex,
									Replacement:   &repl,
									OnReplace:     func(bool) {},
								})
								Text(c, "Document body and concurrent notification viewport.", tokens.BodyMedium)
							})
						}, func() {
							Text(c, "Inspector", tokens.TitleMedium)
							Text(c, "Standard SideSheet docked at trailing edge with 4 DIP handle.", tokens.BodySmall)
							Button(c.Key("ss-act"), "Apply Changes", ButtonOptions{Variant: ButtonTonal})
						}, SideSheetOptions{
							Mode:       SideSheetStandard,
							Label:      "Inspector",
							Width:      &ssW,
							ContentMin: 420,
							MinWidth:   240,
							MaxWidth:   360,
						})
					})
					ToastStack(c.Key("board-toasts"))
				}).Fill()
			}, 960, 620)
			tt.Advance(250 * time.Millisecond)

			var buf bytes.Buffer
			if err := png.Encode(&buf, tt.Image()); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(outDir, "m21_workspace_"+v.name+".png"), buf.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		// Board 2: CommandPalette modal + rune-level CJK/ASCII highlights + shortcuts.
		{
			palOpen := true
			recent := []string{"cmd-open"}
			cmds := []Command{
				{ID: "cmd-open", Label: "打开文件 Open File", Group: "File", Shortcut: KeyChord{Mods: ui.Cmd, Key: ui.KeyO}},
				{ID: "cmd-palette", Label: "Command Palette Settings", Group: "View", Shortcut: KeyChord{Mods: ui.Cmd, Key: ui.KeyK}},
				{ID: "cmd-sync", Label: "Sync Remote Workspace", Group: "Git", Children: []Command{{ID: "push", Label: "Push"}}},
				{ID: "cmd-locked", Label: "Locked Migration", Group: "Admin", Disabled: true},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					ui.Column(c).Fill().Padding(24).Background(bg).Children(func() {
						Text(c, "Background Editor", tokens.TitleMedium)
						CommandPalette(c.Key("board-pal"), &palOpen, cmds, PaletteOptions{
							Recent: &recent,
						})
					})
				}).Fill()
			}, 760, 520)
			tt.Type("open")
			tt.Advance(250 * time.Millisecond)

			var buf bytes.Buffer
			if err := png.Encode(&buf, tt.Image()); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(outDir, "m21_palette_"+v.name+".png"), buf.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		// Board 3: PromptDialog modal with inline validation error + Popover behind/contrast check.
		{
			dlgOpen := true
			nameVal := "reserved"
			tt := ui.NewTester(func(c *ui.Context) {
				ThemeScope(c, th, func() {
					ui.Column(c).Fill().Padding(24).Background(bg).Children(func() {
						Button(c.Key("bg"), "Launch")
						PromptDialog(c.Key("board-prompt"), &dlgOpen, &nameVal, PromptDialogOptions{
							Headline:       "Rename Environment",
							SupportingText: "Choose a unique workspace identifier.",
							FieldLabel:     "Environment Name",
							ConfirmLabel:   "Rename",
							Validate: func(d string) string {
								if d == "reserved" {
									return "Name \"reserved\" is already in use"
								}
								return ""
							},
						})
					})
				}).Fill()
			}, 640, 440)
			tt.Advance(200 * time.Millisecond)
			tt.Click("Rename")
			tt.Advance(200 * time.Millisecond)

			var buf bytes.Buffer
			if err := png.Encode(&buf, tt.Image()); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(outDir, "m21_prompt_"+v.name+".png"), buf.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
