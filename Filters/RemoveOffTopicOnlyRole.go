package Filters

import (
	"TheNeonCenturyBot2/config"

	"github.com/bwmarrin/discordgo"
)

func RemoveOffTopicOnlyRole(d *discordgo.Session, GuildID, userId string) error {
	err := d.GuildMemberRoleRemove(GuildID, userId, config.OffTopicOnlyRoleID)
	if err != nil {
		return err
	}
	return nil
}
