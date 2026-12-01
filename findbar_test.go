package md3e

import (
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFindBarLifecycleMultiDocRegexAndAsyncRevision(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	type docModel struct {
		id            string
		body          string
		open          bool
		query         string
		caseSensitive bool
		regex         bool
		current       int
		matches       int
		latestRev     int
		appliedRev    int
		replace       string
	}

	countMatches := func(text, query string, caseSens, useRegex bool) int {
		if query == "" {
			return 0
		}
		if useRegex {
			pat := query
			if !caseSens {
				pat = "(?i)" + pat
			}
			re, err := regexp.Compile(pat)
			if err != nil {
				return 0
			}
			return len(re.FindAllStringIndex(text, -1))
		}
		h, n := text, query
		if !caseSens {
			h, n = strings.ToLower(h), strings.ToLower(n)
		}
		return strings.Count(h, n)
	}

	docs := []*docModel{
		{id: "doc-1", body: "Alpha beta alpha ALPHA", matches: 0},
		{id: "doc-2", body: "Second file beta BETA", matches: 0},
	}
	activeDoc := 0

	// Simulated asynchronous searcher keyed by (docID, query, rev): stale
	// responses are dropped and never mutate *current or match count.
	deliverAsyncResult := func(docID, query string, rev, foundMatches int) {
		for _, d := range docs {
			if d.id != docID {
				continue
			}
			if rev != d.latestRev || query != d.query {
				return // Stale response cleanly ignored!
			}
			d.matches = foundMatches
			d.appliedRev = rev
			if d.matches == 0 {
				d.current = 0
			} else if d.current >= d.matches {
				d.current = d.matches - 1
			}
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			d := docs[activeDoc]
			win := ui.Column(c).Fill().Padding(16).Gap(10)
			if win.Shortcut(ui.Cmd, ui.KeyF) {
				d.open = true
			}
			win.Children(func() {
				// Active-document-exclusive FindBar mount (other tab mounts nothing).
				fb := FindBar(c.Key(d.id), &d.open, &d.query, d.matches, &d.current, FindOptions{
					CaseSensitive: &d.caseSensitive,
					Regex:         &d.regex,
				})
				_ = fb

				TextArea(c.Key("editor-"+d.id), &d.body, TextFieldOptions{
					Label:  "Editor " + d.id,
					Height: 160,
				})
			})
		}).Fill()
	}, 720, 400)

	// Focus doc-1 editor, press Cmd/Ctrl+F -> opens FindBar and auto-focuses Find field.
	if r, ok := tt.Find("Alpha beta alpha ALPHA"); ok {
		tt.ClickAt(center(r))
	} else {
		edInfo := buttonInfo(t, tt, ui.RoleTextField, "Editor doc-1")
		tt.ClickAt(center(edInfo.Bounds))
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if !docs[0].open || docs[1].open {
		t.Fatalf("Cmd+F did not exclusively open doc-1 FindBar: open=%v/%v", docs[0].open, docs[1].open)
	}

	// Type "alpha" into auto-focused Find field (not the editor body!).
	tt.Type("alpha")
	tt.Frame()
	if docs[0].body != "Alpha beta alpha ALPHA" {
		t.Fatalf("typing after Cmd+F modified editor instead of Find input: %q", docs[0].body)
	}
	if docs[0].query != "alpha" {
		t.Fatalf("Find input did not auto-focus on open: query=%q", docs[0].query)
	}

	// Simulate revision 1 async completion for "alpha" (3 case-insensitive hits).
	docs[0].latestRev = 1
	deliverAsyncResult("doc-1", "alpha", 1, countMatches(docs[0].body, "alpha", docs[0].caseSensitive, docs[0].regex))
	tt.Frame()
	if !tt.HasText("1 of 3") {
		t.Fatalf("expected \"1 of 3\" after async rev 1 delivery")
	}

	// Navigate next/prev wrap-around with Enter and Shift+Enter.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if docs[0].current != 1 || !tt.HasText("2 of 3") {
		t.Fatalf("Enter did not advance to match 2 of 3: current=%d", docs[0].current)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if docs[0].current != 0 || !tt.HasText("1 of 3") {
		t.Fatalf("Shift+Enter did not move back to 1 of 3: current=%d", docs[0].current)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if docs[0].current != 2 || !tt.HasText("3 of 3") {
		t.Fatalf("Shift+Enter did not wrap to 3 of 3: current=%d", docs[0].current)
	}

	// Simulate stale async completion arriving for outdated rev 0 or wrong doc/query -> ignored!
	docs[0].latestRev = 2
	docs[0].current = 2
	deliverAsyncResult("doc-1", "alpha", 1, 99) // stale rev 1
	deliverAsyncResult("doc-1", "other", 2, 77) // wrong query
	deliverAsyncResult("doc-2", "alpha", 2, 88) // wrong doc
	if docs[0].matches != 3 || docs[0].current != 2 {
		t.Fatalf("stale async completion mutated state: matches=%d current=%d", docs[0].matches, docs[0].current)
	}

	// Toggle CaseSensitive ("Aa"): Match case changes count from 3 ("alpha") to 1 ("alpha").
	tt.Click("Match case")
	docs[0].latestRev = 3
	deliverAsyncResult("doc-1", docs[0].query, 3, countMatches(docs[0].body, docs[0].query, docs[0].caseSensitive, docs[0].regex))
	tt.Frame()
	if !docs[0].caseSensitive || !tt.HasText("1 of 1") {
		t.Fatalf("Match case toggle failed: caseSens=%v matches=%d", docs[0].caseSensitive, docs[0].matches)
	}

	// Press Escape while FindBar is open in active doc-1 -> closes FindBar and returns focus immediately to Editor doc-1!
	tt.Key(0, ui.KeyEscape)
	if docs[0].open {
		t.Fatal("Escape did not close doc-1 FindBar")
	}
	ed1 := buttonInfo(t, tt, ui.RoleTextField, "Editor doc-1")
	if !ed1.Focused {
		t.Fatal("closing FindBar via Escape did not return focus to Editor doc-1")
	}

	// Reopen via Cmd+F, verify select-all replacement & Cmd+G/F3 navigation & Done button restoring editor focus.
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Type("beta") // overwrites auto-selected "alpha"!
	tt.Frame()
	if docs[0].query != "beta" {
		t.Fatalf("reopened FindBar did not select-all previous query before typing: query=%q, want \"beta\"", docs[0].query)
	}
	docs[0].matches = 2
	docs[0].current = 0
	tt.Frame()
	tt.Key(0, ui.KeyF3)
	tt.Frame()
	if docs[0].current != 1 {
		t.Fatalf("F3 did not step to next match: current=%d", docs[0].current)
	}
	tt.Click("Done")
	if docs[0].open {
		t.Fatal("Done button did not close FindBar")
	}
	ed1 = buttonInfo(t, tt, ui.RoleTextField, "Editor doc-1")
	if !ed1.Focused {
		t.Fatal("closing FindBar via Done did not return focus to Editor doc-1")
	}

	// Switch to doc-2 and focus its editor -> doc-2 has its own closed FindBar; Cmd+F opens doc-2 cleanly with empty query.
	activeDoc = 1
	tt.Frame()
	if tt.HasText("1 of 1") || tt.HasText("1 of 2") {
		t.Fatal("doc-1 FindBar leaked into doc-2")
	}
	ed2 := buttonInfo(t, tt, ui.RoleTextField, "Editor doc-2")
	tt.ClickAt(center(ed2.Bounds))
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if !docs[1].open || docs[1].query != "" || docs[0].open {
		t.Fatalf("doc-2 FindBar state polluted: doc0=%+v doc1=%+v", docs[0], docs[1])
	}

	// Enable Regex mode in doc-2 and enter invalid regex "[unclosed" -> matches forced to 0, current=0, RoleAlert emitted.
	tt.Click("Regular expression")
	docs[1].query = "[unclosed"
	docs[1].matches = 5
	docs[1].current = 2
	tt.Frame()
	if docs[1].current != 0 {
		t.Fatalf("invalid regex did not clamp current=0: got %d", docs[1].current)
	}
	foundAlert := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleAlert {
			foundAlert = true
			break
		}
	}
	if !foundAlert {
		t.Fatal("invalid regex did not expose RoleAlert accessibility message")
	}
	if !tt.HasText("No matches") {
		t.Fatal("invalid regex did not force effective matches to 0 (\"No matches\")")
	}
	tt.Key(0, ui.KeyEscape)
	if docs[1].open {
		t.Fatal("Escape did not close doc-2 FindBar")
	}
	ed2 = buttonInfo(t, tt, ui.RoleTextField, "Editor doc-2")
	if !ed2.Focused {
		t.Fatal("closing doc-2 FindBar via Escape did not return focus to Editor doc-2")
	}
}

