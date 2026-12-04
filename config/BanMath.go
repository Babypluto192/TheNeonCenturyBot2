package config

import (
	"TheNeonCenturyBot2/storage"
	"time"
)

func calcPoints(ageOfViolation, forgivenessTime time.Duration, weight float64) float64 {
	switch {
	case ageOfViolation >= forgivenessTime:
		return 0
	case ageOfViolation >= forgivenessTime/ViolationReductionTimeDivisor:
		return weight * HalfTimeViolationPointsReduction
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
			banPoints += calcPoints(ageOfViolation, OFFTOPICForgivenessTime, OFFTOPICViolationPoints)
		case SPAMFilter:
			banPoints += calcPoints(ageOfViolation, SPAMForgivenessTime, SPAMViolationPoints)
		case ABUSEFilter:
			banPoints += calcPoints(ageOfViolation, ABUSEForgivenessTime, ABUSEViolationPoints)
		}
	}
	var userRep = min(max(float64(reputation), minReputation), maxReputation)

	banPoints = banPoints - (banPoints * (userRep / reputationReductionReturnDevisor))

	return banPoints >= BanPointsThreshold
}
