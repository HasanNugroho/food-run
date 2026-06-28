package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
)

type postgresAuthRepo struct {
	db *pgxpool.Pool
}

func NewPostgresAuthRepository(db *pgxpool.Pool) AuthRepository {
	return &postgresAuthRepo{db: db}
}

func (r *postgresAuthRepo) FindByEmail(ctx context.Context, email string) (*UserCredential, error) {
	q := `SELECT id, name, email, role, password FROM users WHERE email = $1`
	var u UserCredential
	err := r.db.QueryRow(ctx, q, email).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.HashedPassword)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	return &u, nil
}

func (r *postgresAuthRepo) FindByID(ctx context.Context, id string) (*UserCredential, error) {
	q := `SELECT id, name, email, role, password FROM users WHERE id = $1`
	var u UserCredential
	err := r.db.QueryRow(ctx, q, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.HashedPassword)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	return &u, nil
}

func (r *postgresAuthRepo) CreateUser(ctx context.Context, name, email, hashedPassword, role string) (string, error) {
	id := uuid.New().String()
	q := `INSERT INTO users (id, name, email, password, role, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,NOW(),NOW())`
	if _, err := r.db.Exec(ctx, q, id, name, email, hashedPassword, role); err != nil {
		return "", apperror.Internal("failed to create user", err)
	}
	return id, nil
}

func (r *postgresAuthRepo) UpdatePassword(ctx context.Context, userID, hashedPassword string) error {
	q := `UPDATE users SET password = $1, updated_at = NOW() WHERE id = $2`
	tag, err := r.db.Exec(ctx, q, hashedPassword, userID)
	if err != nil {
		return apperror.Internal("failed to update password", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("user")
	}
	return nil
}
