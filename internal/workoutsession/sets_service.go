package workoutsession

import (
	"context"
	"errors"
	"fmt"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/internal/exercise"
)

type setsService struct {
	repo            SetsRepository
	exerciseService exercise.Service
	sessionService  Service
}

func NewSetsService(repo SetsRepository, exerciseService exercise.Service, sessionService Service) SetsService {
	return &setsService{
		repo:            repo,
		exerciseService: exerciseService,
		sessionService:  sessionService,
	}
}

func (s *setsService) CreateSet(ctx context.Context, createDto *CreateExerciseSetDto) (*ExerciseSet, error) {
	// Also checks that the session belongs to the caller.
	if _, err := s.sessionService.GetSessionById(ctx, createDto.WsessionId); err != nil {
		return nil, err
	}

	set, err := s.repo.Create(ctx, createDto)
	if err != nil {
		return nil, err
	}

	return set, nil
}

func (s *setsService) GetAllSets(ctx context.Context, filters SetFilters, limit, offset int) ([]ExerciseSet, error) {
	filters.UserId = auth.From(ctx).ScopeUser(filters.UserId)

	sets, err := s.repo.GetAll(ctx, filters, limit, offset)
	if err != nil {
		return nil, err
	}

	return sets, nil
}

func (s *setsService) GetSetById(ctx context.Context, id int) (*ExerciseSet, error) {
	set, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.NewNotFoundError(
				fmt.Sprintf("error! exercise set with id: %d not found", id),
				true,
				nil,
			)
		}
		return nil, err
	}

	// A set belongs to the owner of its session.
	if _, err := s.sessionService.GetSessionById(ctx, set.WsessionId); err != nil {
		return nil, err
	}

	return set, nil
}

func (s *setsService) UpdateSet(ctx context.Context, id int, updateDto *UpdateExerciseSetDto) (*ExerciseSet, error) {
	_, err := s.GetSetById(ctx, id)
	if err != nil {
		return nil, err
	}

	set, err := s.repo.Update(ctx, id, updateDto)
	if err != nil {
		return nil, err
	}

	return set, nil
}

func (s *setsService) GetSetProgress(ctx context.Context, userId int, exerciseId int, step int, specificDate string) (*SetProgressResponseDto, error) {
	//validate exercise
	_, err := s.exerciseService.GetExerciseById(ctx, exerciseId)
	if err != nil {
		return nil, err
	}

	userId = auth.From(ctx).TargetUser(userId)

	progress, err := s.repo.GetSetProgress(ctx, userId, exerciseId, step, specificDate)
	if err != nil {
		return nil, err
	}

	return progress, nil
}

func (s *setsService) DeleteExerciseSet(ctx context.Context, id int) error {
	if _, err := s.GetSetById(ctx, id); err != nil {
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

func (s *setsService) Count(ctx context.Context, filters SetFilters) (int, error) {
	filters.UserId = auth.From(ctx).ScopeUser(filters.UserId)

	numSets, err := s.repo.Count(ctx, filters)
	if err != nil {
		return 0, err
	}

	return numSets, nil
}
