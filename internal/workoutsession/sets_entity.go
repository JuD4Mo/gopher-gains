package workoutsession

import "time"

type (
	ExerciseSet struct {
		Id          int       `json:"id" db:"id"`
		WsessionId  int       `json:"wsessionId" db:"wsession_id"`
		ExerciseId  int       `json:"exerciseId" db:"exercise_id"`
		StepNumber  int       `json:"stepNumber" db:"step_number"`
		Weight      float64   `json:"weight" db:"weight"`
		Repetitions int       `json:"repetitions" db:"repetitions"`
		Rir         float64   `json:"rir" db:"rir"`
		ToFailure   bool      `json:"toFailure" db:"to_failure"`
		CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	}

	SetFilters struct {
		UserId     int
		WsessionId int
		ExerciseId int
		Order      int
	}
)
