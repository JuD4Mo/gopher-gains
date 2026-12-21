package workoutsession

import "time"

type (
	WorkoutSession struct {
		Id           int               `json:"id" db:"id"`
		UserId       int               `json:"userId" db:"user_id"`
		StartTime    time.Time         `json:"startTime" db:"start_time"`
		EndTime      *time.Time        `json:"endTime" db:"end_time"`
		Status       SessionStatusEnum `json:"status" db:"status"`
		Observations *string           `json:"observations" db:"observations"`
		// The routine this session follows, if any.
		RoutineId *int `json:"routineId" db:"routine_id"`
		// A note on each exercise trained, by exercise id.
		ExerciseNotes ExerciseNotes `json:"exerciseNotes" db:"exercise_notes"`
		// Made up by the device that created the session, so it can be synced
		// before the API gives it an id.
		ClientId  string    `json:"clientId" db:"client_id"`
		UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
		SyncSeq   int64     `json:"-" db:"sync_seq"`
	}

	Filters struct {
		UserId int
		Status SessionStatusEnum
		// Sessions started in [From, To). The zero time means no limit.
		From  time.Time
		To    time.Time
		Order int
	}
)
