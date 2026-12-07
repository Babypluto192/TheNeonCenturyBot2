package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"log"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func ParseUserId(arg string) (string, bool) {
	id := arg

	if strings.HasPrefix(id, "<@") && strings.HasSuffix(id, ">") {
		id = strings.TrimPrefix(id, "<@")
		id = strings.TrimSuffix(id, "!")
		id = strings.TrimSuffix(id, ">")
	}

	if len(id) < 17 || len(id) > 20 {
		return "", false
	}
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		return "", false
	}

	return id, true
}

func UnBanUser(db *gorm.DB) func(d *discordgo.Session, m *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == d.State.User.ID {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandUnbanUser) {
			args := strings.Fields(m.Content)
			if len(args) < 2 {
				_, err := d.ChannelMessageSend(m.ChannelID, "Wrong number of arguments use >unban userid or >unban @UserPing")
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
			if targetID == m.Author.ID {
				_, err := d.ChannelMessageSend(m.ChannelID, "You can't unban yourself [baka](https://klipy.com/gifs/nanami-aoyama-nanami).")
				if err != nil {
					log.Println(err)
					return
				}
				return
			}
			if targetID == d.State.User.ID {
				_, err := d.ChannelMessageSend(m.ChannelID, "You can't unban the bot.")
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
				_, err := d.ChannelMessageSend(m.ChannelID, "User are not banned")
				if err != nil {
					log.Println(err)
					return
				}
				return
			}

			if !storage.IsUserBanned(db, targetID) {
				_, err := d.ChannelMessageSend(m.ChannelID, "User is not banned")
				if err != nil {
					log.Println(err)
					return
				}
				return
			}

			if config.IsAdmin(d, targetID, m.ChannelID) {
				_, err := d.ChannelMessageSend(m.ChannelID, "You can't unban admins [baka](https://klipy.com/gifs/nanami-aoyama-nanami)")
				if err != nil {
					log.Println(err)
					return
				}
			}

			err := storage.UnBanUser(db, targetID)
			if err != nil {
				log.Println(err)
				return
			}

			err = storage.PardonUser(db, targetID)
			if err != nil {
				log.Println(err)
				return
			}

			err = Filters.RemoveOffTopicOnlyRole(d, m.GuildID, targetID)
			if err != nil {
				log.Println(err)
				return
			}

			if err != nil {
				log.Println(err)
				_, err2 := d.ChannelMessageSend(m.ChannelID, "User has been unbanned, but history wasn't cleared.")
				if err2 != nil {
					log.Println(err2)
					return
				}
				return
			}

			_, err = d.ChannelMessageSend(m.ChannelID, "User has been unbanned.")
			if err != nil {
				log.Println(err)
				return
			}
			_, err = d.ChannelMessageSend(cfg.LogChannelId, m.Author.Username+" unbanned user "+"<@"+targetID+">")
			if err != nil {
				log.Println(err)
				return
			}

		}
	}

}
