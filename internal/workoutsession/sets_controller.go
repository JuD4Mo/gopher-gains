package workoutsession

import (
	"github.com/JuD4Mo/gopher-gains/internal/errs"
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
	SetsController struct {
		service SetsService
		server  *server.Server
	}
)

func NewSetsController(service SetsService, server *server.Server) *SetsController {
	return &SetsController{
		service: service,
		server:  server,
	}
}

func (c *SetsController) Create(w http.ResponseWriter, r *http.Request) {
	logger := zerolog.Ctx(r.Context())

	var createDto CreateExerciseSetDto

	err := validation.BindAndValidate(r, &createDto)
	if err != nil {
		logger.Error().Err(err).Msg("failed to create")
		response.Error(w, err)
		return
	}

	set, err := c.service.CreateSet(r.Context(), &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   set,
	})
}

func (c *SetsController) GetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	userId, _ := strconv.Atoi(queryParams.Get("userId"))
	wsessionId, _ := strconv.Atoi(queryParams.Get("wsessionId"))
	exerciseId, _ := strconv.Atoi(queryParams.Get("exerciseId"))
	order, _ := strconv.Atoi(queryParams.Get("order"))

	filters := SetFilters{
		UserId:     userId,
		WsessionId: wsessionId,
		ExerciseId: exerciseId,
		Order:      order,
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

	sets, err := c.service.GetAllSets(r.Context(), filters, meta.Limit(), meta.Offset())
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   sets,
		Meta:   meta,
	})
}

func (c *SetsController) GetById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	set, err := c.service.GetSetById(r.Context(), idInt)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   set,
	})
}

func (c *SetsController) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	var updateDto UpdateExerciseSetDto
	err := validation.BindAndValidate(r, &updateDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	updatedSet, err := c.service.UpdateSet(r.Context(), idInt, &updateDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   updatedSet,
	})
}

func (c *SetsController) GetProgressSet(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()

	userId, _ := strconv.Atoi(queryParams.Get("userId"))
	exerciseId, _ := strconv.Atoi(queryParams.Get("exerciseId"))
	step, _ := strconv.Atoi(queryParams.Get("step"))
	sdate := queryParams.Get("specificDate")
	side := queryParams.Get("side")
	if side != "" && side != "left" && side != "right" {
		response.Error(w, errs.NewBadRequestError("side must be left or right", true, nil, nil))
		return
	}

	progress, err := c.service.GetSetProgress(r.Context(), userId, exerciseId, step, side, sdate)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   progress,
	})
}

func (c *SetsController) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	err := c.service.DeleteExerciseSet(r.Context(), idInt)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, &response.Body{
		Status: http.StatusNoContent,
	})
}
