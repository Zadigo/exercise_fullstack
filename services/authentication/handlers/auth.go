package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"

	"github.com/Zadigo/authentication/models"
)

type AuthenticationHandler struct {
	ctx context.Context
}

type AuthTokenResponse struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
	Detail  string `json:"detail,omitempty"`
}

type SignupRequest struct {
	Username             string `json:"username"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (h *AuthenticationHandler) Login(w http.ResponseWriter, r *http.Request) {
	credentials := &models.Credentials{}
	err := json.NewDecoder(r.Body).Decode(&credentials)

	if err != nil {
		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Invalid credentials",
			Message: "Bad Request",
		}, http.StatusBadRequest)

		return
	}

	backend, err := url.Parse("http://127.0.0.1:8000/v1/auth/token/")
	if err != nil {
		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to parse backend URL",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)

		return
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/json")
	headers.Set("Accept", "application/json")

	buffer, err := json.Marshal(credentials)
	if err != nil {
		log.Printf("Failed to marshal credentials: %v", err)

		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to marshal credentials",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)

		return
	}

	request, err := http.NewRequest("POST", backend.String(), bytes.NewBuffer(buffer))

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	if err != nil {
		log.Printf("Failed to create authentication request: %v", err)

		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to create authentication request",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)

		return
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		log.Printf("Failed to send request: %v", err)

		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to authenticate",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)

		return
	}

	defer response.Body.Close()

	responseData := &models.AuthTokenResponse{}
	err = json.NewDecoder(response.Body).Decode(responseData)
	if err != nil {
		log.Printf("Failed to decode authentication response: %v", err)

		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to decode authentication response",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)

		return
	}

	if response.StatusCode != http.StatusOK {
		log.Printf("Authentication failed: %s", responseData.Detail)
		message := DefaultErrorResponse{Detail: "Authentication failed", Message: "Unauthorized"}
		JsonResponse(w, message, http.StatusUnauthorized)

		return
	}

	JsonResponse(w, responseData, http.StatusOK)
}

func (h *AuthenticationHandler) Verify(w http.ResponseWriter, r *http.Request) {

}

func (h *AuthenticationHandler) Signup(w http.ResponseWriter, r *http.Request) {
	credentials := &SignupRequest{}
	err := json.NewDecoder(r.Body).Decode(&credentials)
	if err != nil {
		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Invalid signup data",
			Message: "Bad Request",
		}, http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(credentials)
	if err != nil {
		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to marshal signup data",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)
		return
	}

	err = SendRequest("http://127.0.0.1:8000/accounts/v1/signup/", http.MethodPost, bytes.NewBuffer(data), &models.AuthTokenResponse{})
	if err != nil {
		JsonResponse(w, DefaultErrorResponse{
			Detail:  "Failed to send signup request",
			Message: "Internal Server Error",
		}, http.StatusInternalServerError)
		return
	}

	// response, err := http.Post("http://127.0.0.1:8000/accounts/v1/signup/", "application/json", bytes.NewBuffer(data))
	// if err != nil {
	// 	JsonResponse(w, DefaultErrorResponse{
	// 		Detail:  "Failed to send signup request",
	// 		Message: "Internal Server Error",
	// 	}, http.StatusInternalServerError)
	// 	return
	// }

	// responseData := &models.AuthTokenResponse{}
	// err = json.NewDecoder(response.Body).Decode(responseData)
	// if err != nil {
	// 	JsonResponse(w, DefaultErrorResponse{
	// 		Detail:  "Failed to decode signup response",
	// 		Message: "Internal Server Error",
	// 	}, http.StatusInternalServerError)
	// 	return
	// }

	// if response.StatusCode != http.StatusCreated {
	// 	JsonResponse(w, DefaultErrorResponse{
	// 		Detail:  responseData.Detail,
	// 		Message: "Bad Request",
	// 	}, http.StatusBadRequest)
	// 	return
	// }

	// defer response.Body.Close()
	// if response.StatusCode != http.StatusCreated {
	// 	JsonResponse(w, DefaultErrorResponse{
	// 		Detail:  "Signup failed",
	// 		Message: "Bad Request",
	// 	}, http.StatusBadRequest)
	// 	return
	// }

	JsonResponse(w, map[string]string{"message": "Signup successful"}, http.StatusCreated)
}

func NewAuthenticationHandler(ctx context.Context) *AuthenticationHandler {
	return &AuthenticationHandler{ctx: ctx}
}
