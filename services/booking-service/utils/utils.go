package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Response struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

func RespondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := Response{
		Success: status >= 200 && status < 300,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Failed to encode error response: \n%s\n", err.Error())
	}
}

func ParseJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return err
	}

	validate := validator.New()
	if err := validate.Struct(v); err != nil {
		return err
	}

	return nil
}

func ValidationErrors(err error) map[string]string {
	errors := make(map[string]string)

	if validationErr, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErr {
			field := e.Field()
			switch e.Tag() {
			case "required":
				errors[field] = field + " is required"
			case "email":
				errors[field] = field + " must be a valid email"
			case "min":
				errors[field] = field + " is too short"
			case "max":
				errors[field] = field + " is too long"
			case "url":
				errors[field] = field + " must be a valid URL"
			default:
				errors[field] = field + " is invalid"
			}
		}
	}

	return errors
}

func RespondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    http.StatusText(status),
			Message: message,
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Failed to encode error response: %s", err.Error())
	}
}

func RespondErrorWithDetails(w http.ResponseWriter, status int, message string, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    http.StatusText(status),
			Message: message,
			Details: details,
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Failed to encode error response: %s", err.Error())
	}
}

func IsUUID(u string) bool {
	_, err := uuid.Parse(u)
	return err == nil
}

func IsValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

type usernameOrEmail struct {
	Email    bool
	Username bool
}

func IsUserNameOrEmail(value *string) *usernameOrEmail {
	if IsValidEmail(*value) {
		return &usernameOrEmail{
			Email:    true,
			Username: false,
		}
	}
	return &usernameOrEmail{
		Email:    false,
		Username: true,
	}
}
