package workoutsession

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

func TestCreateSetSide(t *testing.T) {
	body := func(side string) string {
		return `{"wsessionId":1,"exerciseId":1,"stepNumber":1,"weight":10,"repetitions":8` + side + `}`
	}
	for name, c := range map[string]struct {
		side string
		ok   bool
	}{
		"left":    {`,"side":"left"`, true},
		"right":   {`,"side":"right"`, true},
		"missing": {``, true},
		"middle":  {`,"side":"middle"`, false},
	} {
		var dto CreateExerciseSetDto
		err := validation.BindAndValidate(httptest.NewRequest("POST", "/", strings.NewReader(body(c.side))), &dto)
		if (err == nil) != c.ok {
			t.Errorf("%s: got error %v, want ok=%v", name, err, c.ok)
		}
		if name == "left" && (dto.Side != "left") {
			t.Errorf("left: side not bound, got %q", dto.Side)
		}
	}
}

// A plank: 45 seconds without weight.
func TestCreateSetUnit(t *testing.T) {
	for unit, ok := range map[string]bool{
		`,"unit":"seconds"`: true,
		`,"unit":"reps"`:    true,
		``:                  true,
		`,"unit":"minutes"`: false,
	} {
		body := `{"wsessionId":1,"exerciseId":1,"stepNumber":1,"weight":0,"repetitions":45` + unit + `}`
		var dto CreateExerciseSetDto
		err := validation.BindAndValidate(httptest.NewRequest("POST", "/", strings.NewReader(body)), &dto)
		if (err == nil) != ok {
			t.Errorf("%q: got error %v, want ok=%v", unit, err, ok)
		}
	}
}
