package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/google/uuid"
)

type NisitInfoRepository interface {
	Create(ctx context.Context, req *requests.NisitInfoCreateRequest, userId string, appInfoId uuid.UUID) error
	Update(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error
	FindNisitInfoById(ctx context.Context, id string) (*models.NisitInfo, error)
	FindNisitInfoByUserId(ctx context.Context, userID string) (*models.NisitInfo, error)
	GetNisitInfos(ctx context.Context, filter *requests.NisitInfosFilter) ([]responses.NisitInfoWithYearResponse, error)
	GetNisitForm(ctx context.Context, userId string) (*responses.NisitInfoFormResponse, error)
	GetNisitFormByNisitUuid(ctx context.Context, id string) (*responses.NisitInfoFormResponse, error)
}
