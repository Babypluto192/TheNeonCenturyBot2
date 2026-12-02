package filters

import (
	"TheNeonCenturyBot2/storage"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func IsChannelAllowedFilterSlashCommands(db *gorm.DB, channelId string, d *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if !storage.IsChannelAllowed(db, channelId) {
		err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "You are not allowed to use this command here",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			return false
		}
		return false
	}
	return true
}
