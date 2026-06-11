package handler

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/furu04/openthewindow/internal/repository"
	"github.com/furu04/openthewindow/internal/service"
)

type APIHandler struct {
	dashboard    *service.DashboardService
	settingsRepo repository.SettingsRepository
	logger       *slog.Logger
}

func NewAPIHandler(dashboard *service.DashboardService, settingsRepo repository.SettingsRepository, logger *slog.Logger) *APIHandler {
	return &APIHandler{
		dashboard:    dashboard,
		settingsRepo: settingsRepo,
		logger:       logger,
	}
}

func (h *APIHandler) Gate() gin.HandlerFunc {
	return func(c *gin.Context) {
		settings, err := h.settingsRepo.Get(c.Request.Context())
		if err != nil {
			h.logger.Error("api gate: get settings", "error", err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		if !settings.APIEnabled {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		applyCORS(c, settings.APIAllowedOrigins)

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func (h *APIHandler) Index(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version": "v1",
		"endpoints": gin.H{
			"profile":  "/api/v1/profile",
			"stats":    "/api/v1/stats",
			"timeline": "/api/v1/timeline",
		},
	})
}

func (h *APIHandler) Profile(c *gin.Context) {
	dash, ok := h.build(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, apiProfileResponse{
		DisplayName:   dash.DisplayName,
		Timezone:      dash.Timezone,
		TargetMinutes: dash.TargetMinutes,
		GeneratedAt:   dash.GeneratedAt.UTC().Format(time.RFC3339),
		Today: apiToday{
			Date:       dash.Today,
			Minutes:    dash.TodayMinutes,
			Achieved:   dash.Achieved,
			IsShame:    dash.IsShame,
			ByCategory: toAPICategories(dash.TodayByCategory),
		},
		Streak: apiStreak{
			Current: dash.CurrentStreak,
			Longest: dash.LongestStreak,
		},
	})
}

func (h *APIHandler) Stats(c *gin.Context) {
	dash, ok := h.build(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, apiStatsResponse{
		GeneratedAt: dash.GeneratedAt.UTC().Format(time.RFC3339),
		Daily:       toAPISeries(dash.DailyStats),
		Weekly:      toAPISeries(dash.WeeklyStats),
		Monthly:     toAPISeries(dash.MonthlyStats),
	})
}

func (h *APIHandler) Timeline(c *gin.Context) {
	dash, ok := h.build(c)
	if !ok {
		return
	}
	days := make([]apiTimelineDay, 0, len(dash.Timeline))
	for _, d := range dash.Timeline {
		day := apiTimelineDay{
			Date:       d.Date,
			Label:      d.Label,
			Minutes:    d.Minutes,
			IsZero:     d.IsZero,
			ByCategory: toAPICategories(d.ByCategory),
		}
		if d.HasNote {
			day.Note = d.Note
		}
		days = append(days, day)
	}
	c.JSON(http.StatusOK, apiTimelineResponse{
		GeneratedAt: dash.GeneratedAt.UTC().Format(time.RFC3339),
		Days:        days,
	})
}

func (h *APIHandler) build(c *gin.Context) (*service.Dashboard, bool) {
	dash, err := h.dashboard.Build(c.Request.Context())
	if err != nil {
		h.logger.Error("api: build dashboard", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return nil, false
	}
	return dash, true
}

type apiCategoryMinutes struct {
	Name    string `json:"name"`
	Color   string `json:"color"`
	Minutes int    `json:"minutes"`
}

type apiToday struct {
	Date       string               `json:"date"`
	Minutes    int                  `json:"minutes"`
	Achieved   bool                 `json:"achieved"`
	IsShame    bool                 `json:"is_shame"`
	ByCategory []apiCategoryMinutes `json:"by_category"`
}

type apiStreak struct {
	Current int `json:"current"`
	Longest int `json:"longest"`
}

type apiProfileResponse struct {
	DisplayName   string    `json:"display_name"`
	Timezone      string    `json:"timezone"`
	TargetMinutes int       `json:"target_minutes"`
	GeneratedAt   string    `json:"generated_at"`
	Today         apiToday  `json:"today"`
	Streak        apiStreak `json:"streak"`
}

type apiSeries struct {
	Label      string               `json:"label"`
	Key        string               `json:"key"`
	Total      int                  `json:"total"`
	Categories []apiCategoryMinutes `json:"categories"`
}

type apiStatsResponse struct {
	GeneratedAt string      `json:"generated_at"`
	Daily       []apiSeries `json:"daily"`
	Weekly      []apiSeries `json:"weekly"`
	Monthly     []apiSeries `json:"monthly"`
}

type apiTimelineDay struct {
	Date       string               `json:"date"`
	Label      string               `json:"label"`
	Minutes    int                  `json:"minutes"`
	IsZero     bool                 `json:"is_zero"`
	Note       string               `json:"note,omitempty"`
	ByCategory []apiCategoryMinutes `json:"by_category"`
}

type apiTimelineResponse struct {
	GeneratedAt string           `json:"generated_at"`
	Days        []apiTimelineDay `json:"days"`
}

func toAPICategories(in []service.CategoryMinutes) []apiCategoryMinutes {
	out := make([]apiCategoryMinutes, 0, len(in))
	for _, c := range in {
		out = append(out, apiCategoryMinutes{Name: c.CategoryName, Color: c.CategoryColor, Minutes: c.Minutes})
	}
	return out
}

func toAPISeries(stats []service.PeriodStat) []apiSeries {
	out := make([]apiSeries, 0, len(stats))
	for _, s := range stats {
		out = append(out, apiSeries{
			Label:      s.Label,
			Key:        s.Key,
			Total:      s.Minutes,
			Categories: toAPICategories(s.ByCategory),
		})
	}
	return out
}

func applyCORS(c *gin.Context, allowed string) {
	origin := c.GetHeader("Origin")
	if origin == "" {
		return
	}

	origins := parseOrigins(allowed)
	if len(origins) == 0 {
		return
	}

	allowAll := false
	matched := false
	for _, o := range origins {
		if o == "*" {
			allowAll = true
			break
		}
		if o == origin {
			matched = true
			break
		}
	}

	switch {
	case allowAll:
		c.Header("Access-Control-Allow-Origin", "*")
	case matched:
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Vary", "Origin")
	default:
		return
	}

	c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Content-Type")
	c.Header("Access-Control-Max-Age", "600")
}

func parseOrigins(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
