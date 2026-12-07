package config

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type Config struct {
	CommandPrefix                    string  `json:"CommandPrefix"`
	CommandHelp                      string  `json:"CommandHelp"`
	CommandAllowChannelNew           string  `json:"CommandAllowChannelNew"`
	CommandDisallowChannelNew        string  `json:"CommandDisallowChannelNew"`
	CommandBanUser                   string  `json:"CommandBanUser"`
	CommandUnbanUser                 string  `json:"CommandUnbanUser"`
	CommandAsk                       string  `json:"CommandAsk"`
	CommandSpeak                     string  `json:"CommandSpeak"`
	CommandPardonUser                string  `json:"CommandPardonUser"`
	CommandFilterToggle              string  `json:"CommandFilterToggle"`
	CommandDevChannelToggle          string  `json:"CommandDevChannelToggle"`
	CommandReloadLore                string  `json:"CommandReloadLore"`
	CommandGetUserReputation         string  `json:"CommandGetUserReputation"`
	CommandGetUserBanCount           string  `json:"CommandGetUserBanCount"`
	CommandGetUserBanDuration        string  `json:"CommandGetUserBanDuration"`
	CommandSuperUserToggle           string  `json:"CommandSuperUserToggle"`
	CommandSendGetRoleMessage        string  `json:"CommandSendGetRoleMessage"`
	FilterPrompt                     string  `json:"FilterPrompt"`
	TNCBotPrompt                     string  `json:"TNCBotPrompt"`
	TNCBotPromptDevServer            string  `json:"TNCBotPromptDevServer"`
	FirstModel                       string  `json:"FirstModel"`
	SecondModel                      string  `json:"SecondModel"`
	AiTemperature                    float32 `json:"AiTemperature"`
	OffTopicOnlyRoleID               string  `json:"OffTopicOnlyRoleID"`
	LogChannelId                     string  `json:"LogChannelId"`
	DiscordSymbolsLimit              int     `json:"DiscordSymbolsLimit"`
	NoLoreFilter                     string  `json:"NoLoreFilter"`
	OFFTOPICFilter                   string  `json:"OFFTOPICFilter"`
	SPAMFilter                       string  `json:"SPAMFilter"`
	ABUSEFilter                      string  `json:"ABUSEFilter"`
	BanPointsThreshold               int     `json:"BanPointsThreshold"`
	OFFTOPICForgivenessHours         int     `json:"OFFTOPICForgivenessHours"`
	SPAMForgivenessHours             int     `json:"SPAMForgivenessHours"`
	ABUSEForgivenessHours            int     `json:"ABUSEForgivenessHours"`
	MaxReputation                    int     `json:"MaxReputation"`
	MinReputation                    int     `json:"MinReputation"`
	ReputationReductionReturnDivisor int     `json:"ReputationReductionReturnDivisor"`
	ChannelToDeleteMessages          string  `json:"ChannelToDeleteMessages"`
	OFFTOPICViolationPoints          int     `json:"OFFTOPICViolationPoints"`
	SPAMViolationPoints              int     `json:"SPAMViolationPoints"`
	ABUSEViolationPoints             int     `json:"ABUSEViolationPoints"`
	HalfTimeViolationPointsReduction float64 `json:"HalfTimeViolationPointsReduction"`
	ViolationReductionTimeDivisor    int     `json:"ViolationReductionTimeDivisor"`
	DocCacheTimeToLive               int     `json:"DocCacheTimeToLive"`
	BotStatusString                  string  `json:"BotStatusString"`
}

func (c Config) OFFTOPICForgivenessTime() time.Duration {
	return time.Duration(c.OFFTOPICForgivenessHours) * time.Hour
}

func (c Config) SPAMForgivenessTime() time.Duration {
	return time.Duration(c.SPAMForgivenessHours) * time.Hour
}

func (c Config) ABUSEForgivenessTime() time.Duration {
	return time.Duration(c.ABUSEForgivenessHours) * time.Hour
}

var (
	mu         sync.RWMutex
	current    Config
	configPath = "config.json"
)

func Load(path string) error {
	configPath = path
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}
	mu.Lock()
	current = config
	mu.Unlock()
	return nil
}

func Get() Config {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

func Save(config Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return err
	}
	mu.Lock()
	current = config
	mu.Unlock()
	return nil
}
