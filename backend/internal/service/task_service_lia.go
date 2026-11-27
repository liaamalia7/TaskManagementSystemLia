package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"task-management-system/internal/dto"
	"task-management-system/internal/model"
	"task-management-system/internal/repository"
)

var (
	ErrTaskNotFound       = errors.New("task tidak ditemukan")
	ErrTaskStatus         = errors.New("status task tidak valid")
	ErrTaskPriority       = errors.New("prioritas task tidak valid")
	ErrInvalidCategoryRef = errors.New("kategori tidak ditemukan")
	ErrForbiddenCategory  = errors.New("akses ditolak: kategori bukan milik Anda")
	ErrInvalidDueDate     = errors.New("format tanggal tidak valid (gunakan YYYY-MM-DD)")
)

type TaskService struct {
	taskRepo *repository.TaskRepository
	catRepo  *repository.CategoryRepository
}

func NewTaskService(taskRepo *repository.TaskRepository, catRepo *repository.CategoryRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
		catRepo:  catRepo,
	}
}

func (s *TaskService) validatePriority(priority string) (string, error) {
	p := strings.ToUpper(strings.TrimSpace(priority))
	if p == "" {
		return "MEDIUM", nil
	}
	switch p {
	case "LOW", "MEDIUM", "HIGH":
		return p, nil
	default:
		return "", ErrTaskPriority
	}
}

func (s *TaskService) validateStatus(status string) (string, error) {
	st := strings.ToUpper(strings.TrimSpace(status))
	if st == "" {
		return "TODO", nil
	}
	switch st {
	case "TODO", "IN_PROGRESS", "DONE":
		return st, nil
	default:
		return "", ErrTaskStatus
	}
}

func (s *TaskService) ensureCategoryOwnership(ctx context.Context, userID int64, categoryID *int64) error {
	if categoryID == nil || *categoryID == 0 {
		return nil
	}
	cat, err := s.catRepo.FindByID(ctx, *categoryID)
	if err != nil {
		return err
	}
	if cat == nil {
		return ErrInvalidCategoryRef
	}
	if cat.UserID != userID {
		return ErrForbiddenCategory
	}
	return nil
}

func parseDueDatePtr(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	val := strings.TrimSpace(*raw)
	if val == "" {
		return nil, nil
	}

	layouts := []string{
		"2006-01-02",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, val); err == nil {
			return &parsed, nil
		}
	}
	return nil, ErrInvalidDueDate
}

func cleanDescPtr(raw *string) *string {
	if raw == nil {
		return nil
	}
	d := strings.TrimSpace(*raw)
	if d == "" {
		return nil
	}
	return &d
}

func (s *TaskService) Create(ctx context.Context, userID int64, req dto.CreateTaskRequest) (*model.Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("judul task wajib diisi")
	}

	if err := s.ensureCategoryOwnership(ctx, userID, req.CategoryID); err != nil {
		return nil, err
	}

	priority, err := s.validatePriority(req.Priority)
	if err != nil {
		return nil, err
	}

	status, err := s.validateStatus(req.Status)
	if err != nil {
		return nil, err
	}

	dueDate, err := parseDueDatePtr(req.DueDate)
	if err != nil {
		return nil, err
	}

	task := &model.Task{
		UserID:      userID,
		CategoryID:  req.CategoryID,
		Title:       title,
		Description: cleanDescPtr(req.Description),
		Priority:    priority,
		Status:      status,
		DueDate:     dueDate,
	}

	id, err := s.taskRepo.Create(ctx, task)
	if err != nil {
		return nil, err
	}

	created, err := s.taskRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *TaskService) GetAll(ctx context.Context, filter repository.TaskFilter) ([]model.Task, error) {
	return s.taskRepo.FindAll(ctx, filter)
}

func (s *TaskService) GetByID(ctx context.Context, userID int64, taskID int64) (*model.Task, error) {
	existing, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrTaskNotFound
	}
	if existing.UserID != userID {
		return nil, ErrForbiddenOwner
	}
	return existing, nil
}

func (s *TaskService) Update(ctx context.Context, userID int64, taskID int64, req dto.UpdateTaskRequest) (*model.Task, error) {
	existing, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrTaskNotFound
	}
	if existing.UserID != userID {
		return nil, ErrForbiddenOwner
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("judul task wajib diisi")
	}

	if err := s.ensureCategoryOwnership(ctx, userID, req.CategoryID); err != nil {
		return nil, err
	}

	priority, err := s.validatePriority(req.Priority)
	if err != nil {
		return nil, err
	}

	status, err := s.validateStatus(req.Status)
	if err != nil {
		return nil, err
	}

	dueDate, err := parseDueDatePtr(req.DueDate)
	if err != nil {
		return nil, err
	}

	existing.Title = title
	existing.Description = cleanDescPtr(req.Description)
	existing.CategoryID = req.CategoryID
	existing.Priority = priority
	existing.Status = status
	existing.DueDate = dueDate

	if err := s.taskRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	updated, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *TaskService) UpdateStatus(ctx context.Context, userID int64, taskID int64, status string) (*model.Task, error) {
	existing, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrTaskNotFound
	}
	if existing.UserID != userID {
		return nil, ErrForbiddenOwner
	}

	validStatus, err := s.validateStatus(status)
	if err != nil {
		return nil, err
	}

	if err := s.taskRepo.UpdateStatus(ctx, taskID, userID, validStatus); err != nil {
		return nil, err
	}

	return s.taskRepo.FindByID(ctx, taskID)
}

func (s *TaskService) Delete(ctx context.Context, userID int64, taskID int64) error {
	existing, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrTaskNotFound
	}
	if existing.UserID != userID {
		return ErrForbiddenOwner
	}

	return s.taskRepo.Delete(ctx, taskID, userID)
}
