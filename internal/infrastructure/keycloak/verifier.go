package keycloak

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

type Claims struct {
	Subject           string `json:"sub"`
	Email             string `json:"email"`
	PreferredUsername string `json:"preferred_username"`
}

type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (Claims, error)
}

type verifier struct {
	idTokenVerifier *oidc.IDTokenVerifier
}

func NewTokenVerifier(ctx context.Context, issuerURL string) (TokenVerifier, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, fmt.Errorf("create provider: %w", err)
	}

	// For API tokens from Keycloak we validate issuer and signature,
	// and accept audience flexibly in this demo.
	idTokenVerifier := provider.Verifier(&oidc.Config{
		SkipClientIDCheck: true,
	})

	return &verifier{idTokenVerifier: idTokenVerifier}, nil
}

func (v *verifier) Verify(ctx context.Context, rawToken string) (Claims, error) {
	idToken, err := v.idTokenVerifier.Verify(ctx, rawToken)
	if err != nil {
		return Claims{}, fmt.Errorf("verify token: %w", err)
	}

	var claims Claims
	if err := idToken.Claims(&claims); err != nil {
		return Claims{}, fmt.Errorf("decode claims: %w", err)
	}
	if claims.Subject == "" {
		return Claims{}, fmt.Errorf("missing subject claim")
	}

	return claims, nil
}

func ParseClaims(raw []byte) (Claims, error) {
	var claims Claims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return Claims{}, err
	}
	return claims, nil
}