func TestFindBarReplaceAllSingleUndoAndKeyboard(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})

	doc := "foo one foo two foo three"
	var undoStack []string
	var redoStack []string
	pushDoc := func(next string) {
		undoStack = append(undoStack, doc)
		redoStack = redoStack[:0]
		doc = next
	}
	undo := func() {
		if len(undoStack) == 0 {
			return
		}
		redoStack = append(redoStack, doc)
		doc = undoStack[len(undoStack)-1]
		undoStack = undoStack[:len(undoStack)-1]
	}

	open := true
	query := "foo"
	replacement := "bar"
	regex := false
	current := 0

	computeHits := func() [][2]int {
		if query == "" {
			return nil
		}
		if regex {
			re, err := regexp.Compile(query)
			if err != nil {
				return nil
			}
			var out [][2]int
			for _, m := range re.FindAllStringIndex(doc, -1) {
				out = append(out, [2]int{m[0], m[1]})
			}
			return out
		}
		var out [][2]int
		off := 0
		for {
			idx := strings.Index(doc[off:], query)
			if idx < 0 {
				break
			}
			out = append(out, [2]int{off + idx, off + idx + len(query)})
			off += idx + max(1, len(query))
		}
		return out
	}

	applyReplace := func(all bool) {
		hits := computeHits()
		if len(hits) == 0 {
			return
		}
		if all {
			// Single atomic undo transaction replacing all matches in one snapshot.
			var b strings.Builder
			prev := 0
			for _, h := range hits {
				b.WriteString(doc[prev:h[0]])
				b.WriteString(replacement)
				prev = h[1]
			}
			b.WriteString(doc[prev:])
			pushDoc(b.String())
			current = 0
			return
		}
		idx := max(0, min(current, len(hits)-1))
		h := hits[idx]
		pushDoc(doc[:h[0]] + replacement + doc[h[1]:])
		rem := len(computeHits())
		if rem > 0 {
			current = idx % rem
		} else {
			current = 0
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
				hits := computeHits()
				FindBar(c.Key("fb"), &open, &query, len(hits), &current, FindOptions{
					Regex:       &regex,
					Replacement: &replacement,
					OnReplace:   applyReplace,
				})
				TextArea(c.Key("doc"), &doc, TextFieldOptions{Label: "Body", Height: 120})
			})
		}).Fill()
	}, 720, 320)

	// Invalid regex disables Replace & Replace All buttons.
	regex = true
	query = "(bad"
	tt.Frame()
	if repInfo := buttonInfo(t, tt, ui.RoleButton, "Replace"); !repInfo.Disabled {
		t.Fatal("Replace should be disabled on invalid regex")
	}
	if repAllInfo := buttonInfo(t, tt, ui.RoleButton, "Replace All"); !repAllInfo.Disabled {
		t.Fatal("Replace All should be disabled on invalid regex")
	}

	// Valid query "foo" (3 hits): Enter in Replace box replaces single match, then Replace All replaces remaining in 1 undo step.
	regex = false
	query = "foo"
	tt.Frame()
	repField := buttonInfo(t, tt, ui.RoleTextField, "Replace")
	tt.ClickAt(center(repField.Bounds))
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if doc != "bar one foo two foo three" || len(undoStack) != 1 {
		t.Fatalf("Enter in Replace box got doc=%q undoDepth=%d", doc, len(undoStack))
	}

	// Reset and verify Replace All replaces all 3 occurrences in ONE undo transaction.
	undo()
	if doc != "foo one foo two foo three" {
		t.Fatalf("undo failed: %q", doc)
	}
	tt.Frame()
	tt.Click("Replace All")
	tt.Frame()
	if doc != "bar one bar two bar three" {
		t.Fatalf("Replace All result = %q, want all 3 replaced", doc)
	}
	if len(undoStack) != 1 {
		t.Fatalf("Replace All pushed %d undo entries, want strictly 1 atomic undo transaction", len(undoStack))
	}
	undo()
	if doc != "foo one foo two foo three" {
		t.Fatalf("single Undo after Replace All did not restore original document: %q", doc)
	}

	// Also verify Cmd/Ctrl+Enter inside Replace box triggers Replace All as one atomic transaction.
	tt.Frame()
	repField = buttonInfo(t, tt, ui.RoleTextField, "Replace")
	tt.ClickAt(center(repField.Bounds))
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if doc != "bar one bar two bar three" || len(undoStack) != 1 {
		t.Fatalf("Cmd+Enter in Replace box got doc=%q undoDepth=%d", doc, len(undoStack))
	}
	undo()
	if doc != "foo one foo two foo three" {
		t.Fatalf("single Undo after Cmd+Enter Replace All failed: %q", doc)
	}
}
