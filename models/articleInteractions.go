package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	. "happyblog/library"
)

// 文章互动:点赞 / 点踩(每人每篇一条)与赠送礼物(每次一条)。

const (
	ReactionLike    = "like"
	ReactionDislike = "dislike"
)

// ArticleGiftTypes 合法礼物品类,与前端展示顺序保持一致。
var ArticleGiftTypes = []string{"flower", "cake", "beer", "star", "heart", "crown"}

// ValidArticleGiftType 判断礼物品类是否合法。
func ValidArticleGiftType(giftType string) bool {
	for _, t := range ArticleGiftTypes {
		if t == giftType {
			return true
		}
	}
	return false
}

// ArticleReaction 点赞/点踩记录:同一用户对同一文章只有一条,重复操作走更新。
type ArticleReaction struct {
	Id         int       `gorm:"primaryKey" json:"id"`
	ArticleId  int       `gorm:"column:articleId;uniqueIndex:uk_article_reaction;index:idx_reaction_article" json:"articleId"`
	UserId     int       `gorm:"column:userId;uniqueIndex:uk_article_reaction;index:idx_reaction_user" json:"-"`
	Kind       string    `gorm:"column:kind;size:8" json:"kind"`
	CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
	UpdateTime time.Time `gorm:"column:updateTime" json:"-"`
}

func (ArticleReaction) TableName() string {
	return "happyblog_tblArticleReaction"
}

// ArticleGift 礼物记录:每赠送一次写入一条,便于统计实际数量。
type ArticleGift struct {
	Id         int       `gorm:"primaryKey" json:"id"`
	ArticleId  int       `gorm:"column:articleId;index:idx_gift_article" json:"articleId"`
	UserId     int       `gorm:"column:userId;index:idx_gift_user" json:"-"`
	GiftType   string    `gorm:"column:giftType;size:16" json:"giftType"`
	CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
}

func (ArticleGift) TableName() string {
	return "happyblog_tblArticleGift"
}

// LikerRow 点赞人展示字段(只含公开信息)。
type LikerRow struct {
	Id           int    `gorm:"column:id"`
	NickName     string `gorm:"column:nick_name"`
	HeadImageUri string `gorm:"column:head_image_uri"`
}

// GifterSummary 送礼人汇总:总份数与最近一次送礼时间。
type GifterSummary struct {
	UserId       int       `gorm:"column:userId"`
	NickName     string    `gorm:"column:nick_name"`
	HeadImageUri string    `gorm:"column:head_image_uri"`
	GiftCount    int64     `gorm:"column:giftCount"`
	LastTime     time.Time `gorm:"column:lastTime"`
}

// GiftTypeCountRow 某用户对某文章的礼物按品类汇总。
type GiftTypeCountRow struct {
	UserId   int    `gorm:"column:userId"`
	GiftType string `gorm:"column:giftType"`
	Count    int64  `gorm:"column:cnt"`
}

// ---------- 点赞 / 点踩 ----------

// GetReactionKind 返回用户对文章的当前选择(like / dislike / 空)。
func (model ArticleReaction) GetReactionKind(articleId, userId int) (string, error) {
	var row ArticleReaction
	err := ConnInstance.Where("articleId = ? AND userId = ?", articleId, userId).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	if err != nil {
		Logf("get article reaction err", "%v", err)
	}
	return row.Kind, err
}

// SetReaction 写入点赞/点踩;kind 为空表示取消。唯一键保证一人一条。
func (model ArticleReaction) SetReaction(articleId, userId int, kind string) error {
	if kind == "" {
		return model.Clear(articleId, userId)
	}
	now := time.Now()
	row := ArticleReaction{
		ArticleId:  articleId,
		UserId:     userId,
		Kind:       kind,
		CreateTime: now,
		UpdateTime: now,
	}
	err := ConnInstance.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "articleId"}, {Name: "userId"}},
		DoUpdates: clause.AssignmentColumns([]string{"kind", "updateTime"}),
	}).Create(&row).Error
	if err != nil {
		Logf("set article reaction err", "%v", err)
	}
	return err
}

