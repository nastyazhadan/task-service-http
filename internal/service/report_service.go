package service

import (
	"context"
	"fmt"

	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type ReportRepository interface {
	TeamSummary(ctx context.Context) ([]models.TeamSummary, error)
	TopTaskCreatorsByTeam(ctx context.Context) ([]models.TopTaskCreator, error)
	FindTasksWithInvalidAssignees(ctx context.Context) ([]models.InvalidTaskAssignee, error)
}

type ReportService struct {
	reports ReportRepository
}

func NewReportService(reports ReportRepository) *ReportService {
	return &ReportService{reports: reports}
}

func (s *ReportService) TeamSummary(ctx context.Context) ([]models.TeamSummary, error) {
	items, err := s.reports.TeamSummary(ctx)
	if err != nil {
		return nil, fmt.Errorf("ReportService.TeamSummary: %w", err)
	}

	return items, nil
}

func (s *ReportService) TopTaskCreatorsByTeam(ctx context.Context) ([]models.TopTaskCreator, error) {
	items, err := s.reports.TopTaskCreatorsByTeam(ctx)
	if err != nil {
		return nil, fmt.Errorf("ReportService.TopTaskCreatorsByTeam: %w", err)
	}

	return items, nil
}

func (s *ReportService) FindTasksWithInvalidAssignees(ctx context.Context) ([]models.InvalidTaskAssignee, error) {
	items, err := s.reports.FindTasksWithInvalidAssignees(ctx)
	if err != nil {
		return nil, fmt.Errorf("ReportService.FindTasksWithInvalidAssignees: %w", err)
	}

	return items, nil
}
