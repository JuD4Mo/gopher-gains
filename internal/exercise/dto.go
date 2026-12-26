package exercise

import "github.com/JuD4Mo/gopher-gains/pkg/validation"

type (
	CreateExerciseDto struct {
		Name              string `json:"name" validate:"required,min=1,max=100"`
		Description       string `json:"description" validate:"max=2000"`
		ExecutionTip      string `json:"executionTip" validate:"max=4000"`
		TargetMuscleGroup string `json:"muscleGroup" validate:"required,oneof=chest back legs arms delts abs"`
		Unilateral        bool   `json:"unilateral"`
		Timed             bool   `json:"timed"`
		// The muscle it works most. The group follows it.
		Muscle *string `json:"muscle" validate:"omitempty,oneof=chest lats 'upper back' traps 'lower back' delts biceps triceps forearms quads hamstrings glutes calves adductors abs"`
	}

	UpdateExerciseDto struct {
		Name              *string `json:"name" validate:"omitempty,min=1,max=100"`
		Description       *string `json:"description" validate:"omitempty,max=2000"`
		ExecutionTip      *string `json:"executionTip" validate:"omitempty,max=4000"`
		TargetMuscleGroup *string `json:"muscleGroup" validate:"omitempty,oneof=chest back legs arms delts abs"`
		Unilateral        *bool   `json:"unilateral"`
		Timed             *bool   `json:"timed"`
		// The muscle it works most. The group follows it.
		Muscle *string `json:"muscle" validate:"omitempty,oneof=chest lats 'upper back' traps 'lower back' delts biceps triceps forearms quads hamstrings glutes calves adductors abs"`
	}

	// UnilateralDto is a viewer's choice: on a catalog exercise it is theirs
	// alone, on their own exercise it changes the exercise.
	UnilateralDto struct {
		Unilateral *bool `json:"unilateral" validate:"required"`
	}

	// TimedDto is a viewer's choice, like UnilateralDto.
	TimedDto struct {
		Timed *bool `json:"timed" validate:"required"`
	}

	// MuscleDto is a viewer's choice, like UnilateralDto.
	MuscleDto struct {
		Muscle *string `json:"muscle" validate:"required,oneof=chest lats 'upper back' traps 'lower back' delts biceps triceps forearms quads hamstrings glutes calves adductors abs"`
	}
)

func (c *CreateExerciseDto) Validate() error {
	return nil
}

func (c *UnilateralDto) Validate() error {
	return nil
}

func (c *TimedDto) Validate() error {
	return nil
}

func (c *MuscleDto) Validate() error {
	return nil
}

func (c *UpdateExerciseDto) Validate() error {
	if c.Name == nil && c.Description == nil && c.ExecutionTip == nil && c.TargetMuscleGroup == nil && c.Unilateral == nil && c.Timed == nil && c.Muscle == nil {
		return validation.CustomValidationErrors{
			{Field: "body", Message: "at least one field must be provided for update"},
		}
	}
	return nil
}
