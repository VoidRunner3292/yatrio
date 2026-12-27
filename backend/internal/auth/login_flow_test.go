package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	firebase "firebase.google.com/go/v4"
	fbauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"yatrio/backend/internal/auth"
	"yatrio/backend/internal/server"
	"yatrio/backend/internal/user"
)

type multiProviderFirebaseVerifier struct{}

func (multiProviderFirebaseVerifier) VerifyIDToken(_ context.Context, idToken string) (auth.VerifiedFirebaseUser, error) {
	switch idToken {
	case "firebase-email-token":
		return auth.VerifiedFirebaseUser{
			UID:          "uid_email_bipul",
			Name:         "Bipul Kumar",
			Email:        "bipulkr2175@gmail.com",
			AuthProvider: "password",
		}, nil
	case "firebase-google-oauth-token":
		return auth.VerifiedFirebaseUser{
			UID:          "uid_google_bipul",
			Name:         "Bipul Kumar",
			Email:        "bipulkr2175@gmail.com",
			AuthProvider: "google.com",
		}, nil
	default:
		return auth.VerifiedFirebaseUser{}, auth.ErrInvalidToken
	}
}

func newAuthTestRouter() http.Handler {
	userRepo := &stubUserRepo{users: map[string]user.AppUser{}}
	userSvc := user.NewService(userRepo)
	jwtMgr := auth.NewJWTManager("test-secret-for-login-flow", 15*time.Minute, 24*time.Hour)
	authSvc := auth.NewService(multiProviderFirebaseVerifier{}, jwtMgr, userSvc)
	authH := auth.NewHandler(authSvc)
	userH := user.NewHandler(userSvc)

	noop := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

	return server.NewRouter(server.RouterDeps{
		Logger:                slog.New(slog.NewTextHandler(os.Stdout, nil)),
		RequireAuth:           auth.RequireAuth(authSvc),
		HealthCheck:           noop,
		AuthFirebase:          authH.LoginWithFirebase,
		AuthRefresh:           authH.Refresh,
		ListCities:            noop,
		SearchStops:           noop,
		NearbyStops:           noop,
		GetStop:               noop,
		GetRoutes:             noop,
		GetRoute:              noop,
		GetRouteStatus:        noop,
		GetRouteSchedule:      noop,
		OSMSearchPlaces:       noop,
		OSMNearbyStops:        noop,
		UserMe:                userH.Me,
		UserUpdatePreferences: noop,
		UserGetFavourites:     noop,
		UserAddFavStop:        noop,
		UserRemoveFavStop:     noop,
		UserAddFavRoute:       noop,
		UserRemoveFavRoute:    noop,
		JourneyList:           noop,
		JourneyStart:          noop,
		JourneyComplete:       noop,
		FavRouteCreate:        noop,
		FavRouteList:          noop,
		FavRouteGet:           noop,
		FavRouteUpdate:        noop,
		FavRouteDelete:        noop,
		FavStopList:           noop,
		FavStopCreate:         noop,
		FavStopDelete:         noop,
		NavStart:              noop,
		NavGet:                noop,
		NavUpdate:             noop,
		NavEnd:                noop,
	})
}

func TestLoginFlow_EmailPasswordAndGoogleOAuth(t *testing.T) {
	router := newAuthTestRouter()

	for _, tc := range []struct {
		name         string
		idToken      string
		wantProvider string
	}{
		{name: "EmailPassword", idToken: "firebase-email-token", wantProvider: "password"},
		{name: "GoogleOAuth", idToken: "firebase-google-oauth-token", wantProvider: "google.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(map[string]string{"idToken": tc.idToken})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/firebase", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 on /api/v1/auth/firebase, got %d: %s", rec.Code, rec.Body.String())
			}

			var authResp auth.AuthResponse
			if err := json.NewDecoder(rec.Body).Decode(&authResp); err != nil {
				t.Fatalf("decode auth response: %v", err)
			}
			if authResp.User.Email != "bipulkr2175@gmail.com" || authResp.User.AuthProvider != tc.wantProvider {
				t.Fatalf("unexpected user: %+v", authResp.User)
			}
			if authResp.Tokens.AccessToken == "" || authResp.Tokens.RefreshToken == "" {
				t.Fatalf("expected non-empty JWT tokens: %+v", authResp.Tokens)
			}

			// Protected route /api/v1/me using issued access token
			meReq := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			meReq.Header.Set("Authorization", "Bearer "+authResp.Tokens.AccessToken)
			meRec := httptest.NewRecorder()
			router.ServeHTTP(meRec, meReq)

			if meRec.Code != http.StatusOK {
				t.Fatalf("expected 200 on /api/v1/me, got %d: %s", meRec.Code, meRec.Body.String())
			}

			// Refresh token flow
			refBody, _ := json.Marshal(map[string]string{"refreshToken": authResp.Tokens.RefreshToken})
			refReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refBody))
			refReq.Header.Set("Content-Type", "application/json")
			refRec := httptest.NewRecorder()
			router.ServeHTTP(refRec, refReq)

			if refRec.Code != http.StatusOK {
				t.Fatalf("expected 200 on /api/v1/auth/refresh, got %d: %s", refRec.Code, refRec.Body.String())
			}
		})
	}

	// Unauthenticated /api/v1/me must return 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	unauthRec := httptest.NewRecorder()
	router.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", unauthRec.Code)
	}
}

func TestLiveFirebaseAdminSDK_YatriooProject(t *testing.T) {
	credPath := filepath.Join("..", "..", "yatrioo-fff40-firebase-adminsdk-fbsvc-8635680837.json")
	if _, err := os.Stat(credPath); err != nil {
		t.Skipf("Firebase service account JSON not present at %s", credPath)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	verifier, err := auth.NewFirebaseVerifier(ctx, "yatrioo-fff40", credPath)
	if err != nil {
		t.Fatalf("NewFirebaseVerifier failed: %v", err)
	}
	if verifier == nil {
		t.Fatal("expected non-nil verifier")
	}

	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: "yatrioo-fff40"}, option.WithCredentialsFile(credPath))
	if err != nil {
		t.Fatalf("firebase.NewApp failed: %v", err)
	}
	client, err := app.Auth(ctx)
	if err != nil {
		t.Fatalf("app.Auth failed: %v", err)
	}

	email := "bipulkr2175@gmail.com"
	u, err := client.GetUserByEmail(ctx, email)
	if err != nil {
		if fbauth.IsUserNotFound(err) {
			params := (&fbauth.UserToCreate{}).
				Email(email).
				Password("bipul123").
				DisplayName("Bipul Kumar").
				EmailVerified(true)
			u, err = client.CreateUser(ctx, params)
			if err != nil {
				t.Fatalf("CreateUser(%s) failed: %v", email, err)
			}
		} else {
			t.Fatalf("GetUserByEmail(%s) failed: %v", email, err)
		}
	}

	customToken, err := client.CustomToken(ctx, u.UID)
	if err != nil || customToken == "" {
		t.Fatalf("CustomToken failed for uid %s: %v", u.UID, err)
	}
	t.Logf("Verified Firebase Admin user uid=%s email=%s on yatrioo-fff40", u.UID, u.Email)
}
