package syncing

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

func TestPushSetSide(t *testing.T) {
	body := func(side string) string {
		return `{"sets":[{"clientId":"5b6f2b1e-8f3a-4c2d-9a1b-1c2d3e4f5a6b","sessionClientId":"6c7f2b1e-8f3a-4c2d-9a1b-1c2d3e4f5a6b",` +
			`"exerciseId":1,"stepNumber":1,"weight":10,"repetitions":8,"createdAt":"2026-12-20T10:00:00Z","updatedAt":"2026-12-20T10:00:00Z"` + side + `}]}`
	}
	for name, c := range map[string]struct {
		side string
		ok   bool
	}{
		"right":   {`,"side":"right"`, true},
		"missing": {``, true},
		"middle":  {`,"side":"middle"`, false},
	} {
		var dto PushDto
		err := validation.BindAndValidate(httptest.NewRequest("POST", "/", strings.NewReader(body(c.side))), &dto)
		if (err == nil) != c.ok {
			t.Errorf("%s: got error %v, want ok=%v", name, err, c.ok)
		}
	}
}

// A plank: 45 seconds without weight.
func TestPushSetUnit(t *testing.T) {
	for unit, ok := range map[string]bool{
		`,"unit":"seconds"`: true,
		`,"unit":"reps"`:    true,
		``:                  true,
		`,"unit":"minutes"`: false,
	} {
		body := `{"sets":[{"clientId":"5b6f2b1e-8f3a-4c2d-9a1b-1c2d3e4f5a6b","sessionClientId":"6c7f2b1e-8f3a-4c2d-9a1b-1c2d3e4f5a6b",` +
			`"exerciseId":1,"stepNumber":1,"weight":0,"repetitions":45,"createdAt":"2026-12-20T10:00:00Z","updatedAt":"2026-12-20T10:00:00Z"` + unit + `}]}`
		var dto PushDto
		err := validation.BindAndValidate(httptest.NewRequest("POST", "/", strings.NewReader(body)), &dto)
		if (err == nil) != ok {
			t.Errorf("%q: got error %v, want ok=%v", unit, err, ok)
		}
	}
}
