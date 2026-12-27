package auth

import (
	"context"
	"fmt"

	"yatrio/backend/internal/user"
)

type Service struct {
	firebase FirebaseVerifier
	jwt      *JWTManager
	users    *user.Service
}

func NewService(firebase FirebaseVerifier, jwtManager *JWTManager, users *user.Service) *Service {
	return &Service{
		firebase: firebase,
		jwt:      jwtManager,
		users:    users,
	}
}

// LoginWithFirebase verifies a Firebase ID token, syncs the user to cloud Postgres, and issues a backend JWT pair.
func (s *Service) LoginWithFirebase(ctx context.Context, idToken string) (AuthResponse, error) {
	verified, err := s.firebase.VerifyIDToken(ctx, idToken)
	if err != nil {
		return AuthResponse{}, err
	}

	u, err := s.users.EnsureUser(ctx, user.AppUser{
		ID:           verified.UID,
		Name:         verified.Name,
		Email:        verified.Email,
		AuthProvider: verified.AuthProvider,
	})
	if err != nil {
		return AuthResponse{}, fmt.Errorf("sync user: %w", err)
	}

	tokens, err := s.jwt.IssueTokenPair(u)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{User: u, Tokens: tokens}, nil
}

// RefreshTokens validates a refresh JWT and issues a fresh access/refresh token pair.
func (s *Service) RefreshTokens(ctx context.Context, refreshToken string) (AuthResponse, error) {
	claims, err := s.jwt.VerifyRefreshToken(refreshToken)
	if err != nil {
		return AuthResponse{}, err
	}

	u, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("load user: %w", err)
	}

	tokens, err := s.jwt.IssueTokenPair(u)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{User: u, Tokens: tokens}, nil
}

// AuthenticateBearer validates a backend access JWT or falls back to verifying a Firebase ID token.
func (s *Service) AuthenticateBearer(ctx context.Context, bearerToken string) (user.AppUser, error) {
	if claims, err := s.jwt.VerifyAccessToken(bearerToken); err == nil {
		return user.AppUser{
			ID:           claims.UserID,
			Name:         claims.Name,
			Email:        claims.Email,
			AuthProvider: claims.AuthProvider,
		}, nil
	}

	verified, err := s.firebase.VerifyIDToken(ctx, bearerToken)
	if err != nil {
		return user.AppUser{}, err
	}

	return s.users.EnsureUser(ctx, user.AppUser{
		ID:           verified.UID,
		Name:         verified.Name,
		Email:        verified.Email,
		AuthProvider: verified.AuthProvider,
	})
}
