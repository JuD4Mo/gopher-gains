package exercise

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repo struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repo{
		pool: pool,
	}
}

// The group of an exercise follows the muscle the viewer chose for it, if any.
const muscleGroup = `CASE
		WHEN p.muscle IS NULL THEN e.target_muscle_group
		WHEN p.muscle IN ('lats', 'upper back', 'traps', 'lower back') THEN 'back'
		WHEN p.muscle IN ('biceps', 'triceps', 'forearms') THEN 'arms'
		WHEN p.muscle IN ('quads', 'hamstrings', 'glutes', 'calves', 'adductors') THEN 'legs'
		ELSE p.muscle::muscle_group_enum END`

// An exercise as the viewer reads it: catalog exercises in the viewer's
// language when there is a translation, their own exercises as they wrote them.
const selectExercise = `
	SELECT e.id, COALESCE(t.name, e.name) AS name, COALESCE(t.description, e.description) AS description,
		e.execution_tip, ` + muscleGroup + ` AS target_muscle_group, e.owner_id, e.created_at, e.updated_at,
		CASE WHEN t.name IS NOT NULL THEN e.name END AS original_name,
		COALESCE(p.unilateral, e.unilateral) AS unilateral,
		COALESCE(p.timed, e.timed) AS timed,
		COALESCE(p.muscle, e.muscle) AS muscle
	FROM exercise e
	LEFT JOIN exercise_translation t ON e.owner_id IS NULL AND t.source_name = e.name AND t.lang = @lang
	LEFT JOIN exercise_preference p ON p.exercise_id = e.id AND p.user_id = @viewer`

// fold lowercases and drops Spanish accents, so "biceps" finds "Bíceps".
func fold(sql string) string {
	return "translate(lower(" + sql + "), 'áéíóúüñ', 'aeiouun')"
}

// like escapes the characters LIKE treats as wildcards.
func like(word string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(word) + "%"
}

// where limits a list to what the viewer may see (the catalog and their own
// exercises; only their own with Mine) and to the filters. Each word of the
// name must be in the English name or in the translation, in any order:
// "press bench" finds "Barbell bench press".
func where(filters Filters, v Viewer, args pgx.NamedArgs) string {
	args["lang"] = v.Lang
	args["viewer"] = v.UserID
	conditions := []string{"(e.owner_id IS NULL OR e.owner_id = @viewer)"}
	if filters.Mine {
		conditions[0] = "e.owner_id = @viewer"
	}

	for i, word := range strings.Fields(filters.Name) {
		key := fmt.Sprintf("word%d", i)
		args[key] = like(word)
		conditions = append(conditions, fmt.Sprintf("(%s LIKE %s OR %s LIKE %s)",
			fold("e.name"), fold("@"+key), fold("COALESCE(t.name, '')"), fold("@"+key)))
	}

	if filters.MuscleGroup != "" {
		conditions = append(conditions, muscleGroup+` = @muscleGroup`)
		args["muscleGroup"] = filters.MuscleGroup
	}

	return " WHERE " + strings.Join(conditions, " AND ")
}

func (r *repo) Create(ctx context.Context, createExerciseDto *CreateExerciseDto, ownerId *int) (*Exercise, error) {
	stmt := `
		INSERT INTO exercise (
			name,
			target_muscle_group,
			description,
			execution_tip,
			owner_id,
			unilateral,
			timed,
			muscle
		)
		VALUES (
			@name,
			@muscleGroup,
			@description,
			@executionTip,
			@ownerId,
			@unilateral,
			@timed,
			@muscle
		)
		RETURNING *, NULL::text AS original_name
	`

	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{
		"name":         createExerciseDto.Name,
		"description":  createExerciseDto.Description,
		"executionTip": createExerciseDto.ExecutionTip,
		"muscleGroup":  createExerciseDto.TargetMuscleGroup,
		"ownerId":      ownerId,
		"unilateral":   createExerciseDto.Unilateral,
		"timed":        createExerciseDto.Timed,
		"muscle":       createExerciseDto.Muscle,
	})
	if err != nil {
		return nil, fmt.Errorf("error inserting exercise: %w", err)
	}

	exercise, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if err != nil {
		return nil, fmt.Errorf("error collecting row from table exercise: %w", err)
	}

	return &exercise, nil
}

