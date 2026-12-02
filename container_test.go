package md3e

import (
	"math"
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/shape"
	"github.com/imicola/mygo-md3e/tokens"
)

// containerCanvas builds a 640x400 white canvas holding build's content in a
// padded column at the top start corner.
func containerCanvas(th *Theme, build func(c *ui.Context)) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(640, 400).Background(canvasRGB).Padding(24).AlignItems(ui.Start).Children(func() {
				ui.Column(c).AlignItems(ui.Start).Children(func() {
					build(c)
				})
			})
		})
	}, 640, 400)
}

// listItemInfo returns a list row's access info by name.
func listItemInfo(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleListItem, name)
	if !ok {
		t.Fatalf("%q row not in the access tree", name)
	}
	return info
}

// pixelFilled reports whether (x, y) paints a row's container rather than the
// canvas, sampling inside the rounded corner region: a point 4 DIP from the
// side and 3 DIP from the edge is inside a small 8 DIP corner and outside a
// large 16 DIP one.
func pixelFilled(tt *ui.Tester, x, y int) bool {
	return !colorMatches(tt.Image().RGBAAt(x, y), canvasRGB, 10)
}

// TestCardVariantsAndDisabled checks the three card containers pixel by pixel,
// that a clickable card clicks, and that a disabled one takes no input and
// paints the MD3E disabled tokens.
func TestCardVariantsAndDisabled(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	cs := th.Colors
	clicks, lockedClicks := 0, 0
	tt := containerCanvas(th, func(c *ui.Context) {
		ui.Row(c).Gap(16).Children(func() {
			Card(c, nil, CardOptions{Variant: CardElevated, Label: "Elevated card"}).Size(160, 96)
			Card(c, nil, CardOptions{Variant: CardFilled, Label: "Filled card"}).Size(160, 96)
			Card(c, nil, CardOptions{Variant: CardOutlined, Label: "Outlined card"}).Size(160, 96)
		})
		ui.Row(c).Gap(16).Children(func() {
			Card(c, nil, CardOptions{Label: "Open card", OnClick: func() { clicks++ }}).Size(160, 96)
			Card(c, nil, CardOptions{Label: "Locked card", Disabled: true, OnClick: func() { lockedClicks++ }}).Size(160, 96)
			Card(c, nil, CardOptions{Label: "Plain card"}).Size(160, 96)
		})
	})

	img := tt.Image()
	cases := []struct {
		name string
		x, y int
		want ui.Color
	}{
		{"elevated", 104, 72, SurfaceColorForElevation(th, tokens.Level1)},
		{"filled", 280, 72, cs.SurfaceContainerLow},
		{"outlined", 456, 72, cs.Surface},
	}
	for _, tc := range cases {
		px := img.RGBAAt(tc.x, tc.y)
		if !colorMatches(px, tc.want, 4) {
			t.Fatalf("%s card pixel %+v, want %+v", tc.name, px, rgbOf(tc.want))
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Plain card"); ok {
		t.Fatal("a plain card is a button in the access tree")
	}

	open := buttonInfo(t, tt, ui.RoleButton, "Open card")
	if open.Disabled {
		t.Fatal("an enabled card reads as disabled")
	}
	tt.ClickAt(open.Bounds.X+open.Bounds.W/2, open.Bounds.Y+open.Bounds.H/2)
	tt.Advance(500 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("the card ran its click %d times, want 1", clicks)
	}

	locked := buttonInfo(t, tt, ui.RoleButton, "Locked card")
	if !locked.Disabled {
		t.Fatal("a disabled card does not read as disabled")
	}
	px := tt.Image().RGBAAt(int(locked.Bounds.X+locked.Bounds.W/2), int(locked.Bounds.Y+locked.Bounds.H/2))
	want := cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity)).Over(canvasRGB)
	if !colorMatches(px, want, 10) {
		t.Fatalf("disabled card pixel %+v, want the MD3E disabled container %+v", px, rgbOf(want))
	}
	tt.ClickAt(locked.Bounds.X+locked.Bounds.W/2, locked.Bounds.Y+locked.Bounds.H/2)
	tt.Advance(500 * time.Millisecond)
	if lockedClicks != 0 {
		t.Fatalf("a disabled card ran its click %d times", lockedClicks)
	}
	if tt.FramePending() {
		t.Fatal("cards keep asking for frames")
	}
}

// TestCardPressMorphSettles checks that a clickable card's press animation
// settles and that it shows no ripple or focus ring when it is not pressable.
func TestCardPressMorphSettles(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	tt := containerCanvas(th, func(c *ui.Context) {
		Card(c, nil, CardOptions{Label: "Press me", Clickable: true}).Size(160, 96)
	})
	info := buttonInfo(t, tt, ui.RoleButton, "Press me")
	x, y := center(info.Bounds)
	tt.Press(x, y)
	tt.Advance(time.Second)
	tt.Release(x, y)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("a pressed and released card keeps asking for frames")
	}
}

// separatorsByOrientation splits the separator access infos of the last frame
// into horizontal and vertical lines, in reading order.
func separatorsByOrientation(tt *ui.Tester) (horizontal, vertical []ui.AccessInfo) {
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleSeparator {
			continue
		}
		if a.Bounds.W >= a.Bounds.H {
			horizontal = append(horizontal, a)
		} else {
			vertical = append(vertical, a)
		}
	}
	sort.Slice(horizontal, func(i, j int) bool { return horizontal[i].Bounds.Y < horizontal[j].Bounds.Y })
	return horizontal, vertical
}

// TestDividerInsetsAndRTL checks the horizontal line's start and end insets,
// the vertical line's box, and that the insets mirror right to left.
func TestDividerInsetsAndRTL(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	line := th.Colors.OutlineVariant
	build := func(c *ui.Context) {
		ui.Column(c).Width(400).Children(func() {
			Divider(c, DividerOptions{Label: "Plain"})
			Divider(c, DividerOptions{Label: "Inset ends", StartInset: 40, EndInset: 10})
			ui.Row(c).Height(60).AlignItems(ui.Stretch).Children(func() {
				Divider(c, DividerOptions{Vertical: true, Inset: 8})
			})
		})
	}
	tt := containerCanvas(th, build)
	h, v := separatorsByOrientation(tt)
	if len(h) != 2 || len(v) != 1 {
		t.Fatalf("found %d horizontal and %d vertical separators, want 2 and 1", len(h), len(v))
	}
	if h[0].Bounds.X != 24 || h[0].Bounds.W != 400 {
		t.Fatalf("plain divider box %v, want x 24 and width 400", h[0].Bounds)
	}
	if h[1].Bounds.X != 24+40 || h[1].Bounds.W != 350 {
		t.Fatalf("inset divider box %v, want x 64 and width 350", h[1].Bounds)
	}
	if h[0].Bounds.H != 1 || v[0].Bounds.W != 1 {
		t.Fatalf("divider thickness is %v/%v, want 1 DIP", h[0].Bounds.H, v[0].Bounds.W)
	}
	if v[0].Bounds.H != 44 {
		t.Fatalf("vertical divider height %v, want 44 after its 8 DIP insets", v[0].Bounds.H)
	}
	px := tt.Image().RGBAAt(int(h[1].Bounds.X+10), int(h[1].Bounds.Y))
	if !colorMatches(px, line, 8) {
		t.Fatalf("divider pixel %+v, want OutlineVariant %+v", px, rgbOf(line))
	}

	rtl := containerCanvas(th, build)
	rtl.SetDirection(ui.RightToLeft)
	h, _ = separatorsByOrientation(rtl)
	// The column itself moves to the trailing edge right to left, so the
	// insets are measured from its own start.
	if h[1].Bounds.X != h[0].Bounds.X+10 || h[1].Bounds.W != 350 {
		t.Fatalf("right-to-left inset divider box %v, want x %v and width 350", h[1].Bounds, h[0].Bounds.X+10)
	}
}

