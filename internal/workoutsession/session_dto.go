package workoutsession

import (
	"time"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

type (
	CreateWorkoutSessionDto struct {
		// Only admins may set it; for anyone else it is the signed in user.
		UserId       int     `json:"userId"`
		RoutineId    *int    `json:"routineId" validate:"omitempty,gt=0"`
		Observations *string `json:"observations"`
	}

	UpdateWorkoutSessionDto struct {
		Status       *SessionStatusEnum `json:"status" validate:"omitempty,oneof=in_progress finished"`
		EndTime      *time.Time         `json:"endTime"`
		Observations *string            `json:"observations"`
		// Replaces all the notes on exercises; an empty note drops it.
		ExerciseNotes *ExerciseNotes `json:"exerciseNotes"`
	}
)

func (c *CreateWorkoutSessionDto) Validate() error {
	return nil
}

func (c *UpdateWorkoutSessionDto) Validate() error {
	if c.Status == nil && c.EndTime == nil && c.Observations == nil && c.ExerciseNotes == nil {
		return validation.CustomValidationErrors{
			{Field: "body", Message: "at least one field must be provided for update"},
		}
	}
	if c.ExerciseNotes != nil {
		return ValidateExerciseNotes(*c.ExerciseNotes)
	}
	return nil
}
