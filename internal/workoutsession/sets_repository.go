package workoutsession

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type setsRepo struct {
	pool *pgxpool.Pool
}

func NewSetsRepository(pool *pgxpool.Pool) SetsRepository {
	return &setsRepo{
		pool: pool,
	}
}

func (r *setsRepo) Create(ctx context.Context, createDto *CreateExerciseSetDto) (*ExerciseSet, error) {
	stmt := `
		INSERT INTO exercise_set (
			wsession_id,
			exercise_id,
			step_number,
			weight,
			repetitions,
			rir,
			to_failure,
			effort_scale,
			side,
			unit,
			warmup,
			weight_unit
		)
		VALUES (
			@wsessionId,
			@exerciseId,
			@stepNumber,
			@weight,
			@repetitions,
			@rir,
			@toFailure,
			@effortScale,
			NULLIF(@side, ''),
			@unit,
			@warmup,
			@weightUnit
		)
		RETURNING *
	`

	args := pgx.NamedArgs{
		"wsessionId":  createDto.WsessionId,
		"exerciseId":  createDto.ExerciseId,
		"stepNumber":  createDto.StepNumber,
		"weight":      createDto.Weight,
		"repetitions": createDto.Repetitions,
		"toFailure":   createDto.ToFailure,
		"effortScale": createDto.EffortScale,
		"side":        createDto.Side,
		"unit":        createDto.Unit,
		"warmup":      createDto.Warmup,
		"weightUnit":  createDto.WeightUnit,
	}

	if createDto.Rir != nil {
		args["rir"] = *createDto.Rir
	} else {
		args["rir"] = 3
	}

	rows, err := r.pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("error inserting exercise set: %w", err)
	}

	set, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[ExerciseSet])
	if err != nil {
		return nil, fmt.Errorf("error collecting row from exercise_set: %w", err)
	}

	return &set, nil
}

func (r *setsRepo) GetAll(ctx context.Context, filters SetFilters, limit, offset int) ([]ExerciseSet, error) {
	args := pgx.NamedArgs{}
	conditions := []string{}

	if filters.UserId != 0 {
		conditions = append(conditions, "wsession_id IN (SELECT id FROM workout_session WHERE user_id = @userId)")
		args["userId"] = filters.UserId
	}

	if filters.WsessionId != 0 {
		conditions = append(conditions, "wsession_id = @wsessionId")
		args["wsessionId"] = filters.WsessionId
	}

	if filters.ExerciseId != 0 {
		conditions = append(conditions, "exercise_id = @exerciseId")
		args["exerciseId"] = filters.ExerciseId
	}

	stmt := `SELECT * FROM exercise_set`

	if len(conditions) > 0 {
		stmt += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	switch filters.Order {
	case 1:
		stmt += " ORDER BY created_at ASC"
	case 0:
		stmt += " ORDER BY created_at DESC"
	default:
		return nil, fmt.Errorf("order type unrecognized")
	}

	stmt += ` LIMIT @lim OFFSET @off`
	args["lim"] = limit
	args["off"] = offset

	rows, err := r.pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("error executing GetAll sets query: %w", err)
	}

	sets, err := pgx.CollectRows(rows, pgx.RowToStructByName[ExerciseSet])
	if err != nil {
		return nil, fmt.Errorf("error collecting exercise sets: %w", err)
	}

	return sets, nil
}

func (r *setsRepo) GetById(ctx context.Context, id int) (*ExerciseSet, error) {
	stmt := `
		SELECT * FROM exercise_set
		WHERE id = @id
	`

	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{"id": id})
	if err != nil {
		return nil, fmt.Errorf("error executing GetById set query: %w", err)
	}

	set, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[ExerciseSet])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w", errs.ErrNotFound)
		}
		return nil, fmt.Errorf("error getting exercise set: %w", err)
	}

	return &set, nil
}

