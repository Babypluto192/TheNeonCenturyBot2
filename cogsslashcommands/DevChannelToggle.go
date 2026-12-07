package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"log"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func DevChannelToggleSlash(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()

		if data.Name == cfg.CommandDevChannelToggle {

			if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
				return
			}

			if !filters.IsAdminFilterSlashCommands(i.ChannelID, d, i.Member.User.ID, i) {
				return
			}

			toggle, err := storage.DevChannelToggle(db, i.ChannelID)
			if err != nil {
				log.Println(err)
				return
			}

			if toggle {
				err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "This channel now is dev channel",
					},
				})
				if err2 != nil {
					log.Println(err)
					return
				}
			} else {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "This channel is not a dev channel now",
					},
				})
				if err != nil {
					log.Println(err)
					return
				}
			}

			return

		}
	}
}
