package charts

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

func TestLineTicksResolveOnlyVisibleLabels(t *testing.T) {
	xs := make([]float32, 10000)
	for i := range xs {
		xs[i] = float32(i) / float32(len(xs)-1)
	}
	labels := make([]string, len(xs))
	labels[2000] = "Milestone"
	labels[2001] = "Between ticks"
	ticks := buildLineXTicks(xs, labels, 6)
	got := make([]string, 0, len(ticks))
	for _, tick := range ticks {
		got = append(got, tick.Label)
	}
	want := []string{"1", "Milestone", "4001", "6001", "8001", "10000"}
	if !slices.Equal(got, want) {
		t.Errorf("visible labels = %q, want %q", got, want)
	}
	if got := lineXLabel(labels, 2001); got != "Between ticks" {
		t.Errorf("intermediate point label = %q", got)
	}
}

func TestLineChartInteractionKeyboardSettlingAndEdges(t *testing.T) {
	sel := -1
	onSelectCount := 0
	series := []LineSeries{
		{Name: "Download", Values: []float64{12, 34, 28, 62, 54, 80}, FillArea: true, ShowPoints: true},
		{Name: "Upload", Values: []float64{6, 14, math.NaN(), 24, 19, 32}},
	}
	labels := []string{"00:00", "04:00", "08:00", "12:00", "16:00", "20:00"}

	tt := ui.NewTester(func(c *ui.Context) {
		th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{Dark: true})
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Background(th.Colors.Surface).Children(func() {
				LineChart(c.Key("net-line"), series, LineChartOptions{
					Labels:   labels,
					Height:   180,
					Selected: &sel,
					OnSelect: func(int) { onSelectCount++ },
					Label:    "Network traffic",
				})
			})
		}).Fill()
	}, 420, 260)

	tt.Frame()
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("LineChart spring entrance did not settle")
	}

	// Verify rendered pixels differ from plain surface background.
	img := tt.Image()
	bg := img.RGBAAt(2, 2)
	nonBg := 0
	for y := 40; y < 220; y += 2 {
		for x := 40; x < 400; x += 2 {
			if img.RGBAAt(x, y) != bg {
				nonBg++
			}
		}
	}
	if nonBg < 120 {
		t.Fatalf("LineChart rendered too few curve/grid pixels: %d", nonBg)
	}

	// Pointer hover over plot selects a point and shows RichTooltip; leaving clears selection.
	tt.Move(220, 120)
	tt.Frame()
	if sel < 0 || sel >= len(labels) {
		t.Fatalf("expected hover selection in 0..%d, got %d", len(labels)-1, sel)
	}
	tt.Move(2, 2)
	tt.Frame()
	if sel != -1 {
		t.Fatalf("expected leaving plot to clear selection, got %d", sel)
	}

	// Legend click toggles series focus without panic.
	tt.Click("Download")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)

	// Keyboard navigation: focus plot via Tab/Click and use Right/End/Escape.
	tt.ClickAt(220, 120)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if sel != len(labels)-1 {
		t.Fatalf("KeyEnd expected index %d, got %d", len(labels)-1, sel)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if sel != -1 {
		t.Fatalf("KeyEscape expected -1, got %d", sel)
	}
	if onSelectCount == 0 {
		t.Fatal("expected OnSelect callback to fire during interaction")
	}

	// ReduceMotion settles immediately with zero pending frames.
	rmTT := ui.NewTester(func(c *ui.Context) {
		th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{ReduceMotion: true})
		md3e.ThemeScope(c, th, func() {
			LineChart(c.Key("line-rm"), series, LineChartOptions{Labels: labels})
		}).Fill()
	}, 360, 240)
	rmTT.Frame()
	if rmTT.FramePending() {
		t.Fatal("LineChart under ReduceMotion must not request animation frames")
	}

	// Edge cases: empty, single point, all NaN/Inf, ghost-draw exit transition.
	show := true
	exitTr := ui.ElementTransition{Duration: 120 * time.Millisecond, Exit: &ui.Motion{Opacity: 0}}
	edgeTT := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, md3e.DefaultTheme(c), func() {
			LineChart(c.Key("empty"), nil)
			LineChart(c.Key("single"), []LineSeries{{Name: "One", Values: []float64{42}}})
			LineChart(c.Key("nan"), []LineSeries{{Name: "Bad", Values: []float64{math.NaN(), math.Inf(1)}}})
			if show {
				LineChart(c.Key("ghost"), series, LineChartOptions{Labels: labels, Height: 100}).Transition(exitTr)
			}
		}).Fill()
	}, 360, 320)
	edgeTT.Frame()
	edgeTT.Advance(800 * time.Millisecond)
	show = false
	edgeTT.Frame()
	edgeTT.Advance(300 * time.Millisecond)
	if edgeTT.FramePending() {
		t.Fatal("LineChart ghost-draw exit did not settle")
	}
}

