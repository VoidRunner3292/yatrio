package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"yatrio/backend/internal/auth"
	"yatrio/backend/internal/user"
)

type stubFirebaseVerifier struct {
	uid string
}

func (s stubFirebaseVerifier) VerifyIDToken(_ context.Context, idToken string) (auth.VerifiedFirebaseUser, error) {
	if idToken != "valid-firebase-token" {
		return auth.VerifiedFirebaseUser{}, errors.New("bad firebase token")
	}
	return auth.VerifiedFirebaseUser{
		UID:          s.uid,
		Name:         "Vipul",
		Email:        "vipul@example.com",
		AuthProvider: "google.com",
	}, nil
}

type stubUserRepo struct {
	users map[string]user.AppUser
}

func (r *stubUserRepo) UpsertUser(_ context.Context, u user.AppUser) (user.AppUser, error) {
	r.users[u.ID] = u
	return u, nil
}
func (r *stubUserRepo) GetUserByID(_ context.Context, id string) (user.AppUser, error) {
	u, ok := r.users[id]
	if !ok {
		return user.AppUser{}, errors.New("not found")
	}
	return u, nil
}
func (r *stubUserRepo) GetPreferences(_ context.Context, userID string) (user.Preferences, error) {
	return user.Preferences{UserID: userID}, nil
}
func (r *stubUserRepo) UpdatePreferences(_ context.Context, p user.Preferences) (user.Preferences, error) {
	return p, nil
}
func (r *stubUserRepo) GetFavourites(_ context.Context, _ string) (user.Favourites, error) {
	return user.Favourites{}, nil
}
func (r *stubUserRepo) AddFavouriteStop(_ context.Context, _, _ string) error    { return nil }
func (r *stubUserRepo) RemoveFavouriteStop(_ context.Context, _, _ string) error { return nil }
func (r *stubUserRepo) AddFavouriteRoute(_ context.Context, _, _ string) error   { return nil }
func (r *stubUserRepo) RemoveFavouriteRoute(_ context.Context, _, _ string) error {
	return nil
}

func TestAuthService_FirebaseLoginAndRefresh(t *testing.T) {
	userRepo := &stubUserRepo{users: map[string]user.AppUser{}}
	userSvc := user.NewService(userRepo)
	jwtMgr := auth.NewJWTManager("test-secret-key", 15*time.Minute, 24*time.Hour)
	svc := auth.NewService(stubFirebaseVerifier{uid: "fb_uid_1"}, jwtMgr, userSvc)

	ctx := context.Background()

	resp, err := svc.LoginWithFirebase(ctx, "valid-firebase-token")
	if err != nil {
		t.Fatalf("LoginWithFirebase failed: %v", err)
	}
	if resp.User.ID != "fb_uid_1" || resp.Tokens.AccessToken == "" || resp.Tokens.RefreshToken == "" {
		t.Fatalf("unexpected auth response: %+v", resp)
	}

	authedUser, err := svc.AuthenticateBearer(ctx, resp.Tokens.AccessToken)
	if err != nil {
		t.Fatalf("AuthenticateBearer with access token failed: %v", err)
	}
	if authedUser.ID != "fb_uid_1" {
		t.Fatalf("expected user fb_uid_1, got %s", authedUser.ID)
	}

	// Refresh token must NOT be accepted as an access token
	if _, err := jwtMgr.VerifyAccessToken(resp.Tokens.RefreshToken); !errors.Is(err, auth.ErrWrongTokenType) {
		t.Fatalf("expected ErrWrongTokenType when using refresh token as access token, got %v", err)
	}

	refreshed, err := svc.RefreshTokens(ctx, resp.Tokens.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshTokens failed: %v", err)
	}
	if refreshed.Tokens.AccessToken == "" {
		t.Fatal("expected new access token on refresh")
	}
}
