package repository

import (
	"context"

	"github.com/insomnia/xbuddy/internal/entities"
)

// TrafficRepository defines persistence operations for TrafficSnapshot.
type TrafficRepository interface {
	Save(ctx context.Context, snap *entities.TrafficSnapshot) error
	GetByEmail(ctx context.Context, email string) ([]entities.TrafficSnapshot, error)
	GetLatest(ctx context.Context, email string) (*entities.TrafficSnapshot, error)
}
