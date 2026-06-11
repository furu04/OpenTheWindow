package config

import (
	"testing"
)

func TestLoad_SecretsAreOptional(t *testing.T) {
	t.Setenv("SESSION_SECURE", "")
	t.Setenv("SESSION_SECRET", "")
	t.Setenv("CSRF_SECRET", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if !cfg.SessionSecure {
		t.Error("SessionSecure = false, want true (default)")
	}
	if cfg.SessionSecretEnv != "" || cfg.CSRFSecretEnv != "" {
		t.Errorf("SessionSecretEnv/CSRFSecretEnv should be empty when unset, got %q/%q", cfg.SessionSecretEnv, cfg.CSRFSecretEnv)
	}
}

func TestLoad_SecretEnvPassthrough(t *testing.T) {
	t.Setenv("SESSION_SECURE", "")
	t.Setenv("SESSION_SECRET", "session-secret-value")
	t.Setenv("CSRF_SECRET", "csrf-secret-value")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}
	if cfg.SessionSecretEnv != "session-secret-value" {
		t.Errorf("SessionSecretEnv = %q, want %q", cfg.SessionSecretEnv, "session-secret-value")
	}
	if cfg.CSRFSecretEnv != "csrf-secret-value" {
		t.Errorf("CSRFSecretEnv = %q, want %q", cfg.CSRFSecretEnv, "csrf-secret-value")
	}
}

func TestLoad_SessionSecureFalse(t *testing.T) {
	t.Setenv("SESSION_SECURE", "false")
	t.Setenv("SESSION_SECRET", "")
	t.Setenv("CSRF_SECRET", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want nil when SESSION_SECURE=false", err)
	}
	if cfg.SessionSecure {
		t.Error("SessionSecure = true, want false")
	}
}

func TestLoad_PortFallback(t *testing.T) {
	tests := []struct {
		name    string
		appPort string
		port    string
		want    string
	}{
		{"both unset defaults to 8080", "", "", "8080"},
		{"PORT used when APP_PORT unset", "", "9090", "9090"},
		{"APP_PORT takes precedence over PORT", "7070", "9090", "7070"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SESSION_SECURE", "false")
			t.Setenv("APP_PORT", tt.appPort)
			t.Setenv("PORT", tt.port)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() error = %v, want nil", err)
			}
			if cfg.Port != tt.want {
				t.Errorf("Port = %q, want %q", cfg.Port, tt.want)
			}
		})
	}
}
