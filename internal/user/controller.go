package user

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
	var userDto CreateUserDto

	err := validation.BindAndValidate(r, &userDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	user, err := c.service.CreateUser(r.Context(), &userDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   user,
	})
}

func (c *Controller) GetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	order, _ := strconv.Atoi(queryParams.Get("order"))

	filters := Filters{
		Name:     queryParams.Get("name"),
		LastName: queryParams.Get("lastName"),
		Email:    queryParams.Get("email"),
		Order:    order,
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

	users, err := c.service.GetAllUsers(r.Context(), filters, meta.Limit(), meta.Offset())
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   users,
		Meta:   meta,
	})
}

func (c *Controller) GetMe(w http.ResponseWriter, r *http.Request) {
	me, err := c.service.GetMe(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   me,
	})
}

func (c *Controller) UpdateMe(w http.ResponseWriter, r *http.Request) {
	var updateMeDto UpdateMeDto
	err := validation.BindAndValidate(r, &updateMeDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	me, err := c.service.UpdateMe(r.Context(), &updateMeDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   me,
	})
}

func (c *Controller) GetById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	user, err := c.service.GetUserById(r.Context(), idInt)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{
		Status: http.StatusOK,
		Data:   user,
	})
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(id)

	var updateUserDto UpdateUserDto
	err := validation.BindAndValidate(r, &updateUserDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	updatedUser, err := c.service.UpdateUser(r.Context(), idInt, &updateUserDto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, &response.Body{
		Status: http.StatusCreated,
		Data:   updatedUser,
	})
}
