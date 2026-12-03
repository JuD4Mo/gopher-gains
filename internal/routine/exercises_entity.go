package routine

import "time"

type (
	RoutineExercise struct {
		RoutineId  int       `json:"routineId" db:"routine_id"`
		ExerciseId int       `json:"exerciseId" db:"exercise_id"`
		StepNumber int       `json:"stepNumber" db:"step_number"`
		AssignedAt time.Time `json:"assignedAt" db:"assigned_at"`
	}
)
