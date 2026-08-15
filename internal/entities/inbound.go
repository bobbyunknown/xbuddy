package entities

// InboundInfo caches an inbound's metadata from Xray for protocol detection.
type InboundInfo struct {
	ID       uint
	Tag      string
	Protocol string
	Port     uint32
	Settings []byte
}
