package models

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupPasswordResetTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "reset.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &PasswordReset{}); err != nil {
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

func TestPasswordResetLifecycle(t *testing.T) {
	setupPasswordResetTestDB(t)
	user := User{AccountEmail: "reset@example.com", NickName: "reset"}
	if err := ConnInstance.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	first := "hash-first"
	if err := (PasswordReset{}).CreatePasswordReset(user.Id, first, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create first: %v", err)
	}
	second := "hash-second"
	if err := (PasswordReset{}).CreatePasswordReset(user.Id, second, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create second: %v", err)
	}

	if row, _ := (PasswordReset{}).GetValidPasswordReset(first); row.Id != 0 {
		t.Fatalf("old token should be invalidated, got %+v", row)
	}
	row, err := (PasswordReset{}).GetValidPasswordReset(second)
	if err != nil || row.Id == 0 {
		t.Fatalf("second token should be valid: %v %+v", err, row)
	}

	if err := (PasswordReset{}).MarkPasswordResetUsed(row.Id); err != nil {
		t.Fatalf("mark used: %v", err)
	}
	if row, _ := (PasswordReset{}).GetValidPasswordReset(second); row.Id != 0 {
		t.Fatalf("used token should be rejected, got %+v", row)
	}
}

func TestPasswordResetExpiry(t *testing.T) {
	setupPasswordResetTestDB(t)
	user := User{AccountEmail: "expired@example.com", NickName: "expired"}
	if err := ConnInstance.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := (PasswordReset{}).CreatePasswordReset(user.Id, "expired", time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if row, _ := (PasswordReset{}).GetValidPasswordReset("expired"); row.Id != 0 {
		t.Fatalf("expired token should be rejected, got %+v", row)
	}
}