func TestBarChartGroupedStackedNegativeAndInteraction(t *testing.T) {
	sel := -1
	cats := []string{"Mon", "Tue", "Wed", "Thu"}
	series := []BarSeries{
		{Name: "API", Values: []float64{40, 65, 50, 80}},
		{Name: "CDN", Values: []float64{25, 30, 45, 35}},
	}

	for _, layout := range []BarLayout{BarGrouped, BarStacked} {
		sel = -1
		tt := ui.NewTester(func(c *ui.Context) {
			th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{
				Dark:     layout == BarStacked,
				Contrast: tokens.ContrastStandard,
			})
			md3e.ThemeScope(c, th, func() {
				ui.Column(c).Fill().Padding(16).Background(th.Colors.Surface).Children(func() {
					BarChart(c.Key("bars"), series, BarChartOptions{
						Categories: cats,
						Layout:     layout,
						Height:     180,
						ShowValues: true,
						Selected:   &sel,
						Label:      "Weekly requests",
					})
				})
			}).Fill()
		}, 400, 260)

		tt.Frame()
		tt.Advance(900 * time.Millisecond)
		if tt.FramePending() {
			t.Fatalf("BarChart(layout=%v) spring entrance did not settle", layout)
		}

		// Hover plot and confirm category selection + RichTooltip.
		tt.Move(180, 120)
		tt.Frame()
		if sel < 0 || sel >= len(cats) {
			t.Fatalf("BarChart(layout=%v) expected hover selection in 0..%d, got %d", layout, len(cats)-1, sel)
		}
		tt.Move(2, 2)
		tt.Frame()
		if sel != -1 {
			t.Fatalf("BarChart(layout=%v) expected leave to clear selection, got %d", layout, sel)
		}
	}

	// Negative values & ReduceMotion zero-frame check.
	negTT := ui.NewTester(func(c *ui.Context) {
		th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{ReduceMotion: true})
		md3e.ThemeScope(c, th, func() {
			BarChart(c.Key("neg"), []BarSeries{
				{Name: "Delta", Values: []float64{-25, 15, -10, 40, math.NaN()}},
			}, BarChartOptions{
				Categories: []string{"Q1", "Q2", "Q3", "Q4", "Q5"},
			})
		}).Fill()
	}, 360, 240)
	negTT.Frame()
	if negTT.FramePending() {
		t.Fatal("BarChart under ReduceMotion must not request frames")
	}
}

