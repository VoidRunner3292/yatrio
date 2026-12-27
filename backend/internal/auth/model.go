package auth

import (
	"github.com/golang-jwt/jwt/v5"

	"yatrio/backend/internal/user"
)

// TokenType distinguishes access tokens from refresh tokens.
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

// Claims represents the signed JWT claims issued by Yatrio backend.
type Claims struct {
	UserID       string    `json:"uid"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	AuthProvider string    `json:"provider"`
	TokenType    TokenType `json:"type"`
	jwt.RegisteredClaims
}

// TokenPair holds signed access and refresh JWTs.
type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
	TokenType    string `json:"tokenType"`
}

// FirebaseLoginRequest is the request body for exchanging a Firebase ID token.
type FirebaseLoginRequest struct {
	IDToken string `json:"idToken"`
}

// RefreshRequest is the request body for refreshing an access token.
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// AuthResponse is returned after successful authentication or token refresh.
type AuthResponse struct {
	User   user.AppUser `json:"user"`
	Tokens TokenPair    `json:"tokens"`
}
