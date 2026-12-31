package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/CryZRz/sprintboard/internal/domain"
)

type UserRepository struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: make(map[string]*domain.User),
	}
}

func (repository *UserRepository) Create(ctx context.Context, user *domain.User) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	user.ID = fmt.Sprintf("user_%d", len(repository.users)+1)
	repository.users[user.ID] = user
	return nil
}

// GetByd
func (repository *UserRepository) GetById(ctx context.Context, id string) (*domain.User, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	user, ok := repository.users[id]

	if !ok {
		return nil, fmt.Errorf("usuario %s: %w", id, domain.ErrNotFound)
	}

	return user, nil
}

func (repository *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	for _, user := range repository.users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, domain.ErrNotFound
}
