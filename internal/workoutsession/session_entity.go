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
