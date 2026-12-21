package workoutsession

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

// ExerciseNotes are a session's notes on each exercise trained in it, by
// exercise id ("12": "my shoulder hurt"). They travel with the session.
type ExerciseNotes map[string]string

const (
	maxExerciseNotes = 100
	maxNoteLength    = 1000
)

// ValidateExerciseNotes checks the keys are exercise ids and the notes are short.
func ValidateExerciseNotes(notes ExerciseNotes) error {
	if len(notes) > maxExerciseNotes {
		return validation.CustomValidationErrors{{Field: "exerciseNotes", Message: fmt.Sprintf("at most %d notes", maxExerciseNotes)}}
	}
	for k, v := range notes {
		if id, err := strconv.Atoi(k); err != nil || id < 1 {
			return validation.CustomValidationErrors{{Field: "exerciseNotes", Message: "keys must be exercise ids"}}
		}
		if len([]rune(v)) > maxNoteLength {
			return validation.CustomValidationErrors{{Field: "exerciseNotes", Message: fmt.Sprintf("a note has at most %d characters", maxNoteLength)}}
		}
	}
	return nil
}

// Value stores the notes as JSON; no notes is an empty object.
func (n ExerciseNotes) Value() (driver.Value, error) {
	if n == nil {
		return "{}", nil
	}
	b, err := json.Marshal(map[string]string(n))
	return string(b), err
}

// withoutEmpty drops blank notes, so clearing a note removes it.
func withoutEmpty(notes ExerciseNotes) ExerciseNotes {
	out := ExerciseNotes{}
	for k, v := range notes {
		if strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	return out
}

// WithoutEmpty is withoutEmpty for other packages (sync).
func WithoutEmpty(notes ExerciseNotes) ExerciseNotes { return withoutEmpty(notes) }
