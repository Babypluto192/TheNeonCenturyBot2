package config

import (
	"github.com/bwmarrin/discordgo"
)

var adminPerm int64 = discordgo.PermissionAdministrator
var guildOnlyContexts = []discordgo.InteractionContextType{
	discordgo.InteractionContextGuild,
}

var SlashCommands = []*discordgo.ApplicationCommand{
	{
		Name:                     CommandAllowChannelNew,
		Description:              "Allows you to use bot in this channel.",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
	},
	{
		Name:                     CommandDisallowChannelNew,
		Description:              "Disallows you to use bot in this channel.",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
	},
	{
		Name:                     CommandFilterToggle,
		Description:              "Allows you to toggle the channel filter. If filter enabled you won't be able to jailbreak bot",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
	},
	{
		Name:                     CommandDevChannelToggle,
		Description:              "Allows you to toggle the dev channel filter. If it's enabled ai will use stricter prompt",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
	},
	{
		Name:                     CommandReloadLore,
		Description:              "Reloads lore, it's automatically done every 5 minutes",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
	},
	{
		Name:        CommandHelp,
		Description: "Shows help message.",
	},
	{
		Name:                     CommandBanUser,
		Description:              "Bans a user",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "User to ban",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "duration",
				Description: "Duration to ban e.g: 1h, 15m (leave empty for permaban)",
				Required:    false,
			},
		},
	},
	{
		Name:                     CommandUnbanUser,
		Description:              "Unbans a user",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "User to unban",
				Required:    true,
			},
		},
	},
	{
		Name:        CommandAsk,
		Description: "Ask any question about the lore of the mod",
		Contexts:    &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "question",
				Description: "Question to ask",
				Required:    true,
			},
		},
	},
	{
		Name:        CommandSpeak,
		Description: "Ask any question about the lore of the mod, bot wil respond in mp3 audio",
		Contexts:    &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "question",
				Description: "Question to ask",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "voice",
				Description: "Voice of tts",
				Required:    false,
				Choices:     buildVoiceChoices(),
			},
		},
	},
	{
		Name:        CommandGetUserReputation,
		Description: "Send user reputation, only can send your reputation",
		Contexts:    &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "user whose reputation you want to see",
				Required:    false,
			},
		},
	},
	{
		Name:        CommandGetUserBanCount,
		Description: "Send user ban count, only can send your ban count",
		Contexts:    &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "user whose ban count you want to see",
				Required:    false,
			},
		},
	},
	{
		Name:                     CommandPardonUser,
		Description:              "Resets User violations",
		DefaultMemberPermissions: &adminPerm,
		Contexts:                 &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "user whose ban count you want to see",
				Required:    false,
			},
		},
	},
	{
		Name:        CommandGetUserBanDuration,
		Description: "Sends how long you banned for, only can send for your ban",
		Contexts:    &guildOnlyContexts,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "user whose ban duration you want to see",
				Required:    false,
			},
		},
	},
	{
		Name:                     CommandSuperUserToggle,
		Description:              "Makes user a superuser",
		Contexts:                 &guildOnlyContexts,
		DefaultMemberPermissions: &adminPerm,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "user who will become superuser",
				Required:    true,
			},
		},
	},
	{
		Name:                     CommandSendGetRoleMessage,
		Description:              "Send a message with reaction to get a role",
		Contexts:                 &guildOnlyContexts,
		DefaultMemberPermissions: &adminPerm,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "message",
				Description: "Message to send",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionRole,
				Name:        "role",
				Description: "Role for people to get",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "emoji",
				Description: "Emoji for reactions",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionChannel,
				Name:        "channel",
				Description: "Channel for message",
				Required:    false,
			},
		},
	},
}
