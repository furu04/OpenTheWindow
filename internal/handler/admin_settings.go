package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"

	"github.com/furu04/openthewindow/internal/auth"
)

func (h *AdminHandler) SettingsForm(c *gin.Context) {
	ctx := c.Request.Context()

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	h.render(c, "admin_settings", gin.H{
		"Meta":      PageMeta{Title: "設定 - OpenTheWindow Admin"},
		"CSRFField": csrf.TemplateField(c.Request),
		"Flashes":   auth.PopFlashes(h.sessionStore, c.Request, c.Writer),
		"Settings":  settings,
		"Timezone":  h.cfg.TimezoneName,
		"PublicURL": h.cfg.PublicURL,
	})
}

func (h *AdminHandler) SettingsUpdate(c *gin.Context) {
	ctx := c.Request.Context()

	displayName, err := validateDisplayName(c.PostForm("display_name"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/settings")
		return
	}

	targetMinutes, err := parseTargetMinutes(c.PostForm("target_minutes"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/settings")
		return
	}

	rolloverHour, err := parseRolloverHour(c.PostForm("rollover_hour"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/settings")
		return
	}

	shameHour, err := parseShameHour(c.PostForm("shame_hour"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/settings")
		return
	}

	startDate, err := parseStartDate(c.PostForm("start_date"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/settings")
		return
	}

	allowedOrigins, err := parseAllowedOrigins(c.PostForm("api_allowed_origins"))
	if err != nil {
		h.flashAndRedirect(c, err.Error(), "/admin/settings")
		return
	}

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	settings.DisplayName = displayName
	settings.TargetMinutes = targetMinutes
	settings.RolloverHour = rolloverHour
	settings.ShameHour = shameHour
	settings.StartDate = startDate
	settings.APIEnabled = c.PostForm("api_enabled") != ""
	settings.APIAllowedOrigins = allowedOrigins

	if err := h.settingsRepo.Update(ctx, settings); err != nil {
		h.logger.Error("update settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	h.dashboard.Invalidate()

	h.flashAndRedirect(c, "設定を更新しました。", "/admin/settings")
}
