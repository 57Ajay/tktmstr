package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/57ajay/tktmstr/services/auth-service/model"
	"github.com/57ajay/tktmstr/services/auth-service/utils"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	InvalidField        = errors.New("Invalid field provided only id, username and email are accepted")
	InvalidUUID         = errors.New("Invalid id, It must be a valid UUID")
	InvalidEmail        = errors.New("Invalid email")
	InvalidFieldOrValue = errors.New("No rows")
)

type UserRepository struct {
	*DBRepository
}

func NewUserRepository(psql_pool *pgxpool.Pool, redis_conn *redis.Client) *UserRepository {
	return &UserRepository{
		DBRepository: NewDBRepository(psql_pool, redis_conn),
	}
}

func (ur *UserRepository) RegisterUser(ctx context.Context, u *model.User) error {
	// fmt.Println("Request Reached Here IN repository: RegisterUser")

	query := `INSERT INTO users(
			email, username, password_hash,
			full_name, avatar_url, role,
			is_active, is_verified, verification_token,
			reset_token, reset_token_expires_at,
			last_login_at
	) VALUES (
		$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11,
			$12
	)
	RETURNING id, created_at, updated_at
	`

	_username := strings.ToLower(strings.TrimSpace(u.Username))

	row := ur.PsqlDBPool.QueryRow(ctx, query,
		u.Email, _username, u.PasswordHash,
		u.FullName, u.AvatarURL, u.Role,
		u.IsActive, u.IsVerified, u.VerificationToken,
		u.ResetToken, u.ResetTokenExpiresAt,
		u.LastLoginAt,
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

type SearchField string

const (
	SearchFieldEmail    SearchField = "email"
	SearchFieldUsername SearchField = "username"
	SearchFieldID       SearchField = "id"
)

func (ur *UserRepository) GetUserByField(ctx context.Context, field SearchField, value string) (*model.User, error) {
	// log.Printf("\nfield: %s, value: %s\n", field, value)

	cleanValue := strings.TrimSpace(value)
	if cleanValue == "" {
		return nil, nil
	}
	// log.Printf("\nfield: %s, value: %s\n", field, cleanValue)

	var fieldName string
	switch field {
	case SearchFieldEmail:
		if utils.IsValidEmail(cleanValue) {
			fieldName = "email"
		} else {
			return nil, InvalidEmail
		}
	case SearchFieldUsername:
		fieldName = "username"
	case SearchFieldID:
		if utils.IsUUID(cleanValue) {
			fieldName = "id"
		} else {
			return nil, InvalidUUID
		}
	default:
		return nil, InvalidField
	}

	query := fmt.Sprintf(`
        SELECT
            id, email, username, password_hash,
            full_name, avatar_url, role,
            is_active, is_verified, verification_token,
            reset_token, reset_token_expires_at,
            last_login_at
        FROM users
        WHERE %s = $1
        LIMIT 1
    `, fieldName)

	u := &model.User{}
	err := ur.PsqlDBPool.QueryRow(ctx, query, cleanValue).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash,
		&u.FullName, &u.AvatarURL, &u.Role,
		&u.IsActive, &u.IsVerified, &u.VerificationToken,
		&u.ResetToken, &u.ResetTokenExpiresAt,
		&u.LastLoginAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, InvalidFieldOrValue
		}
		return nil, fmt.Errorf("failed to fetch user by %s: %w", fieldName, err)
	}

	return u, nil
}

func (ur *UserRepository) EmailOrUsernameExists(ctx context.Context, email, username string) (bool, error) {

	cleanEmail := strings.TrimSpace(email)
	cleanUsername := strings.TrimSpace(username)

	var conditions []string
	var args []any

	paramCounter := 1

	if cleanEmail != "" {
		conditions = append(conditions, fmt.Sprintf("email = $%d", paramCounter))
		args = append(args, cleanEmail)
		paramCounter++
	}

	if cleanUsername != "" {
		conditions = append(conditions, fmt.Sprintf("username = $%d", paramCounter))
		args = append(args, cleanUsername)
		paramCounter++
	}

	if len(conditions) == 0 {
		return false, fmt.Errorf("both email and username are empty or only contain spaces")
	}

	whereClause := strings.Join(conditions, " OR ")

	query := fmt.Sprintf(`
        SELECT EXISTS(
            SELECT 1
            FROM users
            WHERE %s
        )`, whereClause)

	var exists bool

	err := ur.PsqlDBPool.QueryRow(ctx, query, args...).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}

	return exists, nil

}
