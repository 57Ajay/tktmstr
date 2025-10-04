package handler

import (
	"fmt"
	"net/http"

	"github.com/57ajay/tktmstr/services/auth-service/model"
	"github.com/57ajay/tktmstr/services/auth-service/service"
	"github.com/57ajay/tktmstr/services/auth-service/utils"
	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	AuthService *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: service,
	}
}

func (h *AuthHandler) Routes() chi.Router {

	r := chi.NewRouter()
	r.Post("/register", h.RegisterUser)
	r.Post("/GetUserByField", h.GetUserByField)

	return r
}

func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	// fmt.Println("Request Reached Here: RegisterUser")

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

	user, err := h.AuthService.RegisterUser(r.Context(), &req)
	if err != nil {
		switch err {
		case service.ErrEmailUsernameCheck:
			utils.RespondError(w, http.StatusNotFound, "Failed to check username or email")
		case service.ErrEmailOrUsernameExists:
			utils.RespondError(w, http.StatusConflict, "Username/Email already exists")
		case service.ErrPasswordHash:
			utils.RespondError(w, http.StatusNotFound, "Failed to hash password")
		case service.ErrUserRegistration:
			utils.RespondError(w, http.StatusNotFound, "Failed to register User")
		default:
			fmt.Printf("Registration failed: %s", err.Error())
			utils.RespondError(w, http.StatusInternalServerError, "Registration failed")
		}
		return
	}

	utils.RespondJSON(w, 201, user)
}

type GetUserField struct {
	Field string `json:"field"`
	Value string `json:"value"`
}

func (h *AuthHandler) GetUserByField(w http.ResponseWriter, r *http.Request) {
	// fmt.Println("Request Reached Here: GetUserFromEmail")
	var req GetUserField
	if err := utils.ParseJSON(r, &req); err != nil {
		details := utils.ValidationErrors(err)
		if len(details) > 0 {
			utils.RespondErrorWithDetails(w, http.StatusBadRequest, "Validation failed", details)
		} else {
			utils.RespondError(w, http.StatusBadRequest, "Invalid request body")
		}
		return
	}

	// fmt.Println("request -> ", req)

	user, err := h.AuthService.GetUserByField(r.Context(), req.Field, req.Value)
	if err != nil {
		switch err {
		case service.ErrValueEmpty:
			utils.RespondError(w, http.StatusBadRequest, "Value can not empty")
		case service.ErrUserFail:
			utils.RespondError(w, http.StatusNotFound, "Failed to get User")
		case service.ErrInvalidField:
			utils.RespondError(w, http.StatusNotFound, "Invalid field provided only id, username and email are accepted")
		case service.ErrInvalidUuid:
			utils.RespondError(w, http.StatusNotFound, "Invalid id provided, it must be a valid Id of type UUID")
		case service.ErrInvalidEmail:
			utils.RespondError(w, http.StatusNotFound, "Invalid Email provided, make sure it is valid mail")
		default:
			utils.RespondError(w, http.StatusNotFound, "Something went wrong, try again")
		}
		return
	}

	utils.RespondJSON(w, http.StatusOK, user)
}
