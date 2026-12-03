package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/pkg/meta"
	"github.com/JuD4Mo/gopher-gains/pkg/sqlerr"
)

// Body is the envelope of every successful API response.
type Body struct {
	Status int         `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Meta   *meta.Meta  `json:"meta,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func Error(w http.ResponseWriter, err error) {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		JSON(w, httpErr.Status, httpErr)
		return
	}

	converted := sqlerr.HandleError(err)
	if errors.As(converted, &httpErr) {
		JSON(w, httpErr.Status, httpErr)
		return
	}

	JSON(w, http.StatusInternalServerError, errs.NewInternalServerError())
}
