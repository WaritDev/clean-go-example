package usecases

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type InterviewParticipantUsecase interface {
	ReserveOne(ctx context.Context, userID string, interviewID string) error
	UnreserveOne(ctx context.Context, userID string, interviewID string) error
	GetParticipantsInterviewTime(ctx context.Context, userID string) (*responses.ParticipantTimeResponses, error)
	GetAllParticipantsInterviewTime(ctx context.Context) ([]responses.ParticipantTimeResponses, error)
}

type interviewParticipantService struct {
	interviewParticipantRepo repositories.InterviewParticipantsRepository
	userRepo                 repositories.UserRepository
	interviewRepo            repositories.InterviewRepository
}

func NewInterviewParticipantService(interviewParticipant repositories.InterviewParticipantsRepository, user repositories.UserRepository, interview repositories.InterviewRepository) InterviewParticipantUsecase {
	return &interviewParticipantService{
		interviewParticipantRepo: interviewParticipant,
		userRepo:                 user,
		interviewRepo:            interview,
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
		user, err := i.userRepo.FindByUUID(ctx, participant.UserID)
		if err != nil {
			return nil, err
		}

		interview, err := i.interviewRepo.GetInterview(ctx, participant.InterviewID)
		if err != nil {
			return nil, err
		}

		res = append(res, responses.ParticipantTimeResponses{
			ID:          participant.ID,
			Name:        user.Name,
			Email:       user.Email,
			PictureURL:  user.Picture,
			InterviewID: participant.InterviewID,
			Label:       interview.Label,
			StartTime:   interview.StartTime,
			EndTime:     interview.EndTime,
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

	user, err := i.userRepo.FindByUUID(ctx, interviewParticipant.UserID)
	if err != nil {
		return nil, err
	}

	interview, err := i.interviewRepo.GetInterview(ctx, interviewParticipant.InterviewID)
	if err != nil {
		return nil, err
	}

	return &responses.ParticipantTimeResponses{
		ID:          interviewParticipant.ID,
		Name:        user.Name,
		Email:       user.Email,
		PictureURL:  user.Picture,
		InterviewID: interviewParticipant.InterviewID,
		Label:       interview.Label,
		StartTime:   interview.StartTime,
		EndTime:     interview.EndTime,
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

	user, err := i.userRepo.FindByUUID(ctx, userID)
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

	user, err := i.userRepo.FindByUUID(ctx, userID)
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
