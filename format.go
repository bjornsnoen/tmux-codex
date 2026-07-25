package main

import (
	"strconv"
	"strings"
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

func format(value snapshot) string {
	parts := make([]string, 0, 3)
	if value.FiveHour != nil {
		parts = append(parts, "5h "+remaining(value.FiveHour.UsedPercent)+"%")
	}
	if value.Weekly != nil {
		parts = append(parts, "7d "+remaining(value.Weekly.UsedPercent)+"%")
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
