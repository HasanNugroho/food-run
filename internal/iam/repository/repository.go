package repository

import (
	"context"
	"time"
)

type UserCredential struct {
	ID             string
	Name           string
	Email          string
	Role           string
	HashedPassword string
}

type AuthRepository interface {
	FindByEmail(ctx context.Context, email string) (*UserCredential, error)
	FindByID(ctx context.Context, id string) (*UserCredential, error)
	CreateUser(ctx context.Context, name, email, hashedPassword, role string) (string, error)
	UpdatePassword(ctx context.Context, userID, hashedPassword string) error
}

type TokenRepository interface {
	StoreRefreshToken(ctx context.Context, userID, role, token string, ttl time.Duration) error
	GetRefreshToken(ctx context.Context, token string) (userID, role string, err error)
	DeleteRefreshToken(ctx context.Context, userID, token string) error
	BlacklistToken(ctx context.Context, jti string, ttl time.Duration) error
	IsBlacklisted(ctx context.Context, jti string) (bool, error)
	StoreResetToken(ctx context.Context, userID, token string, ttl time.Duration) error
	GetResetToken(ctx context.Context, token string) (userID string, err error)
	DeleteResetToken(ctx context.Context, token string) error
	InvalidateAllUserSessions(ctx context.Context, userID string) error
}
