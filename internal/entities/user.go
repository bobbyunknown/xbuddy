package entities

import "time"

// User represents a proxy user managed by xbuddy.
type User struct {
	ID         uint
	Email      string
	UUID       string
	Protocol   string
	InboundTag string
	Level      uint32
	Expiry     *time.Time
	QuotaBytes int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
