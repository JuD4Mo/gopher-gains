package exercise

import (
	"net/http"
	"strconv"

	"github.com/JuD4Mo/gopher-gains/internal/response"
	"github.com/JuD4Mo/gopher-gains/internal/server"
	"github.com/JuD4Mo/gopher-gains/pkg/meta"
	"github.com/JuD4Mo/gopher-gains/pkg/validation"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
)

type (
	Controller struct {
		service Service
		server  *server.Server
	}
)

func NewController(service Service, server *server.Server) *Controller {
	return &Controller{
		service: service,
		server:  server,
	}
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) {
	var exerciseDto CreateExerciseDto
	logger := zerolog.Ctx(r.Context())

	err := validation.BindAndValidate(r, &exerciseDto)
	if err != nil {
		logger.Error().Err(err).Msg("validation failed")
		response.Error(w, err)
		return
	}

	exercise, err := c.service.CreateExercise(r.Context(), &exerciseDto)
	if err != nil {
		logger.Error().Err(err).Msg("failed to create exercise")
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   exercise,
	})
}

func (c *Controller) GetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	order, _ := strconv.Atoi(queryParams.Get("order"))
	mine, _ := strconv.ParseBool(queryParams.Get("mine"))

	filters := Filters{
		Name:        queryParams.Get("name"),
		MuscleGroup: queryParams.Get("muscleGroup"),
		Order:       order,
		Mine:        mine,
	}

	limit, _ := strconv.Atoi(queryParams.Get("limit"))

	page, _ := strconv.Atoi(queryParams.Get("page"))

	count, err := c.service.Count(r.Context(), filters)
	if err != nil {
		response.Error(w, err)
		return
	}

	meta, err := meta.New(*c.server.Config, page, limit, count)
	if err != nil {
		response.Error(w, err)
		return
	}

	exercises, err := c.service.GetAllExercises(r.Context(), filters, meta.Limit(), meta.Offset())
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   exercises,
		Meta:   meta,
	})
}

func (c *Controller) GetById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	idInt, _ := strconv.Atoi(id)

	exercise, err := c.service.GetExerciseById(r.Context(), idInt)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   exercise,
	})
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	idInt, _ := strconv.Atoi(id)

	var updatedExercisedto UpdateExerciseDto
	err := validation.BindAndValidate(r, &updatedExercisedto)
	if err != nil {
		response.Error(w, err)
		return
	}

	updatedExercise, err := c.service.UpdateExercise(r.Context(), idInt, &updatedExercisedto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   updatedExercise,
	})
}

func (c *Controller) GetExercise1RM(w http.ResponseWriter, r *http.Request) {
	exerciseId := chi.URLParam(r, "exerciseId")
	parsedId, _ := strconv.Atoi(exerciseId)

	userId, _ := strconv.Atoi(r.URL.Query().Get("userId"))

	oneRM, err := c.service.GetExercise1RM(r.Context(), userId, parsedId)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   oneRM,
	})
}