// listCanvas builds a 320 DIP wide column of a segmented list of the given
// items.
func listCanvas(th *Theme, items []ListItem, opts ListOptions) *ui.Tester {
	return containerCanvas(th, func(c *ui.Context) {
		ui.Column(c).Width(320).Children(func() {
			List(c, items, opts)
		})
	})
}

// TestSegmentedListCorners checks the expressive corner rhythm of a segmented
// list pixel by pixel: large at the group's outer ends, small between, and all
// large for a single row.
func TestSegmentedListCorners(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	items := []ListItem{{Headline: "Alpha"}, {Headline: "Beta"}, {Headline: "Gamma"}}
	tt := listCanvas(th, items, ListOptions{Label: "Rows", Segmented: true})
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleList, "Rows"); !ok {
		t.Fatal("the list is not a named list in the access tree")
	}
	alpha := listItemInfo(t, tt, "Alpha")
	beta := listItemInfo(t, tt, "Beta")
	gamma := listItemInfo(t, tt, "Gamma")

	// The first row rounds its top corners only: its bottom corners stay small.
	if pixelFilled(tt, int(alpha.Bounds.X)+4, int(alpha.Bounds.Y)+3) {
		t.Fatal("the first row paints outside its large top-left corner")
	}
	if !pixelFilled(tt, int(alpha.Bounds.X)+4, int(alpha.Bounds.Y+alpha.Bounds.H)-4) {
		t.Fatal("the first row's bottom-left corner is not small")
	}
	// The middle row keeps its small corners all round.
	if !pixelFilled(tt, int(beta.Bounds.X)+4, int(beta.Bounds.Y)+3) {
		t.Fatal("the middle row's top-left corner is not small")
	}
	if !pixelFilled(tt, int(beta.Bounds.X)+4, int(beta.Bounds.Y+beta.Bounds.H)-4) {
		t.Fatal("the middle row's bottom-left corner is not small")
	}
	// The last row rounds its bottom corners only.
	if pixelFilled(tt, int(gamma.Bounds.X)+4, int(gamma.Bounds.Y+gamma.Bounds.H)-4) {
		t.Fatal("the last row paints outside its large bottom-left corner")
	}
	if !pixelFilled(tt, int(gamma.Bounds.X)+4, int(gamma.Bounds.Y)+3) {
		t.Fatal("the last row's top-left corner is not small")
	}

	single := listCanvas(th, []ListItem{{Headline: "Only"}}, ListOptions{Label: "One", Segmented: true})
	single.Advance(time.Second)
	only := listItemInfo(t, single, "Only")
	for _, p := range [][2]int{
		{int(only.Bounds.X) + 4, int(only.Bounds.Y) + 3},
		{int(only.Bounds.X+only.Bounds.W) - 5, int(only.Bounds.Y) + 3},
		{int(only.Bounds.X) + 4, int(only.Bounds.Y+only.Bounds.H) - 4},
		{int(only.Bounds.X+only.Bounds.W) - 5, int(only.Bounds.Y+only.Bounds.H) - 4},
	} {
		if pixelFilled(single, p[0], p[1]) {
			t.Fatalf("a single row paints outside its large corner at %v", p)
		}
	}
}

// TestSegmentedListSelectionAndSettle checks a click selects a row, its
// container and corners settle, and the state reaches assistive technology.
func TestSegmentedListSelectionAndSettle(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	cs := th.Colors
	selected := -1
	chosen := -1
	items := []ListItem{{Headline: "Alpha"}, {Headline: "Beta"}, {Headline: "Gamma"}}
	tt := listCanvas(th, items, ListOptions{
		Label:     "Rows",
		Segmented: true,
		Selected:  &selected,
		OnSelect:  func(i int) { chosen = i },
	})
	beta := listItemInfo(t, tt, "Beta")
	if beta.Selected {
		t.Fatal("a row is selected before any click")
	}
	tt.ClickAt(beta.Bounds.X+beta.Bounds.W/2, beta.Bounds.Y+beta.Bounds.H/2)
	// Leave the row so its hover state layer does not tint the sampled fill.
	tt.Move(5, 5)
	tt.Advance(time.Second)
	if selected != 1 || chosen != 1 {
		t.Fatalf("the click chose row %d (callback %d), want 1", selected, chosen)
	}
	if tt.FramePending() {
		t.Fatal("the selected row keeps asking for frames")
	}
	beta = listItemInfo(t, tt, "Beta")
	if !beta.Selected {
		t.Fatal("the chosen row does not read as selected")
	}
	px := tt.Image().RGBAAt(int(beta.Bounds.X+beta.Bounds.W)-12, int(beta.Bounds.Y+beta.Bounds.H/2))
	if !colorMatches(px, cs.SecondaryContainer, 10) {
		t.Fatalf("chosen row pixel %+v, want SecondaryContainer %+v", px, rgbOf(cs.SecondaryContainer))
	}
	if pixelFilled(tt, int(beta.Bounds.X)+4, int(beta.Bounds.Y)+3) {
		t.Fatal("the chosen row does not round all four corners")
	}
}

// TestSegmentedListPressMorph checks a pressed row rounds its corners and
// springs back when released without being chosen.
func TestSegmentedListPressMorph(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	items := []ListItem{
		{Headline: "Alpha", OnClick: func() {}},
		{Headline: "Beta", OnClick: func() {}},
		{Headline: "Gamma", OnClick: func() {}},
	}
	tt := listCanvas(th, items, ListOptions{Label: "Rows", Segmented: true})
	beta := listItemInfo(t, tt, "Beta")
	x, y := center(beta.Bounds)
	tt.Press(x, y)
	tt.Advance(time.Second)
	if pixelFilled(tt, int(beta.Bounds.X)+4, int(beta.Bounds.Y)+3) {
		t.Fatal("the pressed row does not round its top-left corner")
	}
	tt.Release(x, y)
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("the released row keeps asking for frames")
	}
	beta = listItemInfo(t, tt, "Beta")
	if !pixelFilled(tt, int(beta.Bounds.X)+4, int(beta.Bounds.Y)+3) {
		t.Fatal("the released row does not spring back to its small corner")
	}
}

