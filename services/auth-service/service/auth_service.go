package service

import (
	"context"
	"errors"
	"log"

	"github.com/57ajay/tktmstr/services/auth-service/config"
	"github.com/57ajay/tktmstr/services/auth-service/model"
	"github.com/57ajay/tktmstr/services/auth-service/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrEmailOrUsernameExists = errors.New("username or email already exists")
	ErrUserRegistration      = errors.New("Failed to register User")
	ErrPasswordHash          = errors.New("Failed to hash the Password")
	ErrEmailUsernameCheck    = errors.New("Failed to check Email or Username")
	ErrValueEmpty            = errors.New("value can not be empty")
	ErrUserFail              = errors.New("Failed to get User")
	ErrInvalidField          = errors.New("Invalid field provided only id, username and email are accepted")
	ErrInvalidUuid           = errors.New("Invalid id, It must be a valid UUID")
	ErrInvalidEmail          = errors.New("Invalid Email Format, It must be a valid Email")
)

type AuthService struct {
	UserRepository *repository.UserRepository
	config         *config.Config
}

func NewAuthService(psql_pool *pgxpool.Pool, conf *config.Config) *AuthService {
	return &AuthService{
		UserRepository: repository.NewUserRepository(psql_pool),
		config:         conf,
	}
}

func (a *AuthService) RegisterUser(ctx context.Context, req *model.UserRegistration) (*model.User, error) {
	// fmt.Println("Request Reached Here IN service: RegisterUser")

	if exists, err := a.UserRepository.EmailOrUsernameExists(ctx, req.Email, req.Username); err != nil {
		log.Printf("Error: %s\n", err.Error())
		return nil, ErrEmailUsernameCheck
	} else if exists {
		return nil, ErrEmailOrUsernameExists
	}

	hashedPassword, err := model.HashPassword(req.Password)
	if err != nil {
		log.Printf("Error: %s\n", err.Error())
		return nil, ErrPasswordHash
	}

	user := &model.User{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: hashedPassword,
		IsActive:     true,
		IsVerified:   false,
		FullName:     &req.FullName,
		Role:         model.RoleUser,
	}

	if err := a.UserRepository.RegisterUser(ctx, user); err != nil {
		log.Printf("Error: %s\n", err.Error())
		return nil, ErrUserRegistration
	}

	return user, nil

}

func (a *AuthService) GetUserByField(ctx context.Context, field, value string) (*model.User, error) {
	// fmt.Println("Request Reached Here IN service: GetUserByField")
	if len(value) == 0 {
		return nil, ErrValueEmpty
	}

	user, err := a.UserRepository.GetUserByField(ctx, repository.SearchField(field), value)

	if err != nil {
		log.Printf("Error: %s\n", err.Error())
		switch err {
		case repository.InvalidField:
			return nil, ErrInvalidField
		case repository.InvalidUUID:
			return nil, ErrInvalidUuid
		case repository.InvalidEmail:
			return nil, ErrInvalidEmail
		default:
			return nil, ErrUserFail
		}
	}

	if user == nil {
		return nil, nil
	}

	return user, nil
}

// func (a *AuthService) SignIn(context.Context, )
