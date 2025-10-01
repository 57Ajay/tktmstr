package repository

import (
	"context"
	"fmt"

	model "github.com/57ajay/tktmstr/services/auth-service/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type UserRepository struct {
	*pgxpool.Pool
	*redis.Client
}

func NewUserRepository(db *pgxpool.Pool, redis *redis.Client) *UserRepository {
	return &UserRepository{
		db, redis,
	}
}

func (r *UserRepository) Create(ctx context.Context, u *model.User) error {

	query := `
		INSERT INTO users (
			email, username, password_hash,
			full_name, bio, avatar_url, role,
			is_active, is_verified, verification_token,
			reset_token, reset_token_expires_at,
			last_login_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11,
			$12, $13,
			$14, $15, $16
		)
		RETURNING id, created_at, updated_at
	`

	row := r.QueryRow(ctx, query,
		u.Email, u.Username, u.PasswordHash,
		u.FullName, u.Bio, u.AvatarURL, u.Role,
		u.IsActive, u.IsVerified, u.VerificationToken,
		u.ResetToken, u.ResetTokenExpiresAt,
		u.LastLoginAt, u.CreatedAt, u.UpdatedAt,
	)

	if err := row.Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			return fmt.Errorf("postgres error: %s (detail: %s)", pgErr.Message, pgErr.Detail)
		}
		return fmt.Errorf("failed to insert user: %w", err)
	}

	fmt.Printf("User Created with Id: %s", u.ID)
	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT
			id, email, username, password_hash,
			full_name, bio, avatar_url, role,
			is_active, is_verified, verification_token,
			reset_token, reset_token_expires_at,
			last_login_at, created_at, updated_at
		FROM users
		WHERE email = $1
		LIMIT 1
	`

	u := &model.User{}
	err := r.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash,
		&u.FullName, &u.Bio, &u.AvatarURL, &u.Role,
		&u.IsActive, &u.IsVerified, &u.VerificationToken,
		&u.ResetToken, &u.ResetTokenExpiresAt,
		&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if err.Error() == pgx.ErrNoRows.Error() {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to fetch user by email: %w", err)
	}

	return u, nil
}

func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}

	return exists, nil
}
