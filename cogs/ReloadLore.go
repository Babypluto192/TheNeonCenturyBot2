package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func ReloadLore(db *gorm.DB) func(d *discordgo.Session, m *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if !Filters.AntiBotFilter(d, m.Author.ID) {
			return
		}
		cfg := config.Get()
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandReloadLore) {
			if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
				return
			}

			if !Filters.IsAdminFilter(m.ChannelID, d, m.Author.ID) {
				return
			}

			config.ResetDocumentCache()

			_, err := d.ChannelMessageSend(m.ChannelID, "Lore reloaded")
			if err != nil {
				log.Println(err)
				return
			}

			return

		}
	}
}
