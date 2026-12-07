package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"strconv"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func GetUserReputationSlashCommands(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name == cfg.CommandGetUserReputation {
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
				reputation, err := storage.GetUserReputation(db, i.Member.User.ID)
				if err != nil {
					return
				}
				err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Your reputation is " + strconv.Itoa(reputation),
					},
				})
				if err2 != nil {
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
			reputation, err := storage.GetUserReputation(db, userOpt.UserValue(d).ID)
			if err != nil {
				return
			}
			err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "User reputation is " + strconv.Itoa(reputation),
				},
			})
			if err2 != nil {
				return
			}

			return
		}

	}
}