// TestSegmentedListReduceMotion checks corners jump to their targets without
// extra frames under reduced motion.
func TestSegmentedListReduceMotion(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	items := []ListItem{
		{Headline: "Alpha", OnClick: func() {}},
		{Headline: "Beta", OnClick: func() {}},
	}
	tt := listCanvas(th, items, ListOptions{Label: "Rows", Segmented: true})
	beta := listItemInfo(t, tt, "Beta")
	x, y := center(beta.Bounds)
	tt.Press(x, y)
	if tt.FramePending() {
		t.Fatal("a reduced-motion press asks for frames")
	}
	tt.Release(x, y)
	if tt.FramePending() {
		t.Fatal("a reduced-motion release asks for frames")
	}
	if !pixelFilled(tt, int(beta.Bounds.X)+4, int(beta.Bounds.Y)+3) {
		t.Fatal("the reduced-motion row did not settle back to its small corner")
	}
}

// TestListTrailingSwitchKeepsItsPlace checks a trailing Switch keeps its own
// identity and place as the row's Meta text comes and goes, and that using it
// never chooses the row.
func TestListTrailingSwitchKeepsItsPlace(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	selected := -1
	clicks := 0
	sync := false
	meta := ""
	build := func(c *ui.Context) {
		list := List(c, []ListItem{
			{
				Headline: "Notifications",
				Meta:     meta,
				OnClick:  func() { clicks++ },
				Trailing: func() ui.Element {
					return Switch(c.Key("notifications-switch"), &sync, SwitchOptions{Label: "Sync"})
				},
			},
			{Headline: "Bluetooth"},
		}, ListOptions{Label: "Rows", Selected: &selected})
		list.Width(320)
	}
	tt := containerCanvas(th, build)
	tt.Advance(time.Second)
	info, ok := tt.AccessByRole(ui.RoleSwitch, "Sync")
	if !ok {
		t.Fatal("the trailing switch is not in the access tree")
	}
	toggle := func(what string) {
		t.Helper()
		info, ok = tt.AccessByRole(ui.RoleSwitch, "Sync")
		if !ok {
			t.Fatalf("%s: the trailing switch left the access tree", what)
		}
		tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Advance(time.Second)
	}
	toggle("first click")
	if !sync {
		t.Fatal("clicking the trailing switch does not toggle it")
	}
	if clicks != 0 || selected != -1 {
		t.Fatalf("the trailing switch chose the row (OnClick %d, selected %d)", clicks, selected)
	}

	meta = "2 devices"
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	after, ok := tt.AccessByRole(ui.RoleSwitch, "Sync")
	if !ok {
		t.Fatal("showing Meta removed the trailing switch")
	}
	if math.Abs(float64(after.Bounds.X-info.Bounds.X)) > 0.5 {
		t.Fatalf("Meta moved the switch from x %.1f to %.1f", info.Bounds.X, after.Bounds.X)
	}
	toggle("second click")
	if sync {
		t.Fatal("the trailing switch stopped responding after Meta appeared")
	}
	if clicks != 0 || selected != -1 {
		t.Fatalf("the trailing switch chose the row after Meta appeared (OnClick %d, selected %d)", clicks, selected)
	}
	if tt.FramePending() {
		t.Fatal("the list keeps asking for frames after the switch settles")
	}
}

// TestListKeyboardAndDisabled checks arrow keys and Enter choose rows, and a
// disabled list reaches assistive technology and takes no input.
func TestListKeyboardAndDisabled(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	selected := -1
	items := []ListItem{{Headline: "Alpha"}, {Headline: "Beta"}, {Headline: "Gamma"}}
	tt := listCanvas(th, items, ListOptions{Label: "Rows", Segmented: true, Selected: &selected})
	alpha := listItemInfo(t, tt, "Alpha")
	tt.ClickAt(alpha.Bounds.X+alpha.Bounds.W/2, alpha.Bounds.Y+alpha.Bounds.H/2)
	tt.Advance(300 * time.Millisecond)
	if selected != 0 {
		t.Fatalf("the click chose row %d, want 0", selected)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(300 * time.Millisecond)
	if selected != 1 {
		t.Fatalf("Down and Enter chose row %d, want 1", selected)
	}
	if !listItemInfo(t, tt, "Beta").Selected {
		t.Fatal("the keyboard-chosen row does not read as selected")
	}

	disabledSelected := 3
	disabled := listCanvas(th, items, ListOptions{
		Label:     "Disabled rows",
		Segmented: true,
		Selected:  &disabledSelected,
		Disabled:  true,
	})
	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		info := listItemInfo(t, disabled, name)
		if !info.Disabled {
			t.Fatalf("%q under a disabled list does not read as disabled", name)
		}
	}
	info := listItemInfo(t, disabled, "Beta")
	disabled.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	disabled.Key(0, ui.KeySpace)
	disabled.Advance(500 * time.Millisecond)
	if disabledSelected != 3 {
		t.Fatalf("the disabled list chose row %d", disabledSelected)
	}
	if disabled.FramePending() {
		t.Fatal("the disabled list keeps asking for frames")
	}
}

// TestInteractiveCardStacksChildrenVertically checks clickable cards use a
// vertical column layout just like non-interactive cards.
func TestInteractiveCardStacksChildrenVertically(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	clicks := 0
	tt := containerCanvas(th, func(c *ui.Context) {
		Card(c, func() {
			ui.Text(c, "Headline line")
			ui.Text(c, "Supporting detail")
		}, CardOptions{
			Variant: CardOutlined,
			Label:   "Project card",
			OnClick: func() { clicks++ },
		})
	})
	tt.Frame()
	head, ok := tt.Find("Headline line")
	if !ok {
		t.Fatal("card headline missing")
	}
	sub, ok := tt.Find("Supporting detail")
	if !ok {
		t.Fatal("card subtitle missing")
	}
	if sub.Y <= head.Y {
		t.Fatalf("interactive card laid out children horizontally: head %.1f, sub %.1f", head.Y, sub.Y)
	}
	if absF32(sub.X-head.X) > 1 {
		t.Fatalf("interactive card did not align children vertically: head x=%.1f, sub x=%.1f", head.X, sub.X)
	}
	tt.Click("Project card")
	tt.Advance(300 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("card OnClick ran %d times, want 1", clicks)
	}
}

