package Filters

import (
	"TheNeonCenturyBot2/config"

	"github.com/bwmarrin/discordgo"
)

func AddOffTopicOnlyRole(d *discordgo.Session, GuildID, userId string) error {
	cfg := config.Get()
	err := d.GuildMemberRoleAdd(GuildID, userId, cfg.OffTopicOnlyRoleID)
	if err != nil {
		return err
	}
	return nil
}
