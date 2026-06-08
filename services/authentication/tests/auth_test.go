package tests

import (
	"encoding/json"
	"testing"

	"github.com/Zadigo/authentication/models"
	"github.com/stretchr/testify/assert"
)

func TestSignup(t *testing.T) {
	recorder := CreateSignupRcorder(t)

	t.Run("should signup", func(t *testing.T) {
		assert.Equal(t, 201, recorder.Result().StatusCode)
	})
}

func TestNewAuth(t *testing.T) {
	recorder := CreateLoginRcorder(t)

	t.Run("should login", func(t *testing.T) {
		responseData := &models.AuthTokenResponse{}
		err := json.NewDecoder(recorder.Body).Decode(responseData)
		assert.NoError(t, err)

		assert.Equal(t, 200, recorder.Result().StatusCode)
	})
}
