package handler

import "github.com/furu04/openthewindow/internal/service"

type PageMeta struct {
	Title        string
	Description  string
	ImageURL     string
	CanonicalURL string
}

type chartCategory struct {
	Name    string `json:"name"`
	Color   string `json:"color"`
	Minutes int    `json:"minutes"`
}

type chartSeries struct {
	Label      string          `json:"label"`
	Key        string          `json:"key"`
	Total      int             `json:"total"`
	Categories []chartCategory `json:"categories"`
}

type chartData struct {
	Daily   []chartSeries `json:"daily"`
	Weekly  []chartSeries `json:"weekly"`
	Monthly []chartSeries `json:"monthly"`
}

func buildChartData(d *service.Dashboard) chartData {
	return chartData{
		Daily:   toChartSeries(d.DailyStats),
		Weekly:  toChartSeries(d.WeeklyStats),
		Monthly: toChartSeries(d.MonthlyStats),
	}
}

func toChartSeries(stats []service.PeriodStat) []chartSeries {
	out := make([]chartSeries, 0, len(stats))
	for _, s := range stats {
		cats := make([]chartCategory, 0, len(s.ByCategory))
		for _, c := range s.ByCategory {
			cats = append(cats, chartCategory{Name: c.CategoryName, Color: c.CategoryColor, Minutes: c.Minutes})
		}
		out = append(out, chartSeries{Label: s.Label, Key: s.Key, Total: s.Minutes, Categories: cats})
	}
	return out
}
