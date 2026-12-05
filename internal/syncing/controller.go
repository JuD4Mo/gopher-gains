package syncing

import (
	"net/http"
	"strconv"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/internal/response"
	"github.com/JuD4Mo/gopher-gains/pkg/validation"
)

// Controller syncs the caller's own sessions and sets. Admins sync their own
// data too; working on other people's sessions needs the regular endpoints.
type Controller struct {
	repo Repository
}

func NewController(repo Repository) *Controller {
	return &Controller{repo: repo}
}

func (c *Controller) Push(w http.ResponseWriter, r *http.Request) {
	userId := auth.From(r.Context()).UserID
	if userId == 0 {
		response.Error(w, errs.NewUnauthorizedError("sign in to sync", true))
		return
	}

	var dto PushDto
	if err := validation.BindAndValidate(r, &dto); err != nil {
		response.Error(w, err)
		return
	}

	result, err := c.repo.Push(r.Context(), userId, &dto)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{Status: http.StatusOK, Data: result})
}

func (c *Controller) Pull(w http.ResponseWriter, r *http.Request) {
	userId := auth.From(r.Context()).UserID
	if userId == 0 {
		response.Error(w, errs.NewUnauthorizedError("sign in to sync", true))
		return
	}

	var since int64
	if raw := r.URL.Query().Get("since"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			response.Error(w, errs.NewBadRequestError("since must be a cursor from a previous pull", true, nil, nil))
			return
		}
		since = parsed
	}

	result, err := c.repo.Pull(r.Context(), userId, since)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.JSON(w, http.StatusOK, &response.Body{Status: http.StatusOK, Data: result})
}
