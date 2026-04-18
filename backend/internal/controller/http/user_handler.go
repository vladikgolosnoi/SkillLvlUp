package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"skilllvlup/internal/entity"
	"skilllvlup/internal/usecase"
)

type UserHandler struct {
	useCase *usecase.UserUseCase
}

func NewUserHandler(u *usecase.UserUseCase) *UserHandler {
	return &UserHandler{useCase: u}
}

type registerRequest struct {
	Email          string   `json:"email"`
	Password       string   `json:"password"`
	Name           string   `json:"name"`
	AvatarURL      string   `json:"avatar_url"`
	Preferences    []string `json:"preferences"`
	SecretQuestion string   `json:"secret_question"`
	SecretAnswer   string   `json:"secret_answer"`
}

type updateRequest struct {
	Name        *string  `json:"name"`
	AvatarURL   *string  `json:"avatar_url"`
	Preferences []string `json:"preferences"`
}

type deleteRequest struct {
	SecretAnswer string `json:"secret_answer"`
}

type resetPasswordRequest struct {
	Email        string `json:"email"`
	SecretAnswer string `json:"secret_answer"`
	NewPassword  string `json:"new_password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func sendError(w http.ResponseWriter, message string, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: message})
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.SecretQuestion == "" || req.SecretAnswer == "" {
		sendError(w, "secret_question and secret_answer are required", http.StatusBadRequest)
		return
	}

	id, err := h.useCase.Register(r.Context(), req.Email, req.Password, req.Name, req.AvatarURL, req.Preferences, req.SecretQuestion, req.SecretAnswer)
	if err != nil {
		if errors.Is(err, entity.ErrUserAlreadyExists) {
			sendError(w, err.Error(), http.StatusConflict)
			return
		}
		sendError(w, "failed to register user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	token, err := h.useCase.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidCredentials) {
			sendError(w, err.Error(), http.StatusUnauthorized)
			return
		}
		sendError(w, "failed to login", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		sendError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.useCase.GetProfile(r.Context(), userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			sendError(w, err.Error(), http.StatusNotFound)
			return
		}
		sendError(w, "failed to get profile", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		sendError(w, "id query parameter is required", http.StatusBadRequest)
		return
	}

	var userID int64
	fmt.Sscanf(idStr, "%d", &userID)
	if userID == 0 {
		sendError(w, "invalid id", http.StatusBadRequest)
		return
	}

	user, err := h.useCase.GetProfile(r.Context(), userID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			sendError(w, "user not found", http.StatusNotFound)
			return
		}
		sendError(w, "failed to get user", http.StatusInternalServerError)
		return
	}

	// Безопасно очищаем приватные данные перед отдачей
	user.SecretAnswer = ""
	user.SecretQuestion = ""
	user.Password = ""

	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		sendError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.useCase.UpdateProfile(r.Context(), userID, req.Name, req.AvatarURL, req.Preferences)
	if err != nil {
		sendError(w, "failed to update profile", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserIDFromContext(r.Context())
	if !ok {
		sendError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req deleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body (secret_answer required)", http.StatusBadRequest)
		return
	}

	err := h.useCase.DeleteProfile(r.Context(), userID, req.SecretAnswer)
	if err != nil {
		sendError(w, err.Error(), http.StatusForbidden)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) GetSecretQuestion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	email := r.URL.Query().Get("email")
	if email == "" {
		sendError(w, "email query param required", http.StatusBadRequest)
		return
	}

	question, err := h.useCase.GetSecretQuestion(r.Context(), email)
	if err != nil {
		sendError(w, "user not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"secret_question": question})
}

func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.useCase.ResetPassword(r.Context(), req.Email, req.SecretAnswer, req.NewPassword)
	if err != nil {
		sendError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "password reset successfully"})
}
