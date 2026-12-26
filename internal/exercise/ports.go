package exercise

import "context"

type Repository interface {
	Create(ctx context.Context, createExerciseDto *CreateExerciseDto, ownerId *int) (*Exercise, error)
	GetAll(ctx context.Context, filters Filters, v Viewer, limit, offset int) ([]Exercise, error)
	GetById(ctx context.Context, id int, v Viewer) (*Exercise, error)
	NameTaken(ctx context.Context, name string, except int, v Viewer) (bool, error)
	GetExercise1RM(ctx context.Context, userId, exerciseId int, side string) (*OneRepMax, error)
	Count(ctx context.Context, filter Filters, v Viewer) (int, error)
	Update(ctx context.Context, id int, updateExerciseDto *UpdateExerciseDto) (*Exercise, error)
	// SetPreference saves one choice of a member for an exercise, a *bool or a
	// *string (the muscle); nil removes it.
	SetPreference(ctx context.Context, userId, exerciseId int, preference Preference, value any) error
}

type Service interface {
	CreateExercise(ctx context.Context, createExerciseDto *CreateExerciseDto) (*Exercise, error)
	GetAllExercises(ctx context.Context, filters Filters, limit, offset int) ([]Exercise, error)
	GetExerciseById(ctx context.Context, id int) (*Exercise, error)
	GetExercise1RM(ctx context.Context, userId, exerciseId int, side string) (*OneRepMax, error)
	Count(ctx context.Context, filters Filters) (int, error)
	UpdateExercise(ctx context.Context, id int, updateExerciseDto *UpdateExerciseDto) (*Exercise, error)
	SetPreference(ctx context.Context, id int, preference Preference, value *bool) (*Exercise, error)
	SetMuscle(ctx context.Context, id int, muscle string) (*Exercise, error)
}
