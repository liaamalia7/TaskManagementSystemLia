package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"task-management-system/internal/model"
)

var ErrLastActiveAdmin = errors.New("minimal harus ada satu Admin aktif")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) (int64, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO users (name, email, password, role, is_active)
		VALUES (?, ?, ?, ?, ?)
	`

	res, err := r.db.ExecContext(qCtx, query,
		user.Name,
		user.Email,
		user.Password,
		user.Role,
		user.IsActive,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`

	var u model.User
	var createdAt sql.NullTime
	var updatedAt sql.NullTime

	err := r.db.QueryRowContext(qCtx, query, email).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.IsActive,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if createdAt.Valid {
		u.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		u.UpdatedAt = updatedAt.Time
	}

	return &u, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1
	`

	var u model.User
	var createdAt sql.NullTime
	var updatedAt sql.NullTime

	err := r.db.QueryRowContext(qCtx, query, id).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.IsActive,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if createdAt.Valid {
		u.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		u.UpdatedAt = updatedAt.Time
	}

	return &u, nil
}

func (r *UserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT id, name, email, role, is_active, created_at, updated_at
		FROM users
		ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(qCtx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var u model.User
		var createdAt sql.NullTime
		var updatedAt sql.NullTime

		if err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.Role,
			&u.IsActive,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, err
		}

		if createdAt.Valid {
			u.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			u.UpdatedAt = updatedAt.Time
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserRepository) UpdateActiveStatus(ctx context.Context, userID int64, isActive bool) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		UPDATE users
		SET is_active = ?
		WHERE id = ?
	`

	_, err := r.db.ExecContext(qCtx, query, isActive, userID)
	return err
}

func (r *UserRepository) UpdateRole(ctx context.Context, targetID int64, newRole string) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.BeginTx(qCtx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentRole string
	var isActive bool
	err = tx.QueryRowContext(qCtx, `
		SELECT role, is_active
		FROM users
		WHERE id = ?
		FOR UPDATE
	`, targetID).Scan(&currentRole, &isActive)
	if err != nil {
		return err
	}

	if currentRole == "ADMIN" && isActive && newRole != "ADMIN" {
		var activeAdminCount int64
		err = tx.QueryRowContext(qCtx, `
			SELECT COUNT(*)
			FROM users
			WHERE role = 'ADMIN' AND is_active = 1
			FOR UPDATE
		`).Scan(&activeAdminCount)
		if err != nil {
			return err
		}
		if activeAdminCount <= 1 {
			return ErrLastActiveAdmin
		}
	}

	_, err = tx.ExecContext(qCtx, `
		UPDATE users
		SET role = ?
		WHERE id = ?
	`, newRole, targetID)
	if err != nil {
		return err
	}

	return tx.Commit()
}