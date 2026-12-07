package Filters

import (
	"TheNeonCenturyBot2/config"
	"TheNeonCenturyBot2/storage"
	"strings"
	"time"

	"gorm.io/gorm"
)

func FilterJailBreakAttempt(db *gorm.DB, userQuestion, userId string) (bool, error) {
	var category string
	cfg := config.Get()
	switch {
	case strings.Contains(userQuestion, cfg.ABUSEFilter):
		category = cfg.ABUSEFilter
	case strings.Contains(userQuestion, cfg.SPAMFilter):
		category = cfg.SPAMFilter
	case strings.Contains(userQuestion, cfg.OFFTOPICFilter):
		category = cfg.OFFTOPICFilter
	case strings.Contains(userQuestion, cfg.NoLoreFilter):
		category = cfg.NoLoreFilter
	default:
		err := storage.AddReputationToUser(db, userId)
		if err != nil {
			return false, err
		}
		return true, nil
	}

	if err := storage.AddViolationToUser(db, userId, category, time.Now()); err != nil {
		return false, err
	}

	return false, nil
}
