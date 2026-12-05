package exercise

import (
	"time"
)

type (
	Exercise struct {
		Id                int             `json:"id" db:"id"`
		Name              string          `json:"name" db:"name"`
		Description       string          `json:"description" db:"description"`
		ExecutionTip      string          `json:"executionTip" db:"execution_tip"`
		TargetMuscleGroup MuscleGroupEnum `json:"muscleGroup" db:"target_muscle_group"`
		CreatedAt         time.Time       `json:"createdAt" db:"created_at"`
		UpdatedAt         time.Time       `json:"updatedAt" db:"updated_at"`
	}

	// OneRepMax is an estimate of the most weight that could be lifted once,
	// taken from the best recent set.
	OneRepMax struct {
		OneRm       float64   `json:"oneRm" db:"one_rm"`
		Weight      float64   `json:"weight" db:"weight"`
		Repetitions int       `json:"repetitions" db:"repetitions"`
		Date        time.Time `json:"date" db:"date"`
	}

	Filters struct {
		Name        string
		MuscleGroup string
		Order       int
	}
)
