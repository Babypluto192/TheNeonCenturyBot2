package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func GetUserBanDuration(db *gorm.DB) func(*discordgo.Session, *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if !Filters.AntiBotFilter(d, m.Author.ID) {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandGetUserBanDuration) {

			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}

			if !Filters.CreateUserFilter(db, m.ChannelID, d, m.Author.ID) {
				return
			}

			args := strings.Fields(m.Content)
			if len(args) < 2 {
				if !config.IsBanned(db, m.Author.ID) {
					_, err := d.ChannelMessageSend(m.ChannelID, "You are not banned")
					if err != nil {
						return
					}
					return
				}
				duration, err := storage.GetUserBanDuration(db, m.Author.ID)
				if err != nil {
					return
				}
				_, err2 := d.ChannelMessageSend(m.ChannelID, "You are banned for "+fmt.Sprintf("%s", duration))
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
				duration, err := storage.GetUserBanDuration(db, m.Author.ID)
				if err != nil {
					return
				}
				_, err2 := d.ChannelMessageSend(m.ChannelID, "User banned for"+fmt.Sprintf("%s", duration))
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
			if !config.IsBanned(db, targetID) {
				_, err := d.ChannelMessageSend(m.ChannelID, "User are not banned")
				if err != nil {
					return
				}
				return
			}
			duration, err := storage.GetUserBanDuration(db, targetID)
			if err != nil {
				return
			}
			if duration == 0 {
				_, err2 := d.ChannelMessageSend(m.ChannelID, "User banned permanently")
				if err2 != nil {
					return
				}
				return
			}
			_, err2 := d.ChannelMessageSend(m.ChannelID, "User banned for "+fmt.Sprintf("%s", duration))
			if err2 != nil {
				return
			}

			return

		}
	}
}
