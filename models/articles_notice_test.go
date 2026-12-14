package models

import (
	"testing"
	"time"
)

// seedNoticeTestArticles 构造 2 篇普通文章 + 2 条公告(1 条置顶、1 条仅成员可见)。
func seedNoticeTestArticles(t *testing.T) (dbAuthor User, articleIds []int, noticeIds []int) {
	t.Helper()
	db := ConnInstance

	dbAuthor = User{AccountEmail: "admin@example.com", NickName: "管理员", Role: "admin"}
	if err := db.Create(&dbAuthor).Error; err != nil {
		t.Fatalf("create author: %v", err)
	}

	base := time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	mk := func(title string, articleType string, visibility string, pinned int8, day int) Article {
		row := Article{
			Title:       title,
			Content:     "正文",
			PubStatus:   1,
			Visibility:  visibility,
			ArticleType: articleType,
			Pinned:      pinned,
			AuthorId:    dbAuthor.Id,
			CreateTime:  base.AddDate(0, 0, day),
			UpdateTime:  base.AddDate(0, 0, day),
		}
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("create article %s: %v", title, err)
		}
		return row
	}

	a1 := mk("普通文章A", ArticleTypeArticle, VisibilityPublic, 0, 1)
	a2 := mk("普通文章B", ArticleTypeArticle, VisibilityPublic, 0, 2)
	n1 := mk("置顶公告", ArticleTypeNotice, VisibilityPublic, 1, 3)
	n2 := mk("成员公告", ArticleTypeNotice, VisibilityMember, 0, 4)
	return dbAuthor, []int{a1.Id, a2.Id}, []int{n1.Id, n2.Id}
}

func TestArticleQueriesExcludeNotices(t *testing.T) {
	setupAdminPaginationDB(t)
	author, articleIds, noticeIds := seedNoticeTestArticles(t)

	anonymous := ArticleViewer{}

	// 读者端文章列表与总数:只含普通文章
	list, err := new(Article).GetArticleListView(anonymous, 1)
	if err != nil {
		t.Fatalf("article list: %v", err)
	}
	if len(list) != len(articleIds) {
		t.Fatalf("article list size = %d, want %d", len(list), len(articleIds))
	}
	for _, row := range list {
		for _, noticeId := range noticeIds {
			if row.Id == noticeId {
				t.Fatalf("notice %d leaked into article list", noticeId)
			}
		}
	}

	total, err := new(Article).GetPublishedTotal(anonymous)
	if err != nil {
		t.Fatalf("published total: %v", err)
	}
	if total != len(articleIds) {
		t.Fatalf("published total = %d, want %d", total, len(articleIds))
	}

	feed, err := new(Article).GetPublishedArticlesForFeed(anonymous, 10)
	if err != nil {
		t.Fatalf("feed: %v", err)
	}
	if len(feed) != len(articleIds) {
		t.Fatalf("feed size = %d, want %d", len(feed), len(articleIds))
	}

	// 标签/专辑聚合用的按 ID 查询也不能带出公告
	byIds, err := new(Article).GetPublishedArticlesByIds(anonymous, append(append([]int{}, articleIds...), noticeIds...))
	if err != nil {
		t.Fatalf("by ids: %v", err)
	}
	if len(byIds) != len(articleIds) {
		t.Fatalf("by ids size = %d, want %d", len(byIds), len(articleIds))
	}

	// 成员中心「我的文章」只列普通文章
	mine, err := new(Article).GetArticlesByAuthor(author.Id)
	if err != nil {
		t.Fatalf("by author: %v", err)
	}
	if len(mine) != len(articleIds) {
		t.Fatalf("my articles = %d, want %d", len(mine), len(articleIds))
	}

	// 后台文章列表/总数同样只含普通文章
	adminList, err := new(Article).GetArticlesList("createTime DESC", 1)
	if err != nil {
		t.Fatalf("admin article list: %v", err)
	}
	if len(adminList) != len(articleIds) {
		t.Fatalf("admin article list size = %d, want %d", len(adminList), len(articleIds))
	}
	adminTotal, err := new(Article).GetArticlesTotal()
	if err != nil {
		t.Fatalf("admin total: %v", err)
	}
	if adminTotal != len(articleIds) {
		t.Fatalf("admin total = %d, want %d", adminTotal, len(articleIds))
	}
}

func TestNoticeListQueries(t *testing.T) {
	setupAdminPaginationDB(t)
	_, _, noticeIds := seedNoticeTestArticles(t)

	anonymous := ArticleViewer{}
	notices, err := new(Article).GetNoticeList(anonymous, 1)
	if err != nil {
		t.Fatalf("notice list: %v", err)
	}
	// 匿名读者只能看到公开公告(置顶那条)
	if len(notices) != 1 {
		t.Fatalf("anonymous notice count = %d, want 1", len(notices))
	}
	if notices[0].Id != noticeIds[0] {
		t.Fatalf("anonymous notice id = %d, want pinned public one %d", notices[0].Id, noticeIds[0])
	}
	if notices[0].Pinned != 1 {
		t.Fatalf("pinned = %d, want 1", notices[0].Pinned)
	}

	// 登录成员能看到两条,置顶排在最前
	member := ArticleViewer{LoggedIn: true, UserId: 999}
	all, err := new(Article).GetNoticeList(member, 1)
	if err != nil {
		t.Fatalf("member notice list: %v", err)
	}
	if len(all) != len(noticeIds) {
		t.Fatalf("member notice count = %d, want %d", len(all), len(noticeIds))
	}
	if all[0].Id != noticeIds[0] {
		t.Fatalf("first notice = %d, want pinned %d", all[0].Id, noticeIds[0])
	}

	total, err := new(Article).GetNoticeTotal(member)
	if err != nil {
		t.Fatalf("member notice total: %v", err)
	}
	if total != len(noticeIds) {
		t.Fatalf("member notice total = %d, want %d", total, len(noticeIds))
	}

	// 后台公告列表包含全部公告,置顶优先
	adminList, err := new(Article).GetNoticesAdminList(1)
	if err != nil {
		t.Fatalf("admin notice list: %v", err)
	}
	if len(adminList) != len(noticeIds) {
		t.Fatalf("admin notice size = %d, want %d", len(adminList), len(noticeIds))
	}
	if adminList[0].Id != noticeIds[0] {
		t.Fatalf("admin first notice = %d, want pinned %d", adminList[0].Id, noticeIds[0])
	}
	adminTotal, err := new(Article).GetNoticesAdminTotal()
	if err != nil {
		t.Fatalf("admin notice total: %v", err)
	}
	if adminTotal != len(noticeIds) {
		t.Fatalf("admin notice total = %d, want %d", adminTotal, len(noticeIds))
	}

	// 置顶开关可以取消
	if err := new(Article).UpdatePinned(noticeIds[0], 0); err != nil {
		t.Fatalf("update pinned: %v", err)
	}
	row, err := new(Article).GetArticleInfo(noticeIds[0])
	if err != nil {
		t.Fatalf("get notice: %v", err)
	}
	if row.Pinned != 0 {
		t.Fatalf("pinned after update = %d, want 0", row.Pinned)
	}
}
