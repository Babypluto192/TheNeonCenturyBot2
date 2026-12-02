package Filters

import (
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func CreateUserFilter(db *gorm.DB, channelId string, d *discordgo.Session, userId string) bool {
	if !storage.IsUserExist(db, userId) {
		isAdmin := config.IsAdmin(d, userId, channelId)
		err := storage.AddUser(db, userId, false, isAdmin)
		if err != nil {
			_, err2 := d.ChannelMessageSend(channelId, "Error while saving user to db, please contact devs")
			if err2 != nil {
				return false
			}
			return false
		}
		return true
	}
	return true
}
