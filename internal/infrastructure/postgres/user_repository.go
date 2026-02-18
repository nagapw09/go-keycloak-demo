package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Fullstack/examples/go-keycloak-demo/internal/domain/user"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) UpsertBySubject(ctx context.Context, u user.User) (user.User, error) {
	const q = `
		INSERT INTO users (keycloak_sub, email, preferred_username)
		VALUES ($1, $2, $3)
		ON CONFLICT (keycloak_sub)
		DO UPDATE SET
			email = EXCLUDED.email,
			preferred_username = EXCLUDED.preferred_username,
			updated_at = NOW()
		RETURNING id, keycloak_sub, email, preferred_username, created_at, updated_at;
	`

	var stored user.User
	if err := r.db.QueryRowContext(
		ctx,
		q,
		u.KeycloakSubject,
		u.Email,
		u.PreferredUsername,
	).Scan(
		&stored.ID,
		&stored.KeycloakSubject,
		&stored.Email,
		&stored.PreferredUsername,
		&stored.CreatedAt,
		&stored.UpdatedAt,
	); err != nil {
		return user.User{}, fmt.Errorf("upsert user: %w", err)
	}

	return stored, nil
}
