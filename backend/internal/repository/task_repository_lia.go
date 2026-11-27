package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"task-management-system/internal/model"
)

type TaskFilter struct {
	UserID     int64
	IsAdmin    bool
	Status     string
	Priority   string
	CategoryID *int64
	Search     string
	Sort       string
	SortBy     string
	SortOrder  string
	Page       int
	Limit      int
}

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task *model.Task) (int64, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO tasks (user_id, category_id, title, description, priority, status, due_date)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	var categoryID any
	if task.CategoryID != nil && *task.CategoryID > 0 {
		categoryID = *task.CategoryID
	}

	var dueDate any
	if task.DueDate != nil {
		dueDate = *task.DueDate
	}

	res, err := r.db.ExecContext(qCtx, query,
		task.UserID,
		categoryID,
		task.Title,
		task.Description,
		task.Priority,
		task.Status,
		dueDate,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *TaskRepository) buildWhereClause(filter TaskFilter) (string, []any) {
	where := " WHERE 1=1"
	var args []any

	if !filter.IsAdmin && filter.UserID > 0 {
		where += " AND t.user_id = ?"
		args = append(args, filter.UserID)
	} else if filter.IsAdmin && filter.UserID > 0 {
		where += " AND t.user_id = ?"
		args = append(args, filter.UserID)
	}

	if s := strings.ToUpper(strings.TrimSpace(filter.Status)); s != "" {
		where += " AND t.status = ?"
		args = append(args, s)
	}

	if p := strings.ToUpper(strings.TrimSpace(filter.Priority)); p != "" {
		where += " AND t.priority = ?"
		args = append(args, p)
	}

	if filter.CategoryID != nil && *filter.CategoryID > 0 {
		where += " AND t.category_id = ?"
		args = append(args, *filter.CategoryID)
	}

	if search := strings.TrimSpace(filter.Search); search != "" {
		where += " AND (t.title LIKE ? OR t.description LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}

	return where, args
}

func (r *TaskRepository) CountAll(ctx context.Context, filter TaskFilter) (int64, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	where, args := r.buildWhereClause(filter)
	query := "SELECT COUNT(*) FROM tasks t" + where

	var total int64
	if err := r.db.QueryRowContext(qCtx, query, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (r *TaskRepository) FindAll(ctx context.Context, filter TaskFilter) ([]model.Task, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	baseQuery := `
		SELECT t.id, t.user_id, u.name AS owner_name, t.category_id, t.title, t.description, t.priority, t.status, t.due_date, t.created_at, t.updated_at
		FROM tasks t
		LEFT JOIN users u ON u.id = t.user_id
	`

	where, args := r.buildWhereClause(filter)
	baseQuery += where

	sortColumn := "created_at"
	sortDir := "DESC"

	if rawSort := strings.TrimSpace(filter.Sort); rawSort != "" {
		lowerSort := strings.ToLower(rawSort)
		if strings.HasSuffix(lowerSort, "_asc") {
			sortDir = "ASC"
			lowerSort = strings.TrimSuffix(lowerSort, "_asc")
		} else if strings.HasSuffix(lowerSort, "_desc") {
			sortDir = "DESC"
			lowerSort = strings.TrimSuffix(lowerSort, "_desc")
		} else if strings.HasPrefix(lowerSort, "-") {
			sortDir = "DESC"
			lowerSort = strings.TrimPrefix(lowerSort, "-")
		}

		switch lowerSort {
		case "id":
			sortColumn = "id"
		case "title":
			sortColumn = "title"
		case "priority":
			sortColumn = "priority"
		case "status":
			sortColumn = "status"
		case "due_date":
			sortColumn = "due_date"
		case "updated_at":
			sortColumn = "updated_at"
		case "created_at":
			sortColumn = "created_at"
		}
	} else {
		switch strings.ToLower(strings.TrimSpace(filter.SortBy)) {
		case "id":
			sortColumn = "id"
		case "title":
			sortColumn = "title"
		case "priority":
			sortColumn = "priority"
		case "status":
			sortColumn = "status"
		case "due_date":
			sortColumn = "due_date"
		case "updated_at":
			sortColumn = "updated_at"
		case "created_at", "":
			sortColumn = "created_at"
		}

		if strings.EqualFold(strings.TrimSpace(filter.SortOrder), "asc") {
			sortDir = "ASC"
		}
	}

	orderBy := fmt.Sprintf("t.%s %s", sortColumn, sortDir)
	if sortColumn == "due_date" {
		orderBy = "t.due_date IS NULL, " + orderBy
	}
	baseQuery += " ORDER BY " + orderBy + ", t.id DESC"

	if filter.Limit > 0 {
		page := filter.Page
		if page <= 0 {
			page = 1
		}
		offset := (page - 1) * filter.Limit
		baseQuery += " LIMIT ? OFFSET ?"
		args = append(args, filter.Limit, offset)
	}

	rows, err := r.db.QueryContext(qCtx, baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]model.Task, 0)
	for rows.Next() {
		var t model.Task
		var ownerName sql.NullString
		var catID sql.NullInt64
		var desc sql.NullString
		var dueDate sql.NullTime
		var createdAt sql.NullTime
		var updatedAt sql.NullTime

		if err := rows.Scan(
			&t.ID,
			&t.UserID,
			&ownerName,
			&catID,
			&t.Title,
			&desc,
			&t.Priority,
			&t.Status,
			&dueDate,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, err
		}

		if ownerName.Valid {
			t.OwnerName = ownerName.String
		}
		if catID.Valid {
			val := catID.Int64
			t.CategoryID = &val
		}
		if desc.Valid {
			val := desc.String
			t.Description = &val
		}
		if dueDate.Valid {
			val := dueDate.Time
			t.DueDate = &val
		}
		if createdAt.Valid {
			t.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			t.UpdatedAt = updatedAt.Time
		}

		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepository) FindAllByFilter(ctx context.Context, filter TaskFilter) ([]model.Task, error) {
	return r.FindAll(ctx, filter)
}

func (r *TaskRepository) FindByID(ctx context.Context, id int64) (*model.Task, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT t.id, t.user_id, u.name AS owner_name, t.category_id, t.title, t.description, t.priority, t.status, t.due_date, t.created_at, t.updated_at
		FROM tasks t
		LEFT JOIN users u ON u.id = t.user_id
		WHERE t.id = ?
		LIMIT 1
	`

	var t model.Task
	var ownerName sql.NullString
	var catID sql.NullInt64
	var desc sql.NullString
	var dueDate sql.NullTime
	var createdAt sql.NullTime
	var updatedAt sql.NullTime

	err := r.db.QueryRowContext(qCtx, query, id).Scan(
		&t.ID,
		&t.UserID,
		&ownerName,
		&catID,
		&t.Title,
		&desc,
		&t.Priority,
		&t.Status,
		&dueDate,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if ownerName.Valid {
		t.OwnerName = ownerName.String
	}
	if catID.Valid {
		val := catID.Int64
		t.CategoryID = &val
	}
	if desc.Valid {
		val := desc.String
		t.Description = &val
	}
	if dueDate.Valid {
		val := dueDate.Time
		t.DueDate = &val
	}
	if createdAt.Valid {
		t.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		t.UpdatedAt = updatedAt.Time
	}

	return &t, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *model.Task) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	query := `
		UPDATE tasks
		SET category_id = ?, title = ?, description = ?, priority = ?, status = ?, due_date = ?
		WHERE id = ?
	`

	var categoryID any
	if task.CategoryID != nil && *task.CategoryID > 0 {
		categoryID = *task.CategoryID
	}

	var dueDate any
	if task.DueDate != nil {
		dueDate = *task.DueDate
	}

	_, err := r.db.ExecContext(qCtx, query,
		categoryID,
		task.Title,
		task.Description,
		task.Priority,
		task.Status,
		dueDate,
		task.ID,
	)
	return err
}

func (r *TaskRepository) UpdateStatus(ctx context.Context, id int64, args ...any) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var userID int64
	var status string

	switch len(args) {
	case 1:
		if st, ok := args[0].(string); ok {
			status = st
		}
	default:
		if len(args) >= 2 {
			if uid, ok := args[0].(int64); ok {
				userID = uid
			}
			if st, ok := args[1].(string); ok {
				status = st
			}
		}
	}

	status = strings.ToUpper(strings.TrimSpace(status))

	if userID > 0 {
		query := `
			UPDATE tasks
			SET status = ?
			WHERE id = ? AND user_id = ?
		`
		_, err := r.db.ExecContext(qCtx, query, status, id, userID)
		return err
	}

	query := `
		UPDATE tasks
		SET status = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(qCtx, query, status, id)
	return err
}

func (r *TaskRepository) Delete(ctx context.Context, id int64, userID ...int64) error {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if len(userID) > 0 && userID[0] > 0 {
		query := `DELETE FROM tasks WHERE id = ? AND user_id = ?`
		_, err := r.db.ExecContext(qCtx, query, id, userID[0])
		return err
	}

	query := `DELETE FROM tasks WHERE id = ?`
	_, err := r.db.ExecContext(qCtx, query, id)
	return err
}