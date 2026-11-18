package main

import (
	"testing"
	"time"
)

func TestNormalizeFindsWindowsByDuration(t *testing.T) {
	usage := usageResponse{}
	usage.RateLimit.Primary = &rateLimitWindow{UsedPercent: 35, LimitWindowSeconds: 7 * 24 * 60 * 60, ResetAt: 2}
	usage.RateLimit.Secondary = &rateLimitWindow{UsedPercent: 70, LimitWindowSeconds: 5 * 60 * 60, ResetAt: 1}

	got := normalize(usage)
	if got.FiveHour == nil || got.FiveHour.UsedPercent != 70 {
		t.Fatalf("five-hour window = %#v, want 70%%", got.FiveHour)
	}
	if got.Weekly == nil || got.Weekly.UsedPercent != 35 {
		t.Fatalf("weekly window = %#v, want 35%%", got.Weekly)
	}
}

func TestFormatHandlesMissingFiveHourAndCredits(t *testing.T) {
	got := format(snapshot{
		Weekly:  &window{UsedPercent: 46},
		Credits: &credits{HasCredits: true, Balance: "123.45"},
	}, time.Now())
	if want := "7d 54% · C 123.45"; got != want {
		t.Fatalf("format = %q, want %q", got, want)
	}
}

func TestFormatHidesZeroCredits(t *testing.T) {
	got := format(snapshot{
		Weekly:  &window{UsedPercent: 0},
		Credits: &credits{HasCredits: false, Balance: "0"},
	}, time.Now())
	if want := "7d 100%"; got != want {
		t.Fatalf("format = %q, want %q", got, want)
	}
}

func TestNormalizeCodexFindsWindowsByDuration(t *testing.T) {
	got := normalizeCodex(&codexRateLimit{
		Primary:   &codexWindow{UsedPercent: 20, WindowDurationMins: 10080},
		Secondary: &codexWindow{UsedPercent: 80, WindowDurationMins: 300},
		Credits:   &credits{HasCredits: true, Balance: "4.20"},
	})
	if got.FiveHour == nil || got.FiveHour.UsedPercent != 80 {
		t.Fatalf("five-hour window = %#v, want 80%%", got.FiveHour)
	}
	if got.Weekly == nil || got.Weekly.UsedPercent != 20 {
		t.Fatalf("weekly window = %#v, want 20%%", got.Weekly)
	}
}
