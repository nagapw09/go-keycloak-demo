package auth

import (
	"context"
	"errors"

	"github.com/Fullstack/examples/go-keycloak-demo/internal/domain/user"
)

var ErrMissingSubject = errors.New("missing token subject")

type Identity struct {
	Subject           string
	Email             string
	PreferredUsername string
}

type Service struct {
	userRepo user.Repository
}

func NewService(userRepo user.Repository) *Service {
	return &Service{userRepo: userRepo}
}

func (s *Service) SyncIdentity(ctx context.Context, identity Identity) (user.User, error) {
	if identity.Subject == "" {
		return user.User{}, ErrMissingSubject
	}

	u := user.User{
		KeycloakSubject:   identity.Subject,
		Email:             identity.Email,
		PreferredUsername: identity.PreferredUsername,
	}

	return s.userRepo.UpsertBySubject(ctx, u)
}
