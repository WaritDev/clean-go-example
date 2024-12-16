package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/google/uuid"
)

type ApplicationInfoRepository interface {
	Create(ctx context.Context, req *requests.NisitInfoCreateRequest) (uuid.UUID, error)
	FindByApplicationInfoId(ctx context.Context, id string) (*models.ApplicationInfo, error)
}