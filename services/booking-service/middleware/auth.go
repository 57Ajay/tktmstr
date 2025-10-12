package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/57ajay/tktmstr/services/booking-service/config"
	"github.com/57ajay/tktmstr/services/booking-service/repository"
	"github.com/57ajay/tktmstr/services/booking-service/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	ErrInvalidToken  = errors.New("Invalid Token provided")
	ErrTokenNotFound = errors.New("Token not found in Request")
)

type ContextKey string

const (
	UserIDKey   ContextKey = "userID"
	UserRoleKey ContextKey = "userRole"
	TokenKey    ContextKey = "token"
)

type AuthMiddleware struct {
	DBRepo *repository.DBRepository
	cfg    *config.Config
}

func NewAuthMiddleware(psql_pool *pgxpool.Pool, redis_conn *redis.Client, cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{
		DBRepo: repository.NewDBRepository(psql_pool, redis_conn),
		cfg:    cfg,
	}
}

type JWTClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	Email    string    `json:"email"`
	Username string    `json:"username"`
	Role     string    `json:"role"`
	jwt.RegisteredClaims
}

func (m *AuthMiddleware) RequireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			claims, token, err := m.GetAndValidateToken(r)

			if err != nil {
				switch err {
				case ErrTokenNotFound:
					utils.RespondError(w, http.StatusUnauthorized, "Missing authorization token")
				case ErrInvalidToken:
					utils.RespondError(w, http.StatusUnauthorized, "Invalid or expired token")
				default:
					utils.RespondError(w, http.StatusUnauthorized, "Failed to extract or validate token")
				}
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, TokenKey, token)

			next.ServeHTTP(w, r.WithContext(ctx))

		},
	)
}

func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, token, err := m.GetAndValidateToken(r)
		if token != "" && err != nil {
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, TokenKey, token)
			r = r.WithContext(ctx)
		}

		next.ServeHTTP(w, r)
	})
}

func (m *AuthMiddleware) RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, token, err := m.GetAndValidateToken(r)
			if err != nil {
				switch err {
				case ErrTokenNotFound:
					utils.RespondError(w, http.StatusUnauthorized, "Missing authorization token")
				case ErrInvalidToken:
					utils.RespondError(w, http.StatusUnauthorized, "Invalid/Expired Token string")
				default:
					utils.RespondError(w, http.StatusUnauthorized, "Failed to verify token")
				}
			}

			hasRole := slices.Contains(roles, claims.Role)

			if !hasRole {
				utils.RespondError(w, http.StatusForbidden, "Insufficient permissions")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, TokenKey, token)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func (m *AuthMiddleware) extractToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}

	return parts[1]
}

func (m *AuthMiddleware) ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	blacklistKey := fmt.Sprintf("blacklist:%s", tokenString)
	exists, err := m.DBRepo.Exists(ctx, blacklistKey)
	if err != nil {
		if err == repository.ErrExistenceCheckFailure {
			return nil, ErrInvalidToken
		}
		return nil, fmt.Errorf("failed to check blacklist: %w", err)
	}
	if exists {
		return nil, ErrInvalidToken
	}
	return m.validateToken(tokenString)
}

func (m *AuthMiddleware) validateToken(tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, JWTClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(m.cfg.JWT.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)

	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

type Tokenstr string

func (m *AuthMiddleware) GetAndValidateToken(r *http.Request) (*JWTClaims, Tokenstr, error) {
	token := m.extractToken(r)
	if token == "" {
		return nil, "", ErrTokenNotFound
	}

	claims, err := m.ValidateToken(r.Context(), token)
	if err != nil {
		return nil, "", ErrInvalidToken
	}
	return claims, Tokenstr(token), nil
}
