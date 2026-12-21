package routine

import (
	"context"
	"errors"
	"fmt"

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

func (s *service) CreateRoutine(ctx context.Context, createRoutineDto *CreateRoutineDto) (*Routine, error) {
	p := auth.From(ctx)
	if !p.Admin {
		createRoutineDto.RoutineType = Customized
	}

	routine, err := s.repo.Create(ctx, createRoutineDto, p.UserID)
	if err != nil {
		return nil, err
	}
	return routine, nil
}

func (s *service) GetAllRoutines(ctx context.Context, filters Filters, limit, offset int) ([]Routine, error) {
	filters.VisibleTo = auth.From(ctx).ScopeUser(0)

	routines, err := s.repo.GetAll(ctx, filters, limit, offset)
	if err != nil {
		return nil, err
	}

	return routines, nil
}

func (s *service) GetRoutineById(ctx context.Context, id int) (*Routine, error) {
	routine, err := s.repo.GetById(ctx, id, auth.From(ctx).ScopeUser(0))
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.NewNotFoundError(
				fmt.Sprintf("error! routine with id: %d not found", id),
				true,
				nil,
			)
		}
		return nil, err
	}

	return routine, nil
}

// GetEditableRoutine fails unless the caller may change the routine: admins can
// change any of them, members only the customized ones they created.
func (s *service) GetEditableRoutine(ctx context.Context, id int) (*Routine, error) {
	routine, err := s.GetRoutineById(ctx, id)
	if err != nil {
		return nil, err
	}

	p := auth.From(ctx)
	owns := routine.OwnerId != nil && *routine.OwnerId == p.UserID && routine.RoutineType == Customized
	if !p.Admin && !owns {
		return nil, auth.ErrForbidden()
	}

	return routine, nil
}

func (s *service) UpdateRoutine(ctx context.Context, id int, updateRoutineDto *UpdateRoutineDto) (*Routine, error) {
	_, err := s.GetEditableRoutine(ctx, id)
	if err != nil {
		return nil, err
	}

	if !auth.From(ctx).Admin && updateRoutineDto.RoutineType != nil && *updateRoutineDto.RoutineType != Customized {
		return nil, auth.ErrForbidden()
	}

	routine, err := s.repo.Update(ctx, id, updateRoutineDto)
	if err != nil {
		return nil, err
	}

	return routine, nil
}

func (s *service) Count(ctx context.Context, filters Filters) (int, error) {
	filters.VisibleTo = auth.From(ctx).ScopeUser(0)

	numRoutines, err := s.repo.Count(ctx, filters)
	if err != nil {
		return 0, err
	}

	return numRoutines, nil
}

func (s *service) DeleteRoutine(ctx context.Context, id int) error {
	if _, err := s.GetEditableRoutine(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}
