package workoutsession

import "time"

type (
	ExerciseSet struct {
		Id          int     `json:"id" db:"id"`
		WsessionId  int     `json:"wsessionId" db:"wsession_id"`
		ExerciseId  int     `json:"exerciseId" db:"exercise_id"`
		StepNumber  int     `json:"stepNumber" db:"step_number"`
		Weight      float64 `json:"weight" db:"weight"`
		Repetitions int     `json:"repetitions" db:"repetitions"`
		// "reps" or "seconds": what Repetitions counts.
		Unit      string  `json:"unit" db:"unit"`
		Rir       float64 `json:"rir" db:"rir"`
		ToFailure bool    `json:"toFailure" db:"to_failure"`
		// "rir" or "rpe": how the effort was written. Rir holds the value either way.
		EffortScale string `json:"effortScale" db:"effort_scale"`
		// "left" or "right" for a unilateral exercise logged by side; nil otherwise.
		Side *string `json:"side" db:"side"`
		// A warm-up set does not count for progress, 1RM or volume.
		Warmup bool `json:"warmup" db:"warmup"`
		// "kg" or "lb": how the weight was written. Weight is kilos either way.
		WeightUnit string    `json:"weightUnit" db:"weight_unit"`
		CreatedAt  time.Time `json:"createdAt" db:"created_at"`
		ClientId   string    `json:"clientId" db:"client_id"`
		UpdatedAt  time.Time `json:"updatedAt" db:"updated_at"`
		SyncSeq    int64     `json:"-" db:"sync_seq"`
	}

	SetFilters struct {
		UserId     int
		WsessionId int
		ExerciseId int
		Order      int
	}
)
