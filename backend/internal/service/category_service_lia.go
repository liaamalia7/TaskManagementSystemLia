package service

import (
	"context"
	"errors"
	"strings"

	"task-management-system/internal/dto"
	"task-management-system/internal/model"
	"task-management-system/internal/repository"
)

var (
	ErrCategoryNotFound  = errors.New("kategori tidak ditemukan")
	ErrForbiddenOwner    = errors.New("akses ditolak: resource bukan milik Anda")
	ErrCategoryInUse     = errors.New("kategori tidak dapat dihapus karena masih digunakan oleh task")
	ErrDuplicateCategory = errors.New("nama kategori sudah digunakan")
)

type CategoryService struct {
	catRepo *repository.CategoryRepository
}

func NewCategoryService(catRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{catRepo: catRepo}
}

func (s *CategoryService) hasDuplicateName(ctx context.Context, userID int64, name string, excludeID int64) (bool, error) {
	categories, err := s.catRepo.FindAllByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	target := strings.ToLower(strings.TrimSpace(name))
	for _, c := range categories {
		if c.ID == excludeID {
			continue
		}
		if strings.ToLower(strings.TrimSpace(c.Name)) == target {
			return true, nil
		}
	}
	return false, nil
}

func (s *CategoryService) Create(ctx context.Context, userID int64, req dto.CategoryRequest) (*model.Category, error) {
	name := strings.TrimSpace(req.Name)

	dup, err := s.hasDuplicateName(ctx, userID, name, 0)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, ErrDuplicateCategory
	}

	cat := &model.Category{
		UserID: userID,
		Name:   name,
	}

	id, err := s.catRepo.Create(ctx, cat)
	if err != nil {
		return nil, err
	}

	created, err := s.catRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *CategoryService) GetAll(ctx context.Context, userID int64) ([]model.Category, error) {
	return s.catRepo.FindAllByUserID(ctx, userID)
}

func (s *CategoryService) Update(ctx context.Context, userID int64, categoryID int64, req dto.CategoryRequest) (*model.Category, error) {
	existing, err := s.catRepo.FindByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrCategoryNotFound
	}
	if existing.UserID != userID {
		return nil, ErrForbiddenOwner
	}

	name := strings.TrimSpace(req.Name)
	dup, err := s.hasDuplicateName(ctx, userID, name, categoryID)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, ErrDuplicateCategory
	}

	existing.Name = name
	if err := s.catRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	updated, err := s.catRepo.FindByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *CategoryService) Delete(ctx context.Context, userID int64, categoryID int64) error {
	existing, err := s.catRepo.FindByID(ctx, categoryID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrCategoryNotFound
	}
	if existing.UserID != userID {
		return ErrForbiddenOwner
	}

	inUse, err := s.catRepo.CountTasksByCategoryID(ctx, categoryID)
	if err != nil {
		return err
	}
	if inUse > 0 {
		return ErrCategoryInUse
	}

	return s.catRepo.Delete(ctx, categoryID, userID)
}