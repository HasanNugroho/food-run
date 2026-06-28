package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type redisTokenRepo struct {
	rdb *redis.Client
}

func NewRedisTokenRepository(rdb *redis.Client) TokenRepository {
	return &redisTokenRepo{rdb: rdb}
}

func refreshKey(token string) string   { return fmt.Sprintf("auth:refresh:%s", token) }
func sessionsKey(userID string) string { return fmt.Sprintf("auth:sessions:%s", userID) }
func blacklistKey(jti string) string   { return fmt.Sprintf("auth:blacklist:%s", jti) }
func resetKey(token string) string     { return fmt.Sprintf("auth:reset:%s", token) }

func (r *redisTokenRepo) StoreRefreshToken(ctx context.Context, userID, role, token string, ttl time.Duration) error {
	val := userID + "|" + role
	pipe := r.rdb.Pipeline()
	pipe.Set(ctx, refreshKey(token), val, ttl)
	pipe.SAdd(ctx, sessionsKey(userID), token)
	pipe.Expire(ctx, sessionsKey(userID), ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return apperror.Internal("failed to store refresh token", err)
	}
	return nil
}

func (r *redisTokenRepo) GetRefreshToken(ctx context.Context, token string) (string, string, error) {
	val, err := r.rdb.Get(ctx, refreshKey(token)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", "", apperror.Unauthorized("refresh token not found or expired")
		}
		return "", "", apperror.Internal("failed to get refresh token", err)
	}
	parts := strings.SplitN(val, "|", 2)
	if len(parts) != 2 {
		return "", "", apperror.Internal("malformed refresh token data", nil)
	}
	return parts[0], parts[1], nil
}

func (r *redisTokenRepo) DeleteRefreshToken(ctx context.Context, userID, token string) error {
	pipe := r.rdb.Pipeline()
	pipe.Del(ctx, refreshKey(token))
	pipe.SRem(ctx, sessionsKey(userID), token)
	if _, err := pipe.Exec(ctx); err != nil {
		return apperror.Internal("failed to delete refresh token", err)
	}
	return nil
}

func (r *redisTokenRepo) BlacklistToken(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	if err := r.rdb.Set(ctx, blacklistKey(jti), 1, ttl).Err(); err != nil {
		return apperror.Internal("failed to blacklist token", err)
	}
	return nil
}

func (r *redisTokenRepo) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	n, err := r.rdb.Exists(ctx, blacklistKey(jti)).Result()
	if err != nil {
		return false, apperror.Internal("failed to check blacklist", err)
	}
	return n > 0, nil
}

func (r *redisTokenRepo) StoreResetToken(ctx context.Context, userID, token string, ttl time.Duration) error {
	if err := r.rdb.Set(ctx, resetKey(token), userID, ttl).Err(); err != nil {
		return apperror.Internal("failed to store reset token", err)
	}
	return nil
}

func (r *redisTokenRepo) GetResetToken(ctx context.Context, token string) (string, error) {
	userID, err := r.rdb.Get(ctx, resetKey(token)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", apperror.Unauthorized("reset token not found or expired")
		}
		return "", apperror.Internal("failed to get reset token", err)
	}
	return userID, nil
}

func (r *redisTokenRepo) DeleteResetToken(ctx context.Context, token string) error {
	return r.rdb.Del(ctx, resetKey(token)).Err()
}

func (r *redisTokenRepo) InvalidateAllUserSessions(ctx context.Context, userID string) error {
	tokens, err := r.rdb.SMembers(ctx, sessionsKey(userID)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return apperror.Internal("failed to fetch user sessions", err)
	}
	if len(tokens) == 0 {
		return nil
	}
	pipe := r.rdb.Pipeline()
	for _, t := range tokens {
		pipe.Del(ctx, refreshKey(t))
	}
	pipe.Del(ctx, sessionsKey(userID))
	if _, err := pipe.Exec(ctx); err != nil {
		return apperror.Internal("failed to invalidate user sessions", err)
	}
	return nil
}
