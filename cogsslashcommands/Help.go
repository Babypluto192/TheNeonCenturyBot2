package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogs"
	"TheNeonCenturyBot2/config"
	"log"

	"github.com/bwmarrin/discordgo"
)

func HelpSlash(d *discordgo.Session, i *discordgo.InteractionCreate) {
	if !Filters.AntiBotFilter(d, i.Member.User.ID) {
		return
	}

	if !Filters.FilterNotSlashCommand(i) {
		return
	}

	data := i.ApplicationCommandData()
	cfg := config.Get()
	if data.Name == cfg.CommandHelp {
		isAdmin := config.IsAdmin(d, i.Member.User.ID, i.ChannelID)
		err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Embeds: []*discordgo.MessageEmbed{
					cogs.HelpEmbed(d, isAdmin),
				},
			},
		})
		if err != nil {
			log.Println(err)
			return
		}
	}

}
