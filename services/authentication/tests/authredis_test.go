package tests

import (
	"fmt"
	"os"
	"testing"

	"github.com/Zadigo/authentication/backend"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestAuthRedis(t *testing.T) {
	godotenv.Load("../.env")

	client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	authRedis := backend.NewAuthTokensRedis(t.Context(), client, os.Getenv("TEST_JWT_TOKEN"))

	t.Run("should store tokens into Redis", func(t *testing.T) {
		err := authRedis.StoreTokens("someuser")
		assert.NoError(t, err, fmt.Sprintf("Error: %s", err))
	})
}
