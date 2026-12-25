package models

import (
	"testing"
	"time"
)

func TestWorkGuaranteeAndRemindDerived(t *testing.T) {
	now := time.Now()

	// 未满 12 小时不能催审核
	w1 := Work{
		AuthorId:    1,
		GuarantorId: 2,
		Status:      WorkStatusPending,
		CreateTime:  now.Add(-6 * time.Hour),
		UpdateTime:  now.Add(-6 * time.Hour),
	}.FillDerived()
	if w1.CanRemind {
		t.Fatalf("expected CanRemind=false before 12h")
	}
	if w1.SelfGuaranteed {
		t.Fatalf("expected SelfGuaranteed=false when guarantor != author")
	}

	// 超过 12 小时且无催审记录 -> 允许催审
	w2 := Work{
		AuthorId:    1,
		GuarantorId: 0,
		Status:      WorkStatusPending,
		CreateTime:  now.Add(-13 * time.Hour),
		UpdateTime:  now.Add(-13 * time.Hour),
	}.FillDerived()
	if !w2.CanRemind {
		t.Fatalf("expected CanRemind=true after 12h")
	}

	// 刚催审过 -> 冷却 12 小时
	recent := now.Add(-2 * time.Hour)
	w3 := Work{
		AuthorId:     1,
		GuarantorId:  2,
		Status:       WorkStatusPending,
		CreateTime:   now.Add(-24 * time.Hour),
		UpdateTime:   now.Add(-24 * time.Hour),
		LastRemindAt: &recent,
	}.FillDerived()
	if w3.CanRemind {
		t.Fatalf("expected CanRemind=false within 12h after lastRemindAt")
	}

	// 自审自担保标识
	w4 := Work{
		AuthorId:    5,
		GuarantorId: 5,
		Status:      WorkStatusApproved,
		CreateTime:  now.Add(-24 * time.Hour),
	}.FillDerived()
	if !w4.SelfGuaranteed {
		t.Fatalf("expected SelfGuaranteed=true when guarantor == author")
	}
	if w4.CanRemind {
		t.Fatalf("expected CanRemind=false when approved")
	}
}

func TestDarkRoomAccessAndAnonymize(t *testing.T) {
	now := time.Now()
	future := now.Add(6 * time.Hour)
	past := now.Add(-1 * time.Hour)

	if !(User{Role: "admin"}).IsInDarkRoom() {
		t.Fatalf("admin should always have darkroom access")
	}
	if !(User{Role: "member", InDarkRoom: 1}).IsInDarkRoom() {
		t.Fatalf("admin-forced member should have darkroom access")
	}
	if !(User{Role: "member", DarkRoomUntil: &future}).IsInDarkRoom() {
		t.Fatalf("self-entered member within 12h should have darkroom access")
	}
	if (User{Role: "member", DarkRoomUntil: &past}).IsInDarkRoom() {
		t.Fatalf("expired self-entered member should not have darkroom access")
	}
	if (User{Role: "member"}).IsInDarkRoom() {
		t.Fatalf("normal member should not have darkroom access")
	}

	anon := Work{
		Id:          9,
		Title:       "rejected work",
		AuthorId:    7,
		AuthorName:  "Alice",
		GuarantorId: 8,
		ReviewNote:  "secret note",
		ReviewerId:  1,
		Status:      WorkStatusRejected,
	}.FillDerived().AnonymizeForDarkRoom()
	if anon.AuthorId != 0 || anon.AuthorName != "匿名社员" || anon.GuarantorId != 0 || anon.ReviewerId != 0 || anon.ReviewNote != "" {
		t.Fatalf("darkroom anonymization leaked identity fields: %+v", anon)
	}
}
