package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func SuperUserToggle(db *gorm.DB) func(*discordgo.Session, *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandSuperUserToggle) {
			if !Filters.AntiBotFilter(d, m.Author.ID) {
				return
			}

			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}

			if !Filters.IsAdminFilter(m.ChannelID, d, m.Author.ID) {
				return
			}

			args := strings.Fields(m.Content)
			if len(args) < 2 {
				_, err := d.ChannelMessageSend(m.ChannelID, "Wrong number of arguments use >ban userid or >ban @UserPing")
				if err != nil {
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
			if !storage.IsUserExist(db, targetID) {
				isAdmin := config.IsAdmin(d, targetID, m.ChannelID)
				err := storage.AddUser(db, targetID, false, isAdmin)
				if err != nil {
					return
				}
				if isAdmin {
					_, err2 := d.ChannelMessageSend(m.ChannelID, "You are not allowed to superUser admins.")
					if err2 != nil {
						return
					}
					return
				}
			}

			if config.IsAdmin(d, targetID, m.ChannelID) {
				_, err2 := d.ChannelMessageSend(m.ChannelID, "You are not allowed to superUser admins.")
				if err2 != nil {
					return
				}
				return
			}

			if config.IsBanned(db, targetID) {
				_, err := d.ChannelMessageSend(m.ChannelID, "User banned, unban them first")
				if err != nil {
					return
				}
				return
			}
			if _, err := d.User(targetID); err != nil {
				_, err2 := d.ChannelMessageSend(m.ChannelID, "This user probably doesn't exists lol")
				if err2 != nil {
					return
				}
				return
			}

			toggle, err := storage.SuperUserToggle(db, targetID)
			if err != nil {
				log.Println(err)
				return
			}

			if toggle {
				_, err2 := d.ChannelMessageSend(m.ChannelID, "User is now superuser")
				if err2 != nil {
					log.Println(err)
					return
				}
			} else {
				_, err = d.ChannelMessageSend(m.ChannelID, "User no longer a superuser")
				if err != nil {
					log.Println(err)
					return
				}
			}

			return
		}
	}
}
