package models

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupGalleryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "gallery.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &Article{}, &Gallery{}, &GalleryImage{}, &GalleryTag{}, &Tags{}); err != nil {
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

func galleryTitles(rows []Gallery) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Title)
	}
	sort.Strings(out)
	return out
}

func TestGalleryVisibilityAndArticleLink(t *testing.T) {
	db := setupGalleryTestDB(t)

	author := User{AccountEmail: "author@example.com", NickName: "author", Role: "member"}
	other := User{AccountEmail: "other@example.com", NickName: "other", Role: "member"}
	admin := User{AccountEmail: "admin@example.com", NickName: "admin", Role: "admin"}
	for _, u := range []*User{&author, &other, &admin} {
		if err := db.Create(u).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
	}

	// 三篇已发布文章 + 一篇草稿,图集可见范围与文章保持一致
	articleIds := map[string]int{}
	for _, vis := range []string{VisibilityPublic, VisibilityMember, VisibilityPrivate} {
		id := (Article{}).CreateArticleRow(Article{Title: "article-" + vis, AuthorId: author.Id, PubStatus: 1, Visibility: vis})
		articleIds[vis] = id
	}
	draftId := (Article{}).CreateArticleRow(Article{Title: "article-draft", AuthorId: author.Id, PubStatus: 0, Visibility: VisibilityPublic})

	create := func(title, vis string, articleId int) int {
		id, err := (Gallery{}).SaveGallery(Gallery{
			Title: title, ArticleId: articleId, AuthorId: author.Id, Visibility: vis,
		}, []string{"/img/" + title + "-1.jpg", "/img/" + title + "-2.jpg"})
		if err != nil {
			t.Fatalf("create gallery %s: %v", title, err)
		}
		return id
	}

	// 独立图集
	gPublic := create("standalone-public", VisibilityPublic, 0)
	create("standalone-member", VisibilityMember, 0)
	create("standalone-private", VisibilityPrivate, 0)
	// 文章关联图集
	create("linked-public", VisibilityPublic, articleIds[VisibilityPublic])
	create("linked-member", VisibilityMember, articleIds[VisibilityMember])
	create("linked-private", VisibilityPrivate, articleIds[VisibilityPrivate])
	// 草稿文章的图集:即使 visibility=public 也不应出现在公开列表
	create("linked-draft", VisibilityPublic, draftId)

	cases := []struct {
		name   string
		viewer ArticleViewer
		want   []string
	}{
		{"anonymous", ArticleViewer{}, []string{"linked-public", "standalone-public"}},
		{"other-member", ArticleViewer{LoggedIn: true, UserId: other.Id}, []string{"linked-member", "linked-public", "standalone-member", "standalone-public"}},
		{"author", ArticleViewer{LoggedIn: true, UserId: author.Id}, []string{"linked-member", "linked-private", "linked-public", "standalone-member", "standalone-private", "standalone-public"}},
		{"admin", ArticleViewer{LoggedIn: true, UserId: admin.Id, IsAdmin: true}, []string{"linked-member", "linked-private", "linked-public", "standalone-member", "standalone-private", "standalone-public"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := (Gallery{}).GetGalleriesForViewer(tc.viewer, 0)
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			got := galleryTitles(rows)
			want := append([]string(nil), tc.want...)
			sort.Strings(want)
			if len(got) != len(want) {
				t.Fatalf("list = %v, want %v", got, want)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("list = %v, want %v", got, want)
				}
			}

			// 详情:公开图集可读;私密图集仅作者/管理员可读
			detail, _ := (Gallery{}).GetGalleryForViewer(tc.viewer, gPublic)
			if detail.Id == 0 {
				t.Fatalf("public gallery detail should be visible")
			}
			if len(detail.Images) != 2 {
				t.Fatalf("images = %d, want 2", len(detail.Images))
			}
		})
	}
}

