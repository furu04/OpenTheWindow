package sqlite

import (
	"context"
	"database/sql"

	"github.com/furu04/openthewindow/internal/model"
)

type DailyNoteRepository struct {
	db *sql.DB
}

func NewDailyNoteRepository(db *sql.DB) *DailyNoteRepository {
	return &DailyNoteRepository{db: db}
}

func (r *DailyNoteRepository) Upsert(ctx context.Context, n *model.DailyNote) error {
	now := nowString()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO daily_notes (study_date, body, is_public, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(study_date) DO UPDATE SET
			body = excluded.body,
			is_public = excluded.is_public,
			updated_at = excluded.updated_at`,
		n.StudyDate, n.Body, boolToInt(n.IsPublic), now, now)
	return err
}

func (r *DailyNoteRepository) Delete(ctx context.Context, studyDate string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM daily_notes WHERE study_date = ?`, studyDate)
	return err
}

func (r *DailyNoteRepository) ListByDateRange(ctx context.Context, from, to string) ([]model.DailyNote, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT study_date, body, is_public, created_at, updated_at
		FROM daily_notes
		WHERE study_date >= ? AND study_date <= ?
		ORDER BY study_date DESC`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDailyNotes(rows)
}

func (r *DailyNoteRepository) ListPublicByDateRange(ctx context.Context, from, to string) ([]model.DailyNote, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT study_date, body, is_public, created_at, updated_at
		FROM daily_notes
		WHERE is_public = 1 AND study_date >= ? AND study_date <= ?
		ORDER BY study_date DESC`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDailyNotes(rows)
}

func scanDailyNotes(rows *sql.Rows) ([]model.DailyNote, error) {
	var notes []model.DailyNote
	for rows.Next() {
		var n model.DailyNote
		var isPublic int
		var createdAt, updatedAt string
		if err := rows.Scan(&n.StudyDate, &n.Body, &isPublic, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		n.IsPublic = isPublic != 0
		n.CreatedAt = parseTime(createdAt)
		n.UpdatedAt = parseTime(updatedAt)
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
