package repository

import (
	"context"

	"github.com/furu04/openthewindow/internal/model"
)

type SettingsRepository interface {
	Get(ctx context.Context) (*model.Settings, error)
	Update(ctx context.Context, s *model.Settings) error
}

type CategoryRepository interface {
	List(ctx context.Context, includeArchived bool) ([]model.Category, error)
	Get(ctx context.Context, id int64) (*model.Category, error)
	Create(ctx context.Context, c *model.Category) error
	Update(ctx context.Context, c *model.Category) error
	Archive(ctx context.Context, id int64) error
	Restore(ctx context.Context, id int64) error
}

type StudyRecordFilter struct {
	CategoryID *int64
	From       string
	To         string
	Limit      int
	Offset     int
}

type StudyRecordRepository interface {
	List(ctx context.Context, filter StudyRecordFilter) ([]model.StudyRecord, int, error)
	Get(ctx context.Context, id int64) (*model.StudyRecord, error)
	Create(ctx context.Context, r *model.StudyRecord) error
	Update(ctx context.Context, r *model.StudyRecord) error
	Delete(ctx context.Context, id int64) error
	ListByDateRange(ctx context.Context, from, to string) ([]model.StudyRecord, error)
	TotalsByDate(ctx context.Context, from, to string) (map[string]int, error)
}

type DailyNoteRepository interface {
	Upsert(ctx context.Context, n *model.DailyNote) error
	Delete(ctx context.Context, studyDate string) error
	ListByDateRange(ctx context.Context, from, to string) ([]model.DailyNote, error)
	ListPublicByDateRange(ctx context.Context, from, to string) ([]model.DailyNote, error)
}