func TestGalleryUpdateReplacesImagesAndSyncVisibility(t *testing.T) {
	db := setupGalleryTestDB(t)
	author := User{AccountEmail: "a@example.com", NickName: "a", Role: "member"}
	if err := db.Create(&author).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	id, err := (Gallery{}).SaveGallery(Gallery{Title: "g", AuthorId: author.Id, Visibility: VisibilityMember}, []string{"u1", "u2", "u3"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := (Gallery{}).SaveGallery(Gallery{Id: id, Title: "g2", AuthorId: author.Id, Visibility: VisibilityMember}, []string{"u2", "u4"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	row, _ := (Gallery{}).GetGalleryInfo(id)
	if row.Title != "g2" {
		t.Fatalf("title = %q", row.Title)
	}
	if len(row.Images) != 2 || row.Images[0].Url != "u2" || row.Images[1].Url != "u4" {
		t.Fatalf("images = %+v", row.Images)
	}

	// 文章可见范围同步到关联图集
	articleId := (Article{}).CreateArticleRow(Article{Title: "a", AuthorId: author.Id, PubStatus: 1, Visibility: VisibilityMember})
	linkedId, _ := (Gallery{}).SaveGallery(Gallery{Title: "linked", ArticleId: articleId, AuthorId: author.Id, Visibility: VisibilityMember}, []string{"x"})
	(Gallery{}).SyncArticleVisibility(articleId, VisibilityPrivate)
	linked, _ := (Gallery{}).GetGalleryInfo(linkedId)
	if linked.Visibility != VisibilityPrivate {
		t.Fatalf("linked visibility = %q, want private", linked.Visibility)
	}

	// 删除文章对应的图集
	(Gallery{}).DeleteByArticle(articleId)
	if _, err := (Gallery{}).GetGalleryInfo(linkedId); err == nil {
		t.Fatalf("gallery should be deleted with article")
	}
}

func TestGalleryTags(t *testing.T) {
	db := setupGalleryTestDB(t)

	tagA := Tags{TagName: "吐槽"}
	tagB := Tags{TagName: "活动留念"}
	for _, tag := range []*Tags{&tagA, &tagB} {
		if err := db.Create(tag).Error; err != nil {
			t.Fatalf("create tag: %v", err)
		}
	}

	id, err := (Gallery{}).SaveGallery(Gallery{Title: "tagged", Visibility: VisibilityPublic}, []string{"a.jpg"})
	if err != nil {
		t.Fatalf("save gallery: %v", err)
	}

	// 不存在的标签会被忽略
	if err := (Gallery{}).ReplaceTags(id, []int{tagA.Id, tagB.Id, 9999, tagA.Id}); err != nil {
		t.Fatalf("replace tags: %v", err)
	}
	row, _ := (Gallery{}).GetGalleryInfo(id)
	if len(row.Tags) != 2 {
		t.Fatalf("tags = %+v, want 2", row.Tags)
	}
	if row.Tags[0].TagName != "吐槽" || row.Tags[1].TagName != "活动留念" {
		t.Fatalf("tags = %+v", row.Tags)
	}

	// 再次替换时旧关联被清掉
	if err := (Gallery{}).ReplaceTags(id, []int{tagB.Id}); err != nil {
		t.Fatalf("replace tags again: %v", err)
	}
	row, _ = (Gallery{}).GetGalleryInfo(id)
	if len(row.Tags) != 1 || row.Tags[0].TagName != "活动留念" {
		t.Fatalf("tags after replace = %+v", row.Tags)
	}

	// 列表查询同样带出标签
	rows, _ := (Gallery{}).GetGalleriesForViewer(ArticleViewer{}, 0)
	if len(rows) != 1 || len(rows[0].Tags) != 1 {
		t.Fatalf("list tags = %+v", rows)
	}

	// 删除相册时清理标签关联
	(Gallery{}).RemoveGallery(id)
	var count int64
	db.Model(&GalleryTag{}).Where("galleryId = ?", id).Count(&count)
	if count != 0 {
		t.Fatalf("gallery tags left = %d", count)
	}
}
