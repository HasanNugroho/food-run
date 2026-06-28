package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/user/entity"
)

type postgresUserRepo struct {
	db *pgxpool.Pool
}

// NewPostgresUserRepository returns a PostgreSQL-backed UserRepository
func NewPostgresUserRepository(db *pgxpool.Pool) UserRepository {
	return &postgresUserRepo{db: db}
}

func (r *postgresUserRepo) FindAll(ctx context.Context, filter entity.UserFilter) ([]entity.User, int64, error) {
	offset := (filter.Page - 1) * filter.Limit

	query := `
		SELECT id, name, email, role, created_at, updated_at
		FROM users
		WHERE ($1 = '' OR role = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(ctx, query, filter.Role, filter.Limit, offset)
	if err != nil {
		return nil, 0, apperror.Internal("failed to fetch users", err)
	}
	defer rows.Close()

	var users []entity.User
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, apperror.Internal("failed to scan user", err)
		}
		users = append(users, u)
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM users WHERE ($1 = '' OR role = $1)`
	if err := r.db.QueryRow(ctx, countQuery, filter.Role).Scan(&total); err != nil {
		return nil, 0, apperror.Internal("failed to count users", err)
	}

	return users, total, nil
}

func (r *postgresUserRepo) FindByID(ctx context.Context, id string) (*entity.User, error) {
	query := `SELECT id, name, email, role, created_at, updated_at FROM users WHERE id = $1`
	var u entity.User
	err := r.db.QueryRow(ctx, query, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	return &u, nil
}

func (r *postgresUserRepo) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, name, email, role, created_at, updated_at FROM users WHERE email = $1`
	var u entity.User
	err := r.db.QueryRow(ctx, query, email).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal("failed to fetch user by email", err)
	}
	return &u, nil
}

func (r *postgresUserRepo) Create(ctx context.Context, user *entity.User, hashedPassword string) error {
	user.ID = uuid.New().String()
	query := `
		INSERT INTO users (id, name, email, password, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		user.ID, user.Name, user.Email, hashedPassword, user.Role,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

func (r *postgresUserRepo) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users SET name = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING updated_at
	`
	err := r.db.QueryRow(ctx, query, user.Name, user.ID).Scan(&user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperror.NotFound("user")
		}
		return apperror.Internal("failed to update user", err)
	}
	return nil
}

func (r *postgresUserRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return apperror.Internal("failed to delete user", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("user")
	}
	return fmt.Errorf("%w", err)
}
