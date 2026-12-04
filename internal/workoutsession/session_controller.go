package workoutsession

import (
	"net/http"
	"strconv"
	"time"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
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
	var createDto CreateWorkoutSessionDto

	err := validation.BindAndValidate(r, &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	session, err := c.service.CreateSession(r.Context(), &createDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   session,
	})
}

func (c *Controller) GetAll(w http.ResponseWriter, r *http.Request) {
	logger := zerolog.Ctx(r.Context())
	queryParams := r.URL.Query()
	userId, _ := strconv.Atoi(queryParams.Get("userId"))
	order, _ := strconv.Atoi(queryParams.Get("order"))

	filters := Filters{
		UserId: userId,
		Status: SessionStatusEnum(queryParams.Get("status")),
		Order:  order,
	}

	for name, target := range map[string]*time.Time{"from": &filters.From, "to": &filters.To} {
		value := queryParams.Get(name)
		if value == "" {
			continue
		}
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			response.Error(w, errs.NewBadRequestError(name+" must be an RFC 3339 date", true, nil, nil))
			return
		}
		*target = parsed
	}

	limit, _ := strconv.Atoi(queryParams.Get("limit"))
	page, _ := strconv.Atoi(queryParams.Get("page"))

	count, err := c.service.Count(r.Context(), filters)
	if err != nil {
		logger.Error().Err(err).Msg("failed to count workout sessions")
		response.Error(w, err)
		return
	}

	meta, err := meta.New(*c.server.Config, page, limit, count)
	if err != nil {
		logger.Error().Err(err).Msg("failed to create metadata")
		response.Error(w, err)
		return
	}

	sessions, err := c.service.GetAllSessions(r.Context(), filters, meta.Limit(), meta.Offset())
	if err != nil {
		logger.Error().Err(err).Msg("failed to getAll sessions")
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   sessions,
		Meta:   meta,
	})
}

func (c *Controller) GetById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	session, err := c.service.GetSessionById(r.Context(), idInt)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   session,
	})
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	var updateDto UpdateWorkoutSessionDto
	err := validation.BindAndValidate(r, &updateDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	updatedSession, err := c.service.UpdateSession(r.Context(), idInt, &updateDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   updatedSession,
	})
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	err := c.service.DeleteSession(r.Context(), idInt)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, &response.Body{
		Status: http.StatusNoContent,
	})
}
