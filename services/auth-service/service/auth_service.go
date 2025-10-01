package service

import (
	"context"
	"fmt"

	"errors"

	"github.com/57ajay/tktmstr/services/auth-service/database"
	"github.com/57ajay/tktmstr/services/auth-service/models"
	"github.com/57ajay/tktmstr/services/auth-service/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	ErrInvalidCredentials = errors.New("invalid email/username or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserNotActive      = errors.New("user account is not active")
	ErrEmailExists        = errors.New("email already exists")
	ErrUsernameExists     = errors.New("username already exists")
	ErrInvalidToken       = errors.New("invalid or expired token")
)

type AuthService struct {
	UserRepo *repository.UserRepository
	config   *database.Config
}

func NewAuthService(psql *pgxpool.Pool, redis *redis.Client, conf *database.Config) *AuthService {
	return &AuthService{
		UserRepo: repository.NewUserRepository(psql, redis),
		config:   conf,
	}
}

func (s *AuthService) Register(ctx context.Context, req *model.UserRegistration) (*model.User, error) {

	if exists, err := s.UserRepo.EmailExists(ctx, req.Email); err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	} else if exists {
		return nil, ErrEmailExists
	}

	hashedPassword, err := model.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &model.User{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Role:         model.RoleReader,
		IsActive:     true,
		IsVerified:   false,
		FullName:     &req.FullName,
	}

	if err := s.UserRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil

}

func (s *AuthService) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	user, err := s.UserRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if user == nil {
		return nil, nil
	}

	return user, nil
}
