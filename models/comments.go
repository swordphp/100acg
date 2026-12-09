package models

import (
    . "happyblog/library"
    "time"
)

// Comment 文章评论。成员登录后可对文章发表评论。
type Comment struct {
    Id         int       `gorm:"primaryKey" json:"id"`
    ArticleId  int       `gorm:"column:articleId;index" json:"articleId"`
    UserId     int       `gorm:"column:userId" json:"-"`
    UserInfo   User      `gorm:"foreignKey:UserId;references:Id" json:"userInfo"`
    Content    string    `gorm:"column:content;type:text" json:"content"`
    CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
}

func (Comment) TableName() string {
    return "happyblog_tblComment"
}

// GetByArticle 获取某篇文章的全部评论(按时间正序),并带出评论者信息
func (Comment) GetByArticle(articleId int) (rows []Comment, err error) {
    err = ConnInstance.Preload("UserInfo").
        Where("articleId = ?", articleId).
        Order("id ASC").
        Find(&rows).Error
    if err != nil {
        Logf("get comments err", "%v", err)
    }
    return
}

// GetById 按主键取单条评论
func (Comment) GetById(id int) (row Comment, err error) {
    err = ConnInstance.First(&row, id).Error
    return
}

// Create 新增评论
func (model Comment) Create(row Comment) (id int, err error) {
    row.CreateTime = time.Now()
    err = ConnInstance.Create(&row).Error
    if err != nil {
        Logf("create comment err", "%v", err)
    }
    return row.Id, err
}

// Remove 删除单条评论
func (model Comment) Remove(id int) (affect int64) {
    db := ConnInstance.Delete(Comment{}, "id = ?", id)
    return db.RowsAffected
}

// RemoveByArticle 删除某篇文章下的全部评论(文章删除时调用)
func (model Comment) RemoveByArticle(articleId int) (affect int64) {
    db := ConnInstance.Delete(Comment{}, "articleId = ?", articleId)
    return db.RowsAffected
}