func TestDonutChartHoverKeyboardRTLAndSettling(t *testing.T) {
	sel := -1
	slices := []DonutSlice{
		{Label: "Direct", Value: 50},
		{Label: "Proxy", Value: 30},
		{Label: "DNS", Value: 20},
	}

	// 1. LTR: entrance settle, hover hit test, legend toggle, keyboard navigation & accessibility.
	tt := ui.NewTester(func(c *ui.Context) {
		th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{Dark: true})
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Padding(16).Background(th.Colors.Surface).Children(func() {
				DonutChart(c.Key("donut"), slices, DonutChartOptions{
					Size:     180,
					Selected: &sel,
					Label:    "Traffic split",
				})
			})
		}).Fill()
	}, 420, 240)

	tt.Frame()
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("DonutChart entrance did not settle")
	}

	ringInfo, ok := tt.AccessByRole(ui.RoleGroup, "Traffic split")
	if !ok {
		t.Fatal("expected accessible RoleGroup for DonutChart")
	}
	if !strings.Contains(ringInfo.Value, "100") {
		t.Fatalf("expected resting DonutChart value to mention total 100, got %q", ringInfo.Value)
	}

	// Hover right-side ring (at ~3 o'clock, inside first slice 0..180 deg) -> selects slice 0.
	cx := ringInfo.Bounds.X + ringInfo.Bounds.W*0.5
	cy := ringInfo.Bounds.Y + ringInfo.Bounds.H*0.5
	tt.Move(cx+68, cy)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	if sel != 0 {
		t.Fatalf("expected hovering 3 o'clock to select slice 0, got %d", sel)
	}
	if tt.FramePending() {
		t.Fatal("DonutChart active slice pop-out spring did not settle")
	}

	// Leave ring -> clears selection.
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	if sel != -1 {
		t.Fatalf("expected leaving DonutChart to clear selection, got %d", sel)
	}

	// Legend click selects slice 1 ("Proxy").
	tt.Click("Proxy")
	tt.Frame()
	if sel != 1 {
		t.Fatalf("expected clicking Proxy legend to select slice 1, got %d", sel)
	}

	// Keyboard focus on ring: Home -> 0, Right -> 1, Escape -> -1.
	tt.ClickAt(cx, cy)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if sel != 0 {
		t.Fatalf("KeyHome expected 0, got %d", sel)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if sel != 1 {
		t.Fatalf("LTR KeyRight expected 1, got %d", sel)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if sel != -1 {
		t.Fatalf("KeyEscape expected -1, got %d", sel)
	}

	// 2. RTL keyboard mirroring: KeyLeft advances forward from 0 -> 1.
	rtlSel := 0
	rtlTT := ui.NewTester(func(c *ui.Context) {
		th := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{ReduceMotion: true})
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Direction(ui.RightToLeft).Fill().Padding(16).Children(func() {
				DonutChart(c.Key("donut-rtl"), slices, DonutChartOptions{
					Size:     160,
					Selected: &rtlSel,
					Label:    "RTL Donut",
				})
			})
		}).Fill()
	}, 380, 220)
	rtlTT.Frame()
	if rtlTT.FramePending() {
		t.Fatal("DonutChart under ReduceMotion must not request frames")
	}
	rtlInfo, _ := rtlTT.AccessByRole(ui.RoleGroup, "RTL Donut")
	rtlTT.ClickAt(rtlInfo.Bounds.X+rtlInfo.Bounds.W*0.5, rtlInfo.Bounds.Y+rtlInfo.Bounds.H*0.5)
	rtlTT.Frame()
	rtlTT.Key(0, ui.KeyLeft)
	rtlTT.Frame()
	if rtlSel != 1 {
		t.Fatalf("RTL KeyLeft expected advance 0 -> 1, got %d", rtlSel)
	}

	// 3. Empty / zero / NaN data renders empty ring without panic.
	emptyTT := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, md3e.DefaultTheme(c), func() {
			DonutChart(c, []DonutSlice{
				{Label: "Zero", Value: 0},
				{Label: "NaN", Value: math.NaN()},
			}, DonutChartOptions{PieMode: true})
		}).Fill()
	}, 260, 220)
	emptyTT.Frame()
	emptyTT.Advance(600 * time.Millisecond)
	if emptyTT.FramePending() {
		t.Fatal("empty DonutChart left frames pending")
	}
}

