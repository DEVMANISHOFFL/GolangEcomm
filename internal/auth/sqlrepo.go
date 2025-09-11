package auth

import (
	"context"
	"database/sql"
	"ecomm/internal/database/db"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type SQLRepo struct {
	q      *db.Queries
	dbConn *sql.DB
}

func NewSQLRepo(dbConn *sql.DB, q *db.Queries) *SQLRepo {
	return &SQLRepo{q: q, dbConn: dbConn}
}

func mapCreateUserRowToDomain(r db.CreateUserRow) User {
	return User{
		ID:        r.ID.String(),
		Email:     r.Email,
		Role:      UserRole(r.Role),
		IsActive:  r.IsActive,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func mapGetUserByEmailRowToDomain(r db.GetUserByEmailRow) UserWithPassword {
	u := User{
		ID:        r.ID.String(),
		Email:     r.Email,
		Role:      UserRole(r.Role),
		IsActive:  r.IsActive,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	return UserWithPassword{
		User:         u,
		PasswordHash: r.PasswordHash,
	}
}

func mapGetUserByIDRowToDomain(r db.GetUserByIDRow) UserWithPassword {
	u := User{
		ID:        r.ID.String(),
		Email:     r.Email,
		Role:      UserRole(r.Role),
		IsActive:  r.IsActive,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	return UserWithPassword{
		User:         u,
		PasswordHash: r.PasswordHash,
	}
}

func mapFindRefreshTokenRowToDomain(r db.FindRefreshTokenByHashRow) RefreshToken {
	var ua *string
	if r.UserAgent.Valid {
		s := r.UserAgent.String
		ua = &s
	}

	var ip *string
	if r.Ip.Valid {
		s := r.Ip.String
		ip = &s
	}

	var device *string
	if r.DeviceID.Valid {
		s := r.DeviceID.String
		device = &s
	}

	return RefreshToken{
		ID:        r.ID.String(),
		UserID:    r.UserID.String(),
		CreatedAt: r.CreatedAt,
		ExpiresAt: r.ExpiresAt,
		Revoked:   r.Revoked,
		UserAgent: ua,
		IP:        ip,
		DeviceID:  device,
	}
}

func (r *SQLRepo) CreateUser(ctx context.Context, email, passwordHash, role string) (User, error) {
	arg := db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	}
	row, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		return User{}, err
	}
	return mapCreateUserRowToDomain(row), nil
}

func (r *SQLRepo) GetUserByEmail(ctx context.Context, email string) (UserWithPassword, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		if err == ErrNotFound {
			return UserWithPassword{}, err
		}
		return UserWithPassword{}, err
	}
	return mapGetUserByEmailRowToDomain(row), nil
}

func (r *SQLRepo) GetUserByID(ctx context.Context, id string) (UserWithPassword, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return UserWithPassword{}, fmt.Errorf("invalid uuid: %w", err)
	}
	row, err := r.q.GetUserByID(ctx, uid)
	if err != nil {
		if err == ErrNotFound {

			return UserWithPassword{}, err
		}
		return UserWithPassword{}, err
	}
	return mapGetUserByIDRowToDomain(row), nil
}

func (r *SQLRepo) InsertRefreshToken(ctx context.Context, userID, tokenHash, userAgent, ip, deviceID string, expiredAt time.Time) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user uuid: %w", err)
	}

	var ua sql.NullString
	if userAgent != "" {
		ua = sql.NullString{String: userAgent, Valid: true}
	}

	var sdevice sql.NullString
	if deviceID != "" {
		sdevice = sql.NullString{String: deviceID, Valid: true}
	}

	var sip sql.NullString
	if ip != "" {
		sip = sql.NullString{String: ip, Valid: true}
	}
	arg := db.InsertRefreshTokenParams{
		UserID:    uid,
		TokenHash: tokenHash,
		UserAgent: ua,
		Ip:        sip,
		DeviceID:  sdevice,
		ExpiresAt: expiredAt,
	}
	return r.q.InsertRefreshToken(ctx, arg)
}

func (r *SQLRepo) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshToken, error) {
	row, err := r.q.FindRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if err == ErrNotFound {
			return RefreshToken{}, ErrNotFound
		}
		return RefreshToken{}, err
	}
	return mapFindRefreshTokenRowToDomain(row), nil
}

func (r *SQLRepo) RevokeRefreshTokenByHash(ctx context.Context, tokenHash string) error {
	return r.q.RevokeRefreshTokenByHash(ctx, tokenHash)
}

func (r *SQLRepo) WithTx(ctx context.Context, fn func(r Repository) error) error {
	tx, err := r.dbConn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	txQ := db.New(tx)
	txRepo := NewSQLRepo(r.dbConn, txQ)

	if err := fn(txRepo); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
