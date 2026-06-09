package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Zadigo/authentication/handlers"
)

func CreatePostRecorder(t *testing.T, handler http.HandlerFunc, url string, payload any) *httptest.ResponseRecorder {
	handlerFunc := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
	})

	recorder := httptest.NewRecorder()

	data, _ := json.Marshal(payload)
	buffer := bytes.NewBuffer(data)

	request, _ := http.NewRequest("POST", url, buffer)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Accept", "application/json")
	handlerFunc.ServeHTTP(recorder, request)

	return recorder
}

func CreateLoginRecorder(t *testing.T) *httptest.ResponseRecorder {
	authHandler := handlers.NewAuthenticationHandler(t.Context())

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHandler.Login(w, r)
	})

	recorder := httptest.NewRecorder()

	credentials, _ := json.Marshal(map[string]string{
		"username": "Zadigo",
		"password": "touparet",
	})

	buffer := bytes.NewBuffer(credentials)

	request, _ := http.NewRequest("POST", "/auth/v1/login", buffer)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Accept", "application/json")
	handler.ServeHTTP(recorder, request)

	return recorder
}

func CreateSignupRecorder(t *testing.T) *httptest.ResponseRecorder {
	authHandler := handlers.NewAuthenticationHandler(t.Context())
	return CreatePostRecorder(t, authHandler.Signup, "/auth/v1/signup", handlers.SignupRequest{
		Username:        "new-test-user",
		Email:           "new-test-user@example.com",
		Password:        "newtestpassword",
		PasswordConfirm: "newtestpassword",
	})
}
