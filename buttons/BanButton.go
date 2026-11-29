package buttons

import (
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func BanButton(db *gorm.DB) func(d *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionMessageComponent {
			return
		}

		parts := strings.Split(i.MessageComponentData().CustomID, ":")
		if len(parts) != 2 || parts[0] != "ban_button" {
			return
		}

		if config.IsBanned(db, parts[1]) {
			d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: ".[Nerd Already Banned](https://klipy.com/gifs/gun-anime-4)",
				},
			})
			return
		}

		if config.IsAdmin(d, i.GuildID, i.User.ID) {
			return
		}

		d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: ".[Nerd Eliminated](https://klipy.com/gifs/tsundere-girl)",
			},
		})

		err := storage.BanUser(db, parts[1])
		if err != nil {
			log.Println(err)
			return
		}

	}

}
