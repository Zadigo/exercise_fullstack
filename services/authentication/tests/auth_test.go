package tests

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Zadigo/authentication/models"
	"github.com/stretchr/testify/assert"
)

func TestSignup(t *testing.T) {
	recorder := CreateSignupRecorder(t)

	t.Run("should signup", func(t *testing.T) {
		// assert.Equal(t, 201, recorder.Result().StatusCode, recorder.Body.String())
		fmt.Print("Signup", recorder.Body.String())
	})
}

func TestNewAuth(t *testing.T) {
	recorder := CreateLoginRecorder(t)

	t.Run("should login", func(t *testing.T) {
		responseData := &models.AuthTokenResponse{}
		err := json.NewDecoder(recorder.Body).Decode(responseData)
		assert.NoError(t, err)

		assert.Equal(t, 200, recorder.Result().StatusCode, recorder.Body.String())
	})
}
