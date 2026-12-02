package filters

import (
	"TheNeonCenturyBot2/config"

	"github.com/bwmarrin/discordgo"
)

func IsAdminFilterSlashCommands(channelId string, d *discordgo.Session, userId string, i *discordgo.InteractionCreate) bool {
	if !config.IsAdmin(d, userId, channelId) {
		err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "You are not allowed to use this command.",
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