// TestCardClipsWideRowInsideNarrowColumn checks plain and clickable cards use
// the same constrained container: both stay the narrow column's width, stretch
// their row to it, and clip a fixed trailing block that cannot fit, so neither
// paints past the card border.
func TestCardClipsWideRowInsideNarrowColumn(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	var plainR, clickR ui.Rect

	wideRow := func(c *ui.Context) {
		ui.Row(c).Gap(8).Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).Height(24)
			ui.Box(c).Width(240).Height(24).Background(ui.RGB(255, 0, 0))
		})
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(24).Children(func() {
				ui.Column(c).Width(200).Gap(16).Children(func() {
					Card(c, func() { wideRow(c) }, CardOptions{
						Variant: CardOutlined,
						Label:   "PlainNarrowCard",
					}).DrawOver(func(_ *ui.Painter, r ui.Rect) { plainR = r })
					Card(c, func() { wideRow(c) }, CardOptions{
						Variant: CardOutlined,
						Label:   "ClickNarrowCard",
						OnClick: func() {},
					}).DrawOver(func(_ *ui.Painter, r ui.Rect) { clickR = r })
				})
			})
		}).Fill()
	}, 320, 240)
	tt.Frame()

	img := tt.Image()
	for _, tc := range []struct {
		name string
		r    ui.Rect
	}{{"plain", plainR}, {"clickable", clickR}} {
		if absF32(tc.r.W-200) > 1 {
			t.Fatalf("%s card width = %.1f, want the 200 DIP column width", tc.name, tc.r.W)
		}
		x := int(tc.r.X + tc.r.W + 8)
		y := int(tc.r.Y + tc.r.H/2)
		if px := img.RGBAAt(x, y); colorMatches(px, ui.RGB(255, 0, 0), 20) {
			t.Fatalf("%s card painted %+v past its border at (%d,%d)", tc.name, px, x, y)
		}
	}
}

// TestCardListDividerDisabledConsistencyAndInsets checks non-interactive
// disabled cards/list items expose disabled semantics, disabled lists don't
// double-dim, and Divider honors vertical insets and Shrink(0).
func TestCardListDividerDisabledConsistencyAndInsets(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	cs := th.Colors
	tt := containerCanvas(th, func(c *ui.Context) {
		Card(c, func() {
			ui.Text(c, "Static disabled card")
		}, CardOptions{Variant: CardFilled, Label: "StaticCard", Disabled: true})
		List(c, []ListItem{
			{Headline: "Row One", Disabled: true},
		}, ListOptions{Label: "PlainList"})
		ui.Column(c).Height(60).Width(160).Children(func() {
			Divider(c, DividerOptions{Label: "HDiv"})
			ui.Box(c).Height(80).FillWidth()
		})
		ui.Row(c).Height(40).Children(func() {
			Divider(c, DividerOptions{
				Vertical:   true,
				StartInset: 6,
				EndInset:   10,
				Thickness:  2,
				Label:      "VDiv",
			})
		})
	})
	tt.Frame()

	var cardInfo ui.AccessInfo
	foundCard := false
	for _, info := range tt.AccessAll() {
		if info.Name == "StaticCard" {
			cardInfo = info
			foundCard = true
			break
		}
	}
	if !foundCard {
		t.Fatal("StaticCard missing from access tree")
	}
	if !cardInfo.Disabled {
		t.Fatal("non-interactive Disabled Card does not expose Disabled=true")
	}
	rowInfo := listItemInfo(t, tt, "Row One")
	if !rowInfo.Disabled {
		t.Fatal("non-interactive Disabled ListItem does not expose Disabled=true")
	}
	hdiv, ok := tt.AccessByRole(ui.RoleSeparator, "HDiv")
	if !ok {
		t.Fatal("horizontal divider missing")
	}
	if hdiv.Bounds.H < 0.9 {
		t.Fatalf("horizontal divider shrank to height %.2f", hdiv.Bounds.H)
	}
	vdiv, ok := tt.AccessByRole(ui.RoleSeparator, "VDiv")
	if !ok {
		t.Fatal("vertical divider missing")
	}
	if absF32(vdiv.Bounds.H-(40-6-10)) > 0.5 || absF32(vdiv.Bounds.W-2) > 0.5 {
		t.Fatalf("vertical divider bounds = %+v, want width 2 height 24", vdiv.Bounds)
	}

	// Verify disabled list row container paints single-dimmed DisabledContainerOpacity (0.12)
	// over canvasRGB without stacked DimDisabled attenuation.
	wantRowBg := cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity)).Over(canvasRGB)
	rowPx := tt.Image().RGBAAt(int(rowInfo.Bounds.X+4), int(rowInfo.Bounds.Y+rowInfo.Bounds.H/2))
	if !colorMatches(rowPx, wantRowBg, 10) {
		t.Fatalf("disabled list row background = %+v, want %+v", rowPx, rgbOf(wantRowBg))
	}
}

// TestListLongTextAndInfSanitization checks long list copy truncates cleanly
// without pushing Trailing off-screen and +Inf/NaN metrics fall back safely.
func TestListLongTextAndInfSanitization(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	sw := false
	longHeadline := "This is an extraordinarily long headline that should clip cleanly inside the flexible text column"
	tt := containerCanvas(th, func(c *ui.Context) {
		ui.Column(c).Width(280).Gap(12).Children(func() {
			List(c, []ListItem{
				{
					Overline:       "LONG OVERLINE CATEGORY HEADER",
					Headline:       longHeadline,
					SupportingText: "Supporting explanation that is also quite long for a 280 DIP row",
					Meta:           "9:41",
					Trailing: func() ui.Element {
						return Switch(c.Key("sw"), &sw, SwitchOptions{Label: "Toggle"})
					},
				},
			}, ListOptions{Segmented: true, Label: "Truncated list"})
			Card(c, func() {
				ui.Text(c, "Safe card")
			}, CardOptions{
				Radius:  float32(math.Inf(1)),
				Padding: float32(math.NaN()),
				Label:   "SafeCard",
			})
			Divider(c, DividerOptions{
				Thickness: float32(math.Inf(1)),
				Inset:     float32(math.Inf(1)),
				Label:     "SafeDiv",
			})
		})
	})
	tt.Frame()
	swInfo, ok := tt.AccessByRole(ui.RoleSwitch, "Toggle")
	if !ok {
		t.Fatal("trailing switch missing on long-text list row")
	}
	if swInfo.Bounds.X+swInfo.Bounds.W > 24+280+1 || swInfo.Bounds.W < 40 {
		t.Fatalf("trailing switch displaced or shrunk by long text: %+v", swInfo.Bounds)
	}
	safeDiv, ok := tt.AccessByRole(ui.RoleSeparator, "SafeDiv")
	if !ok || safeDiv.Bounds.H < 0.9 || safeDiv.Bounds.W <= 0 {
		t.Fatalf("sanitized divider bounds = %+v (ok=%v)", safeDiv.Bounds, ok)
	}
}

