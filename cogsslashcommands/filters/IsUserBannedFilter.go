package filters

import (
	"TheNeonCenturyBot2/storage"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func IsUserBannedFilter(db *gorm.DB, userId string, d *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if storage.IsUserBanned(db, userId) {
		err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "You are not allowed to use commands",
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
