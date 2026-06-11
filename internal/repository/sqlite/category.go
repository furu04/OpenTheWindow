package sqlite

import (
	"context"
	"database/sql"

	"github.com/furu04/openthewindow/internal/model"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List(ctx context.Context, includeArchived bool) ([]model.Category, error) {
	query := `SELECT id, name, color, archived_at, created_at FROM categories`
	if !includeArchived {
		query += ` WHERE archived_at IS NULL`
	}
	query += ` ORDER BY archived_at IS NOT NULL, name COLLATE NOCASE ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []model.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) Get(ctx context.Context, id int64) (*model.Category, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, name, color, archived_at, created_at FROM categories WHERE id = ?`, id)
	c, err := scanCategory(row)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) Create(ctx context.Context, c *model.Category) error {
	res, err := r.db.ExecContext(ctx, `INSERT INTO categories (name, color, created_at) VALUES (?, ?, ?)`,
		c.Name, c.Color, nowString())
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = id
	return nil
}

func (r *CategoryRepository) Update(ctx context.Context, c *model.Category) error {
	_, err := r.db.ExecContext(ctx, `UPDATE categories SET name = ?, color = ? WHERE id = ?`, c.Name, c.Color, c.ID)
	return err
}

func (r *CategoryRepository) Archive(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE categories SET archived_at = ? WHERE id = ? AND archived_at IS NULL`, nowString(), id)
	return err
}

func (r *CategoryRepository) Restore(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE categories SET archived_at = NULL WHERE id = ?`, id)
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCategory(row rowScanner) (model.Category, error) {
	var c model.Category
	var archivedAt, createdAt sql.NullString
	if err := row.Scan(&c.ID, &c.Name, &c.Color, &archivedAt, &createdAt); err != nil {
		return model.Category{}, err
	}
	if archivedAt.Valid {
		t := parseTime(archivedAt.String)
		c.ArchivedAt = &t
	}
	c.CreatedAt = parseTime(createdAt.String)
	return c, nil
}
