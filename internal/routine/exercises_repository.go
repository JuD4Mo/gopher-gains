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
		-- Only an exercise the routine's owner can see: the catalog or their own.
		SELECT r.id, e.id, @stepNumber
		FROM exercise e
		JOIN routine r ON r.id = @routineId
		WHERE e.id = @exerciseId AND (e.owner_id IS NULL OR e.owner_id = r.owner_id)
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NewNotFoundError(fmt.Sprintf("exercise with id: %d not found", createDto.ExerciseId), true, nil)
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

// UpdateStep moves an exercise to another place in the routine. If another
// exercise is there, the two trade places.
func (r *exercisesRepo) UpdateStep(ctx context.Context, routineId, exerciseId int, stepNumber int) (*RoutineExercise, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting the step change: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// One change of order at a time for each routine.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM routine WHERE id = $1 FOR UPDATE`, routineId); err != nil {
		return nil, fmt.Errorf("error locking routine: %w", err)
	}

	var current, last int
	err = tx.QueryRow(ctx, `
		SELECT step_number, (SELECT MAX(step_number) FROM routine_exercise WHERE routine_id = $1)
		FROM routine_exercise
		WHERE routine_id = $1 AND exercise_id = $2
	`, routineId, exerciseId).Scan(&current, &last)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrNotFound
		}
		return nil, fmt.Errorf("error reading routine exercise step: %w", err)
	}

	if stepNumber != current {
		// Two rows never share a number, not even for a moment: wait past the end.
		if _, err := tx.Exec(ctx, `
			UPDATE routine_exercise SET step_number = $3
			WHERE routine_id = $1 AND exercise_id = $2
		`, routineId, exerciseId, max(last, stepNumber)+1); err != nil {
			return nil, fmt.Errorf("error freeing routine exercise step: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE routine_exercise SET step_number = $3
			WHERE routine_id = $1 AND step_number = $2
		`, routineId, stepNumber, current); err != nil {
			return nil, fmt.Errorf("error moving the other routine exercise: %w", err)
		}
	}

	rows, err := tx.Query(ctx, `
		UPDATE routine_exercise SET step_number = $3
		WHERE routine_id = $1 AND exercise_id = $2
		RETURNING *
	`, routineId, exerciseId, stepNumber)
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

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error saving the step change: %w", err)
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