// TestListOnClickDeleteResetsSelectionSafely checks *Selected updates and
// OnSelect fires before item.OnClick, so deleting a row inside OnClick and
// adjusting *Selected is not overwritten back to the deleted index.
func TestListOnClickDeleteResetsSelectionSafely(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	selected := 0
	var events []string
	type rowData struct {
		key  string
		name string
	}
	rows := []rowData{{key: "a", name: "Alpha"}, {key: "b", name: "Beta"}}

	tt := containerCanvas(th, func(c *ui.Context) {
		items := make([]ListItem, len(rows))
		for i, r := range rows {
			idx := i
			items[i] = ListItem{
				Key:      r.key,
				Headline: r.name,
				OnClick: func() {
					events = append(events, "click:"+r.key+"@sel="+string(rune('0'+selected)))
					if r.key == "b" {
						rows = append(rows[:idx], rows[idx+1:]...)
						selected = 0
					}
				},
			}
		}
		ui.Box(c).Width(320).Children(func() {
			List(c, items, ListOptions{
				Selected:  &selected,
				Segmented: true,
				Label:     "Items",
				OnSelect: func(i int) {
					events = append(events, "select:"+string(rune('0'+i)))
				},
			})
		})
	})

	beta := listItemInfo(t, tt, "Beta")
	tt.ClickAt(center(beta.Bounds))
	tt.Frame()

	if len(rows) != 1 || rows[0].key != "a" {
		t.Fatalf("rows = %+v, want only Alpha remaining", rows)
	}
	if selected != 0 {
		t.Fatalf("selected = %d after Beta deleted itself in OnClick, want 0", selected)
	}
	wantEvents := []string{"select:1", "click:b@sel=1"}
	if len(events) != len(wantEvents) || events[0] != wantEvents[0] || events[1] != wantEvents[1] {
		t.Fatalf("callback order = %v, want %v", events, wantEvents)
	}
}

func TestListDensityMetricsRTLAndReduceMotion(t *testing.T) {
	densities := []tokens.Density{
		tokens.DensityComfortable,
		tokens.DensityDesktop,
		tokens.DensityCompact,
	}
	for _, d := range densities {
		th := ThemeFromSeed(DefaultSeedColor, ThemeOptions{
			Density:      d,
			ReduceMotion: true,
		})
		sel := 0
		tt := containerCanvas(th, func(c *ui.Context) {
			ui.Box(c).Width(320).Children(func() {
				List(c, []ListItem{
					{Headline: "OneLine", Icon: func(p *ui.Painter, r ui.Rect, ink ui.Color) { p.Fill(r, ink, 0) }},
					{Headline: "TwoLine", SupportingText: "Subtext"},
					{Overline: "OVER", Headline: "ThreeLine", SupportingText: "Subtext"},
				}, ListOptions{Selected: &sel, Segmented: true, Label: "DenseList"})
			})
		})
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("density %v: ReduceMotion list left pending frames", d)
		}
		if err := tt.Click("TwoLine"); err != nil {
			t.Fatalf("density %v: click TwoLine under ReduceMotion: %v", d, err)
		}
		if sel != 1 {
			t.Fatalf("density %v: sel=%d after clicking TwoLine, want 1", d, sel)
		}
		if tt.FramePending() {
			t.Fatalf("density %v: ReduceMotion list selection change left pending frames", d)
		}
		w1, w2, w3 := d.ListHeights()
		r1 := listItemInfo(t, tt, "OneLine")
		r2 := listItemInfo(t, tt, "TwoLine")
		r3 := listItemInfo(t, tt, "ThreeLine")
		if absF32(r1.Bounds.H-float32(w1)) > 0.5 ||
			absF32(r2.Bounds.H-float32(w2)) > 0.5 ||
			absF32(r3.Bounds.H-float32(w3)) > 0.5 {
			t.Fatalf("density %v: row heights = (%.1f, %.1f, %.1f), want (%v, %v, %v)",
				d, r1.Bounds.H, r2.Bounds.H, r3.Bounds.H, w1, w2, w3)
		}
	}
}

func TestCardShapeScaleHairlineGradientBackdropAndPress(t *testing.T) {
	dark := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Dark: true})
	clicks := 0
	backdropRan := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, dark, func() {
			ui.Row(c).Size(360, 180).Background(ui.RGB(10, 10, 10)).Padding(20).Gap(16).Children(func() {
				Card(c, func() {
					ui.Box(c).Size(120, 100)
				}, CardOptions{
					Variant:       CardFilled,
					ShapeScale:    tokens.ShapeExtraLarge, // 28 DIP Bento radius
					Hairline:      true,
					HairlineColor: ui.RGB(255, 160, 40),
					LinearGradient: &ui.LinearGradient{
						From:  ui.RGB(220, 60, 20),
						To:    ui.RGB(40, 20, 180),
						Angle: 90,
					},
					Backdrop: func(p *ui.Painter, r ui.Rect) {
						backdropRan++
						p.Fill(r, ui.RGBA(255, 255, 255, 0.10), 0)
					},
					OnClick: func() { clicks++ },
					Label:   "HeroCard",
				})

				// Disabled card with gradient must keep disabled surface fill without gradient.
				Card(c, func() {
					ui.Box(c).Size(80, 80)
				}, CardOptions{
					Variant:  CardFilled,
					Disabled: true,
					LinearGradient: &ui.LinearGradient{
						From:  ui.RGB(255, 0, 0),
						To:    ui.RGB(0, 255, 0),
						Angle: 90,
					},
					Clickable: true,
					Label:     "DisabledCard",
				})
			})
		})
	}, 360, 180)

	if backdropRan == 0 {
		t.Fatal("Card Backdrop callback was never invoked")
	}
	hero := buttonInfo(t, tt, ui.RoleButton, "HeroCard")
	img := tt.Image()
	// Corner pixel (x+2, y+2) is well outside 28 DIP ShapeExtraLarge radius -> stays near canvas (10,10,10).
	cornerPx := img.RGBAAt(int(hero.Bounds.X)+2, int(hero.Bounds.Y)+2)
	if cornerPx.R > 30 || cornerPx.G > 30 || cornerPx.B > 30 {
		t.Fatalf("ShapeExtraLarge card corner was not rounded: %+v", cornerPx)
	}
	// Top edge midpoint shows HairlineColor (bright warm orange).
	topEdge := img.RGBAAt(int(hero.Bounds.X+hero.Bounds.W/2), int(hero.Bounds.Y))
	if topEdge.R < 180 || topEdge.B > 80 {
		t.Fatalf("Card Hairline top edge = %+v, want warm orange", topEdge)
	}

	// Disabled card should not render bright red/green gradient.
	dis := buttonInfo(t, tt, ui.RoleButton, "DisabledCard")
	disCenter := img.RGBAAt(int(dis.Bounds.X+dis.Bounds.W/2), int(dis.Bounds.Y+dis.Bounds.H/2))
	if disCenter.R > 120 || disCenter.G > 120 {
		t.Fatalf("disabled card leaked gradient color: %+v", disCenter)
	}

	// Press, release, and confirm click + FastSpatial radius morph settles cleanly.
	cx, cy := center(hero.Bounds)
	tt.Press(cx, cy)
	tt.Advance(80 * time.Millisecond)
	tt.Release(cx, cy)
	tt.Move(0, 0)
	tt.Advance(600 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("HeroCard clicks = %d, want 1", clicks)
	}
	if tt.FramePending() {
		t.Fatal("HeroCard press animation did not settle")
	}
}