func (r *repo) GetAll(ctx context.Context, filters Filters, v Viewer, limit, offset int) ([]Exercise, error) {
	args := pgx.NamedArgs{}
	stmt := selectExercise + where(filters, v, args)

	switch filters.Order {
	case 1:
		stmt += " ORDER BY e.created_at ASC, e.id ASC"
	case 0:
		stmt += " ORDER BY e.created_at DESC, e.id DESC"
	case 2:
		stmt += " ORDER BY name ASC"
	default:
		return nil, fmt.Errorf("order type unrecognized")
	}

	stmt += ` LIMIT @lim OFFSET @off`
	args["lim"] = limit
	args["off"] = offset

	rows, err := r.pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("error executing GetAll query: %w", err)
	}

	exercises, err := pgx.CollectRows(rows, pgx.RowToStructByName[Exercise])
	if err != nil {
		return nil, fmt.Errorf("error collecting exercises: %w", err)
	}

	return exercises, nil
}

// GetById finds an exercise the viewer may see. Admins see every exercise,
// so a member's own exercise shows by name in the sets they review.
func (r *repo) GetById(ctx context.Context, id int, v Viewer) (*Exercise, error) {
	stmt := selectExercise + ` WHERE e.id = @id AND (@admin OR e.owner_id IS NULL OR e.owner_id = @viewer)`
	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{"id": id, "lang": v.Lang, "viewer": v.UserID, "admin": v.Admin})
	if err != nil {
		return nil, fmt.Errorf("error executing GetById query: %w", err)
	}

	exercise, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w", errs.ErrNotFound)
		}
		return nil, fmt.Errorf("error getting exercise: %w", err)
	}

	return &exercise, nil
}

// NameTaken tells if the viewer already sees an exercise called name, in
// English or in their language, ignoring case and accents. except is an id
// to leave out, the exercise being renamed.
func (r *repo) NameTaken(ctx context.Context, name string, except int, v Viewer) (bool, error) {
	stmt := `SELECT EXISTS (` + selectExercise + `
		WHERE (e.owner_id IS NULL OR e.owner_id = @viewer) AND e.id <> @except
			AND (` + fold("e.name") + ` = ` + fold("@name") + ` OR ` + fold("COALESCE(t.name, '')") + ` = ` + fold("@name") + `))`
	var taken bool
	err := r.pool.QueryRow(ctx, stmt, pgx.NamedArgs{"name": strings.TrimSpace(name), "except": except, "lang": v.Lang, "viewer": v.UserID}).Scan(&taken)
	if err != nil {
		return false, fmt.Errorf("error checking exercise name: %w", err)
	}
	return taken, nil
}

func (r *repo) Update(ctx context.Context, id int, updateExerciseDto *UpdateExerciseDto) (*Exercise, error) {
	stmt := `
		UPDATE exercise
		SET 
	`
	columns := []string{"updated_at=CURRENT_TIMESTAMP"}
	args := pgx.NamedArgs{}

	if updateExerciseDto.Name != nil {
		columns = append(columns, "name=@name")
		args["name"] = *updateExerciseDto.Name
	}

	if updateExerciseDto.Description != nil {
		columns = append(columns, "description=@description")
		args["description"] = *updateExerciseDto.Description
	}

	if updateExerciseDto.ExecutionTip != nil {
		columns = append(columns, "execution_tip=@executionTip")
		args["executionTip"] = *updateExerciseDto.ExecutionTip
	}

	if updateExerciseDto.TargetMuscleGroup != nil {
		columns = append(columns, "target_muscle_group=@targetMuscleGroup")
		args["targetMuscleGroup"] = *updateExerciseDto.TargetMuscleGroup
	}

	if updateExerciseDto.Unilateral != nil {
		columns = append(columns, "unilateral=@unilateral")
		args["unilateral"] = *updateExerciseDto.Unilateral
	}

	if updateExerciseDto.Timed != nil {
		columns = append(columns, "timed=@timed")
		args["timed"] = *updateExerciseDto.Timed
	}

	if updateExerciseDto.Muscle != nil {
		columns = append(columns, "muscle=@muscle")
		args["muscle"] = *updateExerciseDto.Muscle
	} else if updateExerciseDto.TargetMuscleGroup != nil {
		// Only a group, from an app that does not know muscles: the muscle stays
		// while it belongs to that group.
		columns = append(columns, "muscle=CASE WHEN target_muscle_group=@targetMuscleGroup THEN muscle END")
	}

	stmt += strings.Join(columns, ",")
	stmt += " WHERE id=@id RETURNING *, NULL::text AS original_name"
	args["id"] = id

	rows, err := r.pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("error executing Update query: %w", err)
	}

	updatedExercise, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Exercise])
	if err != nil {
		return nil, fmt.Errorf("error updating exercise: %w", err)
	}

	return &updatedExercise, nil
}