func (r *setsRepo) Update(ctx context.Context, id int, updateDto *UpdateExerciseSetDto) (*ExerciseSet, error) {
	stmt := `
		UPDATE exercise_set
		SET 
	`
	columns := []string{}
	args := pgx.NamedArgs{}

	if updateDto.Weight != nil {
		columns = append(columns, "weight=@weight")
		args["weight"] = *updateDto.Weight
	}

	if updateDto.Repetitions != nil {
		columns = append(columns, "repetitions=@repetitions")
		args["repetitions"] = *updateDto.Repetitions
	}

	if updateDto.Rir != nil {
		columns = append(columns, "rir=@rir")
		args["rir"] = *updateDto.Rir
	}

	if updateDto.EffortScale != nil {
		columns = append(columns, "effort_scale=@effortScale")
		args["effortScale"] = *updateDto.EffortScale
	}

	if updateDto.ToFailure != nil {
		columns = append(columns, "to_failure=@toFailure")
		args["toFailure"] = *updateDto.ToFailure
	}

	if updateDto.StepNumber != nil {
		columns = append(columns, "step_number=@stepNumber")
		args["stepNumber"] = *updateDto.StepNumber
	}

	if updateDto.Warmup != nil {
		columns = append(columns, "warmup=@warmup")
		args["warmup"] = *updateDto.Warmup
	}

	if updateDto.WeightUnit != nil {
		columns = append(columns, "weight_unit=@weightUnit")
		args["weightUnit"] = *updateDto.WeightUnit
	}

	stmt += strings.Join(columns, ",")
	stmt += " WHERE id=@id RETURNING *"
	args["id"] = id

	rows, err := r.pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("error executing Update set query: %w", err)
	}

	updatedSet, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[ExerciseSet])
	if err != nil {
		return nil, fmt.Errorf("error updating exercise set: %w", err)
	}

	return &updatedSet, nil
}

func (r *setsRepo) GetSetProgress(ctx context.Context, userId int, exerciseId int, step int, side string, specificDate string) (*SetProgressResponseDto, error) {
	stmt := `
		WITH exercise_progress AS (
				SELECT
						ws.start_time as start_time,
						es.weight,
						es.repetitions,
						LAG(es.weight) OVER (PARTITION BY es.unit ORDER BY ws.start_time) AS prev_weight,
						LAG(es.repetitions) OVER (PARTITION BY es.unit ORDER BY ws.start_time) AS prev_reps
				FROM workout_session ws
				JOIN exercise_set es ON ws.id = es.wsession_id
				JOIN exercise e ON es.exercise_id = e.id
				WHERE e.id = @exerciseId
					AND ws.user_id = @userId
					AND es.step_number = @step
					AND NOT es.warmup
					AND es.side IS NOT DISTINCT FROM NULLIF(@side, '')
				order by ws.start_time desc
		)
		SELECT
				*,
				CASE
						WHEN prev_weight IS NULL THEN NULL
						WHEN repetitions = prev_reps THEN
								(weight - prev_weight) * 100 / NULLIF(prev_weight, 0)
						WHEN weight = prev_weight THEN
								(repetitions - prev_reps) * 100 / prev_reps
						ELSE
								((weight * repetitions) - (prev_weight * prev_reps))
								* 100
								/ NULLIF(prev_weight * prev_reps, 0)
				END AS progress_pct
		FROM exercise_progress
		where start_time::date = @specificDate;
	`

	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{
		"userId":       userId,
		"exerciseId":   exerciseId,
		"step":         step,
		"side":         side,
		"specificDate": specificDate,
	})
	if err != nil {
		return nil, fmt.Errorf("error executing previous set progress: %w", err)
	}

	progress, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[SetProgressResponseDto])
	if err != nil {
		return nil, fmt.Errorf("error collecting progress row: %w", err)
	}

	return &progress, nil
}

func (r *setsRepo) Delete(ctx context.Context, id int) error {
	stmt := "DELETE FROM exercise_set WHERE id=@id"
	args := pgx.NamedArgs{
		"id": id,
	}

	tag, err := r.pool.Exec(ctx, stmt, args)
	if err != nil {
		return fmt.Errorf("error deleting exercise_set: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *setsRepo) Count(ctx context.Context, filters SetFilters) (int, error) {
	args := pgx.NamedArgs{}
	conditions := []string{}

	if filters.UserId != 0 {
		conditions = append(conditions, "wsession_id IN (SELECT id FROM workout_session WHERE user_id = @userId)")
		args["userId"] = filters.UserId
	}

	if filters.WsessionId != 0 {
		conditions = append(conditions, "wsession_id = @wsessionId")
		args["wsessionId"] = filters.WsessionId
	}

	if filters.ExerciseId != 0 {
		conditions = append(conditions, "exercise_id = @exerciseId")
		args["exerciseId"] = filters.ExerciseId
	}

	stmt := `SELECT COUNT(*) FROM exercise_set`

	if len(conditions) > 0 {
		stmt += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	var count int
	err := r.pool.QueryRow(ctx, stmt, args).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting exercise sets: %w", err)
	}

	return count, nil
}
