package auth

import (
	"context"
	"fmt"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	fbauth "firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

// VerifiedFirebaseUser holds identity claims extracted from a verified Firebase ID token.
type VerifiedFirebaseUser struct {
	UID          string
	Name         string
	Email        string
	AuthProvider string
}

// FirebaseVerifier verifies Firebase ID tokens.
type FirebaseVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (VerifiedFirebaseUser, error)
}

// AdminFirebaseVerifier wraps the Firebase Admin SDK Auth client.
type AdminFirebaseVerifier struct {
	client *fbauth.Client
}

// NewFirebaseVerifier initializes the Firebase Admin SDK using cloud credentials.
func NewFirebaseVerifier(ctx context.Context, projectID, credentialsJSON string) (*AdminFirebaseVerifier, error) {
	cfg := &firebase.Config{ProjectID: projectID}

	var opts []option.ClientOption
	if trimmed := strings.TrimSpace(credentialsJSON); trimmed != "" {
		if strings.HasPrefix(trimmed, "{") {
			opts = append(opts, option.WithCredentialsJSON([]byte(trimmed)))
		} else {
			if _, err := os.Stat(trimmed); err != nil {
				return nil, fmt.Errorf("firebase credentials file %q: %w", trimmed, err)
			}
			opts = append(opts, option.WithCredentialsFile(trimmed))
		}
	}

	app, err := firebase.NewApp(ctx, cfg, opts...)
	if err != nil {
		return nil, fmt.Errorf("init firebase app: %w", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("init firebase auth client: %w", err)
	}

	return &AdminFirebaseVerifier{client: client}, nil
}

// VerifyIDToken validates a Firebase ID token and returns normalized user claims.
func (v *AdminFirebaseVerifier) VerifyIDToken(ctx context.Context, idToken string) (VerifiedFirebaseUser, error) {
	token, err := v.client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return VerifiedFirebaseUser{}, fmt.Errorf("verify firebase id token: %w", err)
	}

	name, _ := token.Claims["name"].(string)
	email, _ := token.Claims["email"].(string)
	if name == "" && email != "" {
		name = strings.Split(email, "@")[0]
	}
	if name == "" {
		name = "Traveller"
	}

	provider := token.Firebase.SignInProvider
	if provider == "" {
		provider = "firebase"
	}

	return VerifiedFirebaseUser{
		UID:          token.UID,
		Name:         name,
		Email:        email,
		AuthProvider: provider,
	}, nil
}
