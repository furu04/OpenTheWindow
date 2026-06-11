package service

import (
	"context"
	"sync"
	"time"

	"github.com/furu04/openthewindow/internal/model"
	"github.com/furu04/openthewindow/internal/repository"
)

const timelineDays = 30

type Dashboard struct {
	DisplayName     string
	Timezone        string
	TargetMinutes   int
	Today           string
	TodayMinutes    int
	TodayByCategory []CategoryMinutes
	Achieved        bool
	IsShame         bool
	CurrentStreak   int
	LongestStreak   int
	Timeline        []DayDetail
	DailyStats      []PeriodStat
	WeeklyStats     []PeriodStat
	MonthlyStats    []PeriodStat
	Categories      []model.Category
	GeneratedAt     time.Time
}

type DayDetail struct {
	Date       string
	Label      string
	Minutes    int
	ByCategory []CategoryMinutes
	Note       string
	HasNote    bool
	IsZero     bool
}

type DashboardService struct {
	settingsRepo  repository.SettingsRepository
	categoryRepo  repository.CategoryRepository
	recordRepo    repository.StudyRecordRepository
	dailyNoteRepo repository.DailyNoteRepository
	loc           *time.Location

	cacheMu    sync.RWMutex
	cache      *Dashboard
	cacheUntil time.Time
}

func NewDashboardService(
	settingsRepo repository.SettingsRepository,
	categoryRepo repository.CategoryRepository,
	recordRepo repository.StudyRecordRepository,
	dailyNoteRepo repository.DailyNoteRepository,
	loc *time.Location,
) *DashboardService {
	return &DashboardService{
		settingsRepo:  settingsRepo,
		categoryRepo:  categoryRepo,
		recordRepo:    recordRepo,
		dailyNoteRepo: dailyNoteRepo,
		loc:           loc,
	}
}

func (s *DashboardService) Build(ctx context.Context) (*Dashboard, error) {
	s.cacheMu.RLock()
	if s.cache != nil && time.Now().Before(s.cacheUntil) {
		defer s.cacheMu.RUnlock()
		return s.cache, nil
	}
	s.cacheMu.RUnlock()

	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if s.cache != nil && time.Now().Before(s.cacheUntil) {
		return s.cache, nil
	}

	dash, err := s.build(ctx)
	if err != nil {
		return nil, err
	}

	s.cache = dash
	s.cacheUntil = time.Now().Add(1 * time.Minute)
	return dash, nil
}

func (s *DashboardService) Invalidate() {
	s.cacheMu.Lock()
	s.cache = nil
	s.cacheMu.Unlock()
}

func (s *DashboardService) build(ctx context.Context) (*Dashboard, error) {
	settings, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	categories, err := s.categoryRepo.List(ctx, false)
	if err != nil {
		return nil, err
	}

	sd := NewStudyDay(s.loc, settings.RolloverHour)
	today := sd.Now()

	monthsStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location()).AddDate(0, -11, 0)
	queryStart := monthsStart

	records, err := s.recordRepo.ListByDateRange(ctx, FormatDate(queryStart), FormatDate(today))
	if err != nil {
		return nil, err
	}

	totals := totalsByDate(records)
	todayBreakdown, todayMinutes := categoryBreakdown(aggregateByDate(records)[FormatDate(today)], categories)

	now := time.Now().In(s.loc)
	isShame := todayMinutes == 0 && now.Hour() >= settings.ShameHour

	dailyStats := DailyStats(records, categories, today, timelineDays)

	timelineStart := today.AddDate(0, 0, -(timelineDays - 1))
	publicNotes, err := s.dailyNoteRepo.ListPublicByDateRange(ctx, FormatDate(timelineStart), FormatDate(today))
	if err != nil {
		return nil, err
	}
	timeline := buildTimeline(dailyStats, publicNotes, settings.StartDate)

	return &Dashboard{
		DisplayName:     settings.DisplayName,
		Timezone:        settings.Timezone,
		TargetMinutes:   settings.TargetMinutes,
		Today:           FormatDate(today),
		TodayMinutes:    todayMinutes,
		TodayByCategory: todayBreakdown,
		Achieved:        settings.TargetMinutes > 0 && todayMinutes >= settings.TargetMinutes,
		IsShame:         isShame,
		CurrentStreak:   CurrentStreak(totals, today),
		LongestStreak:   LongestStreak(totals, monthsStart, today),
		Timeline:        timeline,
		DailyStats:      dailyStats,
		WeeklyStats:     WeeklyStats(records, categories, today, 12),
		MonthlyStats:    MonthlyStats(records, categories, today, 12),
		Categories:      categories,
		GeneratedAt:     time.Now(),
	}, nil
}

func buildTimeline(daily []PeriodStat, publicNotes []model.DailyNote, startDate string) []DayDetail {
	noteByDate := make(map[string]string, len(publicNotes))
	for _, n := range publicNotes {
		noteByDate[n.StudyDate] = n.Body
	}

	timeline := make([]DayDetail, 0, len(daily))
	for i := len(daily) - 1; i >= 0; i-- {
		d := daily[i]
		if startDate != "" && d.Key < startDate {
			continue
		}
		body, ok := noteByDate[d.Key]
		timeline = append(timeline, DayDetail{
			Date:       d.Key,
			Label:      d.Label,
			Minutes:    d.Minutes,
			ByCategory: d.ByCategory,
			Note:       body,
			HasNote:    ok && body != "",
			IsZero:     d.Minutes == 0,
		})
	}
	return timeline
}
