package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/57ajay/tktmstr/services/auth-service/config"
	"github.com/57ajay/tktmstr/services/auth-service/model"
	"github.com/57ajay/tktmstr/services/auth-service/repository"
	"github.com/57ajay/tktmstr/services/auth-service/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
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
	ErrSignAccessToken       = errors.New("Failed to sign AccessTokens")
	ErrSignRefreshToken      = errors.New("Failed to sign RefreshToken")
	ErrInvalidToken          = errors.New("Invalid or Expired token provided")
	ErrFailedToGetUser       = errors.New("Failed to get user details from DB")
	ErrUserInactive          = errors.New("User is Inactive")
	ErrInvalidCredentials    = errors.New("Invalid Credentials, Please make sure username/email or password is correct")
	ErrSignInFailed          = errors.New("Error Signing in user")
	ErrTokenBlacklist        = errors.New("Error blacklisting the token")
	ErrRefreshTokenScan      = errors.New("Error scanning refresh token")
	ErrRefreshTokenDelete    = errors.New("Error deleting refreshToken from redis")
)

type AuthService struct {
	UserRepository *repository.UserRepository
	config         *config.Config
}

func NewAuthService(psql_pool *pgxpool.Pool, redis_conn *redis.Client, conf *config.Config) *AuthService {
	return &AuthService{
		UserRepository: repository.NewUserRepository(psql_pool, redis_conn),
		config:         conf,
	}
}

type JWTClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	Email    string    `json:"email"`
	Username string    `json:"username"`
	Role     string    `json:"role"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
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

func (a *AuthService) SignIn(ctx context.Context, req *model.UserSignIn) (*TokenPair, *model.User, error) {
	usernameOrEmail := utils.IsUserNameOrEmail(&req.UsernameOrEmail)
	var user *model.User
	var err error
	if usernameOrEmail.Email {
		user, err = a.UserRepository.GetUserByField(ctx, repository.SearchFieldEmail, req.UsernameOrEmail)
	} else if usernameOrEmail.Username {
		user, err = a.UserRepository.GetUserByField(ctx, repository.SearchFieldUsername, req.UsernameOrEmail)
	}
	if err != nil {
		switch err {
		case repository.InvalidEmail:
			return nil, nil, ErrInvalidEmail
		case repository.InvalidField:
			return nil, nil, ErrInvalidField
		case repository.InvalidFieldOrValue:
			return nil, nil, ErrInvalidField
		default:
			return nil, nil, ErrFailedToGetUser
		}
	}

	if !user.IsActive {
		return nil, nil, ErrUserInactive
	}

	if !model.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, nil, ErrInvalidCredentials
	}

	tokens, err := a.GenerateTokenPair(user)
	if err != nil {
		return nil, nil, ErrSignInFailed
	}

	refreshTokenKey := fmt.Sprintf("REFRESH:%s:%s", user.ID, tokens.RefreshToken)
	if err := a.UserRepository.SetCache(ctx, refreshTokenKey, "1", 7*24*time.Hour); err != nil {
		if err == repository.ErrNotFound {
			log.Printf("Failed to set refreshTokenKey for user: %s in redis", user.ID)
		}
	}
	log.Printf("User Login Successfull")

	return tokens, user, nil
}

func (a *AuthService) SignOut(ctx context.Context, userId uuid.UUID, accessToken string) error {
	blackListKey := fmt.Sprintf("blacklist:%s", accessToken)
	if err := a.UserRepository.SetCache(ctx, blackListKey, "1", a.config.JWT.Expiry); err != nil {
		return ErrTokenBlacklist
	}

	pattern := fmt.Sprintf("REFRESH:%s:", userId)
	iter := a.UserRepository.Iterator(ctx, 0, pattern, 0)
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return ErrRefreshTokenScan
	}

	if len(keys) > 0 {
		if err := a.UserRepository.DeleteCache(ctx, keys...); err != nil {
			return ErrRefreshTokenDelete
		}
	}

	return nil
}

func (a *AuthService) GenerateTokenPair(user *model.User) (*TokenPair, error) {
	now := time.Now()
	expiresAt := now.Add(a.config.JWT.Expiry)

	accessClaims := JWTClaims{
		UserID:   user.ID,
		Email:    user.Email,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "tktmstr-ajay",
			Subject:   user.ID.String(),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(a.config.JWT.Secret))
	if err != nil {
		return nil, ErrSignAccessToken
	}

	refreshClaims := JWTClaims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "tktmstr-ajay",
			Subject:   user.ID.String(),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(a.config.JWT.Secret))
	if err != nil {
		return nil, ErrSignRefreshToken
	}

	return &TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresAt:    expiresAt,
	}, nil
}

func (a *AuthService) ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	blacklistKey := fmt.Sprintf("blacklist:%s", tokenString)
	exists, err := a.UserRepository.Exists(ctx, blacklistKey)
	if err != nil {
		if err == repository.ErrExistenceCheckFailure {
			return nil, ErrInvalidToken
		}
		return nil, fmt.Errorf("failed to check blacklist: %w", err)
	}
	if exists {
		return nil, ErrInvalidToken
	}
	return a.validateToken(tokenString)
}

func (a *AuthService) validateToken(tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, JWTClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(a.config.JWT.Secret), nil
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
