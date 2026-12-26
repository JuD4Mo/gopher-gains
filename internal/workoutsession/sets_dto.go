package workoutsession

import (
	"math"
	"time"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

type (
	CreateExerciseSetDto struct {
		WsessionId int     `json:"wsessionId" validate:"required"`
		ExerciseId int     `json:"exerciseId" validate:"required"`
		StepNumber int     `json:"stepNumber" validate:"required"`
		Weight     float64 `json:"weight" validate:"min=0,max=9999"`
		// Counted in Unit.
		Repetitions int `json:"repetitions" validate:"required"`
		// "reps" (the default) or "seconds". It cannot change later.
		Unit string `json:"unit" validate:"omitempty,oneof=reps seconds"`
		// Repetitions in reserve, in steps of 0.5. RPE is 10 - RIR.
		Rir *float64 `json:"rir" validate:"omitempty,min=0,max=10"`
		// The last repetition was tried and missed. It sets the RIR to 0.
		ToFailure bool `json:"toFailure"`
		// "rir" (the default) or "rpe": how the effort was written.
		EffortScale string `json:"effortScale" validate:"omitempty,oneof=rir rpe"`
		// "left" or "right" when the exercise is logged by side. It cannot change
		// later: a set on the wrong side is deleted and logged again.
		Side string `json:"side" validate:"omitempty,oneof=left right"`
		// A warm-up set does not count for progress, 1RM or volume.
		Warmup bool `json:"warmup"`
		// "kg" (the default) or "lb": how the weight was written. Weight is kilos either way.
		WeightUnit string `json:"weightUnit" validate:"omitempty,oneof=kg lb"`
	}

	UpdateExerciseSetDto struct {
		Weight      *float64 `json:"weight" validate:"omitempty"`
		Repetitions *int     `json:"repetitions" validate:"omitempty"`
		Rir         *float64 `json:"rir" validate:"omitempty,min=0,max=10"`
		ToFailure   *bool    `json:"toFailure"`
		EffortScale *string  `json:"effortScale" validate:"omitempty,oneof=rir rpe"`
		StepNumber  *int     `json:"stepNumber" validate:"omitempty"`
		Warmup      *bool    `json:"warmup"`
		WeightUnit  *string  `json:"weightUnit" validate:"omitempty,oneof=kg lb"`
	}

	SetProgressResponseDto struct {
		Start_time  time.Time `json:"start_time" db:"start_time"`
		Weight      float64   `json:"weight" db:"weight"`
		Repetitions int       `json:"repetitions" db:"repetitions"`
		PrevWeight  *float64  `json:"prev_weight" db:"prev_weight"`
		PrevReps    *int      `json:"prev_reps" db:"prev_reps"`
		ProgressPct *float64  `json:"progress_pct" db:"progress_pct"`
	}
)

func (c *CreateExerciseSetDto) Validate() error {
	return validateRir(c.Rir)
}

func validateRir(rir *float64) error {
	if rir != nil && *rir*2 != math.Trunc(*rir*2) {
		return validation.CustomValidationErrors{
			{Field: "rir", Message: "must be in steps of 0.5"},
		}
	}
	return nil
}

func (c *UpdateExerciseSetDto) Validate() error {
	if c.Weight == nil && c.Repetitions == nil && c.Rir == nil && c.ToFailure == nil && c.EffortScale == nil && c.StepNumber == nil && c.Warmup == nil && c.WeightUnit == nil {
		return validation.CustomValidationErrors{
			{Field: "body", Message: "at least one field must be provided for update"},
		}
	}
	return validateRir(c.Rir)
}

func (c *SetProgressResponseDto) Validate() error {
	return nil
}
