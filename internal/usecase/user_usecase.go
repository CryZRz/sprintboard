package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/CryZRz/sprintboard/internal/domain"
)

// UserRepository define that usecase nedeed
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, emial string) (*domain.User, error)
}

type UserUseCase struct {
	repo UserRepository
}

func NewUserUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{
		repo: repo,
	}
}

func (uc *UserUseCase) CreateUser(ctx context.Context, email, name, passwordHash string) (*domain.User, error) {
	exist, err := uc.repo.GetByEmail(ctx, email)

	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("verificando email existente: %w", err)
	}

	if exist != nil {
		return nil, fmt.Errorf("email %s: %w", email, domain.ErrAlredyExists)
	}

	user := domain.NewUser(email, name, passwordHash)

	if !user.IsValid() {
		return nil, domain.ErrInvalidInput
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("Creando usuario: %w", err)
	}

	return user, nil
}

func (uc *UserUseCase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := uc.repo.GetByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("Obteniendo usuario %s: %w", id, err)
	}

	return user, nil
}
