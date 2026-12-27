package auth

import (
	"encoding/json"
	"net/http"

	"yatrio/backend/internal/server"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) LoginWithFirebase(w http.ResponseWriter, r *http.Request) {
	var req FirebaseLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		server.WriteError(w, http.StatusBadRequest, "invalid_request", "idToken is required")
		return
	}

	resp, err := h.svc.LoginWithFirebase(r.Context(), req.IDToken)
	if err != nil {
		server.WriteError(w, http.StatusUnauthorized, "firebase_auth_failed", "invalid Firebase ID token")
		return
	}

	server.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		server.WriteError(w, http.StatusBadRequest, "invalid_request", "refreshToken is required")
		return
	}

	resp, err := h.svc.RefreshTokens(r.Context(), req.RefreshToken)
	if err != nil {
		server.WriteError(w, http.StatusUnauthorized, "refresh_failed", "invalid or expired refresh token")
		return
	}

	server.WriteJSON(w, http.StatusOK, resp)
}
