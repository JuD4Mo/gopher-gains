package routine

type (
	CreateUserRoutineDto struct {
		// Only admins may set it; for anyone else it is the signed in user.
		UserId    int `json:"userId"`
		RoutineId int `json:"routineId" validate:"required"`
	}
)

func (c *CreateUserRoutineDto) Validate() error {
	return nil
}
