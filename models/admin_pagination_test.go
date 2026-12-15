package models

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupAdminPaginationDB 准备一个只含活动/专辑的空库,用于后台分页测试。
func setupAdminPaginationDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "pagination.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &Activity{}, &Album{}, &Article{}, &Work{}); err != nil {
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

func TestGetActivitiesPage(t *testing.T) {
	db := setupAdminPaginationDB(t)

	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 25; i++ {
		row := Activity{
			Title:     "活动",
			StartTime: base.AddDate(0, 0, i),
			CreateTime: base,
		}
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("create activity: %v", err)
		}
	}

	page1, err := new(Activity).GetActivitiesPage(1, 20)
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if len(page1) != 20 {
		t.Fatalf("page 1 size = %d, want 20", len(page1))
	}
	// 按活动时间倒序:最新一条(第 25 条)排第一。
	if !page1[0].StartTime.Equal(base.AddDate(0, 0, 24)) {
		t.Fatalf("page 1 first startTime = %v, want latest", page1[0].StartTime)
	}
	for i := 1; i < len(page1); i++ {
		if page1[i].StartTime.After(page1[i-1].StartTime) {
			t.Fatalf("page 1 not sorted desc at %d", i)
		}
	}

	page2, err := new(Activity).GetActivitiesPage(2, 20)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if len(page2) != 5 {
		t.Fatalf("page 2 size = %d, want 5", len(page2))
	}

	page3, err := new(Activity).GetActivitiesPage(3, 20)
	if err != nil {
		t.Fatalf("page 3: %v", err)
	}
	if len(page3) != 0 {
		t.Fatalf("page 3 size = %d, want 0", len(page3))
	}

	total, err := new(Activity).GetActivitiesTotal()
	if err != nil {
		t.Fatalf("total: %v", err)
	}
	if total != 25 {
		t.Fatalf("total = %d, want 25", total)
	}
}

func TestGetAlbumPage(t *testing.T) {
	db := setupAdminPaginationDB(t)

	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 25; i++ {
		row := Album{
			AlbumName:  "专辑",
			CreateTime: base.AddDate(0, 0, i),
		}
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("create album: %v", err)
		}
	}

	page1, err := new(Album).GetAlbumList(1)
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if len(page1) != 20 {
		t.Fatalf("page 1 size = %d, want 20", len(page1))
	}
	if !page1[0].CreateTime.Equal(base.AddDate(0, 0, 24)) {
		t.Fatalf("page 1 first createTime = %v, want latest", page1[0].CreateTime)
	}

	page2, err := new(Album).GetAlbumList(2)
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if len(page2) != 5 {
		t.Fatalf("page 2 size = %d, want 5", len(page2))
	}

	total, err := new(Album).GetAlbumTotal()
	if err != nil {
		t.Fatalf("total: %v", err)
	}
	if total != 25 {
		t.Fatalf("total = %d, want 25", total)
	}
}
