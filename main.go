package main

import (
	"TheNeonCenturyBot2/Filters"
	"TheNeonCenturyBot2/admin"
	"TheNeonCenturyBot2/buttons"
	"TheNeonCenturyBot2/cogs"
	"TheNeonCenturyBot2/cogsslashcommands"
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"github.com/revrost/go-openrouter"
	"github.com/sashabaranov/go-openai"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

func GeminiClient(geminiAPIKey string) (*genai.Client, error) {
	return genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  geminiAPIKey,
		Backend: genai.BackendGeminiAPI,
	})
}
func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	err3 := config.Load("config/config.json")
	if err3 != nil {
		log.Fatal("Error loading config: ", err3)
		return
	}
	db := storage.DbStart()

	token := os.Getenv("BOT_TOKEN")
	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	ai, err := GeminiClient(geminiAPIKey)
	if err != nil {
		log.Fatal("Gemini error: ", err)
	}

	if token == "" {
		log.Fatal("BOT_TOKEN environment variable not set")
	}
	clients := MainAI()
	NvidiaClient := NvidiaApiClient()

	discord, err2 := discordgo.New("Bot " + token)
	if err2 != nil {
		log.Fatal("Error creating Discord session: ", err2)
	}
	LoadCogs(discord, db, ai, clients, NvidiaClient)

	err = discord.Open()
	if err != nil {
		log.Fatal("Error opening Discord session: ", err)
	}
	defer func(discord *discordgo.Session) {
		err := discord.Close()
		if err != nil {
			log.Fatal("Error closing Discord session: ", err)
		}
	}(discord)
	cfg := config.Get()

	err = discord.UpdateCustomStatus(cfg.BotStatusString)
	Filters.StartAutoUnbaner(db, discord, os.Getenv("PUBLIC_SERVER"))
	loadSlashCogs(discord, db, clients, ai, NvidiaClient, cfg)
	fmt.Println("The Neon Century bot is running. Ready to summarize lore")
	adminAddr := os.Getenv("ADMIN_ADDR")
	if adminAddr == "" {
		adminAddr = ":8080"
	}
	logFile := os.Getenv("LOG_FILE_PATH")
	if logFile == "" {
		logFile = "bot.txt"
	}
	config.BackfillUsernames(db, discord)
	admin.NewServer(db, discord, ":8080", logFile).Start()
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

func allowedGuilds(d *discordgo.Session, g *discordgo.GuildCreate) {
	publicServer := os.Getenv("PUBLIC_SERVER")
	devServer := os.Getenv("DEV_SERVER")
	if g.ID != publicServer && g.ID != devServer {
		log.Println("Unauthorized discord server found, Leaving")

		err := d.GuildLeave(g.ID)
		if err != nil {
			log.Fatal("Error leaving discord server: ", err)
		}
	}

	if g.ID == devServer {
		log.Println("Working on dev server")

	}
}

func LoadCogs(discord *discordgo.Session, db *gorm.DB, ai *genai.Client, clients []*openrouter.Client, nvidiaClient *openai.Client) {
	discord.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent | discordgo.IntentsGuildMessageReactions
	discord.AddHandler(allowedGuilds)
	discord.AddHandler(cogs.Help)
	discord.AddHandler(cogs.AllowChannel(db))
	discord.AddHandler(cogs.DisAllowChannel(db))
	discord.AddHandler(cogs.BanUser(db))
	discord.AddHandler(cogs.UnBanUser(db))
	discord.AddHandler(cogs.Ask(db, ai, clients, nvidiaClient))
	discord.AddHandler(cogs.Say(db, ai, clients, nvidiaClient))
	discord.AddHandler(cogs.PardonUser(db))
	discord.AddHandler(buttons.BanButton(db))
	discord.AddHandler(cogs.FilterToggle(db))
	discord.AddHandler(cogs.DevChannelToggle(db))
	discord.AddHandler(cogs.ReloadLore(db))
	discord.AddHandler(cogs.GetUserReputation(db))
	discord.AddHandler(cogs.GetUserBanCount(db))
	discord.AddHandler(cogs.GetUserBanDuration(db))
	discord.AddHandler(cogs.SuperUserToggle(db))
	discord.AddHandler(cogs.DeleteMessageUnlessItsCommand)
	discord.AddHandler(cogs.ReactionRoleAdd(db))
	discord.AddHandler(cogs.ReactionRoleRemove(db))
	log.Println("Loaded Cogs")
}

func loadSlashCogs(discord *discordgo.Session, db *gorm.DB, clients []*openrouter.Client, ai *genai.Client, nvidiaClient *openai.Client, cfg config.Config) {
	devServer := os.Getenv("DEV_SERVER")

	_, err := discord.ApplicationCommandBulkOverwrite(discord.State.User.ID, devServer, config.BuildSlashCommands(cfg))
	if err != nil {
		log.Fatalf("Cannot register slash commands: %v", err)
	}
	discord.AddHandler(cogsslashcommands.AllowChannelSlash(db))
	discord.AddHandler(cogsslashcommands.DevChannelToggleSlash(db))
	discord.AddHandler(cogsslashcommands.FilterToggleSlash(db))
	discord.AddHandler(cogsslashcommands.HelpSlash)
	discord.AddHandler(cogsslashcommands.BanUserSlash(db))
	discord.AddHandler(cogsslashcommands.UnBanUserSlash(db))
	discord.AddHandler(cogsslashcommands.DisAllowChannelSlash(db))
	discord.AddHandler(cogsslashcommands.ReloadLoreSlash(db))
	discord.AddHandler(cogsslashcommands.GetUserReputationSlashCommands(db))
	discord.AddHandler(cogsslashcommands.GetUserBanCountSlashCommands(db))
	discord.AddHandler(cogsslashcommands.AskSlash(db, ai, clients, nvidiaClient))
	discord.AddHandler(cogsslashcommands.SaySlash(db, ai, clients, nvidiaClient))
	discord.AddHandler(cogsslashcommands.PardonUserSlash(db))
	discord.AddHandler(cogsslashcommands.GetUserBanDurationSlashCommands(db))
	discord.AddHandler(cogsslashcommands.SendMessageToGetRole(db))
	discord.AddHandler(cogsslashcommands.SuperUserToggle(db))
	log.Println("Loaded Slash Cogs")
}

func MainAI() []*openrouter.Client {
	apiKeys := []string{
		"OPEN_ROUTER_API_KEY_1",
		"OPEN_ROUTER_API_KEY_2",
		"OPEN_ROUTER_API_KEY_3",
		"OPEN_ROUTER_API_KEY_4",
	}
	var clients []*openrouter.Client

	for _, apiKey := range apiKeys {
		if key := os.Getenv(apiKey); key != "" {
			c := openrouter.NewClient(key, openrouter.WithXTitle("TheNeonCenturyBot"))
			clients = append(clients, c)
		}
	}

	if len(clients) == 0 {
		log.Println("No Open Router API keys found")
		return nil
	}

	return clients
}

func NvidiaApiClient() *openai.Client {
	token := os.Getenv("NVIDIA_API_KEY")
	if token == "" {
		log.Println("NVIDIA_API_KEY environment variable not set")
		return nil
	}
	cfg := openai.DefaultConfig(token)
	cfg.BaseURL = "https://integrate.api.nvidia.com/v1"
	return openai.NewClientWithConfig(cfg)
}
