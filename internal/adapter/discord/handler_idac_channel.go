package discord

import (
	"context"
	"fmt"

	"idac-haruka-bot/internal/domain/entity"
	"idac-haruka-bot/pkg/logger"
	"idac-haruka-bot/pkg/tracer"

	"github.com/bwmarrin/discordgo"
)

// feedLabel is the human-readable name for each OB feed, used in the reply.
var feedLabel = map[entity.OBChannelType]string{
	entity.OBChannelStatus:      "Online Battle status",
	entity.OBChannelPopularCars: "Online Battle popular cars",
}

// HandleSetOBChannel upserts the channel that should receive the given Online
// Battle feed for the server the command was used in.
func (h *Handler) HandleSetOBChannel(i *discordgo.InteractionCreate, channelType entity.OBChannelType, channelID string) {
	ctx := tracer.NewContext(context.Background())
	if u := interactionUser(i); u != nil {
		ctx = tracer.WithUserID(ctx, u.ID)
	}

	// Defer first: the DB write can exceed Discord's 3-second response window,
	// which would expire the token and make the final reply fail.
	if err := h.Session.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		logger.Error(ctx, "failed to defer interaction", err)
		return
	}

	label := feedLabel[channelType]
	if label == "" {
		label = string(channelType)
	}

	msg := ""
	if i.GuildID == "" {
		msg = "❌ This command must be used in a server."
	} else if err := h.OBChannelCfgRepo.SetOBChannel(ctx, i.GuildID, channelID, channelType); err != nil {
		logger.Error(ctx, "failed to set ob channel", err)
		msg = "❌ Failed to save channel: " + err.Error()
	} else {
		msg = fmt.Sprintf("✅ **%s** updates will now be posted to <#%s>.", label, channelID)
	}

	if _, err := h.Session.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content:         &msg,
		AllowedMentions: &discordgo.MessageAllowedMentions{},
	}); err != nil {
		logger.Error(ctx, "failed to edit response", err)
	}
}
