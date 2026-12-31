package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/CryZRz/sprintboard/internal/auth"
	"github.com/CryZRz/sprintboard/internal/domain"
)

type authUserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

type AuthTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

type AuthUseCase struct {
	userRepo             authUserRepository
	jwtManager           *auth.JWTManager
	tokenStore           *auth.TokenStore
	refreshTokenDuration time.Duration
}

func NewAuthUseCase(
	userRepo authUserRepository,
	jwtManager *auth.JWTManager,
	tokenStore *auth.TokenStore,
	refreshDuration time.Duration,
) *AuthUseCase {
	return &AuthUseCase{
		userRepo:             userRepo,
		jwtManager:           jwtManager,
		tokenStore:           tokenStore,
		refreshTokenDuration: refreshDuration,
	}
}

func (uc *AuthUseCase) Register(ctx context.Context, email, name, password string) (*AuthTokens, error) {
	passwordHass, err := auth.HashPassword(password)

	if err != nil {
		return nil, fmt.Errorf("Hashando password: %w", err)
	}

	user := domain.NewUser(email, name, passwordHass)

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("creando usuario: %w", err)
	}

	tokens, err := uc.generateTokenPair(ctx, user.ID, user.Email, "member")

	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func (uc *AuthUseCase) generateTokenPair(ctx context.Context, userID, email, role string) (*AuthTokens, error) {
	accessToken, err := uc.jwtManager.GenerateAccessToken(userID, email, role)

	if err != nil {
		return nil, fmt.Errorf("Generadno access token: %w", err)
	}

	refreshToken, err := uc.jwtManager.GenerateRefreshToken(userID, email, role)

	if err != nil {
		return nil, fmt.Errorf("Generadno access token: %w", err)
	}

	refreshClaims, err := uc.jwtManager.VerifyToken(refreshToken)

	if err != nil {
		return nil, fmt.Errorf("Extrayendo claims del refresh: %w", err)
	}

	if err := uc.tokenStore.StoreRefreshToken(
		ctx,
		refreshClaims.ID,
		userID,
		uc.refreshTokenDuration,
	); err != nil {
		return nil, fmt.Errorf("Guardando refresh token: %w", err)
	}

	return &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    15 * time.Minute,
	}, nil
}

func (uc *AuthUseCase) Login(ctx context.Context, email, passwrod string) (*AuthTokens, error) {
	user, err := uc.userRepo.GetByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, fmt.Errorf("credenciales invalidas: %w", domain.ErrUnauthorized)
		}

		return nil, fmt.Errorf("buscando usuaro: %w", err)
	}

	if err := auth.VerifyPassword(passwrod, user.PasswordHash); err != nil {
		if errors.Is(err, auth.ErrInvalidPasswordMismatch) {
			return nil, fmt.Errorf("credenciales invalidas: %w", domain.ErrUnauthorized)
		}

		return nil, fmt.Errorf("verificando password: %w", err)
	}

	tokens, err := uc.generateTokenPair(ctx, user.ID, user.Email, "member")

	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func (uc *AuthUseCase) RefreshTokens(ctx context.Context, refreshToken string) (*AuthTokens, error) {
	claims, err := uc.jwtManager.VerifyToken(refreshToken)

	if err != nil {
		return nil, fmt.Errorf("refresh token invalido: %w", domain.ErrUnauthorized)
	}

	_, err = uc.tokenStore.ValidateRefreshhhToken(ctx, claims.ID)

	if err != nil {

		if errors.Is(err, auth.ErrorTokenRevoked) || errors.Is(err, auth.ErrTokenNotFound) {
			return nil, fmt.Errorf("refresh token no valido: %w", domain.ErrUnauthorized)
		}

		return nil, fmt.Errorf("validando refresh token: %w", err)
	}

	if err := uc.tokenStore.RevokedRefreshToken(ctx, claims.ID, uc.refreshTokenDuration); err != nil {
		return nil, fmt.Errorf("revocando token anterior: %w", err)
	}

	tokens, err := uc.generateTokenPair(ctx, claims.UserID, claims.Email, claims.Role)

	if err != nil {
		return nil, err
	}

	return tokens, nil
}

// logout
func (uc *AuthUseCase) Logout(ctx context.Context, refreshToken string) error {
	claims, err := uc.jwtManager.VerifyToken(refreshToken)

	if err != nil {
		return nil
	}

	if err := uc.tokenStore.RevokedRefreshToken(ctx, claims.ID, uc.refreshTokenDuration); err != nil {
		return fmt.Errorf("revocando token en logout: %w", err)
	}

	return nil
}
