package model

import "time"

type Settings struct {
	ID                int64
	DisplayName       string
	TargetMinutes     int
	RolloverHour      int
	ShameHour         int
	StartDate         string
	Timezone          string
	APIEnabled        bool
	APIAllowedOrigins string
	AdminUsername     string
	AdminPasswordHash string
	SessionSecret     string
	CSRFSecret        string
	UpdatedAt         time.Time
}

type Category struct {
	ID         int64
	Name       string
	Color      string
	ArchivedAt *time.Time
	CreatedAt  time.Time
}

func (c Category) IsArchived() bool {
	return c.ArchivedAt != nil
}

type StudyRecord struct {
	ID              int64
	CategoryID      int64
	StudyDate       string
	DurationSeconds int
	Note            string
	CreatedAt       time.Time

	CategoryName  string
	CategoryColor string
}

type DailyNote struct {
	StudyDate string
	Body      string
	IsPublic  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
