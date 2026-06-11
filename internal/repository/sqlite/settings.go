package sqlite

import (
	"context"
	"database/sql"

	"github.com/furu04/openthewindow/internal/model"
)

type SettingsRepository struct {
	db *sql.DB
}

func NewSettingsRepository(db *sql.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

func (r *SettingsRepository) Get(ctx context.Context) (*model.Settings, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, display_name, target_minutes, rollover_hour, shame_hour, start_date, timezone, api_enabled, api_allowed_origins, admin_username, admin_password_hash, session_secret, csrf_secret, updated_at
		FROM settings WHERE id = 1`)

	var s model.Settings
	var updatedAt string
	if err := row.Scan(&s.ID, &s.DisplayName, &s.TargetMinutes, &s.RolloverHour, &s.ShameHour, &s.StartDate, &s.Timezone, &s.APIEnabled, &s.APIAllowedOrigins, &s.AdminUsername, &s.AdminPasswordHash, &s.SessionSecret, &s.CSRFSecret, &updatedAt); err != nil {
		return nil, err
	}
	s.UpdatedAt = parseTime(updatedAt)
	return &s, nil
}

func (r *SettingsRepository) Update(ctx context.Context, s *model.Settings) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE settings
		SET display_name = ?, target_minutes = ?, rollover_hour = ?, shame_hour = ?, start_date = ?, timezone = ?, api_enabled = ?, api_allowed_origins = ?, admin_username = ?, admin_password_hash = ?, session_secret = ?, csrf_secret = ?, updated_at = ?
		WHERE id = 1`,
		s.DisplayName, s.TargetMinutes, s.RolloverHour, s.ShameHour, s.StartDate, s.Timezone, s.APIEnabled, s.APIAllowedOrigins, s.AdminUsername, s.AdminPasswordHash, s.SessionSecret, s.CSRFSecret, nowString())
	return err
}
