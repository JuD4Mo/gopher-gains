package workoutsession

import (
	"context"
)

type SetsRepository interface {
	Create(ctx context.Context, createDto *CreateExerciseSetDto) (*ExerciseSet, error)
	GetAll(ctx context.Context, filters SetFilters, limit, offset int) ([]ExerciseSet, error)
	GetById(ctx context.Context, id int) (*ExerciseSet, error)
	Update(ctx context.Context, id int, updateDto *UpdateExerciseSetDto) (*ExerciseSet, error)
	GetSetProgress(ctx context.Context, userId int, exerciseId int, step int, side string, specificDate string) (*SetProgressResponseDto, error)
	Delete(ctx context.Context, id int) error
	Count(ctx context.Context, filters SetFilters) (int, error)
}

type SetsService interface {
	CreateSet(ctx context.Context, createDto *CreateExerciseSetDto) (*ExerciseSet, error)
	GetAllSets(ctx context.Context, filters SetFilters, limit, offset int) ([]ExerciseSet, error)
	GetSetById(ctx context.Context, id int) (*ExerciseSet, error)
	UpdateSet(ctx context.Context, id int, updateDto *UpdateExerciseSetDto) (*ExerciseSet, error)
	GetSetProgress(ctx context.Context, userId int, exerciseId int, step int, side string, specificDate string) (*SetProgressResponseDto, error)
	DeleteExerciseSet(ctx context.Context, id int) error
	Count(ctx context.Context, filters SetFilters) (int, error)
}
