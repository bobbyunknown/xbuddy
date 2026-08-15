package gorm

import (
	"context"

	"gorm.io/gorm"

	"github.com/insomnia/xbuddy/internal/entities"
	"github.com/insomnia/xbuddy/internal/infrastructure/persistence/models"
	"github.com/insomnia/xbuddy/internal/repository"
)

type userRepo struct {
	db *gorm.DB
}

// NewUserRepository creates a GORM-backed UserRepository.
func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *entities.User) error {
	m := models.UserFromDomain(user)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	user.ID = m.ID
	user.CreatedAt = m.CreatedAt
	user.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	var m models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error; err != nil {
		return nil, err
	}
	res := m.ToDomain()
	return &res, nil
}

func (r *userRepo) List(ctx context.Context) ([]entities.User, error) {
	var list []models.User
	if err := r.db.WithContext(ctx).Find(&list).Error; err != nil {
		return nil, err
	}
	users := make([]entities.User, len(list))
	for i, m := range list {
		users[i] = m.ToDomain()
	}
	return users, nil
}

func (r *userRepo) Delete(ctx context.Context, email string) error {
	return r.db.WithContext(ctx).Where("email = ?", email).Delete(&models.User{}).Error
}
