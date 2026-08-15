package gorm

import (
	"context"

	"gorm.io/gorm"

	"github.com/insomnia/xbuddy/internal/entities"
	"github.com/insomnia/xbuddy/internal/infrastructure/persistence/models"
	"github.com/insomnia/xbuddy/internal/repository"
)

type trafficRepo struct {
	db *gorm.DB
}

// NewTrafficRepository creates a GORM-backed TrafficRepository.
func NewTrafficRepository(db *gorm.DB) repository.TrafficRepository {
	return &trafficRepo{db: db}
}

func (r *trafficRepo) Save(ctx context.Context, snap *entities.TrafficSnapshot) error {
	m := models.TrafficSnapshotFromDomain(snap)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	snap.ID = m.ID
	snap.CreatedAt = m.CreatedAt
	return nil
}

func (r *trafficRepo) GetByEmail(ctx context.Context, email string) ([]entities.TrafficSnapshot, error) {
	var list []models.TrafficSnapshot
	if err := r.db.WithContext(ctx).Where("email = ?", email).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	snaps := make([]entities.TrafficSnapshot, len(list))
	for i, m := range list {
		snaps[i] = m.ToDomain()
	}
	return snaps, nil
}

func (r *trafficRepo) GetLatest(ctx context.Context, email string) (*entities.TrafficSnapshot, error) {
	var m models.TrafficSnapshot
	if err := r.db.WithContext(ctx).Where("email = ?", email).Order("created_at DESC").First(&m).Error; err != nil {
		return nil, err
	}
	res := m.ToDomain()
	return &res, nil
}
