package config

import (
	"errors"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type VoiceOptions struct {
	ID   string
	Name string
}

const defaultVoiceID = "nadine"

var availableVoices = []VoiceOptions{
	{ID: defaultVoiceID, Name: "Nadine"},
	{ID: "tabitha", Name: "Tabitha"},
	{ID: "bram", Name: "Bram"},
	{ID: "gareth", Name: "Gareth"},
	{ID: "noelle", Name: "Noelle"},
	{ID: "meredith", Name: "Meredith"},
	{ID: "sabrina", Name: "Sabrina"},
	{ID: "lucian", Name: "Lucian"},
	{ID: "weston", Name: "Weston"},
	{ID: "vincent", Name: "Vincent"},
}

func IsValidVoice(voice string) bool {
	for _, o := range availableVoices {
		if o.ID == voice {
			return true
		}
	}
	return false
}

func buildVoiceChoices() []*discordgo.ApplicationCommandOptionChoice {
	choices := make([]*discordgo.ApplicationCommandOptionChoice, 0, len(availableVoices))
	for _, o := range availableVoices {
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name:  o.Name,
			Value: o.ID,
		})
	}
	return choices
}

var (
	ErrMissingVoice = errors.New("voice name is required after --v")
	ErrInvalidVoice = errors.New("unknown voice")
)

func ResolveVoiceID(input string) (string, bool) {
	needle := strings.ToLower(strings.TrimSpace(input))
	for _, v := range availableVoices {
		if strings.ToLower(v.ID) == needle || strings.ToLower(v.Name) == needle {
			return v.ID, true
		}
	}
	return "", false
}

func ParseVoiceFlag(raw string) (voice string, question string, err error) {
	voice = defaultVoiceID
	tokens := strings.Fields(raw)
	if len(tokens) == 0 {
		return voice, "", nil
	}

	filtered := make([]string, 0, len(tokens))
	voiceFound := false

	for i := 0; i < len(tokens); i++ {
		tokLower := strings.ToLower(tokens[i])

		if !voiceFound && (tokLower == "--v" || strings.HasPrefix(tokLower, "--v=")) {
			var candidate string

			if tokLower == "--v" {
				if i+1 >= len(tokens) {
					return "", "", ErrMissingVoice
				}
				candidate = tokens[i+1]
				i++
			} else {
				candidate = strings.TrimPrefix(tokLower, "--v=")
				if candidate == "" {
					return "", "", ErrMissingVoice
				}
			}

			resolvedID, ok := ResolveVoiceID(candidate)
			if !ok {
				return "", "", ErrInvalidVoice
			}

			voice = resolvedID
			voiceFound = true
			continue
		}

		filtered = append(filtered, tokens[i])
	}

	return voice, strings.Join(filtered, " "), nil
}
