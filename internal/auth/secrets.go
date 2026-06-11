package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/furu04/openthewindow/internal/repository"
)

func ResolveSecrets(ctx context.Context, repo repository.SettingsRepository, sessionEnv, csrfEnv string) (sessionKey, csrfKey []byte, generated bool, err error) {
	settings, err := repo.Get(ctx)
	if err != nil {
		return nil, nil, false, err
	}

	sessionKey, newSessionStored, err := resolveSecret(sessionEnv, settings.SessionSecret)
	if err != nil {
		return nil, nil, false, fmt.Errorf("session secret: %w", err)
	}
	csrfKey, newCSRFStored, err := resolveSecret(csrfEnv, settings.CSRFSecret)
	if err != nil {
		return nil, nil, false, fmt.Errorf("csrf secret: %w", err)
	}

	if newSessionStored != settings.SessionSecret || newCSRFStored != settings.CSRFSecret {
		settings.SessionSecret = newSessionStored
		settings.CSRFSecret = newCSRFStored
		if err := repo.Update(ctx, settings); err != nil {
			return nil, nil, false, err
		}
		generated = true
	}

	return sessionKey, csrfKey, generated, nil
}

func resolveSecret(envVal, stored string) (key []byte, newStored string, err error) {
	if envVal != "" {
		sum := sha256.Sum256([]byte(envVal))
		return sum[:], stored, nil
	}
	if stored != "" {
		key, err := hex.DecodeString(stored)
		if err != nil {
			return nil, "", fmt.Errorf("invalid stored secret: %w", err)
		}
		return key, stored, nil
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", err
	}
	return raw, hex.EncodeToString(raw), nil
}
