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

type UserRepository struct {
	pool    *pgxpool.Pool
	queries *generated.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool:    pool,
		queries: generated.New(pool),
	}
}

func (repository *UserRepository) Create(ctx context.Context, user *domain.User) error {
	result, err := repository.queries.CreateUser(ctx, generated.CreateUserParams{
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Name:         user.Name,
	})

	if err != nil {
		return fmt.Errorf("insertando usuario en db: %w", err)
	}

	user.ID = result.ID.String()
	user.CreatedAt = result.CreatedAt.Time //pgtype.Timestamptz
	user.UpdatedAt = result.UpdatedAt.Time

	return nil
}

// GetByID
func (respository *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var pgId pgtype.UUID

	if err := pgId.Scan(id); err != nil {
		return nil, fmt.Errorf("id invalido %s: %w", id, domain.ErrNotFound)
	}

	result, err := respository.queries.GetUserByID(ctx, pgId)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("usuario %s %w", id, domain.ErrNotFound)
		}

		return nil, fmt.Errorf("consultando usuario %s %w", id, domain.ErrNotFound)
	}

	return toDomainUser(result), nil
}

// GetByEmail
func (repository *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := repository.queries.GetUserByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("el email %s %w", email, domain.ErrNotFound)
		}

		return nil, fmt.Errorf("consultando usuario por email: %w", err)
	}

	return toDomainUser(user), nil
}

func toDomainUser(u generated.User) *domain.User {
	return &domain.User{
		ID:           u.ID.String(),
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		Name:         u.Name,
		CreatedAt:    u.CreatedAt.Time,
		UpdatedAt:    u.UpdatedAt.Time,
	}
}
