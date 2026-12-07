package filters

import (
	"TheNeonCenturyBot2/config"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func SendResponseFromBotSlash(response string, i *discordgo.InteractionCreate, d *discordgo.Session) {
	if strings.TrimSpace(response) == "" {
		msg := "Empty response from AI."
		if _, err := d.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &msg,
		}); err != nil {
			log.Println("InteractionResponseEdit error:", err)
		}
		return
	}
	cfg := config.Get()
	limit := cfg.DiscordSymbolsLimit
	responseMessage := []rune(response)
	for start := 0; start < len(responseMessage); start += limit {
		end := min(start+limit, len(responseMessage))
		chunk := string(responseMessage[start:end])

		if start == 0 {
			if _, err := d.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Content: &chunk,
			}); err != nil {
				log.Println("InteractionResponseEdit error:", err)
				return
			}
		} else {
			if _, err := d.ChannelMessageSend(i.ChannelID, chunk); err != nil {
				log.Println("ChannelMessageSend error:", err)
				return
			}
		}
	}
}
