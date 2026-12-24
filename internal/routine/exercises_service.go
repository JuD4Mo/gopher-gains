package routine

import (
	"context"
	"errors"
	"fmt"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
)

type exercisesService struct {
	repo           ExercisesRepository
	routineService Service
}

func NewExercisesService(repo ExercisesRepository, routineService Service) ExercisesService {
	return &exercisesService{
		repo:           repo,
		routineService: routineService,
	}
}

func (s *exercisesService) AddExercise(ctx context.Context, createDto *CreateRoutineExerciseDto) (*RoutineExercise, error) {
	if _, err := s.routineService.GetEditableRoutine(ctx, createDto.RoutineId); err != nil {
		return nil, err
	}

	re, err := s.repo.Create(ctx, createDto)
	if err != nil {
		return nil, translateStepError(err)
	}

	return re, nil
}

func (s *exercisesService) GetRoutineExercises(ctx context.Context, routineId int) ([]RoutineExercise, error) {
	if _, err := s.routineService.GetRoutineById(ctx, routineId); err != nil {
		return nil, err
	}

	exercises, err := s.repo.GetByRoutineId(ctx, routineId)
	if err != nil {
		return nil, err
	}

	return exercises, nil
}

func (s *exercisesService) UpdateStep(ctx context.Context, routineId, exerciseId int, stepNumber int) (*RoutineExercise, error) {
	if _, err := s.routineService.GetEditableRoutine(ctx, routineId); err != nil {
		return nil, err
	}

	re, err := s.repo.UpdateStep(ctx, routineId, exerciseId, stepNumber)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, notInRoutine(routineId, exerciseId)
		}
		return nil, translateStepError(err)
	}

	return re, nil
}

func (s *exercisesService) RemoveExercise(ctx context.Context, routineId, exerciseId int) error {
	if _, err := s.routineService.GetEditableRoutine(ctx, routineId); err != nil {
		return err
	}

	err := s.repo.Delete(ctx, routineId, exerciseId)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return notInRoutine(routineId, exerciseId)
		}
		return err
	}

	return nil
}

func notInRoutine(routineId, exerciseId int) error {
	return errs.NewNotFoundError(
		fmt.Sprintf("exercise with id: %d is not in routine with id: %d", exerciseId, routineId),
		true,
		nil,
	)
}

func translateStepError(err error) error {
	if errors.Is(err, errDuplicateStep) {
		return errs.NewBadRequestError(
			"There is already an exercise with this step number",
			true,
			nil,
			[]errs.FieldError{
				{
					Field: "step_number",
					Error: "step_number must be unique for each routine",
				},
			},
		)
	}
	return err
}
