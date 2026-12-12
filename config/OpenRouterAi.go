package config

import (
	"context"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/revrost/go-openrouter"
	"github.com/sashabaranov/go-openai"
)

var (
	keyMu     sync.Mutex
	activeIdx int
	thinkRe   = regexp.MustCompile(`(?s)<think>.*?</think>`)
)

func GenerateResponse(guildId, question string, clients []*openrouter.Client, prompt string, nvidiaClient *openai.Client) string {
	if nvidiaClient == nil {
		log.Println("nvidia client is nil")
		return "Something went wrong, Sorry!"
	}
	cfg := Get()
	doc, err := LoadDocument()
	if err != nil {
		return "Something went wrong, Sorry!"
	}

	req := openai.ChatCompletionRequest{
		Model:       cfg.FirstModel,
		Temperature: cfg.AiTemperature,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: prompt + "\n\n=== DOCUMENT === \n\n" + doc,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: question,
			},
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	resp, err2 := nvidiaClient.CreateChatCompletion(ctx, req)
	if err2 != nil {
		log.Println(err2)
		return "Something went wrong, Sorry!"
	}

	if len(resp.Choices) > 0 {
		answer := thinkRe.ReplaceAllString(resp.Choices[0].Message.Content, "")
		answer = strings.TrimSpace(answer)
		if answer != "" {
			log.Printf("[OK] model=%s", resp.Model)
			return answer
		}
	}

	return "Something went wrong, Sorry, Try again or contact devs"
}
