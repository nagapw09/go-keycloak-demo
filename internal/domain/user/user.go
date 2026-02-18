package user

import "time"

// User is a domain entity identified by Keycloak subject.
type User struct {
	ID                int64
	KeycloakSubject   string
	Email             string
	PreferredUsername string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
