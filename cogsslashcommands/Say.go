package cogsslashcommands

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/cogsslashcommands/filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"bytes"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/revrost/go-openrouter"
	"github.com/sashabaranov/go-openai"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

func SaySlash(db *gorm.DB, ai *genai.Client, clients []*openrouter.Client, nvidiaAPiClient *openai.Client) func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(d *discordgo.Session, i *discordgo.InteractionCreate) {
		if !Filters.AntiBotFilter(d, i.Member.User.ID) {
			return
		}

		if !Filters.FilterNotSlashCommand(i) {
			return
		}

		data := i.ApplicationCommandData()

		cfg := config.Get()
		if data.Name != cfg.CommandSpeak {
			return
		}

		if !filters.IsChannelAllowedFilterSlashCommands(db, i.ChannelID, d, i) {
			return
		}
		if !filters.CreateUserFilterSlashCommands(db, i.ChannelID, d, i.Member.User.ID, i) {
			return
		}
		if !filters.IsUserBannedFilter(db, i.Member.User.ID, d, i) {
			return
		}
		config.SyncUsername(db, i.Member.User.ID, i.Member.User.Username)
		var question string
		var voice string
		for _, o := range data.Options {
			if o.Name == "question" {
				question = strings.TrimSpace(o.StringValue())
			}
			if o.Name == "voice" {
				if v := o.StringValue(); config.IsValidVoice(v) {
					voice = v
				}

			}
		}

		if question == "" {
			if err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Question cannot be empty",
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			}); err != nil {
				log.Println("SaySlash empty question respond error:", err)
			}
			return
		}

		if err := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		}); err != nil {
			log.Println("SaySlash defer error:", err)
			return
		}

		editReply := func(msg string) {
			if _, err := d.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Content: &msg,
			}); err != nil {
				log.Println("SaySlash edit error:", err)
			}
		}

		if _, err := d.ChannelMessageSendComplex(cfg.LogChannelId, &discordgo.MessageSend{
			Content: i.Member.User.Username + " asks " + question,
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.Button{
							CustomID: "ban_button:" + i.Member.User.ID,
							Label:    "Ban this User",
							Style:    discordgo.DangerButton,
						},
					},
				},
			},
		}); err != nil {
			log.Println("SaySlash log channel error:", err)
		}

		if !filters.AutoBanFilterSlashCommands(db, i.ChannelID, d, i.Member.User.ID, i.GuildID, i) {
			return
		}

		doc, err := config.GetCachedDocument()
		if err != nil {
			log.Println("GetCachedDocument error:", err)
			editReply("Failed to load lore document.")
			return
		}

		prompt := cfg.TNCBotPrompt
		isSuperUser, err3 := storage.IsUserSuper(db, i.Member.User.ID)
		isAdmin := config.IsAdmin(d, i.Member.User.ID, i.ChannelID)
		if err3 != nil {
			log.Println(err3)
			return
		}
		if storage.IsDevChannel(db, i.ChannelID) || isSuperUser || isAdmin {
			prompt = cfg.TNCBotPromptDevServer
		}

		sendAudio := func() {
			log.Println(i.Member.User.Username, "asks", question)
			response := config.GenerateResponse(i.GuildID, question, clients, prompt, nvidiaAPiClient)
			if strings.TrimSpace(response) == "" {
				editReply("AI returned an empty response.")
				return
			}

			tts, err := config.TTS(response, clients, voice)
			if err != nil || len(tts) == 0 {
				log.Println("TTS error:", err)
				editReply("Failed to generate audio.")
				return
			}

			content := "Audio Summarization of lore"
			if _, err := d.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Content: &content,
				Files: []*discordgo.File{
					{
						Name:        "lore.mp3",
						ContentType: "audio/mpeg",
						Reader:      bytes.NewReader(tts),
					},
				},
			}); err != nil {
				log.Println("SaySlash audio edit error:", err)
			}
		}

		if !storage.IsChanelFiltered(db, i.ChannelID) || isSuperUser || isAdmin {
			sendAudio()
			return
		}

		userFilteredQuestion := config.GeminiFitler(ai, cfg.FilterPrompt, question, doc)

		if !filters.GeminiFilterErrorSlashCommands(d, userFilteredQuestion, i) {
			return
		}

		if strings.Contains(userFilteredQuestion, "NO_LORE") {
			err4 := d.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Country you ask lore for currently is not mentioned in the lore. Please contact developers if you think this should be fixed",
				},
			})
			if err4 != nil {
				return
			}
			return
		}

		log.Println("Filter answer:", userFilteredQuestion)

		isAllowed, err2 := Filters.FilterJailBreakAttempt(db, userFilteredQuestion, i.Member.User.ID)
		if err2 != nil {
			log.Println("FilterJailBreakAttempt error:", err2)
			editReply("Something went wrong while filtering.")
			return
		}
		if !isAllowed {
			editReply("Your question is not related to lore.")
			return
		}

		sendAudio()
	}
}
