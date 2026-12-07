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

func DisAllowChannel(db *gorm.DB) func(d *discordgo.Session, m *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == d.State.User.ID {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandDisallowChannelNew) {
			if !Filters.IsAdminFilter(m.ChannelID, d, m.Author.ID) {
				return
			}
			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}
			err := storage.DisAllowChannel(db, m.ChannelID)
			if err != nil {
				log.Println(err)
				return
			}
			_, err = d.ChannelMessageSend(m.ChannelID, "This channel is now disallowed")
			if err != nil {
				log.Println(err)
				return
			}
		}
	}
}
