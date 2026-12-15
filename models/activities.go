package models

import (
	. "happyblog/library"
	"time"

	"gorm.io/gorm"
)

// Activity 社团活动。读者端按活动时间渲染「预告 / 回顾」纵向时间轴。
// Mode: work(作品征集) | simple(仅报名参与,如户外活动、观影会)。
// SignupEnd/SubmitEnd/VoteEnd 为报名、作品提交、投票的截止时间(为空时按 StartTime 推导)。
type Activity struct {
	Id          int        `gorm:"primaryKey" json:"id"`
	Title       string     `gorm:"column:title;size:200" json:"title"`
	Cover       string     `gorm:"column:cover;size:500" json:"cover"`
	Summary     string     `gorm:"column:summary;size:500" json:"summary"`
	Content     string     `gorm:"column:content;type:text" json:"content"`
	Location    string     `gorm:"column:location;size:200" json:"location"`
	Mode        string     `gorm:"column:mode;size:16;default:work" json:"mode"`
	Status      string     `gorm:"column:status;size:16;default:normal" json:"status"`
	StartTime   time.Time  `gorm:"column:startTime" json:"startTime"`
	EndTime     *time.Time `gorm:"column:endTime" json:"endTime"`
	SignupStart *time.Time `gorm:"column:signupStart" json:"signupStart"`
	SignupEnd   *time.Time `gorm:"column:signupEnd" json:"signupEnd"`
	SubmitEnd   *time.Time `gorm:"column:submitEnd" json:"submitEnd"`
	VoteEnd     *time.Time `gorm:"column:voteEnd" json:"voteEnd"`
	CreateTime  time.Time  `gorm:"column:createTime" json:"createTime"`
}

// 活动形式:work 需要提交作品并投票;simple 只需报名,活动开始/结束。
const (
	ActivityModeWork   = "work"
	ActivityModeSimple = "simple"
)

// 活动状态:normal 正常流转;flaked 被鸽了;postponed 无限延期。
// 后两者只能由管理员设置,设置后活动阶段不再随时间流转。
const (
	ActivityStatusNormal    = "normal"
	ActivityStatusFlaked    = "flaked"
	ActivityStatusPostponed = "postponed"
)

// NormalizedStatus 空值按 normal 处理,兼容旧数据。
func (model Activity) NormalizedStatus() string {
	switch model.Status {
	case ActivityStatusFlaked, ActivityStatusPostponed:
		return model.Status
	default:
		return ActivityStatusNormal
	}
}

// IsLocked 被鸽了/无限延期的活动处于锁定状态,不再流转阶段。
func (model Activity) IsLocked() bool {
	return model.NormalizedStatus() != ActivityStatusNormal
}

// NormalizedMode 空值按 work 处理,兼容旧数据。
func (model Activity) NormalizedMode() string {
	if model.Mode == ActivityModeSimple {
		return ActivityModeSimple
	}
	return ActivityModeWork
}

// IsSimple 是否为「仅报名」活动。
func (model Activity) IsSimple() bool {
	return model.NormalizedMode() == ActivityModeSimple
}

// SignupStartTime 报名开始时间(未配置时默认为活动创建时间)。
// 历史导入活动的创建时间可能晚于活动时间,此时退化为活动开始时间,
// 避免出现「报名期从导入当天开始」这种明显错误的展示。
func (model Activity) SignupStartTime() time.Time {
	if model.SignupStart != nil && !model.SignupStart.IsZero() {
		return *model.SignupStart
	}
	if !model.CreateTime.IsZero() && !model.CreateTime.After(model.StartTime) {
		return model.CreateTime
	}
	return model.StartTime
}

// ActivityEnd 活动结束时间(未配置时默认为活动开始时间)。
func (model Activity) ActivityEnd() time.Time {
	if model.EndTime != nil && !model.EndTime.IsZero() {
		return *model.EndTime
	}
	return model.StartTime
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

// GetActivitiesPage 后台分页:按活动时间倒序取一页。
func (Activity) GetActivitiesPage(page, perPage int) (rows []Activity, err error) {
	if page < 1 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	err = ConnInstance.Model(&Activity{}).Order("startTime DESC, id DESC").
		Offset((page - 1) * perPage).Limit(perPage).Find(&rows).Error
	if err != nil {
		Logf("get activities page err", "%v", err)
	}
	return
}

// GetActivitiesTotal 活动总数,供后台分页使用。
func (Activity) GetActivitiesTotal() (total int64, err error) {
	err = ConnInstance.Model(&Activity{}).Count(&total).Error
	if err != nil {
		Logf("count activities err", "%v", err)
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
	row.Mode = row.NormalizedMode()
	row.Status = row.NormalizedStatus()
	err := ConnInstance.Model(&model).Create(&row).Error
	if err != nil {
		Logf("create activity err", "%v", err)
	}
	return row.Id, err
}

// UpdateActivity 修改活动(用 map 显式更新,避免零值字段被跳过)
func (model Activity) UpdateActivity(row Activity) error {
	return ConnInstance.Model(&model).Where("id = ?", row.Id).Updates(map[string]interface{}{
		"title":       row.Title,
		"cover":       row.Cover,
		"summary":     row.Summary,
		"content":     row.Content,
		"location":    row.Location,
		"mode":        row.NormalizedMode(),
		"status":      row.NormalizedStatus(),
		"startTime":   row.StartTime,
		"endTime":     row.EndTime,
		"signupStart": row.SignupStart,
		"signupEnd":   row.SignupEnd,
		"submitEnd":   row.SubmitEnd,
		"voteEnd":     row.VoteEnd,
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
