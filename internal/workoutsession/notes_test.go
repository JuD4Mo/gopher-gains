package workoutsession

import (
	"strconv"
	"strings"
	"testing"
)

func TestValidateExerciseNotes(t *testing.T) {
	many := ExerciseNotes{}
	for i := 1; i <= 101; i++ {
		many[strconv.Itoa(i)] = "x"
	}
	for name, c := range map[string]struct {
		notes ExerciseNotes
		ok    bool
	}{
		"empty":    {ExerciseNotes{}, true},
		"nil":      {nil, true},
		"one":      {ExerciseNotes{"12": "me molestó el hombro"}, true},
		"bad key":  {ExerciseNotes{"abc": "x"}, false},
		"zero key": {ExerciseNotes{"0": "x"}, false},
		"too long": {ExerciseNotes{"12": strings.Repeat("a", 1001)}, false},
		"too many": {many, false},
	} {
		if err := ValidateExerciseNotes(c.notes); (err == nil) != c.ok {
			t.Errorf("%s: got %v, want ok=%v", name, err, c.ok)
		}
	}
}
