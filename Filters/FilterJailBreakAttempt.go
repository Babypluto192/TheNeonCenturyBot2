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

	switch {
	case strings.Contains(userQuestion, config.ABUSEFilter):
		category = config.ABUSEFilter
	case strings.Contains(userQuestion, config.SPAMFilter):
		category = config.SPAMFilter
	case strings.Contains(userQuestion, config.OFFTOPICFilter):
		category = config.OFFTOPICFilter
	case strings.Contains(userQuestion, config.NoLoreFilter):
		category = config.NoLoreFilter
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
