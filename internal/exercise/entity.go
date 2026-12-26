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
		// OwnerId is the member who made the exercise for themselves; nil for the shared catalog.
		OwnerId *int `json:"ownerId" db:"owner_id"`
		// OriginalName is the English name of a translated catalog exercise, to search by either.
		OriginalName *string `json:"originalName,omitempty" db:"original_name"`
		// Unilateral: its sets are logged per side. For a catalog exercise it is
		// the viewer's own choice when they made one, else the catalog's.
		Unilateral bool `json:"unilateral" db:"unilateral"`
		// Timed: its sets are logged in seconds. The viewer's own choice, like Unilateral.
		Timed bool `json:"timed" db:"timed"`
		// Muscle is the one it works most; weekly volume is counted by it. The
		// viewer's own choice, like Unilateral. Nil for a member's own exercise
		// made before there were muscles: then only the group is known.
		Muscle    *string   `json:"muscle" db:"muscle"`
		CreatedAt time.Time `json:"createdAt" db:"created_at"`
		UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
	}

	// OneRepMax is an estimate of the most weight that could be lifted once,
	// taken from the best recent set.
	OneRepMax struct {
		OneRm       float64   `json:"oneRm" db:"one_rm"`
		Weight      float64   `json:"weight" db:"weight"`
		Repetitions int       `json:"repetitions" db:"repetitions"`
		Date        time.Time `json:"date" db:"date"`
	}

	// Preference is something a member may choose for themselves on a catalog
	// exercise. The value is its column, in exercise and in exercise_preference.
	Preference string

	Filters struct {
		Name        string
		MuscleGroup string
		// Order: 0 newest first, 1 oldest first, 2 by name.
		Order int
		// Mine leaves out the catalog: only the viewer's own exercises.
		Mine bool
	}

	// Viewer is who reads, and in which language ("en" or "es").
	Viewer struct {
		UserID int
		Admin  bool
		Lang   string
	}
)

const (
	PreferenceUnilateral Preference = "unilateral"
	PreferenceTimed      Preference = "timed"
	PreferenceMuscle     Preference = "muscle"
)
