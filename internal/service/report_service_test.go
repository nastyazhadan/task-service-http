package service

import (
	"context"
	"errors"
	"testing"

	"github.com/nastyazhadan/task-service/internal/domain/models"
	"github.com/nastyazhadan/task-service/internal/service/mock"
)

func TestReportService_TeamSummary(t *testing.T) {
	expected := []models.TeamSummary{{TeamName: "Core", MembersCount: 2, DoneLast7Days: 3}}
	repo := &mock.ReportRepoMock{Summary: expected}
	service := NewReportService(repo)

	result, err := service.TeamSummary(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 || result[0].TeamName != "Core" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestReportService_TeamSummaryWrapsError(t *testing.T) {
	repo := &mock.ReportRepoMock{Err: errors.New("db error")}
	service := NewReportService(repo)

	_, err := service.TeamSummary(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
}
