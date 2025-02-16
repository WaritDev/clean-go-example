package usecases

import (
	"context"
	"time"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/cnc-csku/recruiting-web-backend/internal/infrastructure/storage"
	"github.com/cnc-csku/recruiting-web-backend/utils"
)

type InterviewParticipantUsecase interface {
	ReserveOne(ctx context.Context, userID string, interviewID string) error
	UnreserveOne(ctx context.Context, userID string, interviewID string) error
	GetParticipantsInterviewTime(ctx context.Context, userID string) (*responses.ParticipantTimeResponses, error)
	GetAllParticipantsInterviewTime(ctx context.Context) ([]responses.ParticipantTimeResponses, error)
}

type interviewParticipantService struct {
	interviewParticipantRepo repositories.InterviewParticipantsRepository
	nisitInfoRepo            repositories.NisitInfoRepository
	interviewRepo            repositories.InterviewRepository
	s3                       storage.S3Client
}

func NewInterviewParticipantService(interviewParticipant repositories.InterviewParticipantsRepository, nisitInfo repositories.NisitInfoRepository, interview repositories.InterviewRepository, s3 storage.S3Client) InterviewParticipantUsecase {
	return &interviewParticipantService{
		interviewParticipantRepo: interviewParticipant,
		nisitInfoRepo:            nisitInfo,
		interviewRepo:            interview,
		s3:                       s3,
	}
}

// GetAllParticipantsInterviewTime implements InterviewParticipantUsecase.
func (i *interviewParticipantService) GetAllParticipantsInterviewTime(ctx context.Context) ([]responses.ParticipantTimeResponses, error) {
	participants, err := i.interviewParticipantRepo.GetInterviewTimes(ctx)
	if err != nil {
		return nil, err
	}
	var res []responses.ParticipantTimeResponses
	for _, participant := range participants {
		nisitInfo, err := i.nisitInfoRepo.FindNisitInfoByUserId(ctx, participant.UserID)
		if err != nil {
			return nil, err
		}

		if nisitInfo == nil {
			return nil, exceptions.ErrParticipantsNotFound
		}

		interview, err := i.interviewRepo.GetInterview(ctx, participant.InterviewID)
		if err != nil {
			return nil, err
		}
		b, o := utils.ExtractS3ObjectInfo(nisitInfo.ImageURL)
		image, err := i.s3.GetSignedURL(ctx, b, o, 12*time.Hour)
		if err != nil {
			return nil, err
		}
		res = append(res, responses.ParticipantTimeResponses{
			ID:              participant.ID,
			NisitInfoID:     nisitInfo.ID,
			Name:            nisitInfo.Name + " " + nisitInfo.Lastname,
			NickName:        nisitInfo.Nickname,
			TypeOfDpm:       nisitInfo.TypeOfDpm,
			PictureURL:      image,
			InterviewID:     participant.InterviewID,
			Label:           interview.Label,
			StartTime:       interview.StartTime,
			EndTime:         interview.EndTime,
			InterviewStatus: interview.Status,
		})
	}

	return res, nil
}

// GetParticipantsInterviewTime implements InterviewParticipantUsecase.
func (i *interviewParticipantService) GetParticipantsInterviewTime(ctx context.Context, userID string) (*responses.ParticipantTimeResponses, error) {
	if userID == "" {
		return nil, exceptions.ErrFieldRequired
	}
	interviewParticipant, err := i.interviewParticipantRepo.GetParticipantsInterviewTimeByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if interviewParticipant == nil {
		return nil, nil
	}

	nisitInfo, err := i.nisitInfoRepo.FindNisitInfoByUserId(ctx, interviewParticipant.UserID)
	if err != nil {
		return nil, err
	}

	if nisitInfo == nil {
		return nil, exceptions.ErrParticipantsNotFound
	}

	interview, err := i.interviewRepo.GetInterview(ctx, interviewParticipant.InterviewID)
	if err != nil {
		return nil, err
	}
	b, o := utils.ExtractS3ObjectInfo(nisitInfo.ImageURL)
	image, err := i.s3.GetSignedURL(ctx, b, o, 12*time.Hour)
	if err != nil {
		return nil, err
	}

	return &responses.ParticipantTimeResponses{
		ID:              interviewParticipant.ID,
		NisitInfoID:     nisitInfo.ID,
		Name:            nisitInfo.Name + " " + nisitInfo.Lastname,
		NickName:        nisitInfo.Nickname,
		TypeOfDpm:       nisitInfo.TypeOfDpm,
		PictureURL:      image,
		InterviewID:     interviewParticipant.InterviewID,
		Label:           interview.Label,
		StartTime:       interview.StartTime,
		EndTime:         interview.EndTime,
		InterviewStatus: interview.Status,
	}, nil
}

// Reserve implements InterviewParticipantUsecase.
func (i *interviewParticipantService) ReserveOne(ctx context.Context, userID string, interviewID string) error {
	exist, err := i.interviewParticipantRepo.GetParticipantsInterviewTimeByID(ctx, userID)
	if err != nil {
		return err
	}
	if exist != nil {
		return exceptions.ErrAlreadyReserved
	}
	interview, err := i.interviewRepo.GetInterview(ctx, interviewID)
	if err != nil {
		return err
	}

	if interview == nil {
		return exceptions.ErrInterviewNotFound
	}

	user, err := i.nisitInfoRepo.FindNisitInfoByUserId(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return exceptions.ErrUserNotFound
	}

	_, err = i.interviewRepo.ReserveInterview(ctx, interviewID)
	if err != nil {
		return err
	}

	return i.interviewParticipantRepo.Reserve(ctx, userID, interviewID)
}

// Unreserve implements InterviewParticipantUsecase.
func (i *interviewParticipantService) UnreserveOne(ctx context.Context, userID string, interviewID string) error {
	exist, err := i.interviewParticipantRepo.GetParticipantsInterviewTimeByID(ctx, userID)
	if err != nil {
		return err
	}
	if exist == nil {
		return exceptions.ErrNotReserved
	}
	interview, err := i.interviewRepo.GetInterview(ctx, interviewID)
	if err != nil {
		return err
	}

	if interview == nil {
		return exceptions.ErrInterviewNotFound
	}

	user, err := i.nisitInfoRepo.FindNisitInfoByUserId(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return exceptions.ErrUserNotFound
	}

	_, err = i.interviewRepo.UnreserveInterview(ctx, interviewID)
	if err != nil {
		return err
	}
	return i.interviewParticipantRepo.Unreserve(ctx, userID, interviewID)
}
