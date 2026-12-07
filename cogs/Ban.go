package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/boterrors"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func BanUser(db *gorm.DB) func(d *discordgo.Session, m *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if !Filters.AntiBotFilter(d, m.Author.ID) {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandBanUser) {
			args := strings.Fields(m.Content)
			if len(args) < 2 {
				d.ChannelMessageSend(m.ChannelID, "Wrong number of arguments use >ban userid or >ban @UserPing")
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
				d.ChannelMessageSend(m.ChannelID, "Wrong user id.")
				return
			}
			if targetID == m.Author.ID {
				d.ChannelMessageSend(m.ChannelID, "You can't ban yourself [baka](https://klipy.com/gifs/nanami-aoyama-nanami)")
				return
			}
			if targetID == d.State.User.ID {
				d.ChannelMessageSend(m.ChannelID, "You can't ban the bot.")
				return
			}
			if !storage.IsUserExist(db, targetID) {
				isAdmin := config.IsAdmin(d, targetID, m.ChannelID)
				storage.AddUser(db, targetID, false, isAdmin)
				if isAdmin {
					d.ChannelMessageSend(m.ChannelID, "You are not allowed to ban admins.")
					return
				}
			}
			if config.IsBanned(db, targetID) {
				d.ChannelMessageSend(m.ChannelID, "User already banned")
				return
			}

			if _, err := d.User(targetID); err != nil {
				d.ChannelMessageSend(m.ChannelID, "This user probably doesn't exists lol")
				return
			}

			durationText := "Permanently"
			if len(args) > 2 {
				duration, err := Filters.GetBanDuration(args[2])

				if errors.Is(err, boterrors.WrongDurationProvided) {
					d.ChannelMessageSend(m.ChannelID, "You provided wrong duration use 15s - for seconds, 15m for minutes, 15h for hours,15d for days, 15w for weeks")
					return
				}
				if duration > 0 {
					durationText = fmt.Sprintf("for %s", duration)
				}
				err2 := storage.BanUser(db, targetID, duration)
				if err2 != nil {
					log.Println(err2)
					return
				}

			} else {
				err := storage.BanUser(db, targetID)
				if err != nil {
					log.Println(err)
					return
				}
			}
			err := Filters.AddOffTopicOnlyRole(d, m.GuildID, targetID)
			if err != nil {
				return
			}
			_, err = d.ChannelMessageSend(m.ChannelID, "User has been banned. Ban time: "+durationText)
			if err != nil {
				log.Println(err)
				return
			}
			_, err = d.ChannelMessageSend(cfg.LogChannelId, m.Author.Username+" banned user"+"<@"+targetID+">")
			if err != nil {
				log.Println(err)
				return
			}
			return
		}
	}

}
