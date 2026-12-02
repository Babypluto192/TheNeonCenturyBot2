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
			err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: ".[Nerd Already Banned](https://klipy.com/gifs/gun-anime-4)",
				},
			})
			if err != nil {
				return
			}
			return
		}

		if !config.IsAdmin(d, i.Member.User.ID, i.ChannelID) {
			err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "You not allowed to ban anyone",
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})
			if err != nil {
				log.Println(err)
				return
			}
			return
		}

		if config.IsAdmin(d, parts[1], i.ChannelID) {
			err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "You can't ban admin [baka](https://klipy.com/gifs/nanami-aoyama-nanami)",
				},
			})
			if err != nil {
				log.Println(err)
				return
			}
		}

		err := storage.BanUser(db, parts[1])
		if err != nil {
			log.Println(err)
			return
		}

		err = d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: ".[Nerd Eliminated](https://klipy.com/gifs/tsundere-girl)",
			},
		})
		if err != nil {
			log.Println(err)
			return
		}

	}

}
