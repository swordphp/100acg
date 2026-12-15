package controller

import (
	"testing"
	"time"

	. "happyblog/models"
)

func TestBuildActivityStagesSimple(t *testing.T) {
	start := time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)
	after := time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local)
	row := Activity{Mode: ActivityModeSimple, StartTime: start, CreateTime: after}

	stages := buildActivityStages(row, after)
	if len(stages) != 1 || stages[0].Key != "event" {
		t.Fatalf("ended historical simple activity should only show event stage, got %+v", stages)
	}
	if !stages[0].Start.Equal(start) || !stages[0].End.Equal(start) {
		t.Fatalf("event stage should use activity time, got %+v", stages[0])
	}

	upcoming := buildActivityStages(Activity{Mode: ActivityModeSimple, StartTime: after.AddDate(0, 1, 0)}, after)
	if len(upcoming) != 2 || upcoming[0].Key != "signup" || upcoming[1].Key != "event" {
		t.Fatalf("upcoming simple activity should keep signup stage, got %+v", upcoming)
	}
}

func TestBuildActivityStagesConfiguredSignup(t *testing.T) {
	start := time.Date(2023, 6, 1, 0, 0, 0, 0, time.Local)
	signupStart := time.Date(2023, 5, 1, 0, 0, 0, 0, time.Local)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local)
	row := Activity{Mode: ActivityModeSimple, StartTime: start, SignupStart: &signupStart, CreateTime: now}

	stages := buildActivityStages(row, now)
	if len(stages) != 2 || stages[0].Key != "signup" {
		t.Fatalf("explicit signup window should be kept, got %+v", stages)
	}
	if !stages[0].Start.Equal(signupStart) {
		t.Fatalf("signup stage should use configured start, got %+v", stages[0])
	}
}
