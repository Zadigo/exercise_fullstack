package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Zadigo/authentication/handlers"
)

func CreateLoginRcorder(t *testing.T) *httptest.ResponseRecorder {
	authHandler := handlers.AuthenticationHandler{}

	http.HandleFunc("/auth/v1/login", authHandler.Login)

	recorder := httptest.NewRecorder()

	credentials, _ := json.Marshal(map[string]string{
		"username": "test-user",
		"password": "testpassword",
	})

	buffer := bytes.NewBuffer(credentials)

	request, _ := http.NewRequest("POST", "/auth/v1/login", buffer)
	http.DefaultServeMux.ServeHTTP(recorder, request)

	return recorder
}

func CreateSignupRcorder(t *testing.T) *httptest.ResponseRecorder {
	authHandler := handlers.AuthenticationHandler{}

	http.HandleFunc("v1/auth/signup/", authHandler.Signup)

	recorder := httptest.NewRecorder()

	credentials, _ := json.Marshal(handlers.SignupRequest{
		Username:             "new-test-user",
		Password:             "newtestpassword",
		PasswordConfirmation: "newtestpassword",
	})

	buffer := bytes.NewBuffer(credentials)
	request, _ := http.NewRequest("POST", "v1/auth/signup/", buffer)
	
	http.DefaultServeMux.ServeHTTP(recorder, request)
	return recorder
}
