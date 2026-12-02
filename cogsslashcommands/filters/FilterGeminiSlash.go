package filters

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func GeminiFilterErrorSlashCommands(d *discordgo.Session, filteredQuestion string, i *discordgo.InteractionCreate) bool {
	if filteredQuestion == "" {
		log.Println("Something went wrong with filter")
		err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Something went wrong with filter, try again later.",
			},
		})
		if err != nil {
			return false
		}
		return false
	}
	return true
}
