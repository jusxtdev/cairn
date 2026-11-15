package projects

import (
	"errors"
	"net/http"
	"log/slog"

	"github.com/jusxtdev/cairn/internal/httpx"
)

var (
	ErrBadRequest = errors.New("bad request")
)

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadRequest):
		slog.Warn(err.Error())
		httpx.WriteErrorResponse(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("internal server error")
		httpx.WriteErrorResponse(w, http.StatusInternalServerError, "internal server error")
	}
}