package entities

import "time"

// TrafficSnapshot stores a point-in-time traffic reading for a user.
type TrafficSnapshot struct {
	ID        uint
	Email     string
	Uplink    int64
	Downlink  int64
	Total     int64
	CreatedAt time.Time
}
