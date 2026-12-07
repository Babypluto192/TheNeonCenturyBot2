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

func PardonUser(db *gorm.DB) func(d *discordgo.Session, m *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == d.State.User.ID {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandPardonUser) {
			args := strings.Fields(m.Content)
			if len(args) < 2 {
				_, err := d.ChannelMessageSend(m.ChannelID, "Wrong number of arguments use >pardon_user userid or >pardon_user @UserPing")
				if err != nil {
					log.Println(err)
					return
				}
				return
			}
			if !Filters.IsAdminFilter(m.ChannelID, d, m.Author.ID) {
				return
			}

			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}

			targetID, ok := ParseUserId(args[1])
			if !ok {
				_, err := d.ChannelMessageSend(m.ChannelID, "Wrong user id.")
				if err != nil {
					log.Println(err)
					return
				}
				return
			}

			if targetID == d.State.User.ID {
				_, err := d.ChannelMessageSend(m.ChannelID, "You can't clear the bot history.")
				if err != nil {
					log.Println(err)
					return
				}
				return
			}

			if _, err := d.User(targetID); err != nil {
				_, err2 := d.ChannelMessageSend(m.ChannelID, "This user probably doesn't exists lol")
				if err2 != nil {
					log.Println(err2)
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
			}

			err := storage.PardonUser(db, targetID)
			if err != nil {
				log.Println(err)
				return
			}

			_, err = d.ChannelMessageSend(m.ChannelID, "User sins been forgiven")
			if err != nil {
				return
			}
		}
	}

}
