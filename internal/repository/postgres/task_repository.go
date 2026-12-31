package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/CryZRz/sprintboard/internal/domain"
	generated "github.com/CryZRz/sprintboard/internal/repository/postgres/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	Pool    *pgxpool.Pool
	Queries *generated.Queries
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{
		Pool:    pool,
		Queries: generated.New(pool),
	}
}

func (repository *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	var projectId pgtype.UUID

	if err := projectId.Scan(task.ProjectID); err != nil {
		return fmt.Errorf("project_id invalido: %w", domain.ErrInvalidInput)
	}

	var createdBy pgtype.UUID

	if err := createdBy.Scan(task.CreatedBy); err != nil {
		return fmt.Errorf("project_id invalido: %w", domain.ErrInvalidInput)
	}

	result, err := repository.Queries.CreateTask(ctx, generated.CreateTaskParams{
		ProjectID:   projectId,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		CreatedBy:   createdBy,
	})

	if err != nil {
		return fmt.Errorf("insert tarea en db: %w", err)
	}

	task.ID = result.ID.String()
	task.CreatedAt = result.CreatedAt.Time
	task.UpdatedAt = result.UpdatedAt.Time

	return nil
}

func (repository *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
	var id pgtype.UUID

	if err := id.Scan(task.ID); err != nil {
		return fmt.Errorf("id invalido: %w", domain.ErrInvalidInput)
	}

	var assigneeID pgtype.UUID

	if task.AssigneeID != nil {
		if err := assigneeID.Scan(*task.AssigneeID); err != nil {
			return fmt.Errorf("assigneeID invalido: %w", domain.ErrInvalidInput)
		}
	}

	_, err := repository.Queries.UpdateTask(ctx, generated.UpdateTaskParams{
		ID:          id,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		AssigneeID:  assigneeID,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("email %s %w", task.ID, domain.ErrNotFound)
		}

		return fmt.Errorf("actualizando tarea %s %w", task.ID, err)
	}

	return nil
}

// GetByID
func (repository *TaskRepository) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		return nil, fmt.Errorf("id invalido %s: %w", id, domain.ErrNotFound)
	}

	task, err := repository.Queries.GetTaskByID(ctx, uuid)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("tarea %s %w", id, domain.ErrNotFound)
		}

		return nil, fmt.Errorf("consultando tarea %s %w", id, err)
	}

	return toDomainTask(task), nil
}

// ListByProjectId
func (repository *TaskRepository) ListByProject(ctx context.Context, projectId string) ([]*domain.Task, error) {
	var projectUuid pgtype.UUID

	if err := projectUuid.Scan(projectId); err != nil {
		return nil, fmt.Errorf("id invalido %s: %w", projectId, domain.ErrNotFound)
	}

	tasks, err := repository.Queries.ListTaskByProject(ctx, projectUuid)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("tareas por porjectid %s %w", projectId, domain.ErrNotFound)
		}

		return nil, fmt.Errorf("consultando tareas %s %w", projectId, err)

	}

	var tasksMapped = make([]*domain.Task, len(tasks))
	for index, task := range tasks {
		tasksMapped[index] = toDomainTask(task)
	}

	return tasksMapped, nil
}

func toDomainTask(t generated.Task) *domain.Task {
	task := &domain.Task{
		ID:          t.ID.String(),
		ProjectID:   t.ProjectID.String(),
		Title:       t.Title,
		Description: t.Description,
		Status:      domain.TaskStatus(t.Status),
		CreatedBy:   t.CreatedBy.String(),
		CreatedAt:   t.CreatedAt.Time,
		UpdatedAt:   t.UpdatedAt.Time,
	}

	if t.AssigneeID.Valid {
		id := t.AssigneeID.String()
		task.AssigneeID = &id
	}

	return task
}
