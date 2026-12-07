package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func Format(cmd *discordgo.ApplicationCommand) string {
	var b strings.Builder

	b.WriteString("`/")
	b.WriteString(cmd.Name)

	for _, opt := range cmd.Options {
		if opt.Required {
			fmt.Fprintf(&b, " <%s>", opt.Name)
		} else {
			fmt.Fprintf(&b, " [%s]", opt.Name)
		}
	}

	b.WriteString("`")
	if cmd.Description != "" {
		b.WriteString(" - ")
		b.WriteString(cmd.Description)
	}
	return b.String()
}

func HelpEmbed(d *discordgo.Session, isAdmin bool) *discordgo.MessageEmbed {
	var userComands, adminComands []string
	cfg := config.Get()
	for _, cmd := range config.BuildSlashCommands(cfg) {
		command := Format(cmd)
		if cmd.DefaultMemberPermissions != nil {
			adminComands = append(adminComands, command)
		} else {
			userComands = append(userComands, command)
		}
	}

	fields := []*discordgo.MessageEmbedField{}

	if len(userComands) > 0 {
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:  "Commands",
			Value: strings.Join(userComands, "\n"),
		})
	}

	if isAdmin && len(adminComands) > 0 {
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:  "Admin Commands",
			Value: strings.Join(adminComands, "\n"),
		})
	}

	return &discordgo.MessageEmbed{
		Title:       d.State.User.Username,
		Description: fmt.Sprintf("Use `/` slash commands or `%s` prefix, if arg is in <> it's required to be filled, if it's in [] it's optional", cfg.CommandPrefix),
		Color:       0x5b209a,
		Fields:      fields,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: d.State.User.AvatarURL(""),
		},
	}
}

func Help(d *discordgo.Session, m *discordgo.MessageCreate) {
	if !Filters.AntiBotFilter(d, m.Author.ID) {
		return
	}
	cfg := config.Get()
	if strings.HasPrefix(m.Content, cfg.CommandPrefix+cfg.CommandHelp) {

		isAdmin := config.IsAdmin(d, m.Author.ID, m.ChannelID)
		if _, err := d.ChannelMessageSendEmbed(m.ChannelID, HelpEmbed(d, isAdmin)); err == nil {
			log.Println("Send Help Embed")
		}
	}

}
