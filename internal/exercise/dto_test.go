package exercise

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

func TestUpdateExerciseDtoUnilateralAlone(t *testing.T) {
	yes := true
	if err := (&UpdateExerciseDto{Unilateral: &yes}).Validate(); err != nil {
		t.Fatalf("unilateral alone should be a valid update, got %v", err)
	}
	if err := (&UpdateExerciseDto{Timed: &yes}).Validate(); err != nil {
		t.Fatalf("timed alone should be a valid update, got %v", err)
	}
	if err := (&UpdateExerciseDto{}).Validate(); err == nil {
		t.Fatal("an empty update should fail")
	}
}

func TestMuscles(t *testing.T) {
	for muscle := range groupOf {
		var dto MuscleDto
		if err := validation.BindAndValidate(httptest.NewRequest("PUT", "/", strings.NewReader(`{"muscle":"`+muscle+`"}`)), &dto); err != nil {
			t.Errorf("%s: %v", muscle, err)
		}
	}
	for _, body := range []string{`{}`, `{"muscle":""}`, `{"muscle":"legs"}`, `{"muscle":"back"}`} {
		var dto MuscleDto
		if err := validation.BindAndValidate(httptest.NewRequest("PUT", "/", strings.NewReader(body)), &dto); err == nil {
			t.Errorf("%s: accepted", body)
		}
	}
}
