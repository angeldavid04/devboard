package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/angeldavid04/devboard/internal/domain"
	"github.com/angeldavid04/devboard/internal/validator"
)

type errorResponse struct {
	Error   string                      `json:"error"`
	Details []validator.ValidationError `json:"details,omitempty"`
}

// ProblemDetails represents an RFC 7807 problem details response.
type ProblemDetails struct {
	Type     string                      `json:"type"`
	Title    string                      `json:"title"`
	Status   int                         `json:"status"`
	Detail   string                      `json:"detail"`
	Instance string                      `json:"instance"`
	Errors   []validator.ValidationError `json:"errors,omitempty"`
}

const problemBaseURL = "https://ricardocuellar.dev/errors"

// RespondError writes a centralized error response.
func RespondError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, err error) {
	var problem ProblemDetails
	problem.Instance = request.URL.Path

	switch {
	case errors.Is(err, domain.ErrNotFound):
		problem.Type = problemBaseURL + "/not-found"
		problem.Title = "Recurso no encontrado"
		problem.Status = http.StatusNotFound
	case errors.Is(err, domain.ErrAlreadyExists):
		problem.Type = problemBaseURL + "/conflict"
		problem.Title = "El recurso ya existe"
		problem.Status = http.StatusConflict
	case errors.Is(err, domain.ErrUnauthorized):
		problem.Type = problemBaseURL + "/unauthorized"
		problem.Title = "No autorizado"
		problem.Status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbiden):
		problem.Type = problemBaseURL + "/forbidden"
		problem.Title = "Recurso prohíbido"
		problem.Status = http.StatusForbidden
	case errors.Is(err, domain.ErrInvalidInput):
		problem.Type = problemBaseURL + "/bad-request"
		problem.Title = "Solicitud no válida"
		problem.Status = http.StatusBadRequest
	default:
		problem.Type = problemBaseURL + "/not-found"
		problem.Title = "Error interno del servidor"
		problem.Status = http.StatusInternalServerError
		problem.Detail = "ha ocurrido un error inesperado"
		logger.ErrorContext(request.Context(), "error no clasificado",
			slog.Any("error", err),
			slog.String("path", problem.Instance))
	}

	if problem.Status != http.StatusInternalServerError {
		problem.Detail = err.Error()
	}

	writer.Header().Set("Content-Type", "application/problem+json")
	writer.WriteHeader(problem.Status)

	if encodeErr := json.NewEncoder(writer).Encode(problem); encodeErr != nil {
		logger.Error("error al escribir el problem details",
			slog.String("error", encodeErr.Error()))
	}
}

// RespondValidationError responds with validation errors.
func RespondValidationError(writer http.ResponseWriter, errs []validator.ValidationError) error {
	return respondJSON(writer, http.StatusBadRequest, errorResponse{
		Error:   "datos de entrada inválidos",
		Details: errs,
	})
}

// ResponseJSON sends a successful response in JSON format.
func ResponseJSON(writer http.ResponseWriter, status int, data any) error {
	return respondJSON(writer, status, data)
}

func respondJSON(writer http.ResponseWriter, status int, data any) error {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	return json.NewEncoder(writer).Encode(data)
}
