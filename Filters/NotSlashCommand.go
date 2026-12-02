package Filters

import "github.com/bwmarrin/discordgo"

func FilterNotSlashCommand(i *discordgo.InteractionCreate) bool {
	if i.Type != discordgo.InteractionApplicationCommand {
		return false
	}
	return true
}
