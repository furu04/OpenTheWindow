package handler

import (
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"
	"github.com/gorilla/sessions"

	"github.com/furu04/openthewindow/internal/auth"
	"github.com/furu04/openthewindow/internal/config"
	"github.com/furu04/openthewindow/internal/repository"
	"github.com/furu04/openthewindow/internal/service"
)

type AdminHandler struct {
	tmpl          *template.Template
	settingsRepo  repository.SettingsRepository
	categoryRepo  repository.CategoryRepository
	recordRepo    repository.StudyRecordRepository
	dailyNoteRepo repository.DailyNoteRepository
	dashboard     *service.DashboardService
	sessionStore  sessions.Store
	cfg           *config.Config
	loc           *time.Location
	logger        *slog.Logger
	setupToken    string
}

func NewAdminHandler(
	tmpl *template.Template,
	settingsRepo repository.SettingsRepository,
	categoryRepo repository.CategoryRepository,
	recordRepo repository.StudyRecordRepository,
	dailyNoteRepo repository.DailyNoteRepository,
	dashboard *service.DashboardService,
	sessionStore sessions.Store,
	cfg *config.Config,
	logger *slog.Logger,
	setupToken string,
) *AdminHandler {
	return &AdminHandler{
		tmpl:          tmpl,
		settingsRepo:  settingsRepo,
		categoryRepo:  categoryRepo,
		recordRepo:    recordRepo,
		dailyNoteRepo: dailyNoteRepo,
		dashboard:     dashboard,
		sessionStore:  sessionStore,
		cfg:           cfg,
		loc:           cfg.Timezone,
		logger:        logger,
		setupToken:    setupToken,
	}
}

func (h *AdminHandler) render(c *gin.Context, name string, data gin.H) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(c.Writer, name, data); err != nil {
		h.logger.Error("render template", "template", name, "error", err)
	}
}

func (h *AdminHandler) LoginForm(c *gin.Context) {
	if auth.IsAuthenticated(h.sessionStore, c.Request) {
		c.Redirect(http.StatusSeeOther, "/admin")
		return
	}

	settings, err := h.settingsRepo.Get(c.Request.Context())
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	h.render(c, "admin_login", gin.H{
		"Meta":          PageMeta{Title: "ログイン - OpenTheWindow Admin"},
		"CSRFField":     csrf.TemplateField(c.Request),
		"SetupRequired": settings.AdminUsername == "",
	})
}

func (h *AdminHandler) Login(c *gin.Context) {
	ctx := c.Request.Context()
	username := c.PostForm("username")
	password := c.PostForm("password")

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	validUser := settings.AdminUsername != "" && username == settings.AdminUsername
	validPass, _ := auth.VerifyPassword(password, settings.AdminPasswordHash)

	if !validUser || !validPass {
		c.Status(http.StatusUnauthorized)
		h.render(c, "admin_login", gin.H{
			"Meta":          PageMeta{Title: "ログイン - OpenTheWindow Admin"},
			"CSRFField":     csrf.TemplateField(c.Request),
			"Error":         "ユーザー名またはパスワードが正しくありません。",
			"SetupRequired": settings.AdminUsername == "",
		})
		return
	}

	if err := auth.Login(h.sessionStore, c.Request, c.Writer); err != nil {
		h.logger.Error("session login", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusSeeOther, "/admin")
}

func (h *AdminHandler) Logout(c *gin.Context) {
	if err := auth.Logout(h.sessionStore, c.Request, c.Writer); err != nil {
		h.logger.Error("session logout", "error", err)
	}
	c.Redirect(http.StatusSeeOther, "/admin/login")
}

func (h *AdminHandler) flashAndRedirect(c *gin.Context, message, location string) {
	if err := auth.AddFlash(h.sessionStore, c.Request, c.Writer, message); err != nil {
		h.logger.Error("add flash", "error", err)
	}
	c.Redirect(http.StatusSeeOther, location)
}
