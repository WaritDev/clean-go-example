package usecases

import (
	"context"
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/gofiber/fiber/v2/log"
	"strconv"
	"time"
)

type ScheduleUseCase interface {
	GetCurrent(ctx context.Context) (*responses.ScheduleResponse, error)
	BeginSchedule(ctx context.Context, scheduleID string) error
	CreateMany(ctx context.Context, schedules []requests.ScheduleCreateRequest) error
}

type scheduleService struct {
	repo repositories.ScheduleRepository
}

func NewScheduleService(repo repositories.ScheduleRepository) ScheduleUseCase {
	return &scheduleService{
		repo: repo,
	}
}

func (s *scheduleService) GetCurrent(ctx context.Context) (*responses.ScheduleResponse, error) {
	schedule, err := s.repo.GetCurrent(ctx)
	if err != nil {
		log.Error(err.Error())
		return nil, exceptions.ErrInternalServerError
	}

	if schedule == nil {
		return nil, exceptions.ErrScheduleNotFound
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if now >= schedule.Time {
		// completed event
		err := s.repo.CompleteCurrent(ctx, schedule.ID)
		if err != nil {
			return nil, err
		}
	}

	return &responses.ScheduleResponse{
		ID:     schedule.ID,
		Title:  schedule.Title,
		Time:   schedule.Time,
		Status: schedule.Status,
	}, nil
}

func (s *scheduleService) BeginSchedule(ctx context.Context, scheduleID string) error {
	id, err := strconv.Atoi(scheduleID)
	if err != nil {
		log.Error(err.Error())
		return exceptions.ErrInternalServerError
	}

	data, err := s.repo.BeginSchedule(ctx, id)
	if err != nil {
		log.Error(err.Error())
		return exceptions.ErrInternalServerError
	}

	if data == nil {
		return exceptions.ErrScheduleNotFound
	}

	return nil
}

func (s *scheduleService) CreateMany(ctx context.Context, schedules []requests.ScheduleCreateRequest) error {
	for _, schedule := range schedules {
		err := s.repo.Insert(ctx, schedule)
		if err != nil {
			return err
		}
	}

	return nil
}
