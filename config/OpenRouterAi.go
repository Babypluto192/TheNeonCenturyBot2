package config

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/revrost/go-openrouter"
)

var (
	keyMu     sync.Mutex
	activeIdx int
	thinkRe   = regexp.MustCompile(`(?s)<think>.*?</think>`)
)

func GenerateResponse(guildId, question string, clients []*openrouter.Client) string {
	prompt := TNCBotPrompt

	if IsDevServer(guildId) {
		prompt = TNCBotPromptDevServer
	}

	doc, err := LoadDocument()
	if err != nil {
		return "Something went wrong, Sorry!"
	}

	req := openrouter.ChatCompletionRequest{
		Model:       "openrouter/free",
		Temperature: 0.2,
		Messages: []openrouter.ChatCompletionMessage{
			openrouter.SystemMessage(prompt + "\n\n=== DOCUMENT === \n\n" + doc),
			openrouter.UserMessage(question),
		},
	}

	keyMu.Lock()
	startIdx := activeIdx
	keyMu.Unlock()

	for i := range clients {
		idx := (startIdx + i) % len(clients)
		client := clients[idx]

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

		resp, err := client.CreateChatCompletion(ctx, req)
		cancel()

		if err == nil && len(resp.Choices) > 0 {
			answer := thinkRe.ReplaceAllString(resp.Choices[0].Message.Content.Text, "")
			answer = strings.TrimSpace(answer)
			if answer != "" {
				log.Printf("[OK] model=%s key#%d", resp.Model, idx+1)
				keyMu.Lock()
				activeIdx = idx
				keyMu.Unlock()
				return answer
			}
		}

		log.Println("OpenRouter key error:", idx+1, err)
		if errors.Is(err, context.DeadlineExceeded) {
			break
		}

	}

	return "Something went wrong, Sorry, contact devs"
}
