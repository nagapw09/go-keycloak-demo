package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/Fullstack/examples/go-keycloak-demo/internal/application/auth"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/config"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/httpapi/middleware"
)

type Handler struct {
	cfg            config.Config
	authService    *auth.Service
	authMiddleware *middleware.AuthMiddleware
}

func NewHandler(cfg config.Config, authService *auth.Service, authMiddleware *middleware.AuthMiddleware) *Handler {
	return &Handler{
		cfg:            cfg,
		authService:    authService,
		authMiddleware: authMiddleware,
	}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.health)
	mux.Handle("GET /api/v1/me", h.authMiddleware.RequireAuth(http.HandlerFunc(h.me)))

	return mux
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "go-keycloak-demo",
	})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing identity"})
		return
	}

	u, err := h.authService.SyncIdentity(r.Context(), identity)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":                 u.ID,
		"sub":                u.KeycloakSubject,
		"email":              u.Email,
		"preferred_username": u.PreferredUsername,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
