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
	if err := s.checkOpen(ctx, createDto.WsessionId); err != nil {
		return nil, err
	}
	// Someone else's own exercise is not found.
	if _, err := s.exerciseService.GetExerciseById(ctx, createDto.ExerciseId); err != nil {
		return nil, err
	}

	if createDto.EffortScale == "" {
		createDto.EffortScale = "rir"
	}
	if createDto.Unit == "" {
		createDto.Unit = "reps"
	}
	if createDto.WeightUnit == "" {
		createDto.WeightUnit = "kg"
	}
	if createDto.ToFailure {
		createDto.Rir = new(float64)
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

// checkOpen fails unless the session belongs to the caller and is still in progress:
// a finished session is a record and its sets do not change.
func (s *setsService) checkOpen(ctx context.Context, wsessionId int) error {
	session, err := s.sessionService.GetSessionById(ctx, wsessionId)
	if err != nil {
		return err
	}
	if session.Status == SessionStatusFinished {
		return errs.NewConflictError("this session is finished, its sets cannot change", true)
	}
	return nil
}

func (s *setsService) UpdateSet(ctx context.Context, id int, updateDto *UpdateExerciseSetDto) (*ExerciseSet, error) {
	set, err := s.GetSetById(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.checkOpen(ctx, set.WsessionId); err != nil {
		return nil, err
	}

	// A set taken to failure has nothing in reserve, and the other way around.
	if updateDto.ToFailure != nil && *updateDto.ToFailure {
		updateDto.Rir = new(float64)
	} else if updateDto.Rir != nil && *updateDto.Rir > 0 {
		updateDto.ToFailure = new(bool)
	}

	updated, err := s.repo.Update(ctx, id, updateDto)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *setsService) GetSetProgress(ctx context.Context, userId int, exerciseId int, step int, side string, specificDate string) (*SetProgressResponseDto, error) {
	//validate exercise
	_, err := s.exerciseService.GetExerciseById(ctx, exerciseId)
	if err != nil {
		return nil, err
	}

	userId = auth.From(ctx).TargetUser(userId)

	progress, err := s.repo.GetSetProgress(ctx, userId, exerciseId, step, side, specificDate)
	if err != nil {
		return nil, err
	}

	return progress, nil
}

func (s *setsService) DeleteExerciseSet(ctx context.Context, id int) error {
	set, err := s.GetSetById(ctx, id)
	if err != nil {
		return err
	}
	if err := s.checkOpen(ctx, set.WsessionId); err != nil {
		return err
	}

	err = s.repo.Delete(ctx, id)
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
