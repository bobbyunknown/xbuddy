package repository

import (
	"context"

	"github.com/insomnia/xbuddy/internal/entities"
)

// InboundRepository defines persistence operations for InboundInfo.
type InboundRepository interface {
	CreateOrUpdate(ctx context.Context, info *entities.InboundInfo) error
	GetByTag(ctx context.Context, tag string) (*entities.InboundInfo, error)
	List(ctx context.Context) ([]entities.InboundInfo, error)
}
