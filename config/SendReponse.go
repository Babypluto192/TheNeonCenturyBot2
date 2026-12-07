package config

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func SendResponseFromBot(response, channelID string, d *discordgo.Session) {
	cfg := Get()
	limit := cfg.DiscordSymbolsLimit
	responseMessage := []rune(response)
	for i := 0; i < len(responseMessage); i += limit {
		end := min(i+limit, len(responseMessage))
		if _, err := d.ChannelMessageSend(channelID, string(responseMessage[i:end])); err != nil {
			log.Println("ChannelMessageSend error:", err)
			return
		}
	}
}