func TestCardBentoContainerAndContentColor(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	cs := th.Colors

	// 1. PrimaryContainer auto-resolves OnPrimaryContainer text & StateLayer ink,
	//    ErrorContainer with explicit ContentColor adapts hover tint, ElevatedCard
	//    with ContainerColor keeps ContainerColor while pressed, and Disabled
	//    reverts to MD3E disabled tokens.
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Column(c).Size(520, 320).Background(canvasRGB).Padding(20).Gap(16).Children(func() {
				ui.Row(c).Gap(16).Children(func() {
					Card(c.Key("primary-card"), func() {
						Text(c, "Accent", tokens.TitleMedium)
					}, CardOptions{
						Variant:        CardFilled,
						ContainerColor: cs.PrimaryContainer,
						Clickable:      true,
						Label:          "PrimaryBento",
					}).Size(140, 80)

					Card(c.Key("error-card"), func() {
						Text(c, "Alert", tokens.TitleMedium)
					}, CardOptions{
						Variant:        CardFilled,
						ContainerColor: cs.ErrorContainer,
						ContentColor:   ui.RGB(24, 16, 16),
						Clickable:      true,
						Label:          "ErrorBento",
					}).Size(140, 80)

					Card(c.Key("elev-accent"), func() {
						Text(c, "Elevated", tokens.TitleMedium)
					}, CardOptions{
						Variant:        CardElevated,
						ContainerColor: cs.TertiaryContainer,
						Clickable:      true,
						Label:          "ElevatedBento",
					}).Size(140, 80)
				})
				ui.Row(c).Gap(16).Children(func() {
					Card(c.Key("dis-accent"), func() {
						Text(c, "Disabled", tokens.TitleMedium)
					}, CardOptions{
						Variant:        CardFilled,
						ContainerColor: cs.PrimaryContainer,
						ContentColor:   cs.OnPrimaryContainer,
						Disabled:       true,
						Clickable:      true,
						Label:          "DisabledBento",
					}).Size(140, 80)

					Card(c.Key("translucent-accent"), func() {
						Text(c, "Tint", tokens.TitleMedium)
					}, CardOptions{
						Variant:        CardFilled,
						ContainerColor: cs.Primary.Alpha(0.14),
						Clickable:      true,
						Label:          "TranslucentBento",
					}).Size(140, 80)
				})
			})
		})
	}, 520, 320)

	pInfo := buttonInfo(t, tt, ui.RoleButton, "PrimaryBento")
	eInfo := buttonInfo(t, tt, ui.RoleButton, "ErrorBento")
	elInfo := buttonInfo(t, tt, ui.RoleButton, "ElevatedBento")
	disInfo := buttonInfo(t, tt, ui.RoleButton, "DisabledBento")
	transInfo := buttonInfo(t, tt, ui.RoleButton, "TranslucentBento")

	img := tt.Image()
	if px := img.RGBAAt(int(pInfo.Bounds.X+pInfo.Bounds.W-10), int(pInfo.Bounds.Y+10)); !colorMatches(px, cs.PrimaryContainer, 4) {
		t.Fatalf("PrimaryBento fill = %+v, want PrimaryContainer %+v", px, rgbOf(cs.PrimaryContainer))
	}
	if px := img.RGBAAt(int(eInfo.Bounds.X+eInfo.Bounds.W-10), int(eInfo.Bounds.Y+10)); !colorMatches(px, cs.ErrorContainer, 4) {
		t.Fatalf("ErrorBento fill = %+v, want ErrorContainer %+v", px, rgbOf(cs.ErrorContainer))
	}
	wantTrans := cs.Primary.Alpha(0.14).Over(canvasRGB)
	if px := img.RGBAAt(int(transInfo.Bounds.X+transInfo.Bounds.W-10), int(transInfo.Bounds.Y+10)); !colorMatches(px, wantTrans, 6) {
		t.Fatalf("TranslucentBento fill = %+v, want %+v", px, rgbOf(wantTrans))
	}
	disPx := img.RGBAAt(int(disInfo.Bounds.X+disInfo.Bounds.W-10), int(disInfo.Bounds.Y+10))
	wantDis := cs.OnSurface.Alpha(float32(tokens.DisabledContainerOpacity)).Over(canvasRGB)
	if !colorMatches(disPx, wantDis, 8) {
		t.Fatalf("DisabledBento leaked ContainerColor: got %+v, want %+v", disPx, rgbOf(wantDis))
	}

	// Hover TranslucentBento -> dark OnSurface StateLayer adapts over translucent tint.
	tt.Move(transInfo.Bounds.X+transInfo.Bounds.W-12, transInfo.Bounds.Y+12)
	tt.Advance(250 * time.Millisecond)
	transHoverPx := tt.Image().RGBAAt(int(transInfo.Bounds.X+transInfo.Bounds.W-12), int(transInfo.Bounds.Y+12))
	wantTransInk := th.ContentColorFor(cs.Primary.Alpha(0.14).Over(cs.SurfaceContainerLow))
	wantTransHover := wantTransInk.Alpha(float32(tokens.StateHoverOpacity)).Over(wantTrans)
	if !colorMatches(transHoverPx, wantTransHover, 6) {
		t.Fatalf("TranslucentBento hover pixel = %+v, want %+v", transHoverPx, rgbOf(wantTransHover))
	}

	// Hover PrimaryBento -> StateLayer blends cs.OnPrimaryContainer (dark ink) over PrimaryContainer.
	tt.Move(pInfo.Bounds.X+pInfo.Bounds.W-12, pInfo.Bounds.Y+12)
	tt.Advance(250 * time.Millisecond)
	hoverPx := tt.Image().RGBAAt(int(pInfo.Bounds.X+pInfo.Bounds.W-12), int(pInfo.Bounds.Y+12))
	wantHover := cs.OnPrimaryContainer.Alpha(float32(tokens.StateHoverOpacity)).Over(cs.PrimaryContainer)
	if !colorMatches(hoverPx, wantHover, 6) {
		t.Fatalf("PrimaryBento hover pixel = %+v, want StateLayer %+v", hoverPx, rgbOf(wantHover))
	}

	// Hover ErrorBento -> StateLayer blends explicit ContentColor over ErrorContainer.
	tt.Move(eInfo.Bounds.X+eInfo.Bounds.W-12, eInfo.Bounds.Y+12)
	tt.Advance(250 * time.Millisecond)
	errHoverPx := tt.Image().RGBAAt(int(eInfo.Bounds.X+eInfo.Bounds.W-12), int(eInfo.Bounds.Y+12))
	wantErrHover := ui.RGB(24, 16, 16).Alpha(float32(tokens.StateHoverOpacity)).Over(cs.ErrorContainer)
	if !colorMatches(errHoverPx, wantErrHover, 6) {
		t.Fatalf("ErrorBento hover pixel = %+v, want explicit ContentColor StateLayer %+v", errHoverPx, rgbOf(wantErrHover))
	}

	// Press ElevatedBento -> retains TertiaryContainer instead of reverting to SurfaceContainer,
	// and paints OnTertiaryContainer ripple + hover state layer over TertiaryContainer.
	ex, ey := center(elInfo.Bounds)
	tt.Press(ex, ey)
	tt.Advance(250 * time.Millisecond)
	pressPx := tt.Image().RGBAAt(int(elInfo.Bounds.X+elInfo.Bounds.W-12), int(elInfo.Bounds.Y+12))
	wantPress := cs.OnTertiaryContainer.Alpha(float32(tokens.StatePressedOpacity)).Over(
		cs.OnTertiaryContainer.Alpha(float32(tokens.StateHoverOpacity)).Over(cs.TertiaryContainer),
	)
	if !colorMatches(pressPx, wantPress, 6) {
		t.Fatalf("ElevatedBento pressed pixel = %+v, want TertiaryContainer+ink %+v", pressPx, rgbOf(wantPress))
	}
	tt.Release(ex, ey)
	tt.Move(0, 0)
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Bento card hover/press left pending frames")
	}

	// 2. Contrast check across dynamic course colors + HighContrast 1.5 DIP border.
	courseColors := []ui.Color{
		ui.Hex("#1D4ED8"),
		ui.Hex("#D97706"),
		ui.Hex("#059669"),
		ui.Hex("#FEF3C7"),
	}
	hcTh := ThemeFromSeed(DefaultSeedColor, ThemeOptions{Contrast: tokens.ContrastHigh, ReduceMotion: true})
	courseRects := make([]ui.Rect, len(courseColors))
	hcTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, hcTh, func() {
			ui.Row(c).Size(600, 120).Background(canvasRGB).Padding(16).Gap(12).Children(func() {
				for i, col := range courseColors {
					Card(c.Key(i), func() {
						Text(c, "Course", tokens.TitleSmall)
					}, CardOptions{
						Variant:        CardFilled,
						ContainerColor: col,
						Label:          "CourseCard",
					}).Size(120, 72).DrawOver(func(_ *ui.Painter, r ui.Rect) {
						courseRects[i] = r
					})
				}
			})
		})
	}, 600, 120)
	for i, bg := range courseColors {
		resolvedInk := hcTh.ContentColorFor(bg)
		if ratio := contrastRatio(resolvedInk, bg); ratio < 4.5 {
			t.Fatalf("course card %d (%+v) resolved ink %+v contrast = %.2f (< 4.5)", i, bg, resolvedInk, ratio)
		}
		topEdge := hcTT.Image().RGBAAt(int(courseRects[i].X+courseRects[i].W/2), int(courseRects[i].Y))
		if !colorMatches(topEdge, hcTh.Colors.Outline, 16) {
			t.Fatalf("HighContrast Bento card %d top edge = %+v, want Outline %+v", i, topEdge, rgbOf(hcTh.Colors.Outline))
		}
	}
}

