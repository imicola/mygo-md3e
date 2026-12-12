//go:build md3e_charts

package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/imicola/mygo-md3e/charts"
	"github.com/imicola/mygo-md3e/symbols"
)

var extensionRoutes = []galleryRoute{{"/charts", "Charts", symbols.ShowChart.Draw, (*app).chartsPageView}}

func (a *app) chartsPageView(c *ui.Context) {
	page(c, "Data visualization", "Select a legend label to focus a series. Use the arrow keys to inspect values.", func() {
		charts.MetricCard(c.Key("latency"), charts.MetricCardOptions{
			Title: "Request latency", Value: "28", Unit: "ms", Secondary: "Peak 48 ms",
			Sparkline: &charts.AreaSparklineOptions{Values: []float64{32, 26, 35, 48, 42, 29, 31, 28}, ShowEndDot: true, Label: "Latency history"},
		}).FillWidth()
		section(c, "Requests per second", func() {
			charts.LineChart(c.Key("requests"), []charts.LineSeries{
				{Name: "Search", Values: []float64{34, 41, 32, 36, 48, 58, 50, 62}},
				{Name: "Catalog", Values: []float64{22, 26, 37, 28, 32, 40, 43, 36}},
				{Name: "Checkout", Values: []float64{9, 14, 12, 18, 12, 23, 19, 27}},
			}, charts.LineChartOptions{Label: "Requests by service", BaselineZero: true, Labels: []string{"09", "10", "11", "12", "13", "14", "15", "16"}})
		})
		section(c, "Daily transfer in GB", func() {
			charts.BarChart(c.Key("transfer"), []charts.BarSeries{
				{Name: "Ingress", Values: []float64{18, 26, 30, 23, 29}},
				{Name: "Egress", Values: []float64{12, 16, 14, 18, 20}},
			}, charts.BarChartOptions{Label: "Transfer by day", Categories: []string{"Mon", "Tue", "Wed", "Thu", "Fri"}})
		})
		section(c, "Storage usage", func() {
			charts.StackedProgress(c.Key("capacity"), []charts.StackedSegment{{Label: "Used", Value: 72}, {Label: "Reserved", Value: 8}}, charts.StackedProgressOptions{Total: 100, ShowLegend: true, ShowPercent: true, Label: "Storage capacity"})
			charts.DonutChart(c.Key("storage"), []charts.DonutSlice{{Label: "Documents", Value: 36}, {Label: "Images", Value: 24}, {Label: "Backups", Value: 12}}, charts.DonutChartOptions{Label: "Used storage by type", CenterTitle: "72 GB", CenterSubtitle: "Used", LegendBelow: true})
		})
	})
}
