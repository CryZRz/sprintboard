package usecase

import (
	"context"
	"fmt"

	"github.com/CryZRz/sprintboard/internal/domain"
)

// CQRS
type TaskCommandRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	Update(ctx context.Context, task *domain.Task) error
}

// CQRS
type TaskQueryRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Task, error)
	ListByProject(ctx context.Context, projectID string) ([]*domain.Task, error)
}

type TaskUseCase struct {
	commands TaskCommandRepository
	queries  TaskQueryRepository
}

func NewTaskUseCase(commands TaskCommandRepository, queries TaskQueryRepository) *TaskUseCase {
	return &TaskUseCase{
		commands: commands,
		queries:  queries,
	}
}

func (uc *TaskUseCase) CreateTask(ctx context.Context, projectID, title, createdBy string) (*domain.Task, error) {
	task := domain.NewTask(projectID, title, createdBy)

	if err := uc.commands.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("Creando tarea: %w", err)
	}

	return task, nil
}

func (uc *TaskUseCase) ListProjectTasks(ctx context.Context, projectID string) ([]*domain.Task, error) {
	tasks, err := uc.queries.ListByProject(ctx, projectID)

	if err != nil {
		return nil, fmt.Errorf("Listando tareas del proyecto %s: %w", projectID, err)
	}

	return tasks, nil

}

func (uc *TaskUseCase) AssignTask(ctx context.Context, taskID, userID string) (*domain.Task, error) {
	task, err := uc.queries.GetByID(ctx, taskID)

	if err != nil {
		return nil, fmt.Errorf("obteniendo tarea %s: %w", taskID, err)
	}

	if err := task.AssigTo(userID); err != nil {
		return nil, err
	}

	if err := uc.commands.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("Actualizando tarea %w", err)
	}

	return task, nil
}

func (uc *TaskUseCase) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	task, err := uc.queries.GetByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("Obteniendo tarea %s: %w", id, err)
	}

	return task, nil

}

func (uc *TaskUseCase) UpdateStatus(ctx context.Context, taskId string, status domain.TaskStatus) (*domain.Task, error) {
	task, err := uc.queries.GetByID(ctx, taskId)

	if err != nil {
		return nil, fmt.Errorf("obteniendo tarea %s: %w", taskId, err)
	}

	if err := task.MoveToStatus(status); err != nil {
		return nil, err
	}

	if err := uc.commands.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("Actualizando estado de tarea %w", err)
	}

	return task, nil
}
