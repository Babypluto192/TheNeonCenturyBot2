package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"log"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func ReloadLoreSlash(db *gorm.DB) func(d *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name == cfg.CommandReloadLore {
			if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
				return
			}

			if !filters.IsAdminFilterSlashCommands(i.ChannelID, d, i.Member.User.ID, i) {
				return
			}

			config.ResetDocumentCache()

			err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Lore reloaded",
				},
			})
			if err != nil {
				log.Println(err)
				return
			}
			return
		}
	}

}
