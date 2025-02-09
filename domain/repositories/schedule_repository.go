package repositories

import (
	"context"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
)

type ScheduleRepository interface {
	BeginSchedule(ctx context.Context, scheduleID int) (*models.Schedule, error)
	CompleteCurrent(ctx context.Context, scheduleID int) error
	Insert(ctx context.Context, req requests.ScheduleCreateRequest) error
	GetCurrent(ctx context.Context) (*models.Schedule, error)
}
