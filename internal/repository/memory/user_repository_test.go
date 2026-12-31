package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/CryZRz/sprintboard/internal/domain"
)

func TestUserRepository_Create(t *testing.T) {
	repo := NewUserRepository()
	ctx := context.Background()

	user := &domain.User{
		Name:  "Ana",
		Email: "ana@mail.com",
	}

	err := repo.Create(ctx, user)

	if err != nil {
		t.Fatalf("Create() devoldio un error inesperado %v", err)
	}

	if user.ID == "" {
		t.Fatalf("Create() no asigno un ID al usuario")
	}

	if user.ID != "user_1" {
		t.Fatalf("Create() asigno un ID %q; se esperaba %q", user.ID, "user_id")
	}

}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	repo := NewUserRepository()
	ctx := context.Background()

	_, err := repo.GetById(ctx, "user_99")

	if err == nil {
		t.Fatalf("GetById() debia devolver un error")
	}

	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID() devolvio %v se esperaba ErrNotFound", err)
	}
}
