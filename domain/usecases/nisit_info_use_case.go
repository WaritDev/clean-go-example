package usecases

import (
	"context"

	"github.com/google/uuid"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type NisitInfoUseCase interface {
	Create(ctx context.Context, req *requests.NisitInfoCreateRequest, userId string) error
	Edit(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error
	GetNisitInfoById(ctx context.Context, id string) (*responses.NisitInfoResponse, error)
	GetNisitInfos(ctx context.Context, filter *requests.NisitInfosFilter) ([]responses.NisitInfoWithYearResponse, error)
	GetNisitInfosForm(ctx context.Context, userId string) (*responses.NisitInfoFormResponse, error)
	GetNisitInfoFormByNisitUuid(ctx context.Context, id string) (*responses.NisitInfoFormResponse, error)
}

type nisitInfoService struct {
	nisitInfoRepo       repositories.NisitInfoRepository
	applicationInfoRepo repositories.ApplicationInfoRepository
}

func NewNisitInfoService(nisitInfoRepo repositories.NisitInfoRepository, applicationInfoRepo repositories.ApplicationInfoRepository) NisitInfoUseCase {
	return &nisitInfoService{
		nisitInfoRepo:       nisitInfoRepo,
		applicationInfoRepo: applicationInfoRepo,
	}
}

func (n *nisitInfoService) Create(ctx context.Context, req *requests.NisitInfoCreateRequest, userId string) error {
	// Create Application Info First
	id, err := n.applicationInfoRepo.Create(ctx, req)
	if err != nil {
		return err
	}

	// Create Nisit Info
	return n.nisitInfoRepo.Create(ctx, req, userId, id)
}

func (n *nisitInfoService) Edit(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error {
	return n.nisitInfoRepo.Update(ctx, req, id)
}

func (n *nisitInfoService) GetNisitInfoById(ctx context.Context, id string) (*responses.NisitInfoResponse, error) {
	nisitInfo, err := n.nisitInfoRepo.FindNisitInfoById(ctx, id)

	if err != nil {
		return nil, err
	}

	if nisitInfo == nil {
		return nil, exceptions.ErrNisitInfoNotFound
	}

	return &responses.NisitInfoResponse{
		ID:                nisitInfo.ID,
		UserId:            nisitInfo.UserId,
		NisitId:           nisitInfo.NisitId,
		Name:              nisitInfo.Name,
		Lastname:          nisitInfo.Lastname,
		Nickname:          nisitInfo.Nickname,
		TypeOfDpm:         nisitInfo.TypeOfDpm,
		SocialContact:     nisitInfo.SocialContact,
		PhoneNumber:       nisitInfo.PhoneNumber,
		CurrentLiving:     nisitInfo.CurrentLiving,
		ImageURL:          nisitInfo.ImageURL,
		ApplicationInfoId: nisitInfo.ApplicationInfoId,
		CreatedAt:         nisitInfo.CreatedAt,
		UpdatedAt:         nisitInfo.UpdatedAt,
	}, nil
}

func (n *nisitInfoService) GetNisitInfos(ctx context.Context, filter *requests.NisitInfosFilter) ([]responses.NisitInfoWithYearResponse, error) {
	res, err := n.nisitInfoRepo.GetNisitInfos(ctx, filter)
	if err != nil {
		return nil, err
	}

	return res, nil
}

// GetNisitInfosForm implements NisitInfoUseCase.
func (n *nisitInfoService) GetNisitInfosForm(ctx context.Context, userId string) (*responses.NisitInfoFormResponse, error) {
	if userId == "" {
		return nil, exceptions.ErrFieldRequired
	}

	return n.nisitInfoRepo.GetNisitForm(ctx, userId)
}

// GetNisitInfoFormByNisitUuid implements NisitInfoUseCase.
func (n *nisitInfoService) GetNisitInfoFormByNisitUuid(ctx context.Context, id string) (*responses.NisitInfoFormResponse, error) {
	if id == "" {
		return nil, exceptions.ErrFieldRequired
	}

	return n.nisitInfoRepo.GetNisitFormByNisitUuid(ctx, id)
}
