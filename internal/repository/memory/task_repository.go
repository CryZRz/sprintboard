package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/CryZRz/sprintboard/internal/domain"
)

type TaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*domain.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		tasks: make(map[string]*domain.Task),
	}
}

func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	task.ID = fmt.Sprintf("task_%d", len(r.tasks)+1)
	r.tasks[task.ID] = task

	return nil
}

func (r *TaskRepository) Update(_ context.Context, task *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[task.ID] = task

	return nil
}

// GetByID(ctx, id) (tarea, error)
func (r *TaskRepository) GetByID(_ context.Context, id string) (*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, ok := r.tasks[id]

	if !ok {
		return nil, fmt.Errorf("task %s: %w", id, domain.ErrNotFound)
	}

	return task, nil
}

// ListByProject() ([]tasks, error)
func (r *TaskRepository) ListByProject(ctx context.Context, projectId string) ([]*domain.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var tasks []*domain.Task
	for _, task := range r.tasks {
		if task.ProjectID == projectId {
			tasks = append(tasks, task)
		}
	}

	if len(tasks) <= 0 {
		return nil, fmt.Errorf("error lista vacia")
	}

	return tasks, nil
}
