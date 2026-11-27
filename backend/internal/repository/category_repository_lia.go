package repository

import (
	"context"
	"database/sql"
	"time"

	"task-management-system/internal/model"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, cat *model.Category) (int64, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO categories (user_id, name)
		VALUES (?, ?)
	`

	res, err := r.db.ExecContext(qCtx, query, cat.UserID, cat.Name)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *CategoryRepository) FindAllByUserID(ctx context.Context, userID int64) ([]model.Category, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT id, user_id, name, created_at, updated_at
		FROM categories
		WHERE user_id = ?
		ORDER BY id DESC
	`

	rows, err := r.db.QueryContext(qCtx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []model.Category
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if categories == nil {
		categories = []model.Category{}
	}

	return categories, nil
}

func (r *CategoryRepository) FindByID(ctx context.Context, id int64) (*model.Category, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT id, user_id, name, created_at, updated_at
		FROM categories
		WHERE id = ?
		LIMIT 1
	`

	var c model.Category
	err := r.db.QueryRowContext(qCtx, query, id).Scan(
		&c.ID,
		&c.UserID,
		&c.Name,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &c, nil
}

func (r *CategoryRepository) Update(ctx context.Context, cat *model.Category) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		UPDATE categories
		SET name = ?
		WHERE id = ? AND user_id = ?
	`

	_, err := r.db.ExecContext(qCtx, query, cat.Name, cat.ID, cat.UserID)
	return err
}

func (r *CategoryRepository) Delete(ctx context.Context, id int64, userID int64) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		DELETE FROM categories
		WHERE id = ? AND user_id = ?
	`

	_, err := r.db.ExecContext(qCtx, query, id, userID)
	return err
}

func (r *CategoryRepository) CountTasksByCategoryID(ctx context.Context, categoryID int64) (int64, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `SELECT COUNT(*) FROM tasks WHERE category_id = ?`
	var count int64
	if err := r.db.QueryRowContext(qCtx, query, categoryID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// FindAccessibleByID mengembalikan kategori jika milik user sendiri.
func (r *CategoryRepository) FindAccessibleByID(ctx context.Context, id int64, userID int64) (*model.Category, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT id, user_id, name, created_at, updated_at
		FROM categories
		WHERE id = ? AND user_id = ?
		LIMIT 1
	`

	var c model.Category
	err := r.db.QueryRowContext(qCtx, query, id, userID).Scan(
		&c.ID,
		&c.UserID,
		&c.Name,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &c, nil
}