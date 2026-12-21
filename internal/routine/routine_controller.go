package routine

import (
	"net/http"
	"strconv"

	"github.com/JuD4Mo/gopher-gains/internal/response"
	"github.com/JuD4Mo/gopher-gains/internal/server"
	"github.com/JuD4Mo/gopher-gains/pkg/meta"
	"github.com/JuD4Mo/gopher-gains/pkg/validation"
	"github.com/go-chi/chi/v5"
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
	var routineDto CreateRoutineDto
	err := validation.BindAndValidate(r, &routineDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	routine, err := c.service.CreateRoutine(r.Context(), &routineDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   routine,
	})
}

func (c *Controller) GetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	freq, _ := strconv.Atoi(queryParams.Get("frequency"))
	order, _ := strconv.Atoi(queryParams.Get("order"))
	filters := Filters{
		Name:        queryParams.Get("name"),
		Frequency:   freq,
		RoutineType: RoutineTypeEnum(queryParams.Get("type")),
		Order:       order,
	}

	limit, _ := strconv.Atoi(queryParams.Get("limit"))
	page, _ := strconv.Atoi(queryParams.Get("page"))
	numRoutines, err := c.service.Count(r.Context(), filters)
	if err != nil {
		response.Error(w, err)
		return
	}

	meta, err := meta.New(*c.server.Config, page, limit, numRoutines)
	if err != nil {
		response.Error(w, err)
		return
	}

	routines, err := c.service.GetAllRoutines(r.Context(), filters, meta.PerPage, meta.Offset())
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   routines,
		Meta:   meta,
	})
}

func (c *Controller) GetById(w http.ResponseWriter, r *http.Request) {
	routineId := chi.URLParam(r, "id")
	parsedId, _ := strconv.Atoi(routineId)

	routine, err := c.service.GetRoutineById(r.Context(), parsedId)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   routine,
	})
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	var updateRoutineDto UpdateRoutineDto
	err := validation.BindAndValidate(r, &updateRoutineDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	updatedRoutine, err := c.service.UpdateRoutine(r.Context(), idInt, &updateRoutineDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   updatedRoutine,
	})
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	if err := c.service.DeleteRoutine(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, &response.Body{Status: http.StatusNoContent})
}
