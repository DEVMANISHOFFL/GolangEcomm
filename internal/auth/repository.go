package auth

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Repository interface {
	CreateUser(ctx context.Context, email, passwordHash, role string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (UserWithPassword, error)
	GetUserByID(ctx context.Context, id string) (UserWithPassword, error)

	InsertRefreshToken(ctx context.Context, userID, tokenHash, userAgent, ip, deviceID string, expiredAt time.Time) error
	FindRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshToken, error)
	RevokeRefreshTokenByHash(ctx context.Context, tokenHash string) error

	WithTx(ctx context.Context, fn func(repo Repository) error) error
}
