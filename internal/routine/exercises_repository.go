package routine

import (
	"context"
	"errors"
	"fmt"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Name of the UNIQUE (routine_id, step_number) constraint, see migration 003.
const uniqueStepConstraint = "routine_exercise_routine_id_step_number_key"

var errDuplicateStep = errors.New("duplicate step number")

func isDuplicateStep(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.ConstraintName == uniqueStepConstraint
}

type exercisesRepo struct {
	pool *pgxpool.Pool
}

func NewExercisesRepository(pool *pgxpool.Pool) ExercisesRepository {
	return &exercisesRepo{
		pool: pool,
	}
}

func (r *exercisesRepo) Create(ctx context.Context, createDto *CreateRoutineExerciseDto) (*RoutineExercise, error) {
	stmt := `
		INSERT INTO routine_exercise (
			routine_id,
			exercise_id,
			step_number
		)
		VALUES (
			@routineId,
			@exerciseId,
			@stepNumber
		)
		RETURNING *
	`

	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{
		"routineId":  createDto.RoutineId,
		"exerciseId": createDto.ExerciseId,
		"stepNumber": createDto.StepNumber,
	})
	if err != nil {
		return nil, fmt.Errorf("error inserting routine exercise: %w", err)
	}

	re, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[RoutineExercise])
	if err != nil {
		if isDuplicateStep(err) {
			return nil, errDuplicateStep
		}
		return nil, fmt.Errorf("error collecting row from routine_exercise: %w", err)
	}

	return &re, nil
}

func (r *exercisesRepo) GetByRoutineId(ctx context.Context, routineId int) ([]RoutineExercise, error) {
	stmt := `
		SELECT * FROM routine_exercise
		WHERE routine_id = @routineId
		ORDER BY step_number ASC
	`

	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{"routineId": routineId})
	if err != nil {
		return nil, fmt.Errorf("error executing GetByRoutineId query: %w", err)
	}

	exercises, err := pgx.CollectRows(rows, pgx.RowToStructByName[RoutineExercise])
	if err != nil {
		return nil, fmt.Errorf("error collecting routine exercises: %w", err)
	}

	return exercises, nil
}

func (r *exercisesRepo) UpdateStep(ctx context.Context, routineId, exerciseId int, stepNumber int) (*RoutineExercise, error) {
	stmt := `
		UPDATE routine_exercise
		SET step_number = @stepNumber
		WHERE routine_id = @routineId AND exercise_id = @exerciseId
		RETURNING *
	`

	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{
		"routineId":  routineId,
		"exerciseId": exerciseId,
		"stepNumber": stepNumber,
	})
	if err != nil {
		return nil, fmt.Errorf("error updating routine exercise step: %w", err)
	}

	re, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[RoutineExercise])
	if err != nil {
		if isDuplicateStep(err) {
			return nil, errDuplicateStep
		}
		return nil, fmt.Errorf("error collecting updated routine exercise: %w", err)
	}

	return &re, nil
}

func (r *exercisesRepo) Delete(ctx context.Context, routineId, exerciseId int) error {
	stmt := `
		DELETE FROM routine_exercise
		WHERE routine_id = @routineId AND exercise_id = @exerciseId
	`

	tag, err := r.pool.Exec(ctx, stmt, pgx.NamedArgs{
		"routineId":  routineId,
		"exerciseId": exerciseId,
	})
	if err != nil {
		return fmt.Errorf("error deleting routine exercise: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}
