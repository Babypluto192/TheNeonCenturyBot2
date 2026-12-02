package Filters

import (
	"TheNeonCenturyBot2/boterrors"
	"log"
	"strconv"
	"time"
)

func GetBanDuration(duration string) (time.Duration, error) {

	if duration == "" {
		log.Print("No duration provided")
		return time.Duration(0), boterrors.NoDurationProvided
	}

	if duration == "0" {
		return time.Duration(0), nil
	}

	if len(duration) < 2 {
		log.Print("Wrong duration format use: 30s, 15m")
		return time.Duration(0), boterrors.WrongDurationProvided
	}

	unit := duration[len(duration)-1]
	numStr := duration[:len(duration)-1]

	val, err := strconv.Atoi(numStr)
	if err != nil {
		log.Print("Wrong duration format use: 30s, 15m")
	}

	switch unit {
	case 's':
		return time.Duration(val) * time.Second, nil
	case 'm':
		return time.Duration(val) * time.Minute, nil
	case 'h':
		return time.Duration(val) * time.Hour, nil
	case 'd':
		return time.Duration(val) * 24 * time.Hour, nil
	case 'w':
		return time.Duration(val) * 7 * 24 * time.Hour, nil
	default:
		log.Print("Wrong duration format use: 30s, 15m")
		return time.Duration(0), boterrors.WrongDurationProvided
	}

}
