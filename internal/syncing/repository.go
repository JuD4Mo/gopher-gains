package syncing

import (
	"context"
	"errors"
	"fmt"
	"github.com/JuD4Mo/gopher-gains/internal/workoutsession"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Push(ctx context.Context, userId int, dto *PushDto) (*PushResult, error)
	Pull(ctx context.Context, userId int, since int64) (*PullResult, error)
}

type repo struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repo{pool: pool}
}

// Session upsert. Nothing is written when the saved row is newer, belongs to
// someone else or was deleted. A device clock ahead of the server cannot
// make its change win forever: updated_at is capped at now.
const upsertSession = `
	INSERT INTO workout_session (client_id, user_id, start_time, end_time, status, observations, routine_id, exercise_notes, updated_at)
	SELECT @clientId::uuid, @userId::int, @startTime::timestamptz, @endTime::timestamptz, @status::session_status_enum, @observations::text,
		(SELECT id FROM routine WHERE id = @routineId::int), @exerciseNotes::jsonb, LEAST(@updatedAt::timestamptz, CURRENT_TIMESTAMP)
	WHERE NOT EXISTS (SELECT 1 FROM sync_tombstone WHERE client_id = @clientId::uuid)
	ON CONFLICT (client_id) DO UPDATE SET
		start_time = EXCLUDED.start_time,
		end_time = EXCLUDED.end_time,
		status = EXCLUDED.status,
		observations = EXCLUDED.observations,
		routine_id = EXCLUDED.routine_id,
		exercise_notes = EXCLUDED.exercise_notes,
		updated_at = EXCLUDED.updated_at
	WHERE workout_session.user_id = EXCLUDED.user_id AND workout_session.updated_at <= EXCLUDED.updated_at
	RETURNING id
`

// Set upsert, under the same rules. The set only lands in a session of the
// caller, for an exercise the caller can see (the catalog or their own).
const upsertSet = `
	INSERT INTO exercise_set (client_id, wsession_id, exercise_id, step_number, weight, repetitions, rir, to_failure, effort_scale, side, unit, warmup, weight_unit, created_at, updated_at)
	SELECT @clientId::uuid, ws.id, @exerciseId::int, @stepNumber::int, @weight::numeric, @repetitions::int, @rir::numeric, @toFailure::boolean, @effortScale::text, NULLIF(@side::text, ''), COALESCE(NULLIF(@unit::text, ''), 'reps'),
		COALESCE(@warmup::boolean, FALSE), COALESCE(NULLIF(@weightUnit::text, ''), 'kg'),
		LEAST(@createdAt::timestamptz, CURRENT_TIMESTAMP), LEAST(@updatedAt::timestamptz, CURRENT_TIMESTAMP)
	FROM workout_session ws
	WHERE ws.client_id = @sessionClientId::uuid AND ws.user_id = @userId::int
		AND EXISTS (SELECT 1 FROM exercise WHERE id = @exerciseId::int AND (owner_id IS NULL OR owner_id = @userId::int))
		AND NOT EXISTS (SELECT 1 FROM sync_tombstone WHERE client_id = @clientId::uuid)
	ON CONFLICT (client_id) DO UPDATE SET
		exercise_id = EXCLUDED.exercise_id,
		step_number = EXCLUDED.step_number,
		weight = EXCLUDED.weight,
		repetitions = EXCLUDED.repetitions,
		rir = EXCLUDED.rir,
		to_failure = EXCLUDED.to_failure,
		effort_scale = EXCLUDED.effort_scale,
		side = EXCLUDED.side,
		unit = COALESCE(NULLIF(@unit::text, ''), exercise_set.unit),
		warmup = COALESCE(@warmup::boolean, exercise_set.warmup),
		weight_unit = COALESCE(NULLIF(@weightUnit::text, ''), exercise_set.weight_unit),
		updated_at = EXCLUDED.updated_at
	WHERE exercise_set.wsession_id = EXCLUDED.wsession_id AND exercise_set.updated_at <= EXCLUDED.updated_at
	RETURNING id
`

