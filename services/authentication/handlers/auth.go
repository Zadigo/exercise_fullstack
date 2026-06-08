package handlers

import (
	"context"
	"encoding/json"
	"net/http"
)

type AuthenticationHandler struct {
	ctx context.Context
}

func (h *AuthenticationHandler) Login(w http.ResponseWriter, r *http.Request) {
	credentials := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{}

	err := json.NewDecoder(r.Body).Decode(&credentials)

	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusBadRequest)
		return
	}

	
	request := http.Request{Method: http.MethodPost, URL: }
}

func (h *AuthenticationHandler) Verify(w http.ResponseWriter, r *http.Request) {

}

func NewAuthenticationHandler(ctx context.Context) *AuthenticationHandler {
	return &AuthenticationHandler{ctx: ctx}
}
