package auth

import (
	"net/http"
	"strings"

	"yatrio/backend/internal/server"
	"yatrio/backend/internal/user"
)

// RequireAuth verifies the Authorization Bearer token (backend JWT or Firebase ID token)
// and attaches the authenticated user.AppUser to the request context.
func RequireAuth(svc *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if !strings.HasPrefix(authHeader, "Bearer ") {
				server.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid Authorization Bearer token")
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if token == "" {
				server.WriteError(w, http.StatusUnauthorized, "unauthorized", "empty bearer token")
				return
			}

			u, err := svc.AuthenticateBearer(r.Context(), token)
			if err != nil {
				server.WriteError(w, http.StatusUnauthorized, "invalid_token", "failed to authenticate token")
				return
			}

			ctx := user.WithContext(r.Context(), u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
