package service

import (
	"context"
	"errors"
	"strings"

	"task-management-system/internal/model"
	"task-management-system/internal/repository"
)

var (
	ErrAdminUserNotFound    = errors.New("user tidak ditemukan")
	ErrCannotDeactivateSelf = errors.New("admin tidak dapat menonaktifkan akun sendiri")
	ErrCannotChangeOwnRole  = errors.New("admin tidak dapat mengubah role akun sendiri")
	ErrLastActiveAdmin      = repository.ErrLastActiveAdmin
)

type AdminUserDetail struct {
	User        *model.User `json:"user"`
	TotalTasks  int64       `json:"total_tasks"`
	TodoCount   int64       `json:"todo_count"`
	InProgCount int64       `json:"in_progress_count"`
	DoneCount   int64       `json:"done_count"`
}

type AdminService struct {
	userRepo *repository.UserRepository
	taskRepo *repository.TaskRepository
}

func NewAdminService(userRepo *repository.UserRepository, taskRepo *repository.TaskRepository) *AdminService {
	return &AdminService{
		userRepo: userRepo,
		taskRepo: taskRepo,
	}
}

func (s *AdminService) GetAllUsers(ctx context.Context) ([]model.User, error) {
	return s.userRepo.FindAll(ctx)
}

func (s *AdminService) GetUserByID(ctx context.Context, targetUserID int64) (*AdminUserDetail, error) {
	user, err := s.userRepo.FindByID(ctx, targetUserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrAdminUserNotFound
	}

	userTasks, err := s.taskRepo.FindAllByFilter(ctx, repository.TaskFilter{
		UserID:  targetUserID,
		IsAdmin: false,
	})
	if err != nil {
		return nil, err
	}

	detail := &AdminUserDetail{
		User:       user,
		TotalTasks: int64(len(userTasks)),
	}
	for _, t := range userTasks {
		switch t.Status {
		case "TODO":
			detail.TodoCount++
		case "IN_PROGRESS":
			detail.InProgCount++
		case "DONE":
			detail.DoneCount++
		}
	}

	return detail, nil
}

func (s *AdminService) UpdateUserRole(ctx context.Context, actorAdminID int64, targetUserID int64, newRole string) (*model.User, error) {
	if actorAdminID == targetUserID {
		return nil, ErrCannotChangeOwnRole
	}

	role := strings.ToUpper(strings.TrimSpace(newRole))
	if role != "USER" && role != "ADMIN" {
		return nil, errors.New("role tidak valid")
	}

	existing, err := s.userRepo.FindByID(ctx, targetUserID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrAdminUserNotFound
	}

	if err := s.userRepo.UpdateRole(ctx, targetUserID, role); err != nil {
		return nil, err
	}

	return s.userRepo.FindByID(ctx, targetUserID)
}

func (s *AdminService) UpdateUserStatus(ctx context.Context, actorAdminID int64, targetUserID int64, isActive bool) (*model.User, error) {
	if actorAdminID == targetUserID && !isActive {
		return nil, ErrCannotDeactivateSelf
	}

	existing, err := s.userRepo.FindByID(ctx, targetUserID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrAdminUserNotFound
	}

	if err := s.userRepo.UpdateActiveStatus(ctx, targetUserID, isActive); err != nil {
		return nil, err
	}

	return s.userRepo.FindByID(ctx, targetUserID)
}

func (s *AdminService) GetAllTasks(ctx context.Context, filter repository.TaskFilter) ([]model.Task, error) {
	filter.IsAdmin = true
	return s.taskRepo.FindAllByFilter(ctx, filter)
}

func (s *AdminService) GetTaskByID(ctx context.Context, taskID int64) (*model.Task, error) {
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	return task, nil
}