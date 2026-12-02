package config

import (
	"context"
	"log"
	"strings"
	"time"

	"google.golang.org/genai"
)

func GeminiFitler(client *genai.Client, geminiFilterPrompt, question, doc string) string {
	log.Println("Gemini started Filtering")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cfg := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: geminiFilterPrompt + "\\n\\n=== LORE DOCUMENT ===\\n\\n" + doc},
			},
		},
	}

	resp, err := client.Models.GenerateContent(ctx, "gemini-3.5-flash-lite", genai.Text(question), cfg)
	if err != nil {
		return ""
	}
	log.Println("Gemini stopped Filtering")
	answer := strings.TrimSpace(resp.Text())
	log.Print("GeminiFitler: Answer: ", answer)
	return answer
}
