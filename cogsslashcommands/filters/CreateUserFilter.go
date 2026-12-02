package filters

import (
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func CreateUserFilterSlashCommands(db *gorm.DB, channelId string, d *discordgo.Session, userId string, i *discordgo.InteractionCreate) bool {
	if !storage.IsUserExist(db, userId) {
		isAdmin := config.IsAdmin(d, userId, channelId)
		err := storage.AddUser(db, userId, false, isAdmin)
		if err != nil {

			err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Error while saving user to db, please contact devs",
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
	return true
}
