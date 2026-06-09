package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

type AuthenticationClaims struct {
	// Iat  string `json:"iat"`
	// Jiti string `json:"jiti"`
	Exp    uint   `json:"exp"`
	UserId string `json:"user_id"`
}

func (a *AuthenticationClaims) GetAudience() (jwt.ClaimStrings, error) {
	return nil, nil
}

func (a *AuthenticationClaims) GetExpirationTime() (*jwt.NumericDate, error) {
	return nil, nil
}

func (a *AuthenticationClaims) GetIssuedAt() (*jwt.NumericDate, error) {
	return nil, nil
}

func (a *AuthenticationClaims) GetNotBefore() (*jwt.NumericDate, error) {
	return nil, nil
}

func (a *AuthenticationClaims) GetIssuer() (string, error) {
	return "", nil
}

func (a *AuthenticationClaims) GetSubject() (string, error) {
	return "", nil
}

type AuthTokensRedis struct {
	ctx         context.Context
	redisClient *redis.Client
	Access      string
	Refresh     string
}

func (a *AuthTokensRedis) decodeAccessToken() (*jwt.Token, error) {
	claims := &AuthenticationClaims{}
	token, err := jwt.ParseWithClaims(a.Access, claims, func(t *jwt.Token) (any, error) {
		return []byte(os.Getenv("DJANGO_SECRET_KEY")), nil
	})

	if err != nil {
		return nil, fmt.Errorf("Failed to parsed acces token %w", err)
	}
	return token, nil
}

func (a *AuthTokensRedis) StoreTokens(username string) error {
	token, err := a.decodeAccessToken()
	if err != nil {
		return err
	}

	byteTokens, err := json.Marshal(token)
	if err != nil {
		return err
	}

	err = a.redisClient.HSet(a.ctx, fmt.Sprintf("authentication:%s", username), "access", a.Access, "refresh", a.Refresh, "tokens", byteTokens).Err()
	if err != nil {
		return err
	}

	return nil
}

func (a *AuthTokensRedis) RemoveTokens(username string) error {
	err := a.redisClient.Del(a.ctx, fmt.Sprintf("authentication:%s", username))
	if err != nil {
		return fmt.Errorf("Failed to delete tokens")
	}
	return nil
}

func NewAuthTokensRedis(ctx context.Context, client *redis.Client, access string) *AuthTokensRedis {
	return &AuthTokensRedis{
		ctx:         ctx,
		redisClient: client,
		Access:      access,
	}
}
