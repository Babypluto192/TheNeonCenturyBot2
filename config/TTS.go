package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/revrost/go-openrouter"
)

var mdCleanRe = regexp.MustCompile(`[*_` + "`" + `#~>|]+`)

func TTS(text string, clients []*openrouter.Client, voice string) ([]byte, error) {
	text = mdCleanRe.ReplaceAllString(text, "")
	text = strings.Join(strings.Fields(text), " ")

	runes := []rune(text)
	if len(runes) > 4900 {
		text = string(runes[:4900])
	}
	text = strings.TrimSpace(text)
	log.Println(voice)
	if voice == "" {
		voice = "nadine"
	}

	req := openrouter.SpeechRequest{
		Model:          "heygen/heygen-voice-1-turbo:free",
		Input:          text,
		Voice:          voice,
		ResponseFormat: openrouter.SpeechResponseFormatPcm,
	}

	keyMu.Lock()
	startIdx := activeIdx
	keyMu.Unlock()

	for i := range clients {
		idx := (startIdx + i) % len(clients)
		client := clients[idx]

		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		speech, err := client.CreateSpeech(ctx, req)
		cancel()

		if err == nil && len(speech.Audio) > 0 {
			log.Printf("Generated")
			log.Printf("key#%d bytes=%d gen=%s", idx+1, len(speech.Audio), speech.GenerationID)
			keyMu.Lock()
			activeIdx = idx
			keyMu.Unlock()
			return pcmToMP3(speech.Audio)
		}
		log.Printf("OpenRouter TTS key #%d error: %v\n", idx, err)
		if errors.Is(err, context.DeadlineExceeded) {
			break
		}

	}
	return nil, errors.New("all OpenRouter TTS keys failed")
}

func pcmToMP3(pcm []byte) ([]byte, error) {
	log.Println("Trying generate PCM to Mp3")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-hide_banner", "-loglevel", "error",
		"-f", "s16le",
		"-ar", "44100",
		"-ac", "1",
		"-i", "pipe:0",
		"-c:a", "libmp3lame",
		"-b:a", "96k",
		"-f", "mp3",
		"pipe:1",
	)

	var out, errBuf bytes.Buffer
	cmd.Stdin = bytes.NewBuffer(pcm)
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg error: %w (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	log.Println("Generated mp3")
	return out.Bytes(), nil
}
