package port

import (
	"context"

	"idac-haruka-bot/internal/domain/entity"
)

// AliasRepository defines how we interact with player aliases.
type AliasRepository interface {
	GetByAliasKey(ctx context.Context, discordID string) (entity.PlayerAlias, bool, error)
	GetByIgnAndAreaCode(ctx context.Context, ign, areaCode string) (entity.PlayerAlias, bool, error)

	SetPlayerAlias(discordID, ign, area string) error
	Load() error
}

// OBRankingCfgRepository defines how we interact with Online Battle ranking config.
type OBRankingCfgRepository interface {
	GetRankingCfgMap(ctx context.Context) (map[string]entity.OBRankingCfg, error)
	GetBySegaID(ctx context.Context, segaID string) (*entity.OBRankingCfg, error)
}

type CarRepository interface {
	UpsertCars(ctx context.Context, cars []entity.CarMetadata) error
	UpsertCarStyles(ctx context.Context, styles []entity.CarStyleMetadata) error
	GetBaseSpecMap(ctx context.Context) (map[string]entity.CarSpecInfo, error)
	GetSegaIDToUUIDMap(ctx context.Context) (map[int64]string, error)
	GetCarWithSpecsByAliases(ctx context.Context, aliasSpecMap map[string]string) (map[string]entity.CarSpecInfo, error)
	GetListCarWithAggregatedSpecs(ctx context.Context) ([]*entity.CarMetadata, error)
}

type AreaRepository interface {
	GetOBActiveAreas(ctx context.Context) ([]entity.AreaSyncInfo, error)
}

type IDACAreaMetadataRepository interface {
	GetAll(ctx context.Context) ([]entity.IDACAreaMetadata, error)
}

type RankingCfgRepository interface {
	GetListTimeAttackRankingCfg(ctx context.Context) ([]*entity.TimeAttackRankingCfg, error)
	GetListPlayerGradeCfg(ctx context.Context) ([]*entity.PlayerGradeCfg, error)
	GetPlayerGradeBySegaIDs(ctx context.Context, gradeSegaID, gradeNumSegaID string) ([]*entity.PlayerGradeCfg, error)
}

type TATimeMetadataRepository interface {
	GetByCourseID(ctx context.Context, courseID string) ([]*entity.TimeAttackRankingMetadata, error)
}

type AllNetStoreLocationsRepository interface {
	BulkUpsertStoreLocation(ctx context.Context, stores []entity.StoreLocation) error
}

// OBChannelConfigRepository persists which Discord channel receives each Online
// Battle auto-refresh feed, per server.
type OBChannelConfigRepository interface {
	// SetOBChannel upserts the channel for (serverID, channelType), keyed on that
	// pair so each feed keeps its own channel per server.
	SetOBChannel(ctx context.Context, serverID, channelID string, channelType entity.OBChannelType) error
	// GetOBChannel returns the configured channel for (serverID, channelType).
	// The bool is false when none is configured.
	GetOBChannel(ctx context.Context, serverID string, channelType entity.OBChannelType) (entity.OBChannelConfig, bool, error)
	// ListChannelIDsByType returns the configured channel IDs for the given feed
	// across all servers, so a sync can fan out to every subscribed channel.
	ListChannelIDsByType(ctx context.Context, channelType entity.OBChannelType) ([]string, error)
}

// CommandGuideRepository defines how we read authored command help guides.
// GetByCommandKey returns (nil, nil) when no enabled guide matches the key.
type CommandGuideRepository interface {
	GetByCommandKey(ctx context.Context, commandKey string) (*entity.CommandGuide, error)
	ListEnabled(ctx context.Context) ([]entity.CommandGuide, error)
}
