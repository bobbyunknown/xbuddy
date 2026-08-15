package repository

import (
	"context"

	"github.com/insomnia/xbuddy/internal/entities"
)

// UserRepository defines persistence operations for User.
type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	List(ctx context.Context) ([]entities.User, error)
	Delete(ctx context.Context, email string) error
}
