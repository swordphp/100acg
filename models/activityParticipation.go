package models

import (
	"errors"
	"time"

	"gorm.io/gorm"

	. "happyblog/library"
)

// ActivitySignup 活动报名记录。每个成员对同一活动只能报名一次。
type ActivitySignup struct {
	Id         int       `gorm:"primaryKey" json:"id"`
	ActivityId int       `gorm:"column:activityId;uniqueIndex:uk_activity_signup" json:"activityId"`
	UserId     int       `gorm:"column:userId;uniqueIndex:uk_activity_signup" json:"userId"`
	CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
}

func (ActivitySignup) TableName() string {
	return "happyblog_tblActivitySignup"
}

// ActivityWork 活动作品。每个成员在同一活动下只能提交一件作品。
// AuthorName/BaseVotes 供历史活动迁移使用:作者不是站点账号时直接展示姓名,
// BaseVotes 记录迁移前已获得的票数(与站内投票相加后展示)。
type ActivityWork struct {
	Id         int       `gorm:"primaryKey" json:"id"`
	ActivityId int       `gorm:"column:activityId;uniqueIndex:uk_activity_work;index:idx_work_activity" json:"activityId"`
	UserId     int       `gorm:"column:userId;uniqueIndex:uk_activity_work;index:idx_work_user" json:"-"`
	UserInfo   User      `gorm:"foreignKey:UserId;references:Id" json:"userInfo"`
	AuthorName string    `gorm:"column:authorName;size:100" json:"authorName"`
	BaseVotes  int       `gorm:"column:baseVotes;default:0" json:"baseVotes"`
	Title      string    `gorm:"column:title;size:200" json:"title"`
	Cover      string    `gorm:"column:cover;size:500" json:"cover"`
	Link       string    `gorm:"column:link;size:500" json:"link"`
	Content    string    `gorm:"column:content;type:text" json:"content"`
	CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
	UpdateTime time.Time `gorm:"column:updateTime" json:"updateTime"`
}

func (ActivityWork) TableName() string {
	return "happyblog_tblActivityWork"
}

// ActivityVote 活动投票。每个成员在同一活动下只能投一票(可改投,唯一键保证不会刷票)。
type ActivityVote struct {
	Id         int       `gorm:"primaryKey" json:"id"`
	ActivityId int       `gorm:"column:activityId;uniqueIndex:uk_activity_vote;index:idx_vote_activity" json:"activityId"`
	WorkId     int       `gorm:"column:workId;index:idx_vote_work" json:"workId"`
	UserId     int       `gorm:"column:userId;uniqueIndex:uk_activity_vote" json:"-"`
	CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
	UpdateTime time.Time `gorm:"column:updateTime" json:"updateTime"`
}

func (ActivityVote) TableName() string {
	return "happyblog_tblActivityVote"
}

// ---------- 活动报名 ----------

func (model ActivitySignup) Get(activityId, userId int) (row ActivitySignup, err error) {
	err = ConnInstance.Where("activityId = ? AND userId = ?", activityId, userId).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return
}

func (model ActivitySignup) Create(activityId, userId int) error {
	row := ActivitySignup{ActivityId: activityId, UserId: userId, CreateTime: time.Now()}
	if err := ConnInstance.Create(&row).Error; err != nil {
		Logf("create activity signup err", "%v", err)
		return err
	}
	return nil
}

func (model ActivitySignup) Remove(activityId, userId int) (int64, error) {
	db := ConnInstance.Where("activityId = ? AND userId = ?", activityId, userId).Delete(&model)
	if db.Error != nil {
		Logf("remove activity signup err", "%v", db.Error)
	}
	return db.RowsAffected, db.Error
}

func (model ActivitySignup) CountByActivity(activityId int) int64 {
	var total int64
	ConnInstance.Model(&model).Where("activityId = ?", activityId).Count(&total)
	return total
}

// ---------- 活动作品 ----------

func (model ActivityWork) GetById(id int) (row ActivityWork, err error) {
	err = ConnInstance.Preload("UserInfo").First(&row, id).Error
	return
}

func (model ActivityWork) GetByActivityAndUser(activityId, userId int) (row ActivityWork, err error) {
	err = ConnInstance.Where("activityId = ? AND userId = ?", activityId, userId).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return
}

func (model ActivityWork) ListByActivity(activityId int) (rows []ActivityWork, err error) {
	err = ConnInstance.Preload("UserInfo").
		Where("activityId = ?", activityId).
		Order("id ASC").
		Find(&rows).Error
	if err != nil {
		Logf("list activity works err", "%v", err)
	}
	return
}

