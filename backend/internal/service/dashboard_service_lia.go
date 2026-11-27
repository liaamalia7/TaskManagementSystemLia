package service

import (
	"context"

	"task-management-system/internal/dto"
	"task-management-system/internal/repository"
)

type DashboardService struct {
	dashRepo *repository.DashboardRepository
}

func NewDashboardService(dashRepo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{dashRepo: dashRepo}
}

func (s *DashboardService) GetUserDashboard(ctx context.Context, userID int64) (*dto.UserDashboardResponse, error) {
	return s.dashRepo.GetUserSummary(ctx, userID)
}

func (s *DashboardService) GetAdminDashboard(ctx context.Context) (*dto.AdminDashboardResponse, error) {
	return s.dashRepo.GetAdminSummary(ctx)
}