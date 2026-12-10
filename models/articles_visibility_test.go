package models

import (
	"path/filepath"
	"sort"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupArticleVisibilityTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "article.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &Article{}); err != nil {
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

func visibilitySet(rows []Article) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Visibility)
	}
	sort.Strings(out)
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestArticleVisibilityMatrix 覆盖 未登录 / 成员 / 作者 / 管理员 × public/member/private 的可见性矩阵。
func TestArticleVisibilityMatrix(t *testing.T) {
	db := setupArticleVisibilityTestDB(t)

	author := User{AccountEmail: "author@example.com", NickName: "author", Role: "member"}
	other := User{AccountEmail: "other@example.com", NickName: "other", Role: "member"}
	admin := User{AccountEmail: "admin@example.com", NickName: "admin", Role: "admin"}
	for _, u := range []*User{&author, &other, &admin} {
		if err := db.Create(u).Error; err != nil {
			t.Fatalf("create user %s: %v", u.NickName, err)
		}
	}

	ids := map[string]int{}
	for _, vis := range []string{VisibilityPublic, VisibilityMember, VisibilityPrivate} {
		row := Article{Title: "article-" + vis, AuthorId: author.Id, PubStatus: 1, Visibility: vis}
		id := (Article{}).CreateArticleRow(row)
		if id == 0 {
			t.Fatalf("create %s article failed", vis)
		}
		ids[vis] = id
	}

	// 默认值:未显式指定可见范围时按 member 保存

	allIds := []int{ids[VisibilityPublic], ids[VisibilityMember], ids[VisibilityPrivate]}

	cases := []struct {
		name   string
		viewer ArticleViewer
		want   []string
	}{
		{"anonymous", ArticleViewer{}, []string{VisibilityPublic}},
		{"other-member", ArticleViewer{LoggedIn: true, UserId: other.Id}, []string{VisibilityMember, VisibilityPublic}},
		{"author", ArticleViewer{LoggedIn: true, UserId: author.Id}, []string{VisibilityMember, VisibilityPrivate, VisibilityPublic}},
		{"admin", ArticleViewer{LoggedIn: true, UserId: admin.Id, IsAdmin: true}, []string{VisibilityMember, VisibilityPrivate, VisibilityPublic}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 详情:逐篇检查
			for _, vis := range []string{VisibilityPublic, VisibilityMember, VisibilityPrivate} {
				row, _ := (Article{}).GetPublishedArticleInfo(tc.viewer, ids[vis])
				wantVisible := false
				for _, w := range tc.want {
					if w == vis {
						wantVisible = true
					}
				}
				if wantVisible && row.Id == 0 {
					t.Fatalf("detail %s should be visible", vis)
				}
				if !wantVisible && row.Id != 0 {
					t.Fatalf("detail %s should NOT be visible", vis)
				}
			}

			// 列表
			list, err := (Article{}).GetArticleListView(tc.viewer, 1)
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			got := visibilitySet(list)
			want := append([]string(nil), tc.want...)
			sort.Strings(want)
			if !equalStrings(got, want) {
				t.Fatalf("list = %v, want %v", got, want)
			}

			// 标签/专辑入口使用的按 ID 批量查询
			batch, err := (Article{}).GetPublishedArticlesByIds(tc.viewer, allIds)
			if err != nil {
				t.Fatalf("by ids: %v", err)
			}
			got = visibilitySet(batch)
			if !equalStrings(got, want) {
				t.Fatalf("by ids = %v, want %v", got, want)
			}
		})
	}
}

// TestArticleVisibilityDefault 未显式指定可见范围时按 member 保存。
func TestArticleVisibilityDefault(t *testing.T) {
	db := setupArticleVisibilityTestDB(t)
	author := User{AccountEmail: "author@example.com", NickName: "author", Role: "member"}
	if err := db.Create(&author).Error; err != nil {
		t.Fatalf("create author: %v", err)
	}
	id := (Article{}).CreateArticleRow(Article{Title: "default", AuthorId: author.Id, PubStatus: 1})
	stored, _ := (Article{}).GetArticleInfo(id)
	if stored.Visibility != VisibilityMember {
		t.Fatalf("default visibility = %q, want %q", stored.Visibility, VisibilityMember)
	}
}

func TestNormalizeVisibility(t *testing.T) {
	cases := map[string]string{
		"":         VisibilityMember,
		"member":   VisibilityMember,
		" PUBLIC ": VisibilityPublic,
		"private":  VisibilityPrivate,
		"weird":    VisibilityMember,
	}
	for in, want := range cases {
		if got := NormalizeVisibility(in); got != want {
			t.Fatalf("NormalizeVisibility(%q) = %q, want %q", in, got, want)
		}
	}
}
