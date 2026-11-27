package repository

import (
	"context"
	"database/sql"
	"time"

	"task-management-system/internal/dto"
	"task-management-system/internal/model"
)

type DashboardRepository struct {
	db *sql.DB
}

func NewDashboardRepository(db *sql.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetUserSummary(ctx context.Context, userID int64) (*dto.UserDashboardResponse, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res := &dto.UserDashboardResponse{
		UpcomingTasks: make([]model.Task, 0),
		RecentTasks:   make([]model.Task, 0),
	}

	statusQuery := `
		SELECT status, COUNT(*)
		FROM tasks
		WHERE user_id = ?
		GROUP BY status
	`
	rows, err := r.db.QueryContext(qCtx, statusQuery, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		res.TotalTasks += count
		switch status {
		case "TODO":
			res.TodoCount = count
		case "IN_PROGRESS":
			res.InProgressCount = count
		case "DONE":
			res.DoneCount = count
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	upcomingQuery := `
		SELECT id, user_id, category_id, title, description, priority, status, due_date, created_at, updated_at
		FROM tasks
		WHERE user_id = ? AND due_date IS NOT NULL AND status != 'DONE'
		ORDER BY due_date ASC, id DESC
		LIMIT 5
	`
	upRows, err := r.db.QueryContext(qCtx, upcomingQuery, userID)
	if err != nil {
		return nil, err
	}
	defer upRows.Close()

	for upRows.Next() {
		var t model.Task
		var catID sql.NullInt64
		var desc sql.NullString
		var dueDate sql.NullTime
		var createdAt sql.NullTime
		var updatedAt sql.NullTime

		if err := upRows.Scan(
			&t.ID,
			&t.UserID,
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
		if catID.Valid {
			v := catID.Int64
			t.CategoryID = &v
		}
		if desc.Valid {
			v := desc.String
			t.Description = &v
		}
		if dueDate.Valid {
			v := dueDate.Time
			t.DueDate = &v
		}
		if createdAt.Valid {
			t.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			t.UpdatedAt = updatedAt.Time
		}
		res.UpcomingTasks = append(res.UpcomingTasks, t)
	}
	if err := upRows.Err(); err != nil {
		return nil, err
	}

	recentQuery := `
		SELECT id, user_id, category_id, title, description, priority, status, due_date, created_at, updated_at
		FROM tasks
		WHERE user_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`
	recRows, err := r.db.QueryContext(qCtx, recentQuery, userID)
	if err != nil {
		return nil, err
	}
	defer recRows.Close()

	for recRows.Next() {
		var t model.Task
		var catID sql.NullInt64
		var desc sql.NullString
		var dueDate sql.NullTime
		var createdAt sql.NullTime
		var updatedAt sql.NullTime

		if err := recRows.Scan(
			&t.ID,
			&t.UserID,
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
		if catID.Valid {
			v := catID.Int64
			t.CategoryID = &v
		}
		if desc.Valid {
			v := desc.String
			t.Description = &v
		}
		if dueDate.Valid {
			v := dueDate.Time
			t.DueDate = &v
		}
		if createdAt.Valid {
			t.CreatedAt = createdAt.Time
		}
		if updatedAt.Valid {
			t.UpdatedAt = updatedAt.Time
		}
		res.RecentTasks = append(res.RecentTasks, t)
	}
	if err := recRows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (r *DashboardRepository) GetAdminSummary(ctx context.Context) (*dto.AdminDashboardResponse, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res := &dto.AdminDashboardResponse{
		RecentUsers: make([]model.User, 0),
	}

	userStatsQuery := `
		SELECT
			COUNT(*) AS total_users,
			COALESCE(SUM(CASE WHEN is_active = 1 THEN 1 ELSE 0 END), 0) AS active_users,
			COALESCE(SUM(CASE WHEN is_active = 0 THEN 1 ELSE 0 END), 0) AS inactive_users,
			COALESCE(SUM(CASE WHEN role = 'ADMIN' THEN 1 ELSE 0 END), 0) AS total_admins
		FROM users
	`
	if err := r.db.QueryRowContext(qCtx, userStatsQuery).Scan(
		&res.TotalUsers,
		&res.ActiveUsers,
		&res.InactiveUsers,
		&res.TotalAdmins,
	); err != nil {
		return nil, err
	}

	taskStatsQuery := `
		SELECT status, COUNT(*)
		FROM tasks
		GROUP BY status
	`
	tRows, err := r.db.QueryContext(qCtx, taskStatsQuery)
	if err != nil {
		return nil, err
	}
	defer tRows.Close()

	for tRows.Next() {
		var status string
		var count int64
		if err := tRows.Scan(&status, &count); err != nil {
			return nil, err
		}
		res.TotalTasks += count
		switch status {
		case "TODO":
			res.TodoCount = count
		case "IN_PROGRESS":
			res.InProgressCount = count
		case "DONE":
			res.DoneCount = count
		}
	}
	if err := tRows.Err(); err != nil {
		return nil, err
	}

	recentUsersQuery := `
		SELECT id, name, email, role, is_active, created_at, updated_at
		FROM users
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`
	uRows, err := r.db.QueryContext(qCtx, recentUsersQuery)
	if err != nil {
		return nil, err
	}
	defer uRows.Close()

	for uRows.Next() {
		var u model.User
		var createdAt sql.NullTime
		var updatedAt sql.NullTime

		if err := uRows.Scan(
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
		res.RecentUsers = append(res.RecentUsers, u)
	}
	if err := uRows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}