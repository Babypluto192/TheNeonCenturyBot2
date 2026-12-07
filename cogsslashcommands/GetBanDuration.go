package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func GetUserBanDurationSlashCommands(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name == cfg.CommandGetUserBanDuration {
			if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
				return
			}

			opts := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(data.Options))
			for _, o := range data.Options {
				opts[o.Name] = o
			}

			userOpt, ok := opts["user"]
			if !ok {
				if !config.IsBanned(db, i.Member.User.ID) {
					err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "You are not banned",
							Flags:   discordgo.MessageFlagsEphemeral,
						},
					})
					if err != nil {
						log.Println(err)
						return
					}
					return
				}
				duration, err := storage.GetUserBanDuration(db, i.Member.User.ID)
				if err != nil {
					return
				}
				err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "You banned for " + fmt.Sprintf("%s", duration),
					},
				})
				if err2 != nil {
					return
				}
				return
			}
			if !filters.CreateUserFilterSlashCommands(db, i.ChannelID, d, userOpt.UserValue(d).ID, i) {
				return
			}
			if !filters.IsAdminFilterSlashCommands(i.ChannelID, d, i.Member.User.ID, i) {
				return
			}
			log.Println(config.IsBanned(db, userOpt.UserValue(d).ID))

			if !config.IsBanned(db, userOpt.UserValue(d).ID) {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "User are not banned",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					log.Println(err)
					return
				}
				return
			}
			duration, err := storage.GetUserBanDuration(db, userOpt.UserValue(d).ID)
			if duration == 0 {
				err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "User banned permanently",
					},
				})
				if err2 != nil {
					return
				}
			}
			if err != nil {
				return
			}
			err2 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "User banned for " + fmt.Sprintf("%s", duration),
				},
			})
			if err2 != nil {
				return
			}

			return
		}

	}
}
