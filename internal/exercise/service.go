package exercise

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/errs"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

// CreateExercise adds to the catalog when an admin makes it; anyone else
// makes it for themselves, seen by nobody else.
func (s *service) CreateExercise(ctx context.Context, createExerciseDto *CreateExerciseDto) (*Exercise, error) {
	v := viewer(ctx)
	createExerciseDto.Name = strings.TrimSpace(createExerciseDto.Name)
	if err := s.checkName(ctx, createExerciseDto.Name, 0, v); err != nil {
		return nil, err
	}

	var ownerId *int
	if !v.Admin {
		ownerId = &v.UserID
	}

	exercise, err := s.repo.Create(ctx, createExerciseDto, ownerId)
	if err != nil {
		return nil, err
	}

	return exercise, nil
}

func (s *service) GetAllExercises(ctx context.Context, filters Filters, limit, offset int) ([]Exercise, error) {
	exercises, err := s.repo.GetAll(ctx, filters, viewer(ctx), limit, offset)
	if err != nil {
		return nil, err
	}

	return exercises, nil
}

func (s *service) Count(ctx context.Context, filters Filters) (int, error) {
	numExercises, err := s.repo.Count(ctx, filters, viewer(ctx))
	if err != nil {
		return 0, err
	}

	return numExercises, nil
}

func (s *service) GetExerciseById(ctx context.Context, id int) (*Exercise, error) {
	exercise, err := s.repo.GetById(ctx, id, viewer(ctx))
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.NewNotFoundError(
				fmt.Sprintf("error! exercise with id: %d not found", id),
				true,
				nil,
			)
		}
		return nil, err
	}

	return exercise, nil
}

func (s *service) GetExercise1RM(ctx context.Context, userId, exerciseId int) (*OneRepMax, error) {
	//check if the exercise exists
	_, err := s.GetExerciseById(ctx, exerciseId)
	if err != nil {
		return nil, err
	}

	userId = auth.From(ctx).TargetUser(userId)

	oneRM, err := s.repo.GetExercise1RM(ctx, userId, exerciseId)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.NewNotFoundError(
				fmt.Sprintf("user with id: %d has no sets of 1 to 12 repetitions for exercise with id: %d yet", userId, exerciseId),
				true,
				nil,
			)
		}
		return nil, err
	}

	return oneRM, nil
}

// UpdateExercise lets admins change any exercise, and members their own.
func (s *service) UpdateExercise(ctx context.Context, id int, updateExerciseDto *UpdateExerciseDto) (*Exercise, error) {
	current, err := s.GetExerciseById(ctx, id)
	if err != nil {
		return nil, err
	}

	v := viewer(ctx)
	if current.OwnerId == nil && !v.Admin || current.OwnerId != nil && !auth.From(ctx).CanAccess(*current.OwnerId) {
		return nil, auth.ErrForbidden()
	}

	if updateExerciseDto.Name != nil {
		name := strings.TrimSpace(*updateExerciseDto.Name)
		updateExerciseDto.Name = &name
		// Same name as another exercise its owner sees.
		if current.OwnerId != nil {
			v.UserID = *current.OwnerId
		}
		if err := s.checkName(ctx, name, id, v); err != nil {
			return nil, err
		}
	}

	exercise, err := s.repo.Update(ctx, id, updateExerciseDto)
	if err != nil {
		return nil, err
	}

	return exercise, nil
}

func (s *service) checkName(ctx context.Context, name string, except int, v Viewer) error {
	taken, err := s.repo.NameTaken(ctx, name, except, v)
	if err != nil {
		return err
	}
	if taken {
		return errs.NewConflictError("There is already an exercise with this name", true)
	}
	return nil
}
