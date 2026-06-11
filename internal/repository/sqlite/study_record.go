package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/furu04/openthewindow/internal/model"
	"github.com/furu04/openthewindow/internal/repository"
)

type StudyRecordRepository struct {
	db *sql.DB
}

func NewStudyRecordRepository(db *sql.DB) *StudyRecordRepository {
	return &StudyRecordRepository{db: db}
}

const studyRecordSelect = `
	SELECT sr.id, sr.category_id, sr.study_date, sr.duration_seconds, sr.note, sr.created_at,
	       c.name, c.color
	FROM study_records sr
	JOIN categories c ON c.id = sr.category_id`

func (r *StudyRecordRepository) List(ctx context.Context, filter repository.StudyRecordFilter) ([]model.StudyRecord, int, error) {
	var conditions []string
	var args []any

	if filter.CategoryID != nil {
		conditions = append(conditions, "sr.category_id = ?")
		args = append(args, *filter.CategoryID)
	}
	if filter.From != "" {
		conditions = append(conditions, "sr.study_date >= ?")
		args = append(args, filter.From)
	}
	if filter.To != "" {
		conditions = append(conditions, "sr.study_date <= ?")
		args = append(args, filter.To)
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	countQuery := "SELECT COUNT(1) FROM study_records sr" + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := studyRecordSelect + where + " ORDER BY sr.study_date DESC, sr.id DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d OFFSET %d", filter.Limit, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records, err := scanStudyRecords(rows)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (r *StudyRecordRepository) Get(ctx context.Context, id int64) (*model.StudyRecord, error) {
	row := r.db.QueryRowContext(ctx, studyRecordSelect+" WHERE sr.id = ?", id)
	var rec model.StudyRecord
	var createdAt string
	if err := row.Scan(&rec.ID, &rec.CategoryID, &rec.StudyDate, &rec.DurationSeconds, &rec.Note, &createdAt,
		&rec.CategoryName, &rec.CategoryColor); err != nil {
		return nil, err
	}
	rec.CreatedAt = parseTime(createdAt)
	return &rec, nil
}

func (r *StudyRecordRepository) Create(ctx context.Context, rec *model.StudyRecord) error {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO study_records (category_id, study_date, duration_seconds, note, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		rec.CategoryID, rec.StudyDate, rec.DurationSeconds, rec.Note, nowString())
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	rec.ID = id
	return nil
}

func (r *StudyRecordRepository) Update(ctx context.Context, rec *model.StudyRecord) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE study_records
		SET category_id = ?, study_date = ?, duration_seconds = ?, note = ?
		WHERE id = ?`,
		rec.CategoryID, rec.StudyDate, rec.DurationSeconds, rec.Note, rec.ID)
	return err
}

func (r *StudyRecordRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM study_records WHERE id = ?`, id)
	return err
}

func (r *StudyRecordRepository) ListByDateRange(ctx context.Context, from, to string) ([]model.StudyRecord, error) {
	rows, err := r.db.QueryContext(ctx, studyRecordSelect+`
		WHERE sr.study_date >= ? AND sr.study_date <= ?
		ORDER BY sr.study_date ASC, sr.id ASC`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStudyRecords(rows)
}

func (r *StudyRecordRepository) TotalsByDate(ctx context.Context, from, to string) (map[string]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT study_date, SUM(duration_seconds)
		FROM study_records
		WHERE study_date >= ? AND study_date <= ?
		GROUP BY study_date`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make(map[string]int)
	for rows.Next() {
		var date string
		var total int
		if err := rows.Scan(&date, &total); err != nil {
			return nil, err
		}
		totals[date] = total
	}
	return totals, rows.Err()
}

func scanStudyRecords(rows *sql.Rows) ([]model.StudyRecord, error) {
	var records []model.StudyRecord
	for rows.Next() {
		var rec model.StudyRecord
		var createdAt string
		if err := rows.Scan(&rec.ID, &rec.CategoryID, &rec.StudyDate, &rec.DurationSeconds, &rec.Note, &createdAt,
			&rec.CategoryName, &rec.CategoryColor); err != nil {
			return nil, err
		}
		rec.CreatedAt = parseTime(createdAt)
		records = append(records, rec)
	}
	return records, rows.Err()
}
