package config

import (
	"TheNeonCenturyBot2/storage"
	"time"
)

func calcPoints(ageOfViolation, forgivenessTime time.Duration, weight float64, cfg Config) float64 {
	switch {
	case ageOfViolation >= forgivenessTime:
		return 0
	case ageOfViolation >= forgivenessTime/time.Duration(cfg.ViolationReductionTimeDivisor):
		return weight * cfg.HalfTimeViolationPointsReduction
	default:
		return weight
	}
}

func BanMath(violations []storage.Violation, reputation int) bool {
	var banPoints float64
	cfg := Get()

	for _, violation := range violations {
		ageOfViolation := time.Since(violation.CreatedAT)
		switch violation.Category {
		case cfg.OFFTOPICFilter:
			banPoints += calcPoints(ageOfViolation, cfg.OFFTOPICForgivenessTime(), float64(cfg.OFFTOPICViolationPoints), cfg)
		case cfg.SPAMFilter:
			banPoints += calcPoints(ageOfViolation, cfg.SPAMForgivenessTime(), float64(cfg.SPAMViolationPoints), cfg)
		case cfg.ABUSEFilter:
			banPoints += calcPoints(ageOfViolation, cfg.ABUSEForgivenessTime(), float64(cfg.ABUSEViolationPoints), cfg)
		}
	}

	userRep := min(max(float64(reputation), float64(cfg.MinReputation)), float64(cfg.MaxReputation))
	banPoints = banPoints - (banPoints * (userRep / float64(cfg.ReputationReductionReturnDivisor)))

	return banPoints >= float64(cfg.BanPointsThreshold)
}