// Push writes the changes of one device in one transaction: all or nothing.
// Sessions go first, so the sets can find them; deletions go last.
func (r *repo) Push(ctx context.Context, userId int, dto *PushDto) (*PushResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting sync push: %w", err)
	}
	defer tx.Rollback(ctx)

	result := &PushResult{}
	written := func(stmt string, args pgx.NamedArgs) (bool, error) {
		var id int
		err := tx.QueryRow(ctx, stmt, args).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return err == nil, err
	}

	for _, s := range dto.Sessions {
		ok, err := written(upsertSession, pgx.NamedArgs{
			"clientId": s.ClientId, "userId": userId, "startTime": s.StartTime, "endTime": s.EndTime,
			"status": s.Status, "observations": s.Observations, "routineId": s.RoutineId, "exerciseNotes": workoutsession.WithoutEmpty(s.ExerciseNotes), "updatedAt": s.UpdatedAt,
		})
		if err != nil {
			return nil, fmt.Errorf("error pushing session %s: %w", s.ClientId, err)
		}
		if ok {
			result.Sessions++
		} else {
			result.Skipped++
		}
	}

	for _, s := range dto.Sets {
		// Same rules as the sets endpoint: failure means RIR 0, RIR 3 when none was given.
		rir := 3.0
		if s.Rir != nil {
			rir = *s.Rir
		}
		if s.ToFailure {
			rir = 0
		}
		scale := s.EffortScale
		if scale == "" {
			scale = "rir"
		}
		ok, err := written(upsertSet, pgx.NamedArgs{
			"clientId": s.ClientId, "sessionClientId": s.SessionClientId, "userId": userId,
			"exerciseId": s.ExerciseId, "stepNumber": s.StepNumber, "weight": s.Weight, "repetitions": s.Repetitions,
			"rir": rir, "toFailure": s.ToFailure, "effortScale": scale, "side": s.Side, "unit": s.Unit, "warmup": s.Warmup, "weightUnit": s.WeightUnit, "createdAt": s.CreatedAt, "updatedAt": s.UpdatedAt,
		})
		if err != nil {
			return nil, fmt.Errorf("error pushing set %s: %w", s.ClientId, err)
		}
		if ok {
			result.Sets++
		} else {
			result.Skipped++
		}
	}

	for _, d := range dto.Deletes {
		stmt := `DELETE FROM workout_session WHERE client_id = @clientId AND user_id = @userId`
		if d.Kind == "set" {
			stmt = `DELETE FROM exercise_set es USING workout_session ws
				WHERE es.wsession_id = ws.id AND ws.user_id = @userId AND es.client_id = @clientId`
		}
		tag, err := tx.Exec(ctx, stmt, pgx.NamedArgs{"clientId": d.ClientId, "userId": userId})
		if err != nil {
			return nil, fmt.Errorf("error pushing deletion %s: %w", d.ClientId, err)
		}
		if tag.RowsAffected() > 0 {
			result.Deletes++
		} else {
			result.Skipped++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing sync push: %w", err)
	}
	return result, nil
}

// Pull reads every session, set and deletion of the user after the cursor.
// It runs in one repeatable read transaction, so the three lists and the new
// cursor come from the same moment.
func (r *repo) Pull(ctx context.Context, userId int, since int64) (*PullResult, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("error starting sync pull: %w", err)
	}
	defer tx.Rollback(ctx)
	args := pgx.NamedArgs{"userId": userId, "since": since}

	rows, err := tx.Query(ctx, `
		SELECT id, client_id, user_id, start_time, end_time, status, observations, routine_id, exercise_notes, updated_at, sync_seq
		FROM workout_session WHERE user_id = @userId AND sync_seq > @since ORDER BY sync_seq`, args)
	if err != nil {
		return nil, fmt.Errorf("error pulling sessions: %w", err)
	}
	sessions, err := pgx.CollectRows(rows, pgx.RowToStructByName[PulledSession])
	if err != nil {
		return nil, fmt.Errorf("error reading pulled sessions: %w", err)
	}

	rows, err = tx.Query(ctx, `
		SELECT es.id, es.client_id, es.wsession_id, ws.client_id AS session_client_id, es.exercise_id, es.step_number,
			es.weight::float8 AS weight, es.repetitions, COALESCE(es.rir, 3)::float8 AS rir, es.to_failure, es.effort_scale, es.side, es.unit, es.warmup, es.weight_unit,
			es.created_at, es.updated_at, es.sync_seq
		FROM exercise_set es JOIN workout_session ws ON ws.id = es.wsession_id
		WHERE ws.user_id = @userId AND es.sync_seq > @since ORDER BY es.sync_seq`, args)
	if err != nil {
		return nil, fmt.Errorf("error pulling sets: %w", err)
	}
	sets, err := pgx.CollectRows(rows, pgx.RowToStructByName[PulledSet])
	if err != nil {
		return nil, fmt.Errorf("error reading pulled sets: %w", err)
	}

	rows, err = tx.Query(ctx, `SELECT kind, client_id, seq FROM sync_tombstone WHERE user_id = @userId AND seq > @since ORDER BY seq`, args)
	if err != nil {
		return nil, fmt.Errorf("error pulling deletions: %w", err)
	}
	deletes, err := pgx.CollectRows(rows, pgx.RowToStructByName[PulledDeletion])
	if err != nil {
		return nil, fmt.Errorf("error reading pulled deletions: %w", err)
	}

	cursor := since
	for _, s := range sessions {
		cursor = max(cursor, s.Seq)
	}
	for _, s := range sets {
		cursor = max(cursor, s.Seq)
	}
	for _, d := range deletes {
		cursor = max(cursor, d.Seq)
	}

	return &PullResult{Sessions: sessions, Sets: sets, Deletes: deletes, Cursor: cursor}, nil
}
