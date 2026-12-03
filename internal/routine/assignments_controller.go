package routine

import (
	"net/http"
	"strconv"

	"github.com/JuD4Mo/gopher-gains/internal/response"
	"github.com/JuD4Mo/gopher-gains/pkg/validation"
	"github.com/go-chi/chi/v5"
)

type (
	AssignmentsController struct {
		service AssignmentsService
	}
)

func NewAssignmentsController(service AssignmentsService) *AssignmentsController {
	return &AssignmentsController{
		service: service,
	}
}

func (c *AssignmentsController) Assign(w http.ResponseWriter, r *http.Request) {
	var createDto CreateUserRoutineDto

	err := validation.BindAndValidate(r, &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	userRoutine, err := c.service.AssignRoutine(r.Context(), &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   userRoutine,
	})
}

func (c *AssignmentsController) GetByUser(w http.ResponseWriter, r *http.Request) {
	userId, _ := strconv.Atoi(chi.URLParam(r, "userId"))

	routines, err := c.service.GetUserRoutines(r.Context(), userId)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   routines,
	})
}

func (c *AssignmentsController) GetByRoutine(w http.ResponseWriter, r *http.Request) {
	routineId, _ := strconv.Atoi(chi.URLParam(r, "routineId"))

	users, err := c.service.GetRoutineUsers(r.Context(), routineId)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   users,
	})
}
