package handler

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"log-monitoring/internal/app"
)

type AuthHandler struct {
	authUseCase app.AuthUseCase
	templates   *template.Template
}

func NewAuthHandler(authUseCase app.AuthUseCase) *AuthHandler {
	// Parse templates once
	tpl, err := template.ParseFiles("web/templates/login.html", "web/templates/base.html")
	if err != nil {
		log.Fatalf("failed to parse templates: %v", err)
	}

	return &AuthHandler{
		authUseCase: authUseCase,
		templates:   tpl,
	}
}

func (h *AuthHandler) ShowLoginPage(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "base.html", nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Printf("Error executing template: %v", err)
	}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	token, err := h.authUseCase.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LoginResponse{Token: token})
}

