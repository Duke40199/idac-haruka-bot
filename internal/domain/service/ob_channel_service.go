package service

import (
	"context"
	"fmt"

	"idac-haruka-bot/internal/domain/entity"
	"idac-haruka-bot/internal/domain/port"
	"idac-haruka-bot/pkg/logger"
)

// resolveFeedChannels returns the channels a sync should post its feed to.
//
// DB-configured channels (set via /idac set-channel, one per server) take
// precedence; when none are configured — or the lookup fails, or the repo is
// absent — it falls back to the single legacy env channel. An empty result means
// nothing is configured and the caller should skip that run.
func resolveFeedChannels(ctx context.Context, repo port.OBChannelConfigRepository, feed entity.OBChannelType, fallback string) []string {
	if repo != nil {
		ids, err := repo.ListChannelIDsByType(ctx, feed)
		if err != nil {
			logger.Warn(ctx, fmt.Sprintf("could not load %s channels from db, falling back to env: %v", feed, err))
		} else if len(ids) > 0 {
			return ids
		}
	}
	if fallback != "" {
		return []string{fallback}
	}
	return nil
}
