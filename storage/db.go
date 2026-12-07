package storage

import (
	"TheNeonCenturyBot2/boterrors"
	"errors"
	"log"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type AllowedChannels struct {
	ChannelId         string `gorm:"primaryKey"`
	IsChannelFiltered bool
	IsChannelDev      bool
}

type Violation struct {
	Category  string    `json:"category,omitempty"`
	CreatedAT time.Time `json:"createdAT"`
}

type User struct {
	UserId         string `gorm:"primaryKey"`
	IsBanned       bool
	IsAdmin        bool
	Violations     []Violation `gorm:"serializer:json"`
	Reputation     int
	BanCount       int
	IsSuperUser    bool
	CurrentBanTime time.Time
	Username       string `gorm:"default:''"`
}

type ReactionRole struct {
	ID        uint   `gorm:"primaryKey"`
	GuildId   string `gorm:"not null"`
	ChannelId string `gorm:"not null"`
	MessageId string `gorm:"index,not null"`
	Emoji     string `gorm:"not null"`
	RoleId    string `gorm:"not null"`
}

func DbStart() *gorm.DB {
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)
	db, err := gorm.Open(sqlite.Open("storage/bot.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		log.Fatal("Database error: ", err)
	}

	if err := db.AutoMigrate(&AllowedChannels{}, &User{}, &ReactionRole{}); err != nil {
		log.Fatal("Migration Error: ", err)
	}

	return db
}

/////////////////////// CHANNELS DB

func AllowChannel(db *gorm.DB, channelId string) error {
	var ch AllowedChannels
	return db.Where(AllowedChannels{ChannelId: channelId}).
		Attrs(AllowedChannels{IsChannelDev: false, IsChannelFiltered: true}).
		FirstOrCreate(&ch).Error
}

func IsChannelAllowed(db *gorm.DB, channelId string) bool {
	var count int64
	if err := db.Model(&AllowedChannels{}).Where("channel_id = ?", channelId).Count(&count).Error; err != nil {
		log.Println("IsChannelAllowed error:", err)
		return false
	}
	return count > 0
}

func IsChanelFiltered(db *gorm.DB, channelId string) bool {
	var channel AllowedChannels
	err := db.Where(AllowedChannels{ChannelId: channelId}).First(&channel).Error
	if err != nil {
		log.Println("IsChannelAllowed error:", err)
		return false
	}

	return channel.IsChannelFiltered
}

func IsDevChannel(db *gorm.DB, channelId string) bool {
	var channel AllowedChannels
	err := db.Where(AllowedChannels{ChannelId: channelId}).First(&channel).Error
	if err != nil {
		log.Println("IsChannelAllowed error:", err)
		return false
	}

	return channel.IsChannelDev
}

func DisAllowChannel(db *gorm.DB, channelId string) error {
	return db.Where("channel_id = ?", channelId).Delete(&AllowedChannels{}).Error
}

func AllowFilterToggle(db *gorm.DB, channelId string) (bool, error) {
	var channel AllowedChannels
	if err := db.Where("channel_id = ?", channelId).First(&channel).Error; err != nil {
		return false, err
	}

	newState := !channel.IsChannelFiltered
	if err := db.Model(&AllowedChannels{}).
		Where("channel_id = ?", channelId).
		Update("is_channel_filtered", newState).Error; err != nil {
		return false, err
	}

	return newState, nil
}

func DevChannelToggle(db *gorm.DB, channelId string) (bool, error) {
	var channel AllowedChannels
	if err := db.Where("channel_id = ?", channelId).First(&channel).Error; err != nil {
		return false, err
	}

	newState := !channel.IsChannelDev
	if err := db.Model(&AllowedChannels{}).
		Where("channel_id = ?", channelId).
		Update("is_channel_dev", newState).Error; err != nil {
		return false, err
	}

	return newState, nil
}

///////////////////////  USER DB

func IsUserExist(db *gorm.DB, userId string) bool {
	var count int64
	if err := db.Model(&User{}).Where("user_id = ?", userId).Count(&count).Error; err != nil {
		log.Println("IsUserExist error:", err)
		return false
	}
	return count > 0
}

func GetUserViolations(db *gorm.DB, userId string) ([]Violation, error) {
	var user User
	if err := db.Select("violations").First(&user, "user_id = ?", userId).Error; err != nil {
		log.Println("GetUserViolations error:", err)
		return nil, err
	}
	return user.Violations, nil
}

func IsUserBanned(db *gorm.DB, userId string) bool {
	var user User
	err := db.Select("is_banned", "current_ban_time").First(&user, "user_id = ?", userId).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Println("IsUserBanned error:", err)
		}
		return false
	}
	if !user.IsBanned {
		return false
	}
	if !user.CurrentBanTime.IsZero() && time.Now().After(user.CurrentBanTime) {
		if err := UnBanUser(db, userId); err != nil {
			log.Println("IsUserBanned error:", err)
		}
		return false
	}

	return true
}

func AddUser(db *gorm.DB, userId string, isBanned, isAdmin bool) error {
	user := User{
		UserId:     userId,
		IsBanned:   isBanned,
		IsAdmin:    isAdmin,
		Violations: []Violation{},
		Reputation: 0,
		BanCount:   0,
	}
	return db.Create(&user).Error
}

