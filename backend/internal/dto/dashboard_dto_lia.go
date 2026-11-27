package dto

import "task-management-system/internal/model"

type UserDashboardResponse struct {
	TotalTasks      int64        `json:"total_tasks"`
	TodoCount       int64        `json:"todo_count"`
	InProgressCount int64        `json:"in_progress_count"`
	DoneCount       int64        `json:"done_count"`
	UpcomingTasks   []model.Task `json:"upcoming_tasks"`
	RecentTasks     []model.Task `json:"recent_tasks"`
}

type AdminDashboardResponse struct {
	TotalUsers      int64        `json:"total_users"`
	ActiveUsers     int64        `json:"active_users"`
	InactiveUsers   int64        `json:"inactive_users"`
	TotalAdmins     int64        `json:"total_admins"`
	TotalTasks      int64        `json:"total_tasks"`
	TodoCount       int64        `json:"todo_count"`
	InProgressCount int64        `json:"in_progress_count"`
	DoneCount       int64        `json:"done_count"`
	RecentUsers     []model.User `json:"recent_users"`
}