package models

import (
    . "happyblog/library"
    "time"
)

// Activity 社团活动。读者端按活动时间渲染「预告 / 回顾」纵向时间轴。
type Activity struct {
    Id         int       `gorm:"primaryKey" json:"id"`
    Title      string    `gorm:"column:title;size:200" json:"title"`
    Cover      string    `gorm:"column:cover;size:500" json:"cover"`
    Summary    string    `gorm:"column:summary;size:500" json:"summary"`
    Content    string    `gorm:"column:content;type:text" json:"content"`
    Location   string    `gorm:"column:location;size:200" json:"location"`
    StartTime  time.Time `gorm:"column:startTime" json:"startTime"`
    CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
}

func (Activity) TableName() string {
    return "happyblog_tblActivity"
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
    }).Error
}

// RemoveActivity 删除活动
func (model Activity) RemoveActivity(id int) error {
    return ConnInstance.Where("id = ?", id).Delete(&model).Error
}
