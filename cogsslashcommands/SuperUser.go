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

func SuperUserToggle(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}
		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name == cfg.CommandSuperUserToggle {
			if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
				return
			}

			if !filters.IsAdminFilterSlashCommands(i.ChannelID, d, i.Member.User.ID, i) {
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
						Content: "Wrong use of command, /superuser userID or  /superuser @UserPing",
					},
				})
				if err != nil {
					log.Println(err)
					return
				}
				return
			}
			if !filters.CreateUserFilterSlashCommands(db, i.ChannelID, d, userOpt.UserValue(d).ID, i) {
				return
			}

			if config.IsBanned(db, userOpt.UserValue(d).ID) {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "User is banned, first unban them to give them superUser",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					log.Println(err)
					return
				}
				return
			}

			if config.IsAdmin(d, userOpt.UserValue(d).ID, i.ChannelID) {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "You not allowed to superuserAdmin",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					log.Println(err)
					return
				}
				return
			}

			toggle, err := storage.SuperUserToggle(db, userOpt.UserValue(d).ID)
			if err != nil {
				log.Println(err)
				return
			}

			if toggle {
				err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "User is now superUser",
					},
				})
				if err2 != nil {
					log.Println(err2)
					return
				}
			} else {
				err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "User is no longer superUser",
					},
				})
				if err2 != nil {
					log.Println(err2)
					return
				}
			}

			return
		}

	}
}
