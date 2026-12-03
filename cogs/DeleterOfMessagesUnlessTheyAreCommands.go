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

	if m.ChannelID != config.ChannelToDeleteMessages {
		return
	}

	if config.IsAdmin(d, m.Author.ID, m.ChannelID) {
		return
	}

	for _, command := range config.SlashCommands {
		if strings.HasPrefix(m.Content, "/"+command.Name) {
			break
			return
		}
		if strings.HasPrefix(m.Content, config.CommandPrefix+command.Name) {
			break
			return
		}
	}

	if err := d.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
		log.Fatalf("Error deleting message: %v", err)
	}
}
