package main

import (
	"math"
	"strconv"
	"strings"
	"time"
)

func remaining(used float64) string {
	value := 100 - used
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func resetIndicator(resetsAt int64, now time.Time, duration time.Duration) string {
	if resetsAt <= 0 {
		return ""
	}
	quarters := int(math.Ceil(time.Unix(resetsAt, 0).Sub(now).Hours() / duration.Hours() * 4))
	quarters = max(0, min(4, quarters))
	return " " + []string{"○", "◔", "◑", "◕", "●"}[quarters]
}

func format(value snapshot, now time.Time) string {
	parts := make([]string, 0, 3)
	if value.FiveHour != nil {
		parts = append(parts, "5h "+remaining(value.FiveHour.UsedPercent)+"%"+resetIndicator(value.FiveHour.ResetsAt, now, 5*time.Hour))
	}
	if value.Weekly != nil {
		parts = append(parts, "7d "+remaining(value.Weekly.UsedPercent)+"%"+resetIndicator(value.Weekly.ResetsAt, now, 7*24*time.Hour))
	}
	if value.Credits != nil {
		if value.Credits.Unlimited {
			parts = append(parts, "C inf")
		} else if value.Credits.HasCredits && value.Credits.Balance != "" && value.Credits.Balance != "0" {
			parts = append(parts, "C "+value.Credits.Balance)
		}
	}
	return strings.Join(parts, " · ")
}
