package auth

import "time"

// TokenStore defines the interface for storing and retrieving authentication tokens.
type TokenStore interface {
	SaveTokens(accessToken, refreshToken string, expirationTime time.Time) error
	GetValidAccessToken() (string, bool)
	GetRefreshToken() (string, error)
}
