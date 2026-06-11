package handler

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"

	"github.com/furu04/openthewindow/internal/auth"
)

func (h *AdminHandler) validSetupToken(token string) bool {
	if h.setupToken == "" || token == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(h.setupToken)) == 1
}

func (h *AdminHandler) SetupForm(c *gin.Context) {
	ctx := c.Request.Context()

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	if settings.AdminUsername != "" {
		c.Redirect(http.StatusSeeOther, "/admin/login")
		return
	}

	token := c.Query("token")
	if !h.validSetupToken(token) {
		c.Status(http.StatusNotFound)
		return
	}

	h.render(c, "admin_setup", gin.H{
		"Meta":      PageMeta{Title: "初期セットアップ - OpenTheWindow Admin"},
		"CSRFField": csrf.TemplateField(c.Request),
		"Token":     token,
	})
}

func (h *AdminHandler) SetupSubmit(c *gin.Context) {
	ctx := c.Request.Context()

	settings, err := h.settingsRepo.Get(ctx)
	if err != nil {
		h.logger.Error("get settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	if settings.AdminUsername != "" {
		c.Redirect(http.StatusSeeOther, "/admin/login")
		return
	}

	token := c.PostForm("token")
	if !h.validSetupToken(token) {
		c.Status(http.StatusNotFound)
		return
	}

	usernameInput := c.PostForm("username")

	username, err := validateAdminUsername(usernameInput)
	if err != nil {
		c.Status(http.StatusUnprocessableEntity)
		h.render(c, "admin_setup", gin.H{
			"Meta":      PageMeta{Title: "初期セットアップ - OpenTheWindow Admin"},
			"CSRFField": csrf.TemplateField(c.Request),
			"Token":     token,
			"Username":  usernameInput,
			"Error":     err.Error(),
		})
		return
	}

	password := c.PostForm("password")
	confirm := c.PostForm("password_confirm")
	if err := validateAdminPassword(password, confirm); err != nil {
		c.Status(http.StatusUnprocessableEntity)
		h.render(c, "admin_setup", gin.H{
			"Meta":      PageMeta{Title: "初期セットアップ - OpenTheWindow Admin"},
			"CSRFField": csrf.TemplateField(c.Request),
			"Token":     token,
			"Username":  usernameInput,
			"Error":     err.Error(),
		})
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		h.logger.Error("hash password", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	settings.AdminUsername = username
	settings.AdminPasswordHash = hash
	if err := h.settingsRepo.Update(ctx, settings); err != nil {
		h.logger.Error("update settings", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	if err := auth.Login(h.sessionStore, c.Request, c.Writer); err != nil {
		h.logger.Error("session login", "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Redirect(http.StatusSeeOther, "/admin")
}
