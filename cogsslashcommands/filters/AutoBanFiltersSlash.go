package filters

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func AutoBanFilterSlashCommands(db *gorm.DB, channelId string, d *discordgo.Session, userId, guildID string, i *discordgo.InteractionCreate) bool {
	if !storage.IsUserExist(db, userId) {
		return true
	}

	if config.IsAdmin(d, userId, channelId) {
		return true
	}

	violations, err := storage.GetUserViolations(db, userId)
	if err != nil {
		log.Println("AutoBanFilter GetUserViolations error:", err)
		err = d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "There was an error getting the user data",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			log.Println("AutoBanFilter GetUserViolations error:", err)
			return false
		}
		return false
	}

	reputation, err := storage.GetUserReputation(db, userId)
	if err != nil {
		log.Println("AutoBanFilter GetUserReputation error:", err)
		err = d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "There was an error getting the user data",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			log.Println("AutoBanFilter GetUserReputation error:", err)
			return false
		}
		return false
	}

	banCount, err := storage.GetUserBanCount(db, userId)
	if err != nil {
		log.Println("AutoBanFilter GetUserBanCount error:", err)
		err = d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "There was an error getting the user data",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			log.Println("AutoBanFilter GetUserBanCount error:", err)
			return false
		}
		return false
	}

	if !config.BanMath(violations, reputation) {
		return true
	}

	banDuration := GetAutoBanDuration(banCount)
	if err := storage.BanUser(db, userId, banDuration); err != nil {
		log.Println("AutoBanFilter BanUser error:", err)
		return false
	}

	if err := Filters.AddOffTopicOnlyRole(d, guildID, userId); err != nil {
		log.Println("AutoBanFilter AddOffTopicOnlyRole error:", err)
	}

	if _, err := d.ChannelMessageSend(channelId, "You appear to be attempting to misuse the bot, you have been banned [bye byee](https://klipy.com/gifs/mai-sakurajima-rascal-does-not-dream-of-bunny-girl-senpai-3)"); err != nil {
		log.Println("AutoBanFilter channel send error:", err)
	}

	if _, err := d.ChannelMessageSend(config.LogChannelId, fmt.Sprintf("Bot banned user <@%s> for jailbreak attempt (duration: %s)", userId, banDuration)); err != nil {
		log.Println("AutoBanFilter log send error:", err)
	}

	return false
}

func GetAutoBanDuration(banCount int) time.Duration {
	switch banCount {
	case 0:
		return 15 * time.Minute
	case 1:
		return 30 * time.Minute
	case 2:
		return 2 * time.Hour
	case 3:
		return 6 * time.Hour
	case 4:
		return 24 * time.Hour
	case 5:
		return 7 * 24 * time.Hour
	default:
		return 0
	}
}
