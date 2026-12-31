package domain

import (
	"encoding/json"
	"testing"
)

type CreateTaskRequest struct {
	Title  string     `json:"title"`
	Status TaskStatus `json:"status"`
}

func TestCreateTaskRequestWithValidStatus(t *testing.T) {
	body := []byte(`{
		"title": "Mi tarea",
		"status":"todo"
	}`)

	var req CreateTaskRequest

	err := json.Unmarshal(body, &req)

	if err != nil {
		t.Fatalf("i dont wait error but i %v", err)
	}

	if req.Status != TaskStatusTodo {
		t.Fatalf("i wait todo state but i %s", req.Status)
	}
}

func TestCreateTaskRequestWithInvalidStatus(t *testing.T) {
	body := []byte(`{
		"title": "Mi tarea",
		"status":"banana"
	}`)

	var req CreateTaskRequest

	err := json.Unmarshal(body, &req)

	if err == nil {
		t.Fatalf("i wait error but i %v", err)
	}

	expected := `task status invalid banana`

	if err.Error() != expected {
		t.Fatalf("esperaba error %q, recibi %q", expected, err.Error())
	}
}
