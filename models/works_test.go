package models

import (
	"testing"
)

func TestParseVideoLink(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		platform string
		embed    string
		wantErr  bool
	}{
		{name: "bilibili bv", url: "https://www.bilibili.com/video/BV1xx411c7mD?p=2", platform: "bilibili", embed: "https://player.bilibili.com/player.html?bvid=BV1xx411c7mD&page=1&high_quality=1&danmaku=0"},
		{name: "bilibili av", url: "https://www.bilibili.com/video/av170001", platform: "bilibili", embed: "https://player.bilibili.com/player.html?aid=170001&page=1&high_quality=1&danmaku=0"},
		{name: "youtube watch", url: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", platform: "youtube", embed: "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{name: "youtube short url", url: "https://youtu.be/dQw4w9WgXcQ", platform: "youtube", embed: "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{name: "youtube shorts", url: "https://www.youtube.com/shorts/abc123XYZ", platform: "youtube", embed: "https://www.youtube.com/embed/abc123XYZ"},
		{name: "vimeo", url: "https://vimeo.com/123456789", platform: "vimeo", embed: "https://player.vimeo.com/video/123456789"},
		{name: "mp4 file", url: "https://cdn.example.com/club/show.mp4", platform: "file", embed: "https://cdn.example.com/club/show.mp4"},
		{name: "unsupported host", url: "https://example.com/video/1", wantErr: true},
		{name: "short link", url: "https://b23.tv/abcdef", wantErr: true},
		{name: "not http", url: "javascript:alert(1)", wantErr: true},
		{name: "empty", url: "", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			platform, embed, err := ParseVideoLink(c.url)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got platform=%q embed=%q", platform, embed)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if platform != c.platform || embed != c.embed {
				t.Fatalf("got (%q, %q), want (%q, %q)", platform, embed, c.platform, c.embed)
			}
		})
	}
}

func TestWorkReviewFlow(t *testing.T) {
	setupAdminPaginationDB(t)

	author := User{AccountEmail: "author@example.com", NickName: "作者", Role: "member"}
	if err := ConnInstance.Create(&author).Error; err != nil {
		t.Fatalf("create author: %v", err)
	}

	pendingId := new(Work).CreateWork(Work{
		Title:       "翻唱:群青",
		Type:        WorkTypeAudio,
		Description: "第一次投稿",
		AudioUrl:    "https://cdn.example.com/works/audio/a.mp3",
		AuthorId:    author.Id,
	})
	if pendingId == 0 {
		t.Fatalf("create work returned 0")
	}
	pending, err := new(Work).GetWorkInfo(pendingId)
	if err != nil {
		t.Fatalf("get work: %v", err)
	}
	if pending.Status != WorkStatusPending {
		t.Fatalf("new work status = %q, want pending", pending.Status)
	}

	// 待审核作品不进入公开列表
	approved, err := new(Work).GetApprovedWorksPage(1, 12)
	if err != nil {
		t.Fatalf("approved list: %v", err)
	}
	if len(approved) != 0 {
		t.Fatalf("approved list size = %d, want 0", len(approved))
	}
	if _, err := new(Work).GetApprovedWorkInfo(pendingId); err == nil {
		t.Fatalf("pending work should not be visible publicly")
	}

	// 作者自己的列表能看到所有状态
	mine, err := new(Work).GetWorksByAuthor(author.Id)
	if err != nil {
		t.Fatalf("author works: %v", err)
	}
	if len(mine) != 1 || mine[0].Status != WorkStatusPending {
		t.Fatalf("author works = %+v, want one pending", mine)
	}

	// 审核通过后进入公开列表,详情可访问
	if rows := new(Work).ReviewWork(pendingId, WorkStatusApproved, "ok", 1); rows != 1 {
		t.Fatalf("review rows = %d, want 1", rows)
	}
	approved, _ = new(Work).GetApprovedWorksPage(1, 12)
	if len(approved) != 1 || approved[0].Id != pendingId {
		t.Fatalf("approved list = %+v, want the reviewed work", approved)
	}
	detail, err := new(Work).GetApprovedWorkInfo(pendingId)
	if err != nil || detail.Id != pendingId {
		t.Fatalf("approved detail err=%v id=%d", err, detail.Id)
	}

	// 作者修改后重新回到待审核,审核意见清空
	if rows := new(Work).UpdateWork(Work{
		Id:          pendingId,
		Title:       "翻唱:群青(重录)",
		Type:        WorkTypeAudio,
		AudioUrl:    "https://cdn.example.com/works/audio/b.mp3",
		Description: "重新录制",
		Images:      []string{},
	}); rows != 1 {
		t.Fatalf("update rows = %d, want 1", rows)
	}
	updated, _ := new(Work).GetWorkInfo(pendingId)
	if updated.Status != WorkStatusPending || updated.ReviewNote != "" {
		t.Fatalf("updated status=%q note=%q, want pending/empty", updated.Status, updated.ReviewNote)
	}

	// 不通过需要原因,状态与意见都要落库
	if rows := new(Work).ReviewWork(pendingId, WorkStatusRejected, "音频有杂音", 1); rows != 1 {
		t.Fatalf("reject rows = %d, want 1", rows)
	}
	rejected, _ := new(Work).GetWorkInfo(pendingId)
	if rejected.Status != WorkStatusRejected || rejected.ReviewNote != "音频有杂音" {
		t.Fatalf("rejected status=%q note=%q", rejected.Status, rejected.ReviewNote)
	}

	// 后台按状态过滤
	pendingList, _ := new(Work).GetAdminWorksPage(WorkStatusPending, 1)
	if len(pendingList) != 0 {
		t.Fatalf("pending admin list = %d, want 0", len(pendingList))
	}
	rejectedList, _ := new(Work).GetAdminWorksPage(WorkStatusRejected, 1)
	if len(rejectedList) != 1 || rejectedList[0].Id != pendingId {
		t.Fatalf("rejected admin list = %+v", rejectedList)
	}
	if total, _ := new(Work).GetAdminWorksTotal("all"); total != 1 {
		t.Fatalf("admin total = %d, want 1", total)
	}
}

func TestWorkImagesSerializer(t *testing.T) {
	setupAdminPaginationDB(t)

	images := []string{"https://cdn.example.com/1.webp", "https://cdn.example.com/2.webp"}
	id := new(Work).CreateWork(Work{
		Title:    "社团合影",
		Type:     WorkTypeImages,
		Images:   images,
		AuthorId: 1,
	})
	row, err := new(Work).GetWorkInfo(id)
	if err != nil {
		t.Fatalf("get work: %v", err)
	}
	if len(row.Images) != 2 || row.Images[0] != images[0] || row.Images[1] != images[1] {
		t.Fatalf("images roundtrip = %v, want %v", row.Images, images)
	}
}
