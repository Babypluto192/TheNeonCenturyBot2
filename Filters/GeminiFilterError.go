package Filters

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func GeminiFilterError(channelId string, d *discordgo.Session, filteredQuestion string) bool {
	if filteredQuestion == "" {
		log.Println("Something went wrong with filter")
		_, err := d.ChannelMessageSend(channelId, "Something went wrong with filter, try again later")
		if err != nil {
			return false
		}
		return false
	}
	return true
}
