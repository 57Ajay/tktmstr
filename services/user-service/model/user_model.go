package model

import (
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"time"
)

const (
	RoleUser         = "user"
	RoleEventManager = "editor"
	RoleAdmin        = "admin"
)

type User struct {
	ID                  uuid.UUID  `db:"id" json:"id"`
	Email               string     `db:"email" json:"email" validate:"required,email,max=255"`
	Username            string     `db:"username" json:"username" validate:"required,min=3,max=100"`
	PasswordHash        string     `db:"password_hash" json:"-"`
	FullName            *string    `db:"full_name" json:"full_name,omitempty"`
	AvatarURL           *string    `db:"avatar_url" json:"avatar_url,omitempty"`
	Role                string     `db:"role" json:"role"`
	IsActive            bool       `db:"is_active" json:"is_active"`
	IsVerified          bool       `db:"is_verified" json:"is_verified"`
	VerificationToken   *string    `db:"verification_token" json:"-"`
	ResetToken          *string    `db:"reset_token" json:"-"`
	ResetTokenExpiresAt *time.Time `db:"reset_token_expires_at" json:"-"`
	LastLoginAt         *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updated_at"`
}

type UserRegistration struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Username string `json:"username" validate:"required,min=3,max=100,alphanum"`
	Password string `json:"password" validate:"required,min=8,max=100"`
	FullName string `json:"full_name,omitempty" validate:"max=255"`
}

type UserResponse struct {
	ID         uuid.UUID `json:"id"`
	Email      string    `json:"email,omitempty"`
	Username   string    `json:"username"`
	FullName   string    `json:"full_name,omitempty"`
	AvatarURL  string    `json:"avatar_url,omitempty"`
	Role       string    `json:"role"`
	IsVerified bool      `json:"is_verified"`
}

type UserSignIn struct {
	UsernameOrEmail string `json:"username_or_email" validate:"required,max=255"`
	Password        string `json:"password" validate:"required"`
}

type UserSignOut struct {
	UserId      uuid.UUID `json:"userId" validate:"required"`
	AccessToken string    `json:"accessToken" validate:"required"`
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (u *User) CanWrite() bool {
	return u.Role == RoleEventManager || u.Role == RoleAdmin
}

func (u *User) CanModerate() bool {
	return u.Role == RoleAdmin
}

func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u *User) ToResponse() UserResponse {
	resp := UserResponse{
		ID:         u.ID,
		Username:   u.Username,
		Role:       u.Role,
		IsVerified: u.IsVerified,
		FullName:   deref(u.FullName),
		AvatarURL:  deref(u.AvatarURL),
		Email:      u.Email,
	}
	return resp
}

func deref(p *string) string {
	if p != nil {
		return *p
	}
	return ""
}
