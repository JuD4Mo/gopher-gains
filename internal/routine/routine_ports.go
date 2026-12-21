package routine

import "context"

type Repository interface {
	Create(ctx context.Context, createRoutineDto *CreateRoutineDto, ownerId int) (*Routine, error)
	GetAll(ctx context.Context, filters Filters, limit, offset int) ([]Routine, error)
	GetById(ctx context.Context, id, visibleTo int) (*Routine, error)
	Update(ctx context.Context, id int, updateRoutineDto *UpdateRoutineDto) (*Routine, error)
	Count(ctx context.Context, filters Filters) (int, error)
	Delete(ctx context.Context, id int) error
}

type Service interface {
	CreateRoutine(ctx context.Context, createRoutineDto *CreateRoutineDto) (*Routine, error)
	GetAllRoutines(ctx context.Context, filters Filters, limit, offset int) ([]Routine, error)
	GetRoutineById(ctx context.Context, id int) (*Routine, error)
	GetEditableRoutine(ctx context.Context, id int) (*Routine, error)
	UpdateRoutine(ctx context.Context, id int, updateRoutineDto *UpdateRoutineDto) (*Routine, error)
	Count(ctx context.Context, filters Filters) (int, error)
	// DeleteRoutine removes a routine the caller may edit. Sessions that followed
	// it stay, without the routine.
	DeleteRoutine(ctx context.Context, id int) error
}
