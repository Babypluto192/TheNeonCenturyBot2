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

func PardonUserSlash(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name == cfg.CommandPardonUser {
			if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
				return
			}

			if !filters.CreateUserFilterSlashCommands(db, i.ChannelID, d, i.Member.User.ID, i) {
				return
			}

			opts := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(data.Options))
			for _, o := range data.Options {
				opts[o.Name] = o
			}

			userOpt, ok := opts["user"]
			if !ok {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Wrong use of command, /pardon_user userID or  /pardon_user @UserPing",
					},
				})
				if err != nil {
					log.Println(err)
					return
				}
				return
			}
			if !filters.IsAdminFilterSlashCommands(i.ChannelID, d, i.Member.User.ID, i) {
				return
			}
			if !filters.CreateUserFilterSlashCommands(db, i.ChannelID, d, userOpt.UserValue(d).ID, i) {
				return
			}
			err := storage.PardonUser(db, userOpt.UserValue(d).ID)
			if err != nil {
				log.Println(err)
				return
			}
			err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "User sins been forgiven",
				},
			})
			if err2 != nil {
				return
			}

			return
		}

	}
}