func TestChartEmptyTextAndSinglePointLineChartReadability(t *testing.T) {
	// 1. LineChart & BarChart EmptyText: nil series, empty slices, and all-NaN series
	// display centered EmptyText, never select on hover, and never trigger infinite Invalidate().
	var builds int
	emptyTT := ui.NewTester(func(c *ui.Context) {
		builds++
		th := md3e.ThemeFromSeed(md3e.DefaultSeedColor)
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Background(th.Colors.Surface).Padding(12).Gap(12).Children(func() {
				LineChart(c.Key("line-empty"), nil, LineChartOptions{
					Height:    110,
					Label:     "Empty line",
					EmptyText: "No line metrics yet",
				})
				LineChart(c.Key("line-nan"), []LineSeries{{Name: "Bad", Values: []float64{math.NaN(), math.Inf(1)}}}, LineChartOptions{
					Height:    110,
					Label:     "NaN line",
					EmptyText: "All samples invalid",
				})
				BarChart(c.Key("bar-empty"), []BarSeries{{Name: "ZeroValues", Values: nil}}, BarChartOptions{
					Height:     110,
					Categories: []string{"Q1", "Q2"},
					Label:      "Empty bar",
					EmptyText:  "No bar data available",
				})
			})
		}).Fill()
	}, 420, 420)
	emptyTT.Frame()
	if emptyTT.FramePending() {
		t.Fatal("empty LineChart/BarChart with EmptyText left pending frames")
	}
	if !emptyTT.HasText("No line metrics yet") || !emptyTT.HasText("All samples invalid") || !emptyTT.HasText("No bar data available") {
		t.Fatalf("expected all EmptyText states rendered, texts=%q", emptyTT.Texts())
	}
	for _, probe := range []struct {
		lbl, msg string
	}{
		{"Empty line", "No line metrics yet"},
		{"NaN line", "All samples invalid"},
		{"Empty bar", "No bar data available"},
	} {
		plotInfo, okP := emptyTT.AccessByRole(ui.RoleGroup, probe.lbl)
		msgR, okM := emptyTT.Find(probe.msg)
		if !okP || !okM {
			t.Fatalf("missing plot or EmptyText for %q: okP=%v okM=%v", probe.lbl, okP, okM)
		}
		if math.Abs(float64((msgR.X+msgR.W*0.5)-(plotInfo.Bounds.X+plotInfo.Bounds.W*0.5))) > 12 {
			t.Fatalf("EmptyText %q not centered horizontally inside plot %+v: msg=%+v", probe.msg, plotInfo.Bounds, msgR)
		}
	}
	buildsBefore := builds
	emptyTT.Advance(500 * time.Millisecond)
	if emptyTT.FramePending() || builds != buildsBefore {
		t.Fatalf("empty charts triggered unexpected rebuilds or pending frames: pending=%v deltaBuilds=%d", emptyTT.FramePending(), builds-buildsBefore)
	}

	// BarChart with explicit zero values (e.g. [0, 0]) is finite data, not empty.
	zeroDataTT := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, md3e.DefaultTheme(c), func() {
			BarChart(c.Key("bar-zero"), []BarSeries{{Name: "Errors", Values: []float64{0, 0}}}, BarChartOptions{
				Height:     120,
				Categories: []string{"Mon", "Tue"},
				EmptyText:  "Should stay hidden",
			})
		}).Fill()
	}, 320, 180)
	zeroDataTT.Frame()
	zeroDataTT.Advance(time.Second)
	if zeroDataTT.HasText("Should stay hidden") {
		t.Fatal("BarChart with finite zeros incorrectly rendered EmptyText")
	}

	// 2. Single-point LineChart (maxN == 1, ShowPoints == false):
	// renders prominent centered ringed marker with halo at 50% X and shows centered tooltip on hover/focus.
	th := md3e.ThemeFromSeed(md3e.DefaultSeedColor)
	seriesColor := SeriesColor(th, 0)
	sel := -1
	var plotRect ui.Rect
	singleTT := ui.NewTester(func(c *ui.Context) {
		md3e.ThemeScope(c, th, func() {
			ui.Column(c).Fill().Background(th.Colors.Surface).Padding(16).Children(func() {
				LineChart(c.Key("single-line"), []LineSeries{
					{Name: "GPA", Values: []float64{3.85}}, // ShowPoints intentionally false
				}, LineChartOptions{
					Labels:   []string{"Fall"},
					Height:   160,
					Selected: &sel,
					Label:    "Single point metric",
				}).DrawOver(func(_ *ui.Painter, r ui.Rect) { plotRect = r })
			})
		}).Fill()
	}, 360, 240)
	singleTT.Advance(900 * time.Millisecond)
	if singleTT.FramePending() {
		t.Fatal("single-point LineChart entrance did not settle")
	}
	areaInfo, ok := singleTT.AccessByRole(ui.RoleGroup, "Single point metric")
	if !ok {
		t.Fatal("single-point LineChart missing RoleGroup plot")
	}
	fallR, okFall := singleTT.Find("Fall")
	if !okFall {
		t.Fatal("single-point LineChart missing centered X tick label 'Fall'")
	}
	dotProbeX := int(fallR.X + fallR.W*0.5)
	img := singleTT.Image()
	matchedCore := 0
	dotSumY, dotCntY := 0, 0
	for y := int(areaInfo.Bounds.Y); y < int(fallR.Y); y++ {
		for dx := -8; dx <= 8; dx++ {
			px := img.RGBAAt(dotProbeX+dx, y)
			if math.Abs(float64(px.R)-float64(seriesColor.R)) <= 20 &&
				math.Abs(float64(px.G)-float64(seriesColor.G)) <= 20 &&
				math.Abs(float64(px.B)-float64(seriesColor.B)) <= 20 {
				matchedCore++
				dotSumY += y
				dotCntY++
			}
		}
	}
	if matchedCore < 20 {
		t.Fatalf("expected prominent centered marker (>=20 core pixels above Fall label %+v), got %d (plot=%+v area=%+v)",
			fallR, matchedCore, plotRect, areaInfo.Bounds)
	}
	cx := dotProbeX
	cy := dotSumY / dotCntY

	// Hover plot center -> selects index 0 and renders tooltip showing label & formatted value.
	singleTT.Move(float32(cx), float32(cy))
	singleTT.Frame()
	if sel != 0 {
		t.Fatalf("hovering single-point LineChart selected %d, want 0", sel)
	}
	if !singleTT.HasText("Fall") || !singleTT.HasText("3.85") {
		t.Fatalf("single-point tooltip missing expected text (Fall / 3.85), texts=%q", singleTT.Texts())
	}
	singleTT.Move(2, 2)
	singleTT.Frame()
	if sel != -1 {
		t.Fatalf("leaving single-point LineChart did not clear selection: got %d", sel)
	}

	// Single-point under ReduceMotion lands immediately with zero pending frames.
	rmSingleTT := ui.NewTester(func(c *ui.Context) {
		rmTh := md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{ReduceMotion: true})
		md3e.ThemeScope(c, rmTh, func() {
			LineChart(c.Key("single-rm"), []LineSeries{{Name: "GPA", Values: []float64{3.85}}}, LineChartOptions{
				Labels: []string{"Fall"},
				Height: 160,
			})
		}).Fill()
	}, 320, 220)
	rmSingleTT.Frame()
	if rmSingleTT.FramePending() {
		t.Fatal("single-point LineChart under ReduceMotion left pending frames")
	}
}

func TestBarCountTicksAndOutsideLabels(t *testing.T) {
	format := func(v float64) string { return fmt.Sprintf("%.0f 门", v) }
	values := [][]float64{{1, 0, 1, 1, 1}}
	sc := resolveBarYScale(values, nil, BarGrouped, 0, 0, false, 4, true, format)
	ticks := readableYTicks(sc, 4)
	if sc.Hi <= 1 || sc.Lo != 0 || len(ticks) != 2 || ticks[0].Value != 0 || ticks[1].Value != 1 || ticks[1].Label != "1 门" {
		t.Fatalf("single-count scale %+v ticks %+v", sc, ticks)
	}
	fixed := resolveBarYScale(values, nil, BarGrouped, 0, 1, true, 4, true, format)
	if fixed.Hi != 1 || fixed.Lo != 0 {
		t.Fatalf("explicit domain changed: %+v", fixed)
	}
	mixed := resolveBarYScale([][]float64{{-2, 2}}, nil, BarGrouped, 0, 0, false, 4, true, format)
	if mixed.Hi <= 2 || mixed.Lo >= -2 {
		t.Fatalf("no room for signed labels: %+v", mixed)
	}
}