// GetExercise1RM averages the Epley and Brzycki formulas on the best set of the
// four weeks before the last time the exercise was trained: recent enough to
// be today's strength, wide enough that one light day does not hide it.
// Sets of more than 12 repetitions are left out, the formulas are not
// reliable there, and so are sets logged in seconds and warm-up sets.
func (r *repo) GetExercise1RM(ctx context.Context, userId, exerciseId int, side string) (*OneRepMax, error) {
	stmt := `
		WITH valid AS (
			SELECT
				es.weight,
				es.repetitions,
				ws.start_time,
				(es.weight * (1 + es.repetitions / 30.0)
					+ es.weight / (1.0278 - 0.0278 * es.repetitions)) / 2 AS one_rm
			FROM exercise_set es
			JOIN workout_session ws ON ws.id = es.wsession_id
			WHERE es.exercise_id = @exerciseId
				AND ws.user_id = @userId
				AND es.unit = 'reps'
				AND NOT es.warmup
				AND es.repetitions BETWEEN 1 AND 12
				AND es.weight > 0
				AND (@side = '' OR es.side = @side)
		)
		SELECT round(one_rm, 1)::float8 AS one_rm, weight::float8 AS weight, repetitions, start_time AS date
		FROM valid
		WHERE start_time >= (SELECT max(start_time) FROM valid) - interval '28 days'
		ORDER BY one_rm DESC, start_time DESC
		LIMIT 1
	`
	rows, err := r.pool.Query(ctx, stmt, pgx.NamedArgs{
		"userId":     userId,
		"exerciseId": exerciseId,
		"side":       side,
	})
	if err != nil {
		return nil, fmt.Errorf("error executing 1RM: %w", err)
	}

	best, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[OneRepMax])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrNotFound
		}
		return nil, fmt.Errorf("error collecting 1RM: %w", err)
	}

	return &best, nil
}

func (r *repo) Count(ctx context.Context, filters Filters, v Viewer) (int, error) {
	args := pgx.NamedArgs{}
	stmt := `SELECT COUNT(*) FROM (` + selectExercise + where(filters, v, args) + `) x`

	var count int
	err := r.pool.QueryRow(ctx, stmt, args).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting exercises: %w", err)
	}

	return count, nil
}

func (r *repo) SetPreference(ctx context.Context, userId, exerciseId int, preference Preference, value any) error {
	// The column is one of the Preference constants, never input. The other
	// choice in the row stays as it is.
	column := string(preference)
	stmt := `INSERT INTO exercise_preference (user_id, exercise_id, ` + column + `) VALUES (@userId, @exerciseId, @value)
		ON CONFLICT (user_id, exercise_id) DO UPDATE SET ` + column + ` = EXCLUDED.` + column
	if _, err := r.pool.Exec(ctx, stmt, pgx.NamedArgs{"userId": userId, "exerciseId": exerciseId, "value": value}); err != nil {
		return fmt.Errorf("error saving exercise preference: %w", err)
	}
	return nil
}
