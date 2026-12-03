package cogs

import (
	"TheNeonCenturyBot2/storage"
	"log"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func ReactionRoleAdd(db *gorm.DB) func(*discordgo.Session, *discordgo.MessageReactionAdd) {
	return func(d *discordgo.Session, r *discordgo.MessageReactionAdd) {
		if r.UserID == d.State.User.ID {
			return
		}

		rr, err := storage.GetReactionRole(db, r.MessageID, r.Emoji.APIName())
		if err != nil {
			log.Println(err)
			return
		}

		err = d.GuildMemberRoleAdd(r.GuildID, r.UserID, rr.RoleId)
		if err != nil {
			log.Println(err)
			return
		}
		return
	}
}

func ReactionRoleRemove(db *gorm.DB) func(*discordgo.Session, *discordgo.MessageReactionRemove) {
	return func(d *discordgo.Session, r *discordgo.MessageReactionRemove) {
		if r.UserID == d.State.User.ID {
			return
		}
		rr, err := storage.GetReactionRole(db, r.MessageID, r.Emoji.APIName())
		if err != nil {
			log.Println(err)
			return
		}
		err = d.GuildMemberRoleRemove(r.GuildID, r.UserID, rr.RoleId)
		if err != nil {
			log.Println(err)
			return
		}
		return
	}
}
