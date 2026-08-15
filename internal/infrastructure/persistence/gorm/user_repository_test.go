package gorm

import (
	"context"
	"testing"

	"github.com/insomnia/xbuddy/internal/entities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_CRUD(t *testing.T) {
	db, err := OpenDB(":memory:")
	require.NoError(t, err)

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create
	user := &entities.User{
		Email:      "alice@test.com",
		UUID:       "550e8400-e29b-41d4-a716-446655440000",
		Protocol:   "vless",
		InboundTag: "vless-in",
		Level:      0,
	}
	err = repo.Create(ctx, user)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)

	// GetByEmail
	found, err := repo.GetByEmail(ctx, "alice@test.com")
	require.NoError(t, err)
	assert.Equal(t, "alice@test.com", found.Email)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", found.UUID)

	// List
	list, err := repo.List(ctx)
	require.NoError(t, err)
	assert.Len(t, list, 1)

	// Delete
	err = repo.Delete(ctx, "alice@test.com")
	require.NoError(t, err)

	// Verify deleted
	_, err = repo.GetByEmail(ctx, "alice@test.com")
	assert.Error(t, err)
}

func TestUserRepository_DuplicateEmail(t *testing.T) {
	db, err := OpenDB(":memory:")
	require.NoError(t, err)

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := &entities.User{
		Email:      "dup@test.com",
		UUID:       "11111111-1111-1111-1111-111111111111",
		Protocol:   "vless",
		InboundTag: "vless-in",
	}
	require.NoError(t, repo.Create(ctx, user))

	// Duplicate should fail (unique constraint)
	err = repo.Create(ctx, user)
	assert.Error(t, err)
}
