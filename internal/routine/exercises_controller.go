package routine

import (
	"net/http"
	"strconv"

	"github.com/JuD4Mo/gopher-gains/internal/response"
	"github.com/JuD4Mo/gopher-gains/pkg/validation"
	"github.com/go-chi/chi/v5"
)

type (
	ExercisesController struct {
		service ExercisesService
	}
)

func NewExercisesController(service ExercisesService) *ExercisesController {
	return &ExercisesController{
		service: service,
	}
}

func (c *ExercisesController) AddExercise(w http.ResponseWriter, r *http.Request) {
	var createDto CreateRoutineExerciseDto

	err := validation.BindAndValidate(r, &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	re, err := c.service.AddExercise(r.Context(), &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   re,
	})
}

func (c *ExercisesController) GetByRoutine(w http.ResponseWriter, r *http.Request) {
	routineId, _ := strconv.Atoi(chi.URLParam(r, "routineId"))

	exercises, err := c.service.GetRoutineExercises(r.Context(), routineId)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   exercises,
	})
}

func (c *ExercisesController) UpdateStep(w http.ResponseWriter, r *http.Request) {
	routineId, _ := strconv.Atoi(chi.URLParam(r, "routineId"))
	exerciseId, _ := strconv.Atoi(chi.URLParam(r, "exerciseId"))

	var updateDto UpdateRoutineExerciseDto
	err := validation.BindAndValidate(r, &updateDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	re, err := c.service.UpdateStep(r.Context(), routineId, exerciseId, *updateDto.StepNumber)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   re,
	})
}

func (c *ExercisesController) RemoveExercise(w http.ResponseWriter, r *http.Request) {
	routineId, _ := strconv.Atoi(chi.URLParam(r, "routineId"))
	exerciseId, _ := strconv.Atoi(chi.URLParam(r, "exerciseId"))

	err := c.service.RemoveExercise(r.Context(), routineId, exerciseId)
	if err != nil {
		response.Error(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
