package usecases

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type ApplicationInfoUseCase interface {
	GetApplicationInfoById (ctx context.Context, req *requests.ApplicationInfoFindRequest) (*responses.ApplicationInfoResponse, error)
}

type applicationInfoService struct {
	applicationInfoRepo repositories.ApplicationInfoRepository
}

func NewApplicationInfoService(applicationInfoRepo repositories.ApplicationInfoRepository) ApplicationInfoUseCase {
	return &applicationInfoService{
		applicationInfoRepo: applicationInfoRepo,
	}
}

func (a *applicationInfoService) GetApplicationInfoById(ctx context.Context, req *requests.ApplicationInfoFindRequest) (*responses.ApplicationInfoResponse, error) {
	applicationInfo, err := a.applicationInfoRepo.FindByApplicationInfoId(ctx, req.ApplicationInfoID)

	if err != nil {
		return nil, err
	}

	if applicationInfo == nil {
		return nil, exceptions.ErrApplicationInfoNotFound
	}

	return &responses.ApplicationInfoResponse{
		ID: applicationInfo.ID,
		Grade: applicationInfo.Grade,
		Expected: applicationInfo.Expected,
		WhyCnc: applicationInfo.WhyCnc,
		MBTI: applicationInfo.MBTI,
		Clubs: applicationInfo.Clubs,
		Tools: applicationInfo.Tools,
		Projects: applicationInfo.Projects,
		Interests: applicationInfo.Interests,
		Hobbies: applicationInfo.Hobbies,
		Transcript: applicationInfo.Transcript,
		NisitYearParticipated: applicationInfo.NisitYearParticipated,
		CreatedAt: applicationInfo.CreatedAt,
		UpdatedAt: applicationInfo.UpdatedAt,
	}, nil
}