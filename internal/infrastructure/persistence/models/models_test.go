package models

import (
	"testing"
	"time"

	"github.com/insomnia/xbuddy/internal/entities"
	"github.com/stretchr/testify/assert"
)

func TestModelConversions(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	u := entities.User{
		ID:         1,
		Email:      "test@example.com",
		UUID:       "uuid-123",
		Protocol:   "vless",
		InboundTag: "vless-in",
		Level:      1,
		Expiry:     &now,
		QuotaBytes: 1024,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	model := UserFromDomain(&u)
	assert.Equal(t, u.Email, model.Email)
	assert.Equal(t, u.UUID, model.UUID)
	assert.Equal(t, u.Protocol, model.Protocol)
	assert.Equal(t, u.InboundTag, model.InboundTag)
	assert.Equal(t, u.Level, model.Level)
	assert.Equal(t, u.Expiry, model.Expiry)
	assert.Equal(t, u.QuotaBytes, model.QuotaBytes)

	domainBack := model.ToDomain()
	assert.Equal(t, u.Email, domainBack.Email)
	assert.Equal(t, u.UUID, domainBack.UUID)
	assert.Equal(t, u.Protocol, domainBack.Protocol)
	assert.Equal(t, u.InboundTag, domainBack.InboundTag)
	assert.Equal(t, u.Level, domainBack.Level)
	assert.Equal(t, u.Expiry, domainBack.Expiry)
	assert.Equal(t, u.QuotaBytes, domainBack.QuotaBytes)

	// TrafficSnapshot
	ts := entities.TrafficSnapshot{
		ID:        2,
		Email:     "test@example.com",
		Uplink:    100,
		Downlink:  200,
		Total:     300,
		CreatedAt: now,
	}
	tsModel := TrafficSnapshotFromDomain(&ts)
	assert.Equal(t, ts.Email, tsModel.Email)
	assert.Equal(t, ts.Total, tsModel.Total)
	assert.Equal(t, ts, tsModel.ToDomain())

	// InboundInfo
	in := entities.InboundInfo{
		ID:       3,
		Tag:      "vless-in",
		Protocol: "vless",
		Port:     443,
		Settings: []byte(`{}`),
	}
	inModel := InboundInfoFromDomain(&in)
	assert.Equal(t, in.Tag, inModel.Tag)
	assert.Equal(t, in.Port, inModel.Port)
	assert.Equal(t, in, inModel.ToDomain())
}
