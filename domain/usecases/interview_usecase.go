package usecases

import (
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
)

type InterviewUseCase interface {
	CreateInterview(ctx *fiber.Ctx, req *requests.CreateInterviewRequest) error
	GetInterviews(ctx *fiber.Ctx) ([]responses.InterviewResponse, error)
	ReserveInterview(ctx *fiber.Ctx, interviewID string) (*responses.InterviewResponse, error)
	UnreserveInterview(ctx *fiber.Ctx, interviewID string) (*responses.InterviewResponse, error)
	EndInterview(ctx *fiber.Ctx, interviewID string) (*responses.InterviewResponse, error)
}

type interviewService struct {
	repo repositories.InterviewRepository
}

func NewInterviewService(repository repositories.InterviewRepository) InterviewUseCase {
	return &interviewService{
		repo: repository,
	}
}

func (i interviewService) CreateInterview(ctx *fiber.Ctx, req *requests.CreateInterviewRequest) error {
	model := &models.Interview{
		Label:     req.Label,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	}
	err := i.repo.CreateInterview(ctx.Context(), model)
	if err != nil {
		return err
	}

	return nil
}

func (i interviewService) GetInterviews(ctx *fiber.Ctx) ([]responses.InterviewResponse, error) {
	data, err := i.repo.GetInterviews(ctx.Context())
	if err != nil {
		return nil, err
	}

	var interviews []responses.InterviewResponse
	for _, interview := range data {
		interviews = append(interviews, responses.InterviewResponse{
			ID:        interview.ID,
			Label:     interview.Label,
			Status:    interview.Status,
			StartTime: interview.StartTime,
			EndTime:   interview.EndTime,
			Count:     interview.Count,
			MaxCount:  interview.MaxCount,
		})
	}

	return interviews, nil
}

func (i interviewService) ReserveInterview(ctx *fiber.Ctx, interviewID string) (*responses.InterviewResponse, error) {
	// check existed interview
	existedInterview, err := i.repo.GetInterview(ctx.Context(), interviewID)
	if err != nil {
		return nil, err
	}

	if existedInterview.Status == utils.ReservedInterview {
		return nil, exceptions.ErrInvalidInterview
	} else if existedInterview.Status == utils.CompletedInterview {
		return nil, exceptions.ErrCompletedInterview
	}

	data, err := i.repo.ReserveInterview(ctx.Context(), interviewID)
	if err != nil {
		return nil, err
	}

	return &responses.InterviewResponse{
		ID:        data.ID,
		Label:     data.Label,
		StartTime: data.StartTime,
		EndTime:   data.EndTime,
		Count:     data.Count,
		MaxCount:  data.MaxCount,
		Status:    data.Status,
	}, nil
}

func (i interviewService) UnreserveInterview(ctx *fiber.Ctx, interviewID string) (*responses.InterviewResponse, error) {
	// check existed interview
	existedInterview, err := i.repo.GetInterview(ctx.Context(), interviewID)
	if err != nil {
		return nil, err
	}

	if existedInterview.Status == utils.CompletedInterview {
		return nil, exceptions.ErrCompletedInterview
	}

	data, err := i.repo.UnreserveInterview(ctx.Context(), interviewID)
	if err != nil {
		return nil, err
	}

	return &responses.InterviewResponse{
		ID:        data.ID,
		Label:     data.Label,
		StartTime: data.StartTime,
		EndTime:   data.EndTime,
		Count:     data.Count,
		MaxCount:  data.MaxCount,
		Status:    data.Status,
	}, nil
}

// EndInterview implements InterviewUseCase.
func (i *interviewService) EndInterview(ctx *fiber.Ctx, interviewID string) (*responses.InterviewResponse, error) {
	// check existed interview
	existedInterview, err := i.repo.GetInterview(ctx.Context(), interviewID)
	if err != nil {
		return nil, err
	}

	if existedInterview.Status == utils.CompletedInterview {
		return nil, exceptions.ErrCompletedInterview
	}

	data, err := i.repo.EndInterview(ctx.Context(), interviewID)
	if err != nil {
		return nil, err
	}

	return &responses.InterviewResponse{
		ID:        data.ID,
		Label:     data.Label,
		StartTime: data.StartTime,
		EndTime:   data.EndTime,
		Count:     data.Count,
		MaxCount:  data.MaxCount,
		Status:    data.Status,
	}, nil
}
