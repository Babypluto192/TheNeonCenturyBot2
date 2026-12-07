package admin

import (
	"errors"
	"log"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

type BotFactory func() (*discordgo.Session, error)

type BotStatus struct {
	Running   bool   `json:"running"`
	StartedAt string `json:"started_at"`
	UptimeSec int64  `json:"uptime_sec"`
}

type BotController struct {
	mu        sync.RWMutex
	session   *discordgo.Session
	factory   BotFactory
	running   bool
	startedAt time.Time
}

func NewBotController(factory BotFactory) *BotController {
	return &BotController{factory: factory}
}

func (b *BotController) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.running {
		return errors.New("bot is already running")
	}

	s, err := b.factory()
	if err != nil {
		return err
	}

	b.session = s
	b.running = true
	b.startedAt = time.Now()
	log.Println("[BotController] Bot started")
	return nil
}

func (b *BotController) Stop() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.running || b.session == nil {
		return errors.New("bot is already stopped")
	}

	err := b.session.Close()
	b.session = nil
	b.running = false
	b.startedAt = time.Time{}
	log.Println("[BotController] Bot stopped")
	return err
}

func (b *BotController) Restart() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.running && b.session != nil {
		if err := b.session.Close(); err != nil {
			log.Println("[BotController] Error closing session:", err)
		}
		b.session = nil
		b.running = false
	}

	s, err := b.factory()
	if err != nil {
		return err
	}

	b.session = s
	b.running = true
	b.startedAt = time.Now()
	log.Println("[BotController] Bot restarted")
	return nil
}

func (b *BotController) Session() *discordgo.Session {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.session
}

func (b *BotController) Status() BotStatus {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if !b.running {
		return BotStatus{Running: false}
	}
	return BotStatus{
		Running:   true,
		StartedAt: b.startedAt.Format("2006-01-02 15:04:05"),
		UptimeSec: int64(time.Since(b.startedAt).Seconds()),
	}
}