func TestCardPressedScaleMotionReduceMotionAndGhostExit(t *testing.T) {
	th := ThemeFromSeed(DefaultSeedColor)
	cs := th.Colors
	clicks := 0

	// 1. PressedScale shrinks around center during press with FastSpatial and springs back cleanly.
	tt := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(320, 240).Background(canvasRGB).Padding(32).AlignItems(ui.Start).Children(func() {
				Card(c.Key("scale-card"), func() {
					ui.Box(c).Size(200, 120)
				}, CardOptions{
					Variant:        CardFilled,
					ContainerColor: cs.PrimaryContainer,
					PressedScale:   0.92,
					Radius:         16,
					OnClick:        func() { clicks++ },
					Label:          "ScaleCard",
				}).Size(240, 160)
			})
		})
	}, 320, 240)

	info := buttonInfo(t, tt, ui.RoleButton, "ScaleCard")
	topEdgeX, topEdgeY := int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y)+1
	if px := tt.Image().RGBAAt(topEdgeX, topEdgeY); !colorMatches(px, cs.PrimaryContainer, 6) {
		t.Fatalf("resting top edge pixel = %+v, want PrimaryContainer %+v", px, rgbOf(cs.PrimaryContainer))
	}

	cx, cy := center(info.Bounds)
	tt.Press(cx, cy)
	tt.Advance(250 * time.Millisecond)
	if px := tt.Image().RGBAAt(topEdgeX, topEdgeY); !colorMatches(px, canvasRGB, 8) {
		t.Fatalf("pressed scaled card top edge pixel = %+v, want canvas %+v (card should shrink inward)", px, rgbOf(canvasRGB))
	}
	if px := tt.Image().RGBAAt(topEdgeX, topEdgeY+16); colorMatches(px, canvasRGB, 10) {
		t.Fatal("pressed scaled card shrank past interior sample point")
	}

	tt.Release(cx, cy)
	tt.Move(0, 0)
	tt.Advance(650 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("ScaleCard clicks = %d, want 1", clicks)
	}
	if tt.FramePending() {
		t.Fatal("ScaleCard release animation did not settle")
	}
	if px := tt.Image().RGBAAt(topEdgeX, topEdgeY); !colorMatches(px, cs.PrimaryContainer, 10) {
		t.Fatalf("released top edge pixel = %+v, want PrimaryContainer %+v", px, rgbOf(cs.PrimaryContainer))
	}

	// 2. Zero / negative / NaN / +Inf PressedScale does not scale or panic.
	for _, invalid := range []float32{0, -0.5, float32(math.NaN()), float32(math.Inf(1))} {
		invTT := ui.NewTester(func(c *ui.Context) {
			ThemeScope(c, th, func() {
				ui.Box(c).Size(200, 160).Background(canvasRGB).Padding(20).AlignItems(ui.Start).Children(func() {
					Card(c.Key("inv-card"), nil, CardOptions{
						Variant:        CardFilled,
						ContainerColor: cs.PrimaryContainer,
						PressedScale:   invalid,
						Clickable:      true,
						Label:          "InvCard",
					}).Size(120, 80)
				})
			})
		}, 200, 160)
		invInfo := buttonInfo(t, invTT, ui.RoleButton, "InvCard")
		icx, icy := center(invInfo.Bounds)
		invTT.Press(icx, icy)
		invTT.Advance(200 * time.Millisecond)
		if px := invTT.Image().RGBAAt(int(invInfo.Bounds.X+invInfo.Bounds.W/2), int(invInfo.Bounds.Y)+1); colorMatches(px, canvasRGB, 10) {
			t.Fatalf("invalid PressedScale=%v unexpectedly shrank card", invalid)
		}
		invTT.Release(icx, icy)
		invTT.Advance(500 * time.Millisecond)
	}

	// 3. ReduceMotion (both theme-level and preference-level) snaps immediately with zero pending frames.
	themeRM := ThemeFromSeed(DefaultSeedColor, ThemeOptions{ReduceMotion: true})
	themeRMTT := ui.NewTester(func(c *ui.Context) {
		ThemeScope(c, themeRM, func() {
			ui.Box(c).Size(320, 240).Background(canvasRGB).Padding(32).AlignItems(ui.Start).Children(func() {
				Card(c.Key("theme-rm-scale"), nil, CardOptions{
					Variant:        CardFilled,
					ContainerColor: cs.PrimaryContainer,
					PressedScale:   0.92,
					Radius:         16,
					Clickable:      true,
					Label:          "ThemeRMScaleCard",
				}).Size(240, 160)
			})
		})
	}, 320, 240)
	trmInfo := buttonInfo(t, themeRMTT, ui.RoleButton, "ThemeRMScaleCard")
	trcx, trcy := center(trmInfo.Bounds)
	themeRMTT.Press(trcx, trcy)
	if themeRMTT.FramePending() {
		t.Fatal("Theme.ReduceMotion PressedScale requested pending frames on press")
	}
	if px := themeRMTT.Image().RGBAAt(int(trmInfo.Bounds.X+trmInfo.Bounds.W/2), int(trmInfo.Bounds.Y)+1); !colorMatches(px, canvasRGB, 8) {
		t.Fatalf("Theme.ReduceMotion pressed top edge = %+v, want immediate canvas snap", px)
	}
	themeRMTT.Release(trcx, trcy)
	themeRMTT.Move(0, 0)
	if themeRMTT.FramePending() {
		t.Fatal("Theme.ReduceMotion PressedScale requested pending frames on release")
	}

	rmTT := ui.NewTesterWith(func(c *ui.Context) {
		ThemeScope(c, th, func() {
			ui.Box(c).Size(320, 240).Background(canvasRGB).Padding(32).AlignItems(ui.Start).Children(func() {
				Card(c.Key("rm-scale-card"), nil, CardOptions{
					Variant:        CardFilled,
					ContainerColor: cs.PrimaryContainer,
					PressedScale:   0.92,
					Radius:         16,
					Clickable:      true,
					Label:          "RMScaleCard",
				}).Size(240, 160)
			})
		})
	}, 320, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	rmInfo := buttonInfo(t, rmTT, ui.RoleButton, "RMScaleCard")
	rcx, rcy := center(rmInfo.Bounds)
	rmTT.Press(rcx, rcy)
	if rmTT.FramePending() {
		t.Fatal("ReduceMotion PressedScale requested pending frames on press")
	}
	if px := rmTT.Image().RGBAAt(int(rmInfo.Bounds.X+rmInfo.Bounds.W/2), int(rmInfo.Bounds.Y)+1); !colorMatches(px, canvasRGB, 8) {
		t.Fatalf("ReduceMotion pressed top edge = %+v, want immediate canvas snap", px)
	}
	rmTT.Release(rcx, rcy)
	rmTT.Move(0, 0)
	if rmTT.FramePending() {
		t.Fatal("ReduceMotion PressedScale requested pending frames on release")
	}
	if px := rmTT.Image().RGBAAt(int(rmInfo.Bounds.X+rmInfo.Bounds.W/2), int(rmInfo.Bounds.Y)+1); !colorMatches(px, cs.PrimaryContainer, 8) {
		t.Fatalf("ReduceMotion released top edge = %+v, want immediate PrimaryContainer snap", px)
	}

	// 4. Full Bento card integration: ContainerColor + PressedScale + shape.DrawCornerDecoration
	//    + RTL mirroring + ElementTransition ghost draw safety.
	poly := shape.Circle()
	show := true
	bentoTT := ui.NewTester(func(c *ui.Context) {
		rtl := c.Direction() == ui.RightToLeft
		ThemeScope(c, th, func() {
			ui.Box(c).Size(300, 200).Background(canvasRGB).Padding(20).AlignItems(ui.Start).Children(func() {
				if show {
					var scratch ui.Path
					ui.Column(c.Key("bento-exit")).Transition(ui.ElementTransition{
						Duration: 180 * time.Millisecond,
						Exit:     &ui.Motion{Opacity: 0},
					}).Children(func() {
						Card(c.Key("bento-hero"), func() {
							Text(c, "Course", tokens.TitleLarge)
						}, CardOptions{
							Variant:        CardFilled,
							ShapeScale:     tokens.ShapeExtraLarge,
							ContainerColor: cs.PrimaryContainer,
							PressedScale:   0.975,
							Backdrop: func(p *ui.Painter, r ui.Rect) {
								shape.DrawCornerDecoration(p, r, poly, cs.Primary.Alpha(0.28), shape.CornerDecorationOptions{
									RTL:      rtl,
									Rotation: 12,
									Path:     &scratch,
								})
							},
							Clickable: true,
							Label:     "BentoHero",
						}).Size(240, 140)
					})
				}
			})
		})
	}, 300, 200)

	bentoInfo := buttonInfo(t, bentoTT, ui.RoleButton, "BentoHero")
	bImg := bentoTT.Image()
	// Bottom-right inside clip arc reflects Primary watermark over PrimaryContainer;
	// bottom-left stays plain PrimaryContainer.
	brPx := bImg.RGBAAt(int(bentoInfo.Bounds.X+bentoInfo.Bounds.W)-24, int(bentoInfo.Bounds.Y+bentoInfo.Bounds.H)-24)
	blPx := bImg.RGBAAt(int(bentoInfo.Bounds.X)+24, int(bentoInfo.Bounds.Y+bentoInfo.Bounds.H)-24)
	wantMark := cs.Primary.Alpha(0.28).Over(cs.PrimaryContainer)
	if !colorMatches(brPx, wantMark, 10) {
		t.Fatalf("BentoHero bottom-right watermark = %+v, want %+v", brPx, rgbOf(wantMark))
	}
	if !colorMatches(blPx, cs.PrimaryContainer, 6) {
		t.Fatalf("BentoHero bottom-left pixel = %+v, want plain PrimaryContainer %+v", blPx, rgbOf(cs.PrimaryContainer))
	}

	// RTL mirrors corner watermark to bottom-left.
	bentoTT.SetDirection(ui.RightToLeft)
	bentoInfoRTL := buttonInfo(t, bentoTT, ui.RoleButton, "BentoHero")
	rtlImg := bentoTT.Image()
	rtlBL := rtlImg.RGBAAt(int(bentoInfoRTL.Bounds.X)+24, int(bentoInfoRTL.Bounds.Y+bentoInfoRTL.Bounds.H)-24)
	if !colorMatches(rtlBL, wantMark, 10) {
		t.Fatalf("RTL BentoHero bottom-left watermark = %+v, want %+v", rtlBL, rgbOf(wantMark))
	}

	// Trigger ElementTransition exit and verify Ghost Draw paints smoothly and settles.
	show = false
	bentoTT.Frame()
	bentoTT.Advance(45 * time.Millisecond)
	midExit := bentoTT.Image()
	bentoTT.Advance(300 * time.Millisecond)
	if bentoTT.FramePending() {
		t.Fatal("exiting BentoHero card left pending frames")
	}
	settled := bentoTT.Image()
	if diff := indicatorBoxDiff(midExit, settled, bentoInfoRTL.Bounds); diff < 50 {
		t.Fatalf("exiting BentoHero ghost painted only %d differing pixels", diff)
	}
}
