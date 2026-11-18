package main

import (
	"testing"
	"time"
)

func TestFormatResetIndicators(t *testing.T) {
	now := time.Unix(1800000000, 0)
	got := format(snapshot{
		FiveHour: &window{UsedPercent: 24, ResetsAt: now.Add(2 * time.Hour).Unix()},
		Weekly:   &window{UsedPercent: 33, ResetsAt: now.Add(3 * 24 * time.Hour).Unix()},
	}, now)
	if want := "5h 76% ◑ · 7d 67% ◑"; got != want {
		t.Fatalf("format = %q, want %q", got, want)
	}
}

func TestResetIndicatorBoundaries(t *testing.T) {
	now := time.Unix(1800000000, 0)
	for _, tc := range []struct {
		name     string
		resetsAt int64
		duration time.Duration
		want     string
	}{
		{"missing", 0, 5 * time.Hour, ""},
		{"invalid", -1, 5 * time.Hour, ""},
		{"past", now.Add(-time.Hour).Unix(), 5 * time.Hour, " ○"},
		{"reset now", now.Unix(), 5 * time.Hour, " ○"},
		{"last second", now.Add(time.Second).Unix(), 5 * time.Hour, " ◔"},
		{"quarter", now.Add(75 * time.Minute).Unix(), 5 * time.Hour, " ◔"},
		{"above quarter", now.Add(75*time.Minute + time.Second).Unix(), 5 * time.Hour, " ◑"},
		{"half", now.Add(150 * time.Minute).Unix(), 5 * time.Hour, " ◑"},
		{"above half", now.Add(150*time.Minute + time.Second).Unix(), 5 * time.Hour, " ◕"},
		{"three quarters", now.Add(225 * time.Minute).Unix(), 5 * time.Hour, " ◕"},
		{"above three quarters", now.Add(225*time.Minute + time.Second).Unix(), 5 * time.Hour, " ●"},
		{"full five hours", now.Add(5 * time.Hour).Unix(), 5 * time.Hour, " ●"},
		{"weekly quarter", now.Add(42 * time.Hour).Unix(), 7 * 24 * time.Hour, " ◔"},
		{"weekly above quarter", now.Add(42*time.Hour + time.Second).Unix(), 7 * 24 * time.Hour, " ◑"},
		{"full week", now.Add(7 * 24 * time.Hour).Unix(), 7 * 24 * time.Hour, " ●"},
		{"clamp unexpected reset", now.Add(30 * 24 * time.Hour).Unix(), 7 * 24 * time.Hour, " ●"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resetIndicator(tc.resetsAt, now, tc.duration); got != tc.want {
				t.Fatalf("resetIndicator = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResetIndicatorCountsDownWithoutRefreshing(t *testing.T) {
	now := time.Unix(1800000000, 0)
	value := snapshot{FiveHour: &window{UsedPercent: 24, ResetsAt: now.Add(2 * time.Hour).Unix()}}
	if got := format(value, now.Add(time.Hour)); got != "5h 76% ◔" {
		t.Fatalf("format after one hour = %q", got)
	}
}
