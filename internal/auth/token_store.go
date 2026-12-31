package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrorTokenRevoked = errors.New("token revocado")
var ErrTokenNotFound = errors.New("refresh token no encontrado")

type TokenStore struct {
	redis *redis.Client
}

func NewTokenStore(redisClient *redis.Client) *TokenStore {
	return &TokenStore{
		redis: redisClient,
	}
}

func refreshKey(tokenId string) string {
	return "refresh:" + tokenId
}

func revokedhKey(tokenId string) string {
	return "revoked:" + tokenId
}

func (s *TokenStore) StoreRefreshToken(ctx context.Context, tokenId, userID string, ttl time.Duration) error {
	err := s.redis.Set(
		ctx,
		refreshKey(tokenId),
		userID,
		ttl,
	).Err()

	if err != nil {
		return fmt.Errorf("guardando refresh token en redis: %w", err)
	}

	return nil
}

func (s *TokenStore) ValidateRefreshhhToken(ctx context.Context, tokenId string) (string, error) {
	revoked, err := s.redis.Exists(ctx, revokedhKey(tokenId)).Result()

	if err != nil {
		return "", fmt.Errorf("verificando revocacion: %w", err)
	}

	if revoked > 0 {
		return "", ErrorTokenRevoked
	}

	userId, err := s.redis.Get(ctx, refreshKey(tokenId)).Result()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrTokenNotFound
		}

		return "", fmt.Errorf("obteniendo refresh token: %w", err)
	}

	return userId, nil

}

func (s *TokenStore) RevokedRefreshToken(ctx context.Context, tokenID string, ttl time.Duration) error {
	pipe := s.redis.Pipeline()

	pipe.Set(ctx, refreshKey(tokenID), "1", ttl)
	pipe.Del(ctx, refreshKey(tokenID))

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("revocando refresh token: %w", err)
	}

	return nil
}

func (s *TokenStore) RevokeAllUserTokens(ctx context.Context, userId string, ttl time.Duration) error {
	var cursor uint64

	pattern := "refresh:*"

	for {
		keys, nextCursor, err := s.redis.Scan(ctx, cursor, pattern, 100).Result()

		if err != nil {
			return fmt.Errorf("buscnado tokens del usuario: %w", err)
		}

		for _, key := range keys {
			storeUserID, err := s.redis.Get(ctx, key).Result()

			if err != nil {
				continue
			}

			if storeUserID == userId {
				tokenID := key[len("reresh:"):]
				_ = s.RevokedRefreshToken(ctx, tokenID, ttl)
			}

		}

		cursor = nextCursor

		if cursor == 0 {
			break
		}

	}

	return nil
}
