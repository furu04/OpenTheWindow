package handler

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/furu04/openthewindow/internal/config"
	"github.com/furu04/openthewindow/internal/service"
)

type PublicHandler struct {
	tmpl      *template.Template
	dashboard *service.DashboardService
	ogImage   *service.OGImageRenderer
	cfg       *config.Config
	logger    *slog.Logger

	ogCacheMu  sync.Mutex
	ogCache    []byte
	ogExpireAt time.Time
}

func NewPublicHandler(tmpl *template.Template, dashboard *service.DashboardService, ogImage *service.OGImageRenderer, cfg *config.Config, logger *slog.Logger) *PublicHandler {
	return &PublicHandler{
		tmpl:      tmpl,
		dashboard: dashboard,
		ogImage:   ogImage,
		cfg:       cfg,
		logger:    logger,
	}
}

func (h *PublicHandler) Profile(c *gin.Context) {
	dash, err := h.dashboard.Build(c.Request.Context())
	if err != nil {
		h.logger.Error("build dashboard", "error", err)
		c.String(http.StatusInternalServerError, "internal server error")
		return
	}

	displayName := dash.DisplayName
	if displayName == "" {
		displayName = "名称未設定"
	}

	meta := PageMeta{
		Title:        fmt.Sprintf("%s - OpenTheWindow", displayName),
		Description:  fmt.Sprintf("本日 %d 分・連続 %d 日", dash.TodayMinutes, dash.CurrentStreak),
		ImageURL:     h.cfg.PublicURL + "/og.png",
		CanonicalURL: h.cfg.PublicURL + "/",
	}

	data := gin.H{
		"Meta":      meta,
		"Dashboard": dash,
		"StatsData": buildChartData(dash),
		"ShareText": shareText(dash),
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(c.Writer, "profile", data); err != nil {
		h.logger.Error("render profile template", "error", err)
	}
}

func (h *PublicHandler) OGImage(c *gin.Context) {
	if img, ok := h.cachedOGImage(); ok {
		c.Header("Cache-Control", "public, max-age=300")
		c.Data(http.StatusOK, "image/png", img)
		return
	}

	dash, err := h.dashboard.Build(c.Request.Context())
	if err != nil {
		h.logger.Error("build dashboard for og image", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	img, err := h.ogImage.Render(dash)
	if err != nil {
		h.logger.Error("render og image", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	h.ogCacheMu.Lock()
	h.ogCache = img
	h.ogExpireAt = time.Now().Add(5 * time.Minute)
	h.ogCacheMu.Unlock()

	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, "image/png", img)
}

func (h *PublicHandler) cachedOGImage() ([]byte, bool) {
	h.ogCacheMu.Lock()
	defer h.ogCacheMu.Unlock()
	if h.ogCache != nil && time.Now().Before(h.ogExpireAt) {
		return h.ogCache, true
	}
	return nil, false
}

func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func shareText(d *service.Dashboard) string {
	name := d.DisplayName
	if name == "" {
		name = "名称未設定"
	}

	switch {
	case d.TodayMinutes == 0:
		return fmt.Sprintf("%s: 本日まだ 0 分。連続学習 %d 日を死守できるか…", name, d.CurrentStreak)
	case d.Achieved:
		return fmt.Sprintf("%s: 本日 %d 分 学習し、目標達成！（連続 %d 日）", name, d.TodayMinutes, d.CurrentStreak)
	default:
		return fmt.Sprintf("%s: 本日 %d 分 学習中（連続 %d 日）", name, d.TodayMinutes, d.CurrentStreak)
	}
}
