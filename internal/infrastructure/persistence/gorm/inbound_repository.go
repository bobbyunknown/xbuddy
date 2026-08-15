package gorm

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/insomnia/xbuddy/internal/entities"
	"github.com/insomnia/xbuddy/internal/infrastructure/persistence/models"
	"github.com/insomnia/xbuddy/internal/repository"
)

type inboundRepo struct {
	db *gorm.DB
}

// NewInboundRepository creates a GORM-backed InboundRepository.
func NewInboundRepository(db *gorm.DB) repository.InboundRepository {
	return &inboundRepo{db: db}
}

func (r *inboundRepo) CreateOrUpdate(ctx context.Context, info *entities.InboundInfo) error {
	m := models.InboundInfoFromDomain(info)
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tag"}},
		DoUpdates: clause.AssignmentColumns([]string{"protocol", "port", "settings"}),
	}).Create(m).Error
	if err != nil {
		return err
	}
	info.ID = m.ID
	return nil
}

func (r *inboundRepo) GetByTag(ctx context.Context, tag string) (*entities.InboundInfo, error) {
	var m models.InboundInfo
	if err := r.db.WithContext(ctx).Where("tag = ?", tag).First(&m).Error; err != nil {
		return nil, err
	}
	res := m.ToDomain()
	return &res, nil
}

func (r *inboundRepo) List(ctx context.Context) ([]entities.InboundInfo, error) {
	var list []models.InboundInfo
	if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
		return nil, err
	}
	inbounds := make([]entities.InboundInfo, len(list))
	for i, m := range list {
		inbounds[i] = m.ToDomain()
	}
	return inbounds, nil
}
