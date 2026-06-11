package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port             string
	PublicURL        string
	DatabasePath     string
	Timezone         *time.Location
	TimezoneName     string
	RolloverHour     int
	SessionSecretEnv string
	CSRFSecretEnv    string
	SessionSecure    bool
	LogLevel         slog.Level
	RateLimitRPS     float64
	RateLimitBurst   int
	LoginRateLimit   float64
	LoginRateBurst   int
	OGFontRegular    string
	OGFontBold       string
	TrustedProxies   []string
}

func Load() (*Config, error) {
	tzName := getEnv("APP_TIMEZONE", "Asia/Tokyo")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return nil, fmt.Errorf("invalid APP_TIMEZONE %q: %w", tzName, err)
	}

	rolloverHour, err := strconv.Atoi(getEnv("APP_DEFAULT_ROLLOVER_HOUR", "4"))
	if err != nil || rolloverHour < 0 || rolloverHour > 23 {
		return nil, fmt.Errorf("invalid APP_DEFAULT_ROLLOVER_HOUR: must be 0-23")
	}

	sessionSecure := getEnv("SESSION_SECURE", "true") == "true"

	level := slog.LevelInfo
	switch getEnv("LOG_LEVEL", "info") {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	rps, _ := strconv.ParseFloat(getEnv("RATE_LIMIT_RPS", "5"), 64)
	burst, _ := strconv.Atoi(getEnv("RATE_LIMIT_BURST", "20"))
	loginRps, _ := strconv.ParseFloat(getEnv("LOGIN_RATE_LIMIT_RPS", "0.2"), 64)
	loginBurst, _ := strconv.Atoi(getEnv("LOGIN_RATE_LIMIT_BURST", "5"))

	trustedProxies := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))

	return &Config{
		Port:             getEnv("APP_PORT", getEnv("PORT", "8080")),
		PublicURL:        getEnv("APP_PUBLIC_URL", "http://localhost:8080"),
		DatabasePath:     getEnv("DB_PATH", "./data/openthewindow.db"),
		Timezone:         loc,
		TimezoneName:     tzName,
		RolloverHour:     rolloverHour,
		SessionSecretEnv: os.Getenv("SESSION_SECRET"),
		CSRFSecretEnv:    os.Getenv("CSRF_SECRET"),
		SessionSecure:    sessionSecure,
		LogLevel:         level,
		RateLimitRPS:     rps,
		RateLimitBurst:   burst,
		LoginRateLimit:   loginRps,
		LoginRateBurst:   loginBurst,
		OGFontRegular:    os.Getenv("OG_FONT_REGULAR_PATH"),
		OGFontBold:       os.Getenv("OG_FONT_BOLD_PATH"),
		TrustedProxies:   trustedProxies,
	}, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func parseTrustedProxies(s string) []string {
	fields := strings.Split(s, ",")
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
