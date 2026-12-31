package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/CryZRz/sprintboard/internal/auth"
	"github.com/CryZRz/sprintboard/internal/domain"
	"github.com/CryZRz/sprintboard/internal/usecase"
	"github.com/CryZRz/sprintboard/internal/validator"
)

type UserHandler struct {
	usecase   *usecase.UserUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

func NewUserHandler(uc *usecase.UserUseCase, v *validator.Validator, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		usecase:   uc,
		validator: v,
		logger:    logger,
	}
}

type createUserRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Password string `json:"password" validate:"required,min=8"`
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// HealthCheck verifica que el servidor este funcionando
//
// @Summary Crear usuario
// @Description Registra un nuevo usuario en el sistema
// @Tags users
// @Produce json
// @Accept json
// @Param request body createUserRequest true "Datos del usuario"
// @Success 201 {object} userResponse
// @Failure 400 {object} ProblemDatails
// @Router /users [post]
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		if err := RespondValidationError(w, errs); err != nil {
			h.logger.ErrorContext(r.Context(), "error al escribir respuesta de validacion", "err", err, "method", r.Method, "path", r.URL.Path)
		}
		return
	}

	//temporal
	passwordHash, err := auth.HashPassword(req.Password)

	if err != nil {
		RespondError(w, r, h.logger, domain.ErrInternal)
		return
	}

	user, err := h.usecase.CreateUser(r.Context(), req.Email, req.Name, passwordHash)

	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusCreated, userResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "error al escribir respuesta json", "err", err, "method", r.Method, "path", r.URL.Path)
	}

}

// @Summary Crear usuario
// @Description Registra un nuevo usuario en el sistema
// @Tags users
// @Produce json
// @Accept json
// @Param request body createUserRequest true "Datos del usuario"
// @Success 201 {object} userResponse
// @Failure 400 {object} ProblemDatails
// @Router /users [get]
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	user, err := h.usecase.GetUser(r.Context(), id)

	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := respondJSON(w, http.StatusOK, userResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "error al escribir respuesta json", "err", err, "method", r.Method, "path", r.URL.Path)
	}

}
