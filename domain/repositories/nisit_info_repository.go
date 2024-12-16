package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/google/uuid"
)

type NisitInfoRepository interface {
	Create(ctx context.Context, req *requests.NisitInfoCreateRequest, appInfoId uuid.UUID) error
	Update(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error
	FindNisitInfoById(ctx context.Context, id string) (*models.NisitInfo, error)
}