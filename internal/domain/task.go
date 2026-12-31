package domain

import (
	"errors"
	"time"
)

type Task struct {
	ID          string
	ProjectID   string
	Title       string
	Description string
	Status      TaskStatus
	AssigneeID  *string
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTask(projectId, title, createdBy string) *Task {
	now := time.Now()

	return &Task{
		ProjectID: projectId,
		Title:     title,
		Status:    TaskStatusTodo,
		CreatedBy: createdBy,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

var (
	ErrTaskAlreadyDone   = errors.New("La tarea ya esta completada")
	ErrTaskNotAssignable = errors.New("La tarea no puede asignarse en este estado")
)

// Asign task to user
func (t *Task) AssigTo(userId string) error {
	if t.Status == TaskStatusDone {
		return ErrTaskNotAssignable
	}

	t.AssigneeID = &userId
	t.UpdatedAt = time.Now()

	return nil
}

// MarkHasDone mark taks like ended
func (t *Task) MarkHasDone() error {
	if t.Status != TaskStatusDone {
		t.Status = TaskStatusDone
		t.UpdatedAt = time.Now()

		return nil
	}

	return ErrTaskAlreadyDone
}

// MoveToStatus move task to a new place in the
func (t *Task) MoveToStatus(status TaskStatus) error {
	if !status.IsValid() {
		return errors.New("Estado destino invalido")
	}

	t.Status = status
	t.UpdatedAt = time.Now()

	return nil
}
