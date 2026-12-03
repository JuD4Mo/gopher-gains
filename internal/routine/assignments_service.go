package routine

import (
	"context"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
)

type assignmentsService struct {
	repo           AssignmentsRepository
	routineService Service
}

func NewAssignmentsService(repo AssignmentsRepository, routineService Service) AssignmentsService {
	return &assignmentsService{
		repo:           repo,
		routineService: routineService,
	}
}

func (s *assignmentsService) AssignRoutine(ctx context.Context, createDto *CreateUserRoutineDto) (*UserRoutine, error) {
	createDto.UserId = auth.From(ctx).TargetUser(createDto.UserId)

	// Members can only take routines they can already see.
	if _, err := s.routineService.GetRoutineById(ctx, createDto.RoutineId); err != nil {
		return nil, err
	}

	userRoutine, err := s.repo.Create(ctx, createDto)
	if err != nil {
		return nil, err
	}

	return userRoutine, nil
}

func (s *assignmentsService) GetUserRoutines(ctx context.Context, userId int) ([]UserRoutine, error) {
	if !auth.From(ctx).CanAccess(userId) {
		return nil, auth.ErrForbidden()
	}

	routines, err := s.repo.GetByUserId(ctx, userId)
	if err != nil {
		return nil, err
	}

	return routines, nil
}

func (s *assignmentsService) GetRoutineUsers(ctx context.Context, routineId int) ([]UserRoutine, error) {
	users, err := s.repo.GetByRoutineId(ctx, routineId)
	if err != nil {
		return nil, err
	}

	return users, nil
}
