package models

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupJoinClaimTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "join.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &JoinRequest{}, &Work{}); err != nil {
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

func TestJoinRequestLifecycle(t *testing.T) {
	setupJoinClaimTestDB(t)

	target := User{AccountEmail: "host@example.com", NickName: "host", Role: "member"}
	if err := ConnInstance.Create(&target).Error; err != nil {
		t.Fatalf("create target: %v", err)
	}

	requestId, err := new(JoinRequest).CreateJoinRequest(JoinRequest{
		Email:        "newbie@example.com",
		PasswordHash: "hash",
		TargetUserId: target.Id,
	})
	if err != nil || requestId == 0 {
		t.Fatalf("create request: id=%d err=%v", requestId, err)
	}
	if active, _ := new(JoinRequest).HasActiveJoinRequest("newbie@example.com"); !active {
		t.Fatal("request should be active")
	}

	// 只有被点名的成员能处理
	if rows, _ := new(JoinRequest).RejectJoinRequest(requestId, target.Id+1); rows != 0 {
		t.Fatal("other member should not be able to process the request")
	}
	if rows, _ := new(JoinRequest).ApproveJoinRequest(requestId, target.Id, "token-hash", time.Now().Add(time.Hour)); rows != 1 {
		t.Fatal("approve should affect one row")
	}

	user, err := new(JoinRequest).VerifyJoinRequest("token-hash")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if user.AccountEmail != "newbie@example.com" || user.NickName != "newbie" || user.Role != "member" || user.EmailVerify != 1 {
		t.Fatalf("unexpected user: %+v", user)
	}
	if _, err := new(JoinRequest).VerifyJoinRequest("token-hash"); err == nil {
		t.Fatal("token should be single use")
	}

	var saved JoinRequest
	if err := ConnInstance.First(&saved, requestId).Error; err != nil {
		t.Fatalf("load request: %v", err)
	}
	if saved.Status != JoinStatusVerified || saved.TokenHash != "" {
		t.Fatalf("unexpected request state: %+v", saved)
	}
}

func TestWorkClaim(t *testing.T) {
	setupJoinClaimTestDB(t)

	work := Work{Title: "历史作品", Type: WorkTypeImages, Status: WorkStatusApproved, Images: []string{"https://cdn.example.com/a.webp"}}
	if err := ConnInstance.Create(&work).Error; err != nil {
		t.Fatalf("create work: %v", err)
	}
	if got := work.FillDerived().Claimable; !got {
		t.Fatal("unowned approved work should be claimable")
	}

	if rows := new(Work).ClaimWork(work.Id, 7, "认领人"); rows != 1 {
		t.Fatalf("first claim should affect one row, got %d", rows)
	}
	if rows := new(Work).ClaimWork(work.Id, 8, "另一个人"); rows != 0 {
		t.Fatalf("second claim should fail, got %d", rows)
	}

	saved, err := new(Work).GetApprovedWorkInfo(work.Id)
	if err != nil {
		t.Fatalf("load work: %v", err)
	}
	if saved.AuthorId != 7 || saved.AuthorName != "认领人" || saved.ClaimTime == nil {
		t.Fatalf("unexpected claimed work: %+v", saved)
	}
	if saved.Claimable {
		t.Fatal("claimed work should not be claimable")
	}
}
