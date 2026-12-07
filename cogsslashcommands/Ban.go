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
	"time"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func BanUserSlash(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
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
		if data.Name != cfg.CommandBanUser {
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

		if !filters.IsAdminFilterSlashCommands(i.ChannelID, d, i.Member.User.ID, i) {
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
		if targetUser == nil {
			reply("User not found", true)
			return
		}

		if targetUser.ID == i.Member.User.ID {
			reply("You can't ban yourself [baka](https://klipy.com/gifs/nanami-aoyama-nanami)", true)
			return
		}

		if targetUser.ID == d.State.User.ID {
			reply("You can't ban bot [baka](https://klipy.com/gifs/nanami-aoyama-nanami)", true)
			return
		}
		if !filters.CreateUserFilterSlashCommands(db, i.ChannelID, d, targetUser.ID, i) {
			return
		}

		if config.IsBanned(db, targetUser.ID) {
			reply("User is already banned.", true)
			return
		}

		var banDuration time.Duration
		if durOpt, ok := opts["duration"]; ok {
			parsed, err := Filters.GetBanDuration(durOpt.StringValue())
			if err != nil {
				reply("Invalid duration format. Use e.g. `30s`, `15m`, `2h`, `7d`, or `perm`.", true)
				return
			}
			banDuration = parsed
		}

		if err := storage.BanUser(db, targetUser.ID, banDuration); err != nil {
			switch {
			case errors.Is(err, boterrors.CantBanAdmin):
				reply("You are not allowed to ban admins.", true)
			case errors.Is(err, boterrors.UserIsAlreadyBanned):
				reply("User is already banned.", true)
			default:
				log.Println("BanUser error:", err)
				reply("Failed to ban user.", true)
			}
			return
		}

		durationText := "permanently"
		if banDuration > 0 {
			durationText = fmt.Sprintf("Ban duration: %s", banDuration)
		}

		reply(fmt.Sprintf("User <@%s> has been banned %s.", targetUser.ID, durationText), false)
		err := Filters.AddOffTopicOnlyRole(d, i.GuildID, targetUser.ID)
		if err != nil {
			log.Println("BanUserSlash add off topic role error:", err)
			reply("Failed to add off topic role to the bot.", true)
		}
		logMsg := fmt.Sprintf("%s banned user <@%s> (%s)", i.Member.User.Username, targetUser.ID, durationText)
		if _, err2 := d.ChannelMessageSend(cfg.LogChannelId, logMsg); err != nil {
			log.Println("LogChannelId send error:", err2)
		}
	}
}
