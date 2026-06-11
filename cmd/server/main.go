package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"

	"github.com/furu04/openthewindow/internal/auth"
	"github.com/furu04/openthewindow/internal/config"
	"github.com/furu04/openthewindow/internal/db"
	"github.com/furu04/openthewindow/internal/handler"
	"github.com/furu04/openthewindow/internal/middleware"
	"github.com/furu04/openthewindow/internal/repository/sqlite"
	"github.com/furu04/openthewindow/internal/service"
	"github.com/furu04/openthewindow/web"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)

	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		logger.Error("create database directory", "error", err)
		os.Exit(1)
	}

	conn, err := db.Open(cfg.DatabasePath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	if err := db.Migrate(conn); err != nil {
		logger.Error("migrate database", "error", err)
		os.Exit(1)
	}

	settingsRepo := sqlite.NewSettingsRepository(conn)
	categoryRepo := sqlite.NewCategoryRepository(conn)
	recordRepo := sqlite.NewStudyRecordRepository(conn)
	dailyNoteRepo := sqlite.NewDailyNoteRepository(conn)

	ctx := context.Background()

	sessionSecret, csrfSecret, generated, err := auth.ResolveSecrets(ctx, settingsRepo, cfg.SessionSecretEnv, cfg.CSRFSecretEnv)
	if err != nil {
		logger.Error("resolve secrets", "error", err)
		os.Exit(1)
	}
	if generated {
		logger.Info("generated and persisted session/csrf secrets")
	}

	settings, err := settingsRepo.Get(ctx)
	if err != nil {
		logger.Error("get settings", "error", err)
		os.Exit(1)
	}

	var setupToken string
	if settings.AdminUsername == "" {
		setupToken, err = auth.GenerateToken(24)
		if err != nil {
			logger.Error("generate setup token", "error", err)
			os.Exit(1)
		}
		logger.Warn("admin account not configured, complete setup to continue", "setup_url", cfg.PublicURL+"/admin/setup?token="+setupToken)
	}

	dashboardService := service.NewDashboardService(settingsRepo, categoryRepo, recordRepo, dailyNoteRepo, cfg.Timezone)

	ogImage, err := service.NewOGImageRenderer(cfg.OGFontRegular, cfg.OGFontBold)
	if err != nil {
		logger.Error("init og image renderer", "error", err)
		os.Exit(1)
	}

	tmpl, err := handler.LoadTemplates()
	if err != nil {
		logger.Error("load templates", "error", err)
		os.Exit(1)
	}

	sessionStore := auth.NewSessionStore(sessionSecret, cfg.SessionSecure)

	publicHandler := handler.NewPublicHandler(tmpl, dashboardService, ogImage, cfg, logger)
	adminHandler := handler.NewAdminHandler(tmpl, settingsRepo, categoryRepo, recordRepo, dailyNoteRepo, dashboardService, sessionStore, cfg, logger, setupToken)
	apiHandler := handler.NewAPIHandler(dashboardService, settingsRepo, logger)

	router := newRouter(cfg, logger, sessionStore, csrfSecret, publicHandler, adminHandler, apiHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}

func newRouter(cfg *config.Config, logger *slog.Logger, sessionStore sessions.Store, csrfSecret []byte, publicHandler *handler.PublicHandler, adminHandler *handler.AdminHandler, apiHandler *handler.APIHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		logger.Error("set trusted proxies", "error", err)
		os.Exit(1)
	}
	router.Use(gin.Recovery())
	router.Use(middleware.Logging(logger))
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CSRF(csrfSecret, cfg.SessionSecure))

	staticFS, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		logger.Error("load static assets", "error", err)
		os.Exit(1)
	}
	router.StaticFS("/static", http.FS(staticFS))

	router.GET("/healthz", handler.Healthz)

	publicLimiter := middleware.NewRateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst)
	loginLimiter := middleware.NewRateLimiter(cfg.LoginRateLimit, cfg.LoginRateBurst)
	requireAuth := middleware.RequireAuth(sessionStore)

	router.GET("/", publicLimiter.Middleware(), publicHandler.Profile)
	router.GET("/og.png", publicLimiter.Middleware(), publicHandler.OGImage)

	api := router.Group("/api/v1", publicLimiter.Middleware(), apiHandler.Gate())
	api.GET("", apiHandler.Index)
	api.GET("/profile", apiHandler.Profile)
	api.GET("/stats", apiHandler.Stats)
	api.GET("/timeline", apiHandler.Timeline)
	api.OPTIONS("", func(*gin.Context) {})
	api.OPTIONS("/profile", func(*gin.Context) {})
	api.OPTIONS("/stats", func(*gin.Context) {})
	api.OPTIONS("/timeline", func(*gin.Context) {})

	admin := router.Group("/admin")
	admin.GET("/setup", loginLimiter.Middleware(), adminHandler.SetupForm)
	admin.POST("/setup", loginLimiter.Middleware(), adminHandler.SetupSubmit)
	admin.GET("/login", adminHandler.LoginForm)
	admin.POST("/login", loginLimiter.Middleware(), adminHandler.Login)
	admin.POST("/logout", requireAuth, adminHandler.Logout)

	admin.GET("", requireAuth, adminHandler.RecordsList)
	admin.POST("/records", requireAuth, adminHandler.RecordCreate)
	admin.GET("/records/:id/edit", requireAuth, adminHandler.RecordEditForm)
	admin.POST("/records/:id", requireAuth, adminHandler.RecordUpdate)
	admin.POST("/records/:id/delete", requireAuth, adminHandler.RecordDelete)

	admin.GET("/notes", requireAuth, adminHandler.DailyNotesList)
	admin.POST("/notes", requireAuth, adminHandler.DailyNoteSave)
	admin.POST("/notes/:date/delete", requireAuth, adminHandler.DailyNoteDelete)

	admin.GET("/categories", requireAuth, adminHandler.CategoriesList)
	admin.POST("/categories", requireAuth, adminHandler.CategoryCreate)
	admin.POST("/categories/:id", requireAuth, adminHandler.CategoryUpdate)
	admin.POST("/categories/:id/archive", requireAuth, adminHandler.CategoryArchive)
	admin.POST("/categories/:id/restore", requireAuth, adminHandler.CategoryRestore)

	admin.GET("/settings", requireAuth, adminHandler.SettingsForm)
	admin.POST("/settings", requireAuth, adminHandler.SettingsUpdate)

	return router
}
