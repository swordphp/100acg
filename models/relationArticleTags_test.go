package models

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRelationArticleTagsClearAll(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "tags.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&RelationArticleTags{}); err != nil {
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

	rel := RelationArticleTags{}
	rel.Relations([]int{1, 2, 3}, 7)
	var count int64
	db.Model(&RelationArticleTags{}).Where("articleId = ?", 7).Count(&count)
	if count != 3 {
		t.Fatalf("tags = %d, want 3", count)
	}

	// 提交空标签列表表示清空该文章的全部标签
	rel.Relations(nil, 7)
	db.Model(&RelationArticleTags{}).Where("articleId = ?", 7).Count(&count)
	if count != 0 {
		t.Fatalf("tags after clear = %d, want 0", count)
	}
}
