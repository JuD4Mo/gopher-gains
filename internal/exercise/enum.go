package exercise

type MuscleGroupEnum string

const (
	Chest MuscleGroupEnum = "chest"
	Back  MuscleGroupEnum = "back"
	Legs  MuscleGroupEnum = "legs"
	Arms  MuscleGroupEnum = "arms"
	Delts MuscleGroupEnum = "delts"
	Abs   MuscleGroupEnum = "abs"
)

// groupOf is the group each muscle belongs to.
var groupOf = map[string]MuscleGroupEnum{
	"chest":      Chest,
	"lats":       Back,
	"upper back": Back,
	"traps":      Back,
	"lower back": Back,
	"delts":      Delts,
	"biceps":     Arms,
	"triceps":    Arms,
	"forearms":   Arms,
	"quads":      Legs,
	"hamstrings": Legs,
	"glutes":     Legs,
	"calves":     Legs,
	"adductors":  Legs,
	"abs":        Abs,
}
