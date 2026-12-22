package repository

import (
	"context"
	"database/sql"
	"fmt"

	"idac-haruka-bot/internal/config"
	"idac-haruka-bot/internal/domain/entity"
	"idac-haruka-bot/internal/domain/port"
	"idac-haruka-bot/pkg/logger"

	_ "github.com/lib/pq"
)

type OBChannelConfigRepository struct {
	DB        *sql.DB
	tableName string
}

// NewOBChannelConfigRepository returns the struct that satisfies
// port.OBChannelConfigRepository.
func NewOBChannelConfigRepository(db *sql.DB, tables config.DatabaseTablesConfig) port.OBChannelConfigRepository {
	return &OBChannelConfigRepository{
		DB:        db,
		tableName: quoteIdent(tables.OBChannelConfig),
	}
}

// SetOBChannel inserts or updates the channel for a (server_id, channel_type)
// pair. Requires a UNIQUE constraint on (server_id, channel_type) so each feed
// keeps its own row per server.
func (r *OBChannelConfigRepository) SetOBChannel(ctx context.Context, serverID, channelID string, channelType entity.OBChannelType) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (server_id, channel_id, channel_type, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (server_id, channel_type)
		DO UPDATE SET channel_id = EXCLUDED.channel_id, updated_at = NOW();
	`, r.tableName)
	if _, err := r.DB.ExecContext(ctx, query, serverID, channelID, string(channelType)); err != nil {
		logger.Error(ctx, "failed to upsert ob channel config", err)
		return err
	}
	return nil
}

// GetOBChannel returns the configured channel for (server_id, channel_type).
func (r *OBChannelConfigRepository) GetOBChannel(ctx context.Context, serverID string, channelType entity.OBChannelType) (entity.OBChannelConfig, bool, error) {
	query := fmt.Sprintf(`
		SELECT id, server_id, channel_id, channel_type, created_at, updated_at
		FROM %s
		WHERE server_id = $1 AND channel_type = $2
		LIMIT 1;
	`, r.tableName)

	var cfg entity.OBChannelConfig
	var ct string
	err := r.DB.QueryRowContext(ctx, query, serverID, string(channelType)).
		Scan(&cfg.ID, &cfg.ServerID, &cfg.ChannelID, &ct, &cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return entity.OBChannelConfig{}, false, nil
		}
		logger.Error(ctx, "failed to get ob channel config", err)
		return entity.OBChannelConfig{}, false, err
	}
	cfg.ChannelType = entity.OBChannelType(ct)
	return cfg, true, nil
}

// ListChannelIDsByType returns the channel IDs configured for the given feed
// across every server, oldest configuration first.
func (r *OBChannelConfigRepository) ListChannelIDsByType(ctx context.Context, channelType entity.OBChannelType) ([]string, error) {
	query := fmt.Sprintf(`
		SELECT channel_id FROM %s
		WHERE channel_type = $1
		ORDER BY created_at;
	`, r.tableName)

	rows, err := r.DB.QueryContext(ctx, query, string(channelType))
	if err != nil {
		logger.Error(ctx, "failed to list ob channel ids by type", err)
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			logger.Error(ctx, "failed to scan ob channel id", err)
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}
