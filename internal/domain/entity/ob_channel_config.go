package entity

import (
	"time"

	"github.com/google/uuid"
)

// OBChannelType identifies which Online Battle auto-refresh feed a configured
// channel receives. It is the discriminator that lets a single server store a
// distinct channel per feed in ob_channel_config.
type OBChannelType string

const (
	// OBChannelStatus is the feed for Online Battle active-player status.
	OBChannelStatus OBChannelType = "online-battle-status"
	// OBChannelPopularCars is the feed for Online Battle popular cars.
	OBChannelPopularCars OBChannelType = "online-battle-popular-cars"
)

// Valid reports whether t is a known feed type.
func (t OBChannelType) Valid() bool {
	switch t {
	case OBChannelStatus, OBChannelPopularCars:
		return true
	default:
		return false
	}
}

// OBChannelConfig maps a Discord server + feed type to the channel that should
// receive that feed's auto-refresh messages.
type OBChannelConfig struct {
	ID          uuid.UUID     `json:"id"`
	ServerID    string        `json:"server_id"`
	ChannelID   string        `json:"channel_id"`
	ChannelType OBChannelType `json:"channel_type"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}
