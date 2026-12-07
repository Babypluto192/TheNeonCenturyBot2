package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func GetUserBanCount(db *gorm.DB) func(*discordgo.Session, *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if !Filters.AntiBotFilter(d, m.Author.ID) {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandGetUserBanCount) {

			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}

			if !Filters.CreateUserFilter(db, m.ChannelID, d, m.Author.ID) {
				return
			}

			args := strings.Fields(m.Content)
			if len(args) < 2 {
				reputation, err := storage.GetUserBanCount(db, m.Author.ID)
				if err != nil {
					return
				}
				_, err2 := d.ChannelMessageSend(m.ChannelID, "You've been banned "+strconv.Itoa(reputation)+" times")
				if err2 != nil {
					return
				}
				return
			}
			targetID, ok := ParseUserId(args[1])
			if !ok {
				_, err := d.ChannelMessageSend(m.ChannelID, "Wrong user id.")
				if err != nil {
					return
				}
				return
			}

			if targetID == m.Author.ID {
				banCount, err := storage.GetUserBanCount(db, m.Author.ID)
				if err != nil {
					return
				}
				_, err2 := d.ChannelMessageSend(m.ChannelID, "Your ban count is "+strconv.Itoa(banCount))
				if err2 != nil {
					return
				}
				return
			}

			if !Filters.IsAdminFilter(m.ChannelID, d, m.Author.ID) {
				return
			}

			if !Filters.CreateUserFilter(db, m.ChannelID, d, targetID) {
				return
			}
			banCount, err := storage.GetUserBanCount(db, targetID)
			if err != nil {
				return
			}
			_, err2 := d.ChannelMessageSend(m.ChannelID, "User ban count is "+strconv.Itoa(banCount))
			if err2 != nil {
				return
			}

			return

		}
	}
}
