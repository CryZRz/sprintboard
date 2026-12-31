package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/CryZRz/sprintboard/internal/domain"
	"github.com/CryZRz/sprintboard/internal/middlewares"
	"github.com/CryZRz/sprintboard/internal/usecase"
	"github.com/CryZRz/sprintboard/internal/validator"
)

type TaskHandler struct {
	usecase   *usecase.TaskUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

type updateSatusRequest struct {
	Status domain.TaskStatus `json:"status" validate:"required"`
}

type assignTaskRequest struct {
	AssigneeID string `json:"assignee_id" validate:"required,uuid4"`
}

func NewTaskHandler(uc *usecase.TaskUseCase, validator *validator.Validator, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{
		usecase:   uc,
		validator: validator,
		logger:    logger,
	}
}

type createTaskRequest struct {
	ProjectID string `json:"project_id" validate:"required"`
	Title     string `json:"title" validate:"required,min=3,max=200"`
}

type createTaskResponse struct {
	ProjectID string `json:"project_id"`
	Tittle    string `json:"title"`
}

type taskReponse struct {
	ID          string            `json:"id"`
	ProjectID   string            `json:"project_id"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Status      domain.TaskStatus `json:"status"`
	AssigneeID  *string           `json:"assignee_id,omitempty"`
	CreatedBy   string            `json:"created_by"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func toTaskResponse(task *domain.Task) taskReponse {
	return taskReponse{
		ID:          task.ID,
		ProjectID:   task.ProjectID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		AssigneeID:  task.AssigneeID,
		CreatedBy:   task.CreatedBy,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// @Summary Crear tarea
// @Description Registra un nueva tarea en el sistema
// @Tags tasks
// @Produce json
// @Accept json
// @Param request body createTaskRequest true "Datos de la tarea"
// @Success 201 {object} createTaskResponse
// @Failure 400 {object} ProblemDatails
// @Router /tasks [post]
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		if err := RespondValidationError(w, errs); err != nil {
			h.logger.ErrorContext(
				r.Context(),
				"Error al escribir respuesta de validacion",
				"error", err,
				"method", r.Method,
				"path", r.URL.Path,
			)
		}
		return
	}

	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	task, err := h.usecase.CreateTask(r.Context(), req.ProjectID, req.Title, userID)

	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusCreated, toTaskResponse(task)); err != nil {
		h.logger.ErrorContext(
			r.Context(),
			"Error al escribir respuesta json de tarea",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
	}
}

// @Summary Obtener tarea por id
// @Description Obtiene una tarea por su id
// @Tags tasks
// @Produce json
// @Param id path string true "Id de la tarea"
// @Success 200 {object} taskResponse
// @Failure 404 {object} ProblemDatails
// @Router /tasks/{id} [get]
func (handler *TaskHandler) Get(writter http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")

	task, err := handler.usecase.GetByID(request.Context(), id)

	if err != nil {
		RespondError(writter, request, handler.logger, err)
		return
	}

	if err := respondJSON(writter, http.StatusOK, toTaskResponse(task)); err != nil {
		handler.logger.ErrorContext(
			request.Context(),
			"Error al escribir respuesta json de tarea",
			"error", err,
			"method", request.Method,
			"path", request.URL.Path,
		)
	}
}

// ListByProject metodo para obtenrr tareas mediante un poject id
// @Summary Listar tareas del proyecto
// @Description Retorna todas las tareas de un proyecto
// @Tags tasks
// @Produce json
// @Param id path string true "Id del protecto"
// @Success 200 {object} PaginatedResponse[taskReponse]
// @Failure 404 {object} ProblemDatails
// @Router /projects/{id}/tasks [get]
func (handler *TaskHandler) ListByProject(writter http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id")

	tasks, err := handler.usecase.ListProjectTasks(request.Context(), id)

	if err != nil {
		RespondError(writter, request, handler.logger, err)
		return
	}

	response := make([]taskReponse, len(tasks))
	for i, task := range tasks {
		response[i] = toTaskResponse(task)
	}

	if err := respondJSON(writter, http.StatusOK, PaginatedResponse[taskReponse]{
		Data:    response,
		HasMore: false,
	}); err != nil {
		handler.logger.ErrorContext(
			request.Context(),
			"Error al onbtener respuesta json para obtener tareas",
			"error", err,
			"method", request.Method,
			"path", request.URL.Path,
		)
	}
}

// Assign
func (handler *TaskHandler) Assign(writter http.ResponseWriter, request *http.Request) {
	taskId := request.PathValue("id")

	var req assignTaskRequest

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		RespondError(writter, request, handler.logger, domain.ErrInvalidInput)
		return
	}

	if errs := handler.validator.Validate(req); errs != nil {
		if err := RespondValidationError(writter, errs); err != nil {
			handler.logger.ErrorContext(
				request.Context(),
				"Error al escribir respuesta json de tarea",
				"error", err,
				"method", request.Method,
				"path", request.URL.Path,
			)
		}

		return
	}

	task, err := handler.usecase.AssignTask(request.Context(), taskId, req.AssigneeID)

	if err != nil {
		RespondError(writter, request, handler.logger, err)
		return
	}

	if err := respondJSON(writter, http.StatusOK, createTaskResponse{
		Tittle:    task.Title,
		ProjectID: task.ProjectID,
	}); err != nil {
		handler.logger.ErrorContext(
			request.Context(),
			"Error al escribir respuesta json de tarea",
			"error", err,
			"method", request.Method,
			"path", request.URL.Path,
		)
	}
}

// UpdateStatus

// ListByProject metodo para obtener tareas mediante un poject id
// @Summary Actualizar estado de tarea
// @Description Mueve una tarea a un estado del tablero
// @Accept json
// @Tags tasks
// @Produce json
// @Param id path string true "ID de la tarea"
// @Param request body updateSatusRequest true "nuevo estadp"
// @Success 200 {object} taskResponse
// @Failure 404 {object} ProblemDatails
// @Router /tasks/{id}/status [put]
func (handler *TaskHandler) UpdateStatus(writter http.ResponseWriter, request *http.Request) {
	taskId := request.PathValue("id")

	var req updateSatusRequest

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		RespondError(writter, request, handler.logger, domain.ErrInvalidInput)
		return
	}

	if errs := handler.validator.Validate(req); errs != nil {
		if err := RespondValidationError(writter, errs); err != nil {
			handler.logger.ErrorContext(
				request.Context(),
				"Error al escribir respuesta json de tarea",
				"error", err,
				"method", request.Method,
				"path", request.URL.Path,
			)
		}
		return
	}

	task, err := handler.usecase.UpdateStatus(request.Context(), taskId, req.Status)

	if err != nil {
		RespondError(writter, request, handler.logger, err)
		return
	}

	if err := respondJSON(writter, http.StatusOK, toTaskResponse(task)); err != nil {
		handler.logger.ErrorContext(
			request.Context(),
			"Error al escribir respuesta json de tarea",
			"error", err,
			"method", request.Method,
			"path", request.URL.Path,
		)
	}

}
