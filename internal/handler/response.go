package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/CryZRz/sprintboard/internal/domain"
	"github.com/CryZRz/sprintboard/internal/validator"
)

type errorResponse struct {
	Error   string                      `json:"error"`
	Deatils []validator.ValidationError `json:"details,omitempty"`
}

type ProblemDetails struct {
	Type     string                      `json:"type"`
	Title    string                      `json:"title"`
	Status   int                         `json:"status"`
	Detail   string                      `json:"detail"`
	Instance string                      `json:"instance"`
	Errors   []validator.ValidationError `json:"errors,omitempty"`
}

const problemBaseUrl = "https://cryzrz.com/errors"

func RespondError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, err error) {
	var problem ProblemDetails
	problem.Instance = request.URL.Path

	switch {
	case errors.Is(err, domain.ErrNotFound):
		problem.Type = problemBaseUrl + "/not-found"
		problem.Title = "Recurso no encontrado"
		problem.Status = http.StatusNotFound
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrAlredyExists):
		problem.Type = problemBaseUrl + "/conflict"
		problem.Title = "El recurso ya existe"
		problem.Status = http.StatusNotFound
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		problem.Type = problemBaseUrl + "/unauthorized"
		problem.Title = "No authorizado"
		problem.Status = http.StatusNotFound
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrForbidden):
		problem.Type = problemBaseUrl + "/forbidden"
		problem.Title = "Recurso prohibido"
		problem.Status = http.StatusNotFound
		problem.Detail = err.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		problem.Type = problemBaseUrl + "/bad-request"
		problem.Title = "Solicitud no valida"
		problem.Status = http.StatusNotFound
		problem.Detail = err.Error()
	default:
		problem.Type = problemBaseUrl + "/internal"
		problem.Title = "Error interno del servidor"
		problem.Status = http.StatusInternalServerError
		problem.Detail = "ha ocurrido un error inesperado"
		logger.ErrorContext(
			request.Context(),
			"eror no clasificado",
			slog.Any("error", err),
			slog.String("path", problem.Instance),
		)
	}

	writer.Header().Set("Content-Type", "application/problem+json")
	writer.WriteHeader(problem.Status)
	if encodeErr := json.NewEncoder(writer).Encode(problem); encodeErr != nil {
		logger.Error(
			"erro al escribir problem details",
			slog.String("error", encodeErr.Error()),
		)
	}
}

func RespondValidationError(writter http.ResponseWriter, errs []validator.ValidationError) error {
	return respondJSON(writter, http.StatusBadRequest, errorResponse{
		Error:   "datos de entrada invalidos",
		Deatils: errs,
	})
}

func RespondJSON(wriiter http.ResponseWriter, status int, data any) error {
	return respondJSON(wriiter, status, data)
}

func respondJSON(wriiter http.ResponseWriter, status int, data any) error {
	wriiter.Header().Set("Content-Type", "application/json")
	wriiter.WriteHeader(status)
	return json.NewEncoder(wriiter).Encode(data)
}
