package models

import (
	"testing"
	"time"
)

func TestSignupStartTimeFallback(t *testing.T) {
	start := time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)
	imported := time.Date(2026, 12, 15, 11, 46, 0, 0, time.Local)
	signup := time.Date(2023, 5, 1, 0, 0, 0, 0, time.Local)

	cases := []struct {
		name string
		row  Activity
		want time.Time
	}{
		{name: "explicit signup start wins", row: Activity{StartTime: start, CreateTime: imported, SignupStart: &signup}, want: signup},
		{name: "created before start uses create time", row: Activity{StartTime: start, CreateTime: start.AddDate(0, 0, -10)}, want: start.AddDate(0, 0, -10)},
		{name: "imported after start clamps to start", row: Activity{StartTime: start, CreateTime: imported}, want: start},
		{name: "zero create time uses start", row: Activity{StartTime: start}, want: start},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.row.SignupStartTime(); !got.Equal(c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
