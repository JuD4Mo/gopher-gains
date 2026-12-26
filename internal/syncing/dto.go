// Package syncing lets a device work without internet: it sends the sessions
// and sets it changed (push) and asks for what changed elsewhere (pull).
package syncing

import (
	"github.com/JuD4Mo/gopher-gains/internal/workoutsession"
	"math"
	"time"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

type (
	// Session is a workout session as a device knows it.
	Session struct {
		ClientId     string     `json:"clientId" validate:"required,uuid"`
		StartTime    time.Time  `json:"startTime" validate:"required"`
		EndTime      *time.Time `json:"endTime"`
		Status       string     `json:"status" validate:"required,oneof=in_progress finished"`
		Observations *string    `json:"observations" validate:"omitempty,max=2000"`
		RoutineId    *int       `json:"routineId" validate:"omitempty,min=1"`
		// A note on each exercise trained, by exercise id.
		ExerciseNotes workoutsession.ExerciseNotes `json:"exerciseNotes"`
		// When the device made the change. The newer change wins.
		UpdatedAt time.Time `json:"updatedAt" validate:"required"`
	}

	// Set is an exercise set as a device knows it. It points to its session by
	// the session's clientId, since the session may have no id yet.
	Set struct {
		ClientId        string  `json:"clientId" validate:"required,uuid"`
		SessionClientId string  `json:"sessionClientId" validate:"required,uuid"`
		ExerciseId      int     `json:"exerciseId" validate:"required,min=1"`
		StepNumber      int     `json:"stepNumber" validate:"required,min=1"`
		Weight          float64 `json:"weight" validate:"min=0,max=9999"`
		// Counted in Unit; the top is ten hours in seconds.
		Repetitions int `json:"repetitions" validate:"required,min=1,max=36000"`
		// "reps" or "seconds". An older app sends none: a new set counts reps, a
		// saved one keeps its unit.
		Unit        string   `json:"unit" validate:"omitempty,oneof=reps seconds"`
		Rir         *float64 `json:"rir" validate:"omitempty,min=0,max=10"`
		ToFailure   bool     `json:"toFailure"`
		EffortScale string   `json:"effortScale" validate:"omitempty,oneof=rir rpe"`
		Side        string   `json:"side" validate:"omitempty,oneof=left right"`
		// An older app sends neither: a new set is effective and in kilos, a
		// saved one keeps what it has.
		Warmup     *bool     `json:"warmup"`
		WeightUnit string    `json:"weightUnit" validate:"omitempty,oneof=kg lb"`
		CreatedAt  time.Time `json:"createdAt" validate:"required"`
		UpdatedAt  time.Time `json:"updatedAt" validate:"required"`
	}

	// Deletion of a session (with its sets) or of one set.
	Deletion struct {
		Kind     string `json:"kind" validate:"required,oneof=session set"`
		ClientId string `json:"clientId" validate:"required,uuid"`
	}

	PushDto struct {
		Sessions []Session  `json:"sessions" validate:"max=500,dive"`
		Sets     []Set      `json:"sets" validate:"max=5000,dive"`
		Deletes  []Deletion `json:"deletes" validate:"max=5000,dive"`
	}

	// PushResult counts what was taken. Changes older than the saved ones,
	// or for something already deleted, are skipped: the pull that follows
	// gives the device the version that won.
	PushResult struct {
		Sessions int `json:"sessions"`
		Sets     int `json:"sets"`
		Deletes  int `json:"deletes"`
		Skipped  int `json:"skipped"`
	}

	PulledSession struct {
		Id            int                          `json:"id" db:"id"`
		ClientId      string                       `json:"clientId" db:"client_id"`
		UserId        int                          `json:"userId" db:"user_id"`
		StartTime     time.Time                    `json:"startTime" db:"start_time"`
		EndTime       *time.Time                   `json:"endTime" db:"end_time"`
		Status        string                       `json:"status" db:"status"`
		Observations  *string                      `json:"observations" db:"observations"`
		RoutineId     *int                         `json:"routineId" db:"routine_id"`
		ExerciseNotes workoutsession.ExerciseNotes `json:"exerciseNotes" db:"exercise_notes"`
		UpdatedAt     time.Time                    `json:"updatedAt" db:"updated_at"`
		Seq           int64                        `json:"-" db:"sync_seq"`
	}

	PulledSet struct {
		Id              int       `json:"id" db:"id"`
		ClientId        string    `json:"clientId" db:"client_id"`
		WsessionId      int       `json:"wsessionId" db:"wsession_id"`
		SessionClientId string    `json:"sessionClientId" db:"session_client_id"`
		ExerciseId      int       `json:"exerciseId" db:"exercise_id"`
		StepNumber      int       `json:"stepNumber" db:"step_number"`
		Weight          float64   `json:"weight" db:"weight"`
		Repetitions     int       `json:"repetitions" db:"repetitions"`
		Unit            string    `json:"unit" db:"unit"`
		Rir             float64   `json:"rir" db:"rir"`
		ToFailure       bool      `json:"toFailure" db:"to_failure"`
		EffortScale     string    `json:"effortScale" db:"effort_scale"`
		Side            *string   `json:"side" db:"side"`
		Warmup          bool      `json:"warmup" db:"warmup"`
		WeightUnit      string    `json:"weightUnit" db:"weight_unit"`
		CreatedAt       time.Time `json:"createdAt" db:"created_at"`
		UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
		Seq             int64     `json:"-" db:"sync_seq"`
	}

	PulledDeletion struct {
		Kind     string `json:"kind" db:"kind"`
		ClientId string `json:"clientId" db:"client_id"`
		Seq      int64  `json:"-" db:"seq"`
	}

	// PullResult is everything that changed after a cursor. Cursor is the
	// value to send next time.
	PullResult struct {
		Sessions []PulledSession  `json:"sessions"`
		Sets     []PulledSet      `json:"sets"`
		Deletes  []PulledDeletion `json:"deletes"`
		Cursor   int64            `json:"cursor"`
	}
)

func (p *PushDto) Validate() error {
	for _, s := range p.Sessions {
		if err := workoutsession.ValidateExerciseNotes(s.ExerciseNotes); err != nil {
			return err
		}
	}
	for _, s := range p.Sets {
		if s.Rir != nil && *s.Rir*2 != math.Trunc(*s.Rir*2) {
			return validation.CustomValidationErrors{{Field: "sets.rir", Message: "must be in steps of 0.5"}}
		}
	}
	return nil
}