func AddViolationToUser(db *gorm.DB, userId, violation string, createdAT time.Time) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.First(&user, "user_id = ?", userId).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Println("AddRequestToUser error:", err)
			}
			return err
		}

		user.Violations = append(user.Violations, Violation{
			Category:  violation,
			CreatedAT: createdAT,
		})

		return tx.Model(&user).Select("Violations").Updates(&user).Error
	})
}

func BanUser(db *gorm.DB, userId string, duration ...time.Duration) error {
	var banDuration time.Duration
	if len(duration) > 0 {
		banDuration = duration[0]
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.First(&user, "user_id = ?", userId).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Println("BanUser error:", err)
			}
			return err
		}

		if user.IsBanned && (user.CurrentBanTime.IsZero() || time.Now().Before(user.CurrentBanTime)) {
			return boterrors.UserIsAlreadyBanned
		}

		if user.IsAdmin {
			return boterrors.CantBanAdmin
		}

		var BanUntil time.Time
		if banDuration > 0 {
			BanUntil = time.Now().Add(banDuration)
		}
		user.BanCount = user.BanCount + 1

		return tx.Model(&user).Select("IsBanned", "CurrentBanTime", "Violations", "BanCount", "IsSuperUser").Updates(User{
			IsBanned:       true,
			CurrentBanTime: BanUntil,
			Violations:     make([]Violation, 0),
			BanCount:       user.BanCount,
			IsSuperUser:    false,
		}).Error
	})
}

func UnBanUser(db *gorm.DB, userId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.First(&user, "user_id = ?", userId).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Println("UnBanUser error:", err)
			}
			return err
		}

		if !user.IsBanned {
			return boterrors.UserIsNotBanned
		}
		if user.IsAdmin {
			return boterrors.CantUnbanAdmin
		}

		return tx.Model(&user).Select("IsBanned", "CurrentBanTime").Updates(User{
			IsBanned:       false,
			CurrentBanTime: time.Time{},
		}).Error
	})
}

func PardonUser(db *gorm.DB, userId string) error {
	res := db.Model(&User{}).
		Where("user_id = ?", userId).
		Select("Violations", "Reputation").
		Updates(&User{Violations: []Violation{}, Reputation: 0})

	if res.Error != nil {
		log.Println("CleanUserQuestionsHistory error:", res.Error)
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func GetUserReputation(db *gorm.DB, userId string) (int, error) {
	var user User
	if err := db.Select("reputation").First(&user, "user_id = ?", userId).Error; err != nil {
		log.Println("GetUserReputation error:", err)
		return 0, err
	}
	return user.Reputation, nil
}

func GetUserBanCount(db *gorm.DB, userId string) (int, error) {
	var user User
	if err := db.Select("BanCount").First(&user, "user_id = ?", userId).Error; err != nil {
		log.Println("GetUserReputation error:", err)
		return 0, err
	}
	return user.BanCount, nil
}

func GetUserBanDuration(db *gorm.DB, userId string) (time.Duration, error) {
	var user User
	if err := db.First(&user, "user_id = ?", userId).Error; err != nil {
		log.Println("GetUserBanDuration error:", err)
		return 0, err
	}
	if !user.IsBanned {
		return 0, errors.New("user is not banned")
	}
	if user.CurrentBanTime.IsZero() && user.IsBanned {
		return 0, nil
	}

	duration := time.Until(user.CurrentBanTime)

	if duration <= 0 {
		err := UnBanUser(db, userId)
		if err != nil {
			return 0, err
		}
		return 0, errors.New("user is not banned")
	}

	return duration, nil
}

func AddReputationToUser(db *gorm.DB, userId string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.First(&user, "user_id = ?", userId).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Println("AddReputationToUser error:", err)
			}
			return err
		}

		user.Reputation += 1

		return tx.Model(&user).Update("reputation", user.Reputation).Error
	})
}

func GetExpiredBannedUsers(db *gorm.DB) ([]User, error) {
	var users []User
	now := time.Now()

	err := db.Where("is_banned = ? AND current_ban_time IS NOT NULL AND current_ban_time > ? AND current_ban_time <= ?",
		true, time.Time{}, now).Find(&users).Error
	return users, err
}

func SuperUserToggle(db *gorm.DB, userId string) (bool, error) {
	var isSuperUser bool

	err := db.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := tx.First(&user, "user_id = ?", userId).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Println("SuperUserToggle error:", err)
			}
			return err
		}

		isSuperUser = !user.IsSuperUser
		return tx.Model(&user).Update("is_super_user", isSuperUser).Error
	})
	if err != nil {
		return false, err
	}

	return isSuperUser, nil
}

func IsUserSuper(db *gorm.DB, userId string) (bool, error) {
	var user User
	err := db.First(&user, "user_id = ?", userId).Error
	if err != nil {
		return false, err
	}
	return user.IsSuperUser, nil
}

//////////////// reaction db

func AddReactionRole(db *gorm.DB, guildID, channelID, messageID, roleId, emoji string) error {
	rr := ReactionRole{
		GuildId:   guildID,
		ChannelId: channelID,
		MessageId: messageID,
		RoleId:    roleId,
		Emoji:     emoji,
	}

	return db.Create(&rr).Error
}

func GetReactionRole(db *gorm.DB, messageID, emoji string) (*ReactionRole, error) {
	var rr ReactionRole
	err := db.Where("message_id = ? AND emoji = ?", messageID, emoji).First(&rr).Error
	if err != nil {
		return nil, err
	}
	return &rr, nil
}
