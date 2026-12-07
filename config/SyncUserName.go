package config

import (
	"TheNeonCenturyBot2/storage"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
)

func SyncUsername(db *gorm.DB, userID, username string) {
	if username == "" {
		return
	}
	db.Model(&storage.User{}).
		Where("user_id = ? AND username != ?", userID, username).
		Update("username", username)
}

func BackfillUsernames(db *gorm.DB, d *discordgo.Session) {
	var users []storage.User
	if err := db.Where("username = '' OR username IS NULL").Find(&users).Error; err != nil {
		log.Println("BackfillUsernames query error:", err)
		return
	}

	for _, u := range users {
		du, err := d.User(u.UserId)
		if err != nil {
			log.Printf("Cannot fetch user %s: %v", u.UserId, err)
			continue
		}
		db.Model(&storage.User{}).Where("user_id = ?", u.UserId).Update("username", du.Username)
		time.Sleep(300 * time.Millisecond) // чтобы не словить rate limit Discord
	}
	log.Printf("BackfillUsernames finished (%d users processed)", len(users))
}
