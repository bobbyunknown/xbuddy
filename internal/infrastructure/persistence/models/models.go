package models

import (
	"time"

	"github.com/insomnia/xbuddy/internal/entities"
)

// User is the GORM model for users table.
type User struct {
	ID         uint       `gorm:"primaryKey;autoIncrement"`
	Email      string     `gorm:"type:text;uniqueIndex;not null"`
	UUID       string     `gorm:"type:text;not null"`
	Protocol   string     `gorm:"type:text;not null"`
	InboundTag string     `gorm:"type:text;not null;index"`
	Level      uint32     `gorm:"default:0"`
	Expiry     *time.Time `gorm:"type:datetime"`
	QuotaBytes int64      `gorm:"default:0"`
	CreatedAt  time.Time  `gorm:"not null"`
	UpdatedAt  time.Time  `gorm:"not null"`
}

func (User) TableName() string {
	return "users"
}

func (m *User) ToDomain() entities.User {
	return entities.User{
		ID:         m.ID,
		Email:      m.Email,
		UUID:       m.UUID,
		Protocol:   m.Protocol,
		InboundTag: m.InboundTag,
		Level:      m.Level,
		Expiry:     m.Expiry,
		QuotaBytes: m.QuotaBytes,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}

func UserFromDomain(u *entities.User) *User {
	if u == nil {
		return nil
	}
	return &User{
		ID:         u.ID,
		Email:      u.Email,
		UUID:       u.UUID,
		Protocol:   u.Protocol,
		InboundTag: u.InboundTag,
		Level:      u.Level,
		Expiry:     u.Expiry,
		QuotaBytes: u.QuotaBytes,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
	}
}

// TrafficSnapshot is the GORM model for traffic_snapshots table.
type TrafficSnapshot struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	Email     string    `gorm:"type:text;not null;index"`
	Uplink    int64     `gorm:"default:0"`
	Downlink  int64     `gorm:"default:0"`
	Total     int64     `gorm:"default:0"`
	CreatedAt time.Time `gorm:"not null"`
}

func (TrafficSnapshot) TableName() string {
	return "traffic_snapshots"
}

func (m *TrafficSnapshot) ToDomain() entities.TrafficSnapshot {
	return entities.TrafficSnapshot{
		ID:        m.ID,
		Email:     m.Email,
		Uplink:    m.Uplink,
		Downlink:  m.Downlink,
		Total:     m.Total,
		CreatedAt: m.CreatedAt,
	}
}

func TrafficSnapshotFromDomain(t *entities.TrafficSnapshot) *TrafficSnapshot {
	if t == nil {
		return nil
	}
	return &TrafficSnapshot{
		ID:        t.ID,
		Email:     t.Email,
		Uplink:    t.Uplink,
		Downlink:  t.Downlink,
		Total:     t.Total,
		CreatedAt: t.CreatedAt,
	}
}

// InboundInfo is the GORM model for inbound_infos table.
type InboundInfo struct {
	ID       uint   `gorm:"primaryKey;autoIncrement"`
	Tag      string `gorm:"type:text;uniqueIndex;not null"`
	Protocol string `gorm:"type:text;not null"`
	Port     uint32 `gorm:"default:0"`
	Settings []byte `gorm:"type:blob"`
}

func (InboundInfo) TableName() string {
	return "inbound_infos"
}

func (m *InboundInfo) ToDomain() entities.InboundInfo {
	return entities.InboundInfo{
		ID:       m.ID,
		Tag:      m.Tag,
		Protocol: m.Protocol,
		Port:     m.Port,
		Settings: m.Settings,
	}
}

func InboundInfoFromDomain(i *entities.InboundInfo) *InboundInfo {
	if i == nil {
		return nil
	}
	return &InboundInfo{
		ID:       i.ID,
		Tag:      i.Tag,
		Protocol: i.Protocol,
		Port:     i.Port,
		Settings: i.Settings,
	}
}
