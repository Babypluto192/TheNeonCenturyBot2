package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"log"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func SendMessageToGetRole(db *gorm.DB) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()
		cfg := config.Get()
		if data.Name == cfg.CommandSendGetRoleMessage {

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

			roleOpt, ok := opts["role"]
			if !ok {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "You need to specify a role",
					},
				})
				if err != nil {
					log.Print(err)
					return
				}
				return
			}
			role := roleOpt.RoleValue(d, i.GuildID)
			if role == nil {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Role is not found",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					return
				}
				return
			}
			messageOpt, ok := opts["message"]
			if !ok {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "You need to specify a message",
					},
				})
				if err != nil {
					log.Print(err)
					return
				}
				return
			}
			emojiOpt, ok := opts["emoji"]
			if !ok {
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "You need to specify a emoji",
					},
				})
				if err != nil {
					log.Print(err)
					return
				}
				return
			}
			channel := i.ChannelID
			if channelOPT, ok := opts["channel"]; ok && channelOPT != nil {
				ch := channelOPT.ChannelValue(d)
				if ch != nil {
					channel = ch.ID
				}
			}

			var customEmojiRe = regexp.MustCompile(`^<a?:([a-zA-Z0-9_]+:[0-9]+)>$`)

			emoji := strings.TrimSpace(emojiOpt.StringValue())
			if match := customEmojiRe.FindStringSubmatch(emoji); len(match) == 2 {
				emoji = match[1]
			}

			sentMsg, err := d.ChannelMessageSend(channel, messageOpt.StringValue())
			if err != nil {
				log.Print(err)
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Send message failed",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					return
				}
				return
			}

			if err := d.MessageReactionAdd(channel, sentMsg.ID, emoji); err != nil {
				log.Println("SendMessageToGetRole: Reaction error: ", err)
				_ = d.ChannelMessageDelete(sentMsg.ChannelID, sentMsg.ID)
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Sorry something went wrong",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					return
				}
				return
			}

			err = storage.AddReactionRole(db, i.GuildID, channel, sentMsg.ID, role.ID, emoji)
			if err != nil {
				log.Print(err)
				err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Sorry something went wrong while saving to db",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				if err != nil {
					return
				}
				return
			}

			err = d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Reaction role message sent",
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})

		}

	}
}