// Clear 取消点赞/点踩。
func (model ArticleReaction) Clear(articleId, userId int) error {
	err := ConnInstance.Where("articleId = ? AND userId = ?", articleId, userId).Delete(&model).Error
	if err != nil {
		Logf("clear article reaction err", "%v", err)
	}
	return err
}

// CountByKind 统计某篇文章的点赞或点踩数量。
func (model ArticleReaction) CountByKind(articleId int, kind string) int64 {
	var total int64
	ConnInstance.Model(&model).Where("articleId = ? AND kind = ?", articleId, kind).Count(&total)
	return total
}

// RecentLikers 最近点赞的用户列表(不含点踩,点踩的人永不公开)。
func (model ArticleReaction) RecentLikers(articleId, limit int) ([]LikerRow, error) {
	rows := make([]LikerRow, 0)
	err := ConnInstance.Table(model.TableName()+" AS r").
		Select("u.id AS id, u.nickName AS nick_name, u.headImageUri AS head_image_uri").
		Joins("JOIN "+(User{}).TableName()+" AS u ON u.id = r.userId").
		Where("r.articleId = ? AND r.kind = ?", articleId, ReactionLike).
		Order("r.createTime DESC, r.id DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		Logf("list article likers err", "%v", err)
	}
	return rows, err
}

// ---------- 礼物 ----------

// AddGift 记录一次赠送。
func (model ArticleGift) AddGift(articleId, userId int, giftType string) error {
	err := ConnInstance.Create(&ArticleGift{
		ArticleId:  articleId,
		UserId:     userId,
		GiftType:   giftType,
		CreateTime: time.Now(),
	}).Error
	if err != nil {
		Logf("add article gift err", "%v", err)
	}
	return err
}

// CountByArticle 礼物总份数(按实际赠送次数累计)。
func (model ArticleGift) CountByArticle(articleId int) int64 {
	var total int64
	ConnInstance.Model(&model).Where("articleId = ?", articleId).Count(&total)
	return total
}

// CountGifters 送过礼物的不同用户数。
func (model ArticleGift) CountGifters(articleId int) int64 {
	var total int64
	ConnInstance.Model(&model).Where("articleId = ?", articleId).Distinct("userId").Count(&total)
	return total
}

// RecentGifters 最近送礼的用户(按用户聚合),limit 为人数上限。
func (model ArticleGift) RecentGifters(articleId, limit int) ([]GifterSummary, error) {
	rows := make([]GifterSummary, 0)
	err := ConnInstance.Table(model.TableName()+" AS g").
		Select("g.userId AS userId, u.nickName AS nick_name, u.headImageUri AS head_image_uri, COUNT(*) AS giftCount, MAX(g.createTime) AS lastTime").
		Joins("JOIN "+(User{}).TableName()+" AS u ON u.id = g.userId").
		Where("g.articleId = ?", articleId).
		Group("g.userId, u.nickName, u.headImageUri").
		Order("lastTime DESC").
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		Logf("list article gifters err", "%v", err)
	}
	return rows, err
}

// GiftTypeCountsByUsers 批量取这些用户对文章的礼物品类汇总。
func (model ArticleGift) GiftTypeCountsByUsers(articleId int, userIds []int) ([]GiftTypeCountRow, error) {
	rows := make([]GiftTypeCountRow, 0)
	if len(userIds) == 0 {
		return rows, nil
	}
	err := ConnInstance.Model(&model).
		Select("userId, giftType, COUNT(*) AS cnt").
		Where("articleId = ? AND userId IN ?", articleId, userIds).
		Group("userId, giftType").
		Scan(&rows).Error
	if err != nil {
		Logf("count article gift types err", "%v", err)
	}
	return rows, err
}

// RemoveByArticle 文章删除时清理互动记录。
func (model ArticleReaction) RemoveByArticle(articleId int) {
	if err := ConnInstance.Where("articleId = ?", articleId).Delete(&model).Error; err != nil {
		Logf("remove article reactions err", "%v", err)
	}
}

// RemoveByArticle 文章删除时清理礼物记录。
func (model ArticleGift) RemoveByArticle(articleId int) {
	if err := ConnInstance.Where("articleId = ?", articleId).Delete(&model).Error; err != nil {
		Logf("remove article gifts err", "%v", err)
	}
}
