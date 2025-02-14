package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
)

type InterviewRepository interface {
	CreateInterview(ctx context.Context, req *models.Interview) error
	GetInterviews(ctx context.Context) ([]models.Interview, error)
	GetInterview(ctx context.Context, id string) (*models.Interview, error)
	ReserveInterview(ctx context.Context, interviewID string) (*models.Interview, error)
	UnreserveInterview(ctx context.Context, interviewID string) (*models.Interview, error)
	EndInterview(ctx context.Context, interviewID string) (*models.Interview, error)
	UpdateInterview(ctx context.Context, interview *models.Interview) (*models.Interview, error)
}
