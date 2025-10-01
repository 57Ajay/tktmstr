package handlers

import (
	"fmt"
	"net/http"

	model "github.com/57ajay/tktmstr/services/auth-service/models"
	"github.com/57ajay/tktmstr/services/auth-service/service"
	"github.com/57ajay/tktmstr/services/auth-service/utils"
	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authServ *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authServ,
	}
}

func (h *AuthHandler) Routes() chi.Router {

	r := chi.NewRouter()
	r.Post("/register", h.Register)
	r.Post("/getByEmail", h.GetByEmail)

	return r

}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {

	var req model.UserRegistration

	if err := utils.ParseJSON(r, &req); err != nil {
		details := utils.ValidationErrors(err)
		if len(details) > 0 {
			utils.RespondErrorWithDetails(w, http.StatusBadRequest, "Validation failed", details)
		} else {
			utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		}
		return
	}

	user, err := h.authService.Register(r.Context(), &req)

	if err != nil {
		switch err {
		case service.ErrEmailExists:
			utils.RespondError(w, http.StatusConflict, "Email already exists")
		case service.ErrUsernameExists:
			utils.RespondError(w, http.StatusConflict, "Username already exists")
		default:
			fmt.Printf("Registration failed: %s", err.Error())
			utils.RespondError(w, http.StatusInternalServerError, "Registration failed")
		}
		return
	}

	response := utils.Response{
		Success: true,
		Data:    user,
		Error:   nil,
	}

	utils.RespondJSON(w, 201, response)
	return

}

type Mail struct {
	Email string `json:"email,omitempty"`
}

func (h *AuthHandler) GetByEmail(w http.ResponseWriter, r *http.Request) {

	var req Mail
	if err := utils.ParseJSON(r, &req); err != nil {
		details := utils.ValidationErrors(err)
		if len(details) > 0 {
			utils.RespondErrorWithDetails(w, http.StatusBadRequest, "Validation failed", details)
		} else {
			utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		}
		return
	}

	user, err := h.authService.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		fmt.Printf("Error getting user: %s", err.Error())
	}

	response := utils.Response{
		Success: true,
		Data:    user,
		Error:   nil,
	}

	utils.RespondJSON(w, 200, response)
	return

}
