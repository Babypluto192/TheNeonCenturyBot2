package Filters

import (
	"TheNeonCenturyBot2/config"

	"github.com/bwmarrin/discordgo"
)

func AddOffTopicOnlyRole(d *discordgo.Session, GuildID, userId string) error {
	err := d.GuildMemberRoleAdd(GuildID, userId, config.OffTopicOnlyRoleID)
	if err != nil {
		return err
	}
	return nil
}
