package models

import (
	. "happyblog/library"
	"time"

	"gorm.io/gorm"
)

// Activity 社团活动。读者端按活动时间渲染「预告 / 回顾」纵向时间轴。
// SignupEnd/SubmitEnd/VoteEnd 为报名、作品提交、投票的截止时间(为空时按 StartTime 推导)。
type Activity struct {
	Id         int        `gorm:"primaryKey" json:"id"`
	Title      string     `gorm:"column:title;size:200" json:"title"`
	Cover      string     `gorm:"column:cover;size:500" json:"cover"`
	Summary    string     `gorm:"column:summary;size:500" json:"summary"`
	Content    string     `gorm:"column:content;type:text" json:"content"`
	Location   string     `gorm:"column:location;size:200" json:"location"`
	StartTime  time.Time  `gorm:"column:startTime" json:"startTime"`
	SignupEnd  *time.Time `gorm:"column:signupEnd" json:"signupEnd"`
	SubmitEnd  *time.Time `gorm:"column:submitEnd" json:"submitEnd"`
	VoteEnd    *time.Time `gorm:"column:voteEnd" json:"voteEnd"`
	CreateTime time.Time  `gorm:"column:createTime" json:"createTime"`
}

func (Activity) TableName() string {
	return "happyblog_tblActivity"
}

// SignupDeadline 报名截止时间(未显式配置时默认到活动开始)
func (model Activity) SignupDeadline() time.Time {
	if model.SignupEnd != nil && !model.SignupEnd.IsZero() {
		return *model.SignupEnd
	}
	return model.StartTime
}

// SubmitDeadline 作品提交截止时间(未配置时默认报名截止后 7 天)
func (model Activity) SubmitDeadline() time.Time {
	if model.SubmitEnd != nil && !model.SubmitEnd.IsZero() {
		return *model.SubmitEnd
	}
	return model.SignupDeadline().AddDate(0, 0, 7)
}

// VoteDeadline 投票截止时间(未配置时默认作品提交截止后 7 天)
func (model Activity) VoteDeadline() time.Time {
	if model.VoteEnd != nil && !model.VoteEnd.IsZero() {
		return *model.VoteEnd
	}
	return model.SubmitDeadline().AddDate(0, 0, 7)
}

// GetActivities 返回全部活动,按活动时间倒序(前端再拆分为即将开始/往期回顾)
func (model Activity) GetActivities() (rows []Activity, err error) {
	err = ConnInstance.Model(&model).Order("startTime DESC").Find(&rows).Error
	if err != nil {
		Logf("get activities err", "%v", err)
	}
	return
}

// GetActivityById 按主键获取单个活动
func (model Activity) GetActivityById(id int) (row Activity, err error) {
	err = ConnInstance.Model(&model).First(&row, id).Error
	return
}

// CreateActivity 新增活动
func (model Activity) CreateActivity(row Activity) (int, error) {
	row.CreateTime = time.Now()
	err := ConnInstance.Model(&model).Create(&row).Error
	if err != nil {
		Logf("create activity err", "%v", err)
	}
	return row.Id, err
}

// UpdateActivity 修改活动(用 map 显式更新,避免零值字段被跳过)
func (model Activity) UpdateActivity(row Activity) error {
	return ConnInstance.Model(&model).Where("id = ?", row.Id).Updates(map[string]interface{}{
		"title":     row.Title,
		"cover":     row.Cover,
		"summary":   row.Summary,
		"content":   row.Content,
		"location":  row.Location,
		"startTime": row.StartTime,
		"signupEnd": row.SignupEnd,
		"submitEnd": row.SubmitEnd,
		"voteEnd":   row.VoteEnd,
	}).Error
}

// RemoveActivity 删除活动,并清理报名、作品与投票(单事务,避免留下孤儿数据)
func (model Activity) RemoveActivity(id int) error {
	return ConnInstance.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("activityId = ?", id).Delete(&ActivityVote{}).Error; err != nil {
			return err
		}
		if err := tx.Where("activityId = ?", id).Delete(&ActivityWork{}).Error; err != nil {
			return err
		}
		if err := tx.Where("activityId = ?", id).Delete(&ActivitySignup{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&Activity{}).Error
	})
}
