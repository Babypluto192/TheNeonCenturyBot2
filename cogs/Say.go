package cogs

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"bytes"
	"log"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
	"github.com/revrost/go-openrouter"
	"github.com/sashabaranov/go-openai"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

func Say(db *gorm.DB, ai *genai.Client, clients []*openrouter.Client, nvidiaAPiClient *openai.Client) func(*discordgo.Session, *discordgo.MessageCreate) {
	return func(d *discordgo.Session, m *discordgo.MessageCreate) {
		if !Filters.AntiBotFilter(d, m.Author.ID) {
			return
		}
		cfg := config.Get()
		cmd := cfg.CommandPrefix + cfg.CommandSpeak
		if !strings.HasPrefix(m.Content, cmd) {
			return
		}
		rest, ok := strings.CutPrefix(strings.TrimSpace(m.Content), cmd)
		if !ok {
			_, err := d.ChannelMessageSend(m.ChannelID, "Wrong use of command >ask question")
			if err != nil {
				return
			}
			return
		}

		if rest != "" {
			r, _ := utf8.DecodeRuneInString(rest)
			if !unicode.IsSpace(r) {
				return
			}
		}
		voice, question, err := config.ParseVoiceFlag(rest)
		if question == "" {
			_, err := d.ChannelMessageSend(m.ChannelID, "Wrong number of arguments, use "+cmd+" question")
			if err != nil {
				return
			}
			return
		}
		voice = strings.ToLower(voice)
		if !Filters.IsChannelAllowedFilter(db, m.ChannelID, d) {
			return
		}

		_, err2 := d.ChannelMessageSendComplex(cfg.LogChannelId, &discordgo.MessageSend{
			Content: m.Author.Username + " asks " + question,
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.Button{
							CustomID: "ban_button:" + m.Author.ID,
							Label:    "Ban this User",
							Style:    discordgo.DangerButton,
						},
					},
				},
			},
		})
		if err2 != nil {
			return
		}

		if !Filters.CreateUserFilter(db, m.ChannelID, d, m.Author.ID) {
			return
		}
		if !Filters.IsUserBannedFilter(db, m.Author.ID, d, m.ChannelID) {
			return
		}
		if !Filters.AutoBanFilter(db, m.ChannelID, d, m.Author.ID, m.GuildID) {
			return
		}
		config.SyncUsername(db, m.Author.ID, m.Author.Username)
		doc, err := config.GetCachedDocument()
		if err != nil {
			log.Println(err)
			return
		}
		prompt := cfg.TNCBotPrompt
		isSuperUser, err3 := storage.IsUserSuper(db, m.Author.ID)
		isAdmin := config.IsAdmin(d, m.Author.ID, m.ChannelID)
		if err3 != nil {
			log.Println(err3)
			return
		}

		if storage.IsDevChannel(db, m.ChannelID) || isSuperUser || isAdmin {
			prompt = cfg.TNCBotPromptDevServer
		}

		if !storage.IsChanelFiltered(db, m.ChannelID) || isSuperUser || isAdmin {
			log.Println(m.Author.Username, "asks", question)
			stopTyping := startTyping(d, m.ChannelID)
			response := config.GenerateResponse(m.GuildID, question, clients, prompt, nvidiaAPiClient)
			stopTyping()
			tts, err := config.TTS(response, clients, voice)
			if err != nil {
				log.Println("TTS error:", err)
			}
			_, err = d.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
				Content: "Audio Summarization of lore",
				Files: []*discordgo.File{
					{
						Name:        "lore.mp3",
						ContentType: "audio/mpeg",
						Reader:      bytes.NewReader(tts),
					},
				},
			})
			if err != nil {
				log.Println("ChannelMessageSendComplex error:", err)
			}
			return
		}

		userFilteredQuestion := config.GeminiFitler(ai, cfg.FilterPrompt, question, doc)
		if strings.Contains(userFilteredQuestion, "NO_LORE") {
			_, err4 := d.ChannelMessageSend(m.ChannelID, "Country you ask lore for currently is not mentioned in the lore. Please contact developers if you think this should be fixed")
			if err4 != nil {
				return
			}
			return
		}

		if !Filters.GeminiFilterError(m.ChannelID, d, userFilteredQuestion) {
			return
		}

		log.Println("Filter answer:", userFilteredQuestion)

		isAllowed, err3 := Filters.FilterJailBreakAttempt(db, userFilteredQuestion, m.Author.ID)
		if err3 != nil {
			log.Println("FilterJailBreakAttempt error:", err3)
			_, err = d.ChannelMessageSend(m.ChannelID, "Something went wrong while filtering")
			if err != nil {
				log.Println("FilterJailBreakAttempt error:", err)
				return
			}
			return
		}
		if !isAllowed {
			_, err = d.ChannelMessageSend(m.ChannelID, "Your question is not related to lore")
			if err != nil {
				log.Println("FilterJailBreakAttempt error:", err)
				return
			}
			return
		}

		log.Println(m.Author.Username, "asks", question)
		stopTyping := startTyping(d, m.ChannelID)
		response := config.GenerateResponse(m.GuildID, question, clients, prompt, nvidiaAPiClient)
		stopTyping()
		tts, err := config.TTS(response, clients, voice)
		if err != nil {
			log.Println("TTS error:", err)
		}
		_, err = d.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
			Content: "Audio Summarization of lore",
			Files: []*discordgo.File{
				{
					Name:        "lore.mp3",
					ContentType: "audio/mpeg",
					Reader:      bytes.NewReader(tts),
				},
			},
		})
		if err != nil {
			log.Println("ChannelMessageSendComplex error:", err)
		}
		return
	}
}
