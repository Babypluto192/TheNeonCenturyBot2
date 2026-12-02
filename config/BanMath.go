package config

import (
	"TheNeonCenturyBot2/storage"
	"time"
)

func calcPoints(ageOfViolation, forgivenessTime time.Duration, weight float64) float64 {
	switch {
	case ageOfViolation >= forgivenessTime:
		return 0
	case ageOfViolation >= forgivenessTime/2:
		return weight * 0.5
	default:
		return weight
	}
}

func BanMath(violations []storage.Violation, reputation int) bool {
	var banPoints float64
	for _, violation := range violations {
		ageOfViolation := time.Since(violation.CreatedAT)
		switch violation.Category {
		case OFFTOPICFilter:
			banPoints += calcPoints(ageOfViolation, OFFTOPICForgivenessTime, 1)
		case SPAMFilter:
			banPoints += calcPoints(ageOfViolation, SPAMForgivenessTime, 2)
		case ABUSEFilter:
			banPoints += calcPoints(ageOfViolation, ABUSEForgivenessTime, 3)
		}
	}
	var userRep = min(max(float64(reputation), 0), maxReputation)

	banPoints = banPoints - (banPoints * (userRep / 200))

	return banPoints >= BanPointsThreshold
}