// SaveForUser 新建或更新某成员的作品。activityId + userId 唯一。
func (model ActivityWork) SaveForUser(row ActivityWork) (ActivityWork, error) {
	existing, err := model.GetByActivityAndUser(row.ActivityId, row.UserId)
	if err != nil {
		return row, err
	}
	now := time.Now()
	if existing.Id > 0 {
		row.Id = existing.Id
		row.UpdateTime = now
		err = ConnInstance.Model(&ActivityWork{}).
			Where("id = ? AND userId = ?", row.Id, row.UserId).
			Updates(map[string]interface{}{
				"title":      row.Title,
				"cover":      row.Cover,
				"link":       row.Link,
				"content":    row.Content,
				"updateTime": now,
			}).Error
		if err != nil {
			Logf("update activity work err", "%v", err)
			return row, err
		}
		return model.GetById(row.Id)
	}

	row.CreateTime = now
	row.UpdateTime = now
	if err := ConnInstance.Create(&row).Error; err != nil {
		// 并发重复提交:唯一键冲突时退回更新
		again, findErr := model.GetByActivityAndUser(row.ActivityId, row.UserId)
		if findErr == nil && again.Id > 0 {
			row.Id = again.Id
			row.UpdateTime = now
			if upErr := ConnInstance.Model(&ActivityWork{}).
				Where("id = ? AND userId = ?", row.Id, row.UserId).
				Updates(map[string]interface{}{
					"title":      row.Title,
					"cover":      row.Cover,
					"link":       row.Link,
					"content":    row.Content,
					"updateTime": now,
				}).Error; upErr == nil {
				return model.GetById(row.Id)
			}
		}
		Logf("create activity work err", "%v", err)
		return row, err
	}
	return model.GetById(row.Id)
}

func (model ActivityWork) Remove(id int) error {
	return ConnInstance.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("workId = ?", id).Delete(&ActivityVote{}).Error; err != nil {
			return err
		}
		return tx.Delete(&ActivityWork{}, "id = ?", id).Error
	})
}

// ---------- 活动投票 ----------

type activityVoteCount struct {
	WorkId int   `gorm:"column:workId"`
	Cnt    int64 `gorm:"column:cnt"`
}

func (model ActivityVote) Get(activityId, userId int) (row ActivityVote, err error) {
	err = ConnInstance.Where("activityId = ? AND userId = ?", activityId, userId).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return
}

// Cast 投票或改投。同一成员在同一活动只有一票,唯一键兜底。
func (model ActivityVote) Cast(activityId, workId, userId int) error {
	now := time.Now()
	existing, err := model.Get(activityId, userId)
	if err != nil {
		return err
	}
	if existing.Id == 0 {
		row := ActivityVote{
			ActivityId: activityId,
			WorkId:     workId,
			UserId:     userId,
			CreateTime: now,
			UpdateTime: now,
		}
		if err := ConnInstance.Create(&row).Error; err != nil {
			// 并发下唯一键冲突:改为更新已有票
			res := ConnInstance.Model(&ActivityVote{}).
				Where("activityId = ? AND userId = ?", activityId, userId).
				Updates(map[string]interface{}{"workId": workId, "updateTime": now})
			if res.Error != nil {
				Logf("cast activity vote err", "%v", err)
			}
			return res.Error
		}
		return nil
	}
	return ConnInstance.Model(&ActivityVote{}).
		Where("id = ?", existing.Id).
		Updates(map[string]interface{}{"workId": workId, "updateTime": now}).Error
}

func (model ActivityVote) CountByWork(workId int) int64 {
	var total int64
	ConnInstance.Model(&model).Where("workId = ?", workId).Count(&total)
	return total
}

func (model ActivityVote) CountByActivity(activityId int) int64 {
	var total int64
	ConnInstance.Model(&model).Where("activityId = ?", activityId).Count(&total)
	return total
}

// CountsByActivity 返回活动下每个作品的票数,避免逐条作品查询。
func (model ActivityVote) CountsByActivity(activityId int) (map[int]int64, error) {
	var rows []activityVoteCount
	err := ConnInstance.Model(&model).
		Select("workId, COUNT(*) AS cnt").
		Where("activityId = ?", activityId).
		Group("workId").
		Scan(&rows).Error
	if err != nil {
		Logf("count activity votes err", "%v", err)
		return nil, err
	}
	out := make(map[int]int64, len(rows))
	for _, r := range rows {
		out[r.WorkId] = r.Cnt
	}
	return out, nil
}
