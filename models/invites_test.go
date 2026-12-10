package models

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupInviteTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "invite.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &InviteCode{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	old := ConnInstance
	ConnInstance = db
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		ConnInstance = old
	})
	return db
}

func TestInviteDailyLimitAndSingleUse(t *testing.T) {
	db := setupInviteTestDB(t)
	creator := User{AccountEmail: "creator@example.com", NickName: "creator", Role: "member"}
	if err := db.Create(&creator).Error; err != nil {
		t.Fatalf("create creator: %v", err)
	}

	var first InviteCode
	for i := 0; i < InviteDailyLimit; i++ {
		row, err := (InviteCode{}).CreateFor(creator.Id)
		if err != nil {
			t.Fatalf("create #%d: %v", i+1, err)
		}
		if i == 0 {
			first = row
		}
	}
	if _, err := (InviteCode{}).CreateFor(creator.Id); !errors.Is(err, ErrInviteDailyLimit) {
		t.Fatalf("6th create should hit daily limit, got %v", err)
	}
	if got := (InviteCode{}).CountToday(creator.Id); got != InviteDailyLimit {
		t.Fatalf("CountToday = %d, want %d", got, InviteDailyLimit)
	}

	user, err := RegisterWithInvite(first.Code, User{
		AccountEmail:    "newbie@example.com",
		AccountPassword: "hash",
		NickName:        "newbie",
	})
	if err != nil {
		t.Fatalf("register with invite: %v", err)
	}
	if user.Role != "member" || user.Id == 0 {
		t.Fatalf("unexpected user: %+v", user)
	}

	code, _ := new(InviteCode).ListByCreator(creator.Id)
	used := 0
	for _, c := range code {
		if c.Code == first.Code {
			if c.Used != 1 || c.UsedBy != user.Id {
				t.Fatalf("code not marked used: %+v", c)
			}
			used++
		}
	}
	if used != 1 {
		t.Fatalf("used code not found")
	}

	if _, err := RegisterWithInvite(first.Code, User{
		AccountEmail:    "another@example.com",
		AccountPassword: "hash",
	}); !errors.Is(err, ErrInviteInvalid) {
		t.Fatalf("reuse should be invalid, got %v", err)
	}

	if _, err := RegisterWithInvite("ZZZZZZZZ", User{
		AccountEmail:    "third@example.com",
		AccountPassword: "hash",
	}); !errors.Is(err, ErrInviteInvalid) {
		t.Fatalf("bogus code should be invalid, got %v", err)
	}
}
