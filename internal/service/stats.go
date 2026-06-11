package service

import (
	"fmt"
	"time"

	"github.com/furu04/openthewindow/internal/model"
)

type CategoryMinutes struct {
	CategoryID    int64
	CategoryName  string
	CategoryColor string
	Minutes       int
}

type PeriodStat struct {
	Label      string
	Key        string
	Minutes    int
	ByCategory []CategoryMinutes
}

func aggregateByDate(records []model.StudyRecord) map[string]map[int64]int {
	m := make(map[string]map[int64]int)
	for _, r := range records {
		if m[r.StudyDate] == nil {
			m[r.StudyDate] = make(map[int64]int)
		}
		m[r.StudyDate][r.CategoryID] += r.DurationSeconds
	}
	return m
}

func totalsByDate(records []model.StudyRecord) map[string]int {
	m := make(map[string]int)
	for _, r := range records {
		m[r.StudyDate] += r.DurationSeconds
	}
	return m
}

func categoryBreakdown(secsByCategory map[int64]int, categories []model.Category) ([]CategoryMinutes, int) {
	breakdown := make([]CategoryMinutes, 0, len(categories))
	totalSeconds := 0
	for _, c := range categories {
		secs := secsByCategory[c.ID]
		totalSeconds += secs
		breakdown = append(breakdown, CategoryMinutes{
			CategoryID:    c.ID,
			CategoryName:  c.Name,
			CategoryColor: c.Color,
			Minutes:       secs / 60,
		})
	}
	return breakdown, totalSeconds / 60
}

func DailyStats(records []model.StudyRecord, categories []model.Category, today time.Time, days int) []PeriodStat {
	byDate := aggregateByDate(records)
	start := today.AddDate(0, 0, -(days - 1))

	stats := make([]PeriodStat, 0, days)
	for d := start; !d.After(today); d = d.AddDate(0, 0, 1) {
		dateStr := FormatDate(d)
		breakdown, minutes := categoryBreakdown(byDate[dateStr], categories)
		stats = append(stats, PeriodStat{
			Label:      d.Format("01/02"),
			Key:        dateStr,
			Minutes:    minutes,
			ByCategory: breakdown,
		})
	}
	return stats
}

func WeeklyStats(records []model.StudyRecord, categories []model.Category, today time.Time, weeks int) []PeriodStat {
	byDate := aggregateByDate(records)
	weekEnd := today.AddDate(0, 0, 6-int(today.Weekday()))

	stats := make([]PeriodStat, 0, weeks)
	for w := weeks - 1; w >= 0; w-- {
		end := weekEnd.AddDate(0, 0, -7*w)
		start := end.AddDate(0, 0, -6)

		catTotals := make(map[int64]int)
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			for catID, secs := range byDate[FormatDate(d)] {
				catTotals[catID] += secs
			}
		}
		breakdown, minutes := categoryBreakdown(catTotals, categories)
		stats = append(stats, PeriodStat{
			Label:      fmt.Sprintf("%d/%d", start.Month(), start.Day()),
			Key:        FormatDate(start),
			Minutes:    minutes,
			ByCategory: breakdown,
		})
	}
	return stats
}

func MonthlyStats(records []model.StudyRecord, categories []model.Category, today time.Time, months int) []PeriodStat {
	byDate := aggregateByDate(records)
	firstMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location()).AddDate(0, -(months - 1), 0)

	stats := make([]PeriodStat, 0, months)
	for m := 0; m < months; m++ {
		monthStart := firstMonth.AddDate(0, m, 0)
		monthEnd := monthStart.AddDate(0, 1, 0).AddDate(0, 0, -1)
		if monthEnd.After(today) {
			monthEnd = today
		}

		catTotals := make(map[int64]int)
		for d := monthStart; !d.After(monthEnd); d = d.AddDate(0, 0, 1) {
			for catID, secs := range byDate[FormatDate(d)] {
				catTotals[catID] += secs
			}
		}
		breakdown, minutes := categoryBreakdown(catTotals, categories)
		stats = append(stats, PeriodStat{
			Label:      monthStart.Format("2006/01"),
			Key:        monthStart.Format("2006-01"),
			Minutes:    minutes,
			ByCategory: breakdown,
		})
	}
	return stats
}
