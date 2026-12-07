package Filters

import (
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func StartAutoUnbaner(db *gorm.DB, d *discordgo.Session, guildID string) {
	ticker := time.NewTicker(30 * time.Second)

	go func() {
		defer ticker.Stop()

		for range ticker.C {
			users, err := storage.GetExpiredBannedUsers(db)
			if err != nil {
				log.Println("AutoUnbanWorker query error:", err)
				continue
			}

			for _, u := range users {
				if err := storage.UnBanUser(db, u.UserId); err != nil {
					log.Println("AutoUnbanWorker UnbanUser error:", err)
					continue
				}

				if err := RemoveOffTopicOnlyRole(d, guildID, u.UserId); err != nil {
					log.Println("AutoUnbanWorker remove role error:", err)
				}
				cfg := config.Get()
				_, _ = d.ChannelMessageSend(cfg.LogChannelId, "Auto-unbanned user <@"+u.UserId+">")
			}
		}
	}()
}
