package user

import "context"

type Repository interface {
	UpsertBySubject(ctx context.Context, u User) (User, error)
}
