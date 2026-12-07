package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/boterrors"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"errors"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func UnBanUserSlash(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Member == nil || i.Member.User == nil {
			return
		}

		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name != cfg.CommandUnbanUser {
			return
		}

		reply := func(msg string, ephemeral bool) {
			respData := &discordgo.InteractionResponseData{
				Content: msg,
			}
			if ephemeral {
				respData.Flags = discordgo.MessageFlagsEphemeral
			}
			if err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: respData,
			}); err != nil {
				log.Println("BanUserSlash respond error:", err)
			}
		}

		if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
			return
		}

		if !Filters.IsChannelAllowedFilter(db, i.ChannelID, d) {
			reply("This command is not allowed in this channel", true)
			return
		}

		opts := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(data.Options))
		for _, o := range data.Options {
			opts[o.Name] = o
		}

		userOpt, ok := opts["user"]
		if !ok {
			reply("User option is required.", true)
			return
		}
		targetUser := userOpt.UserValue(d)

		if targetUser.ID == i.Member.User.ID {
			reply("You can't unban yourself [baka](https://klipy.com/gifs/nanami-aoyama-nanami)", true)
			return
		}

		if targetUser.ID == d.State.User.ID {
			reply("You can't unban bot [baka](https://klipy.com/gifs/nanami-aoyama-nanami)", true)
			return
		}

		if config.IsAdmin(d, targetUser.ID, i.ChannelID) {
			reply("You can't unban admins [baka](https://klipy.com/gifs/nanami-aoyama-nanami)", true)
			return
		}

		if !config.IsBanned(db, targetUser.ID) {
			reply("User is not banned", true)
			return
		}

		if err := storage.UnBanUser(db, targetUser.ID); err != nil {
			switch {
			case errors.Is(err, boterrors.CantUnbanAdmin):
				reply("You are not allowed to unban admins.", true)
			case errors.Is(err, boterrors.UserIsNotBanned):
				reply("User is not banned.", true)
			default:
				log.Println("BanUser error:", err)
				reply("Failed to ban user.", true)
			}
			return
		}

		err := storage.PardonUser(db, targetUser.ID)
		if err != nil {
			log.Println(err)
			return
		}

		err = Filters.RemoveOffTopicOnlyRole(d, i.GuildID, targetUser.ID)
		if err != nil {
			log.Println(err)
			return
		}

		reply(fmt.Sprintf("User <@%s> has been unbanned", targetUser.ID), false)

		logMsg := fmt.Sprintf("%s unbanned user <@%s>", i.Member.User.Username, targetUser.ID)
		if _, err := d.ChannelMessageSend(cfg.LogChannelId, logMsg); err != nil {
			log.Println("LogChannelId send error:", err)
		}
	}
}
