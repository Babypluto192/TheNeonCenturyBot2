package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func DeleteMessageUnlessItsCommand(d *discordgo.Session, m *discordgo.MessageCreate) {
	if !Filters.AntiBotFilter(d, m.Author.ID) {
		return
	}
	cfg := config.Get()
	if m.ChannelID != cfg.ChannelToDeleteMessages {
		return
	}

	if config.IsAdmin(d, m.Author.ID, m.ChannelID) {
		return
	}

	for _, command := range config.BuildSlashCommands(cfg) {
		if strings.HasPrefix(m.Content, cfg.CommandPrefix+command.Name) {
			return
		}
	}

	if err := d.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
		log.Printf("Error deleting message: %v", err)
	}
}
