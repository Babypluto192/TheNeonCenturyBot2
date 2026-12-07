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

func FilterToggle(db *gorm.DB) func(*discordgo.Session, *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandFilterToggle) {
			if !Filters.AntiBotFilter(d, m.Author.ID) {
				return
			}

			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}

			if !Filters.IsAdminFilter(m.ChannelID, d, m.Author.ID) {
				return
			}

			toggle, err := storage.AllowFilterToggle(db, m.ChannelID)
			if err != nil {
				log.Println(err)
				return
			}

			if toggle {
				_, err2 := d.ChannelMessageSend(m.ChannelID, "Filter has been enabled.")
				if err2 != nil {
					log.Println(err)
					return
				}
			} else {
				_, err = d.ChannelMessageSend(m.ChannelID, "Filter has been disabled.")
				if err != nil {
					log.Println(err)
					return
				}
			}

			return

		}
	}
}
