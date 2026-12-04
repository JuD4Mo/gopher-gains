package workoutsession

import (
	"context"
	"errors"
	"fmt"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/internal/routine"
)

type service struct {
	repo           Repository
	routineService routine.Service
}

func NewService(repo Repository, routineService routine.Service) Service {
	return &service{
		repo:           repo,
		routineService: routineService,
	}
}

func (s *service) CreateSession(ctx context.Context, createDto *CreateWorkoutSessionDto) (*WorkoutSession, error) {
	createDto.UserId = auth.From(ctx).TargetUser(createDto.UserId)

	// Only a routine the caller can see may be followed.
	if createDto.RoutineId != nil {
		if _, err := s.routineService.GetRoutineById(ctx, *createDto.RoutineId); err != nil {
			return nil, err
		}
	}

	session, err := s.repo.Create(ctx, createDto)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *service) GetAllSessions(ctx context.Context, filters Filters, limit, offset int) ([]WorkoutSession, error) {
	filters.UserId = auth.From(ctx).ScopeUser(filters.UserId)

	sessions, err := s.repo.GetAll(ctx, filters, limit, offset)
	if err != nil {
		return nil, err
	}

	return sessions, nil
}

func (s *service) GetSessionById(ctx context.Context, id int) (*WorkoutSession, error) {
	session, err := s.repo.GetById(ctx, id)
	if err == nil && !auth.From(ctx).CanAccess(session.UserId) {
		err = errs.ErrNotFound // do not reveal that it exists
	}
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.NewNotFoundError(
				fmt.Sprintf("error! session with id: %d not found", id),
				true,
				nil,
			)
		}
		return nil, err
	}

	return session, nil
}

func (s *service) UpdateSession(ctx context.Context, id int, updateDto *UpdateWorkoutSessionDto) (*WorkoutSession, error) {
	_, err := s.GetSessionById(ctx, id)
	if err != nil {
		return nil, err
	}

	session, err := s.repo.Update(ctx, id, updateDto)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *service) DeleteSession(ctx context.Context, id int) error {
	if _, err := s.GetSessionById(ctx, id); err != nil {
		return err
	}

	err := s.repo.Delete(ctx, id)
	if err == errs.ErrNotFound {
		return errs.NewNotFoundError(
			fmt.Sprintf("error! session with id: %d not found", id),
			true,
			nil,
		)
	}
	return err
}

func (s *service) Count(ctx context.Context, filters Filters) (int, error) {
	filters.UserId = auth.From(ctx).ScopeUser(filters.UserId)

	numSessions, err := s.repo.Count(ctx, filters)
	if err != nil {
		return 0, err
	}

	return numSessions, nil
}
