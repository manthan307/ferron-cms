package responses

import (
	"errors"
	"net/http"

	apperrors "github.com/manthan307/ferron/internal/errors"
)

func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		Error(w, http.StatusNotFound, "NOT_FOUND", "Resource not found")

	case errors.Is(err, apperrors.ErrUnauthorized):
		Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")

	case errors.Is(err, apperrors.ErrForbidden):
		Error(w, http.StatusForbidden, "FORBIDDEN", "Permission denied")

	case errors.Is(err, apperrors.ErrBadRequest):
		Error(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid request")

	case errors.Is(err, apperrors.ErrConflict):
		Error(w, http.StatusConflict, "CONFLICT", "Resource already exists")

	default:
		Error(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong")
	}
}
