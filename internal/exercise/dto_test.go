package exercise

import "testing"

func TestUpdateExerciseDtoUnilateralAlone(t *testing.T) {
	yes := true
	if err := (&UpdateExerciseDto{Unilateral: &yes}).Validate(); err != nil {
		t.Fatalf("unilateral alone should be a valid update, got %v", err)
	}
	if err := (&UpdateExerciseDto{}).Validate(); err == nil {
		t.Fatal("an empty update should fail")
	}
}
