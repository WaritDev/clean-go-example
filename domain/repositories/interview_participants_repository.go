package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
)

type InterviewParticipantsRepository interface {
	GetParticipantsInterviewTimeByID(ctx context.Context, id string) (*models.InterviewParticipant, error)
	GetInterviewTimes(ctx context.Context) ([]models.InterviewParticipant, error)
	Reserve(ctx context.Context, userID string, interviewID string) error
	Unreserve(ctx context.Context, userID string, interviewID string) error
}
