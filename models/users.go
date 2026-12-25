package models

import (
	. "happyblog/library"
	"time"

	"gorm.io/gorm"
)

// DarkRoomSelfDuration 社员自助进入小黑屋后的自动退出时长
const DarkRoomSelfDuration = 12 * time.Hour

// User 用户 / 社团成员。Role: admin(管理员) | member(普通成员)
type User struct {
	Id              int        `gorm:"primaryKey" json:"id"`
	AccountEmail    string     `gorm:"column:accountEmail" json:"accountEmail"`
	AccountPassword string     `gorm:"column:accountPassword" json:"-"`
	NickName        string     `gorm:"column:nickName" json:"nickName"`
	Role            string     `gorm:"column:role;size:16;default:member" json:"role"`
	InDarkRoom      int8       `gorm:"column:inDarkRoom;default:0" json:"inDarkRoom"`
	DarkRoomUntil   *time.Time `gorm:"column:darkRoomUntil" json:"darkRoomUntil,omitempty"`
	DarkRoomActive  bool       `gorm:"-" json:"darkRoomActive"`
	CreateTime      time.Time  `gorm:"column:createTime" json:"createTime"`
	UpdateTime      time.Time  `gorm:"column:updateTime" json:"-"`
	LastLogin       time.Time  `gorm:"column:lastLogin" json:"-"`
	HeadImageUri    string     `gorm:"column:headImageUri" json:"headImageUri"`
	Tagline         string     `gorm:"column:tagline;size:200" json:"tagline"`
	EmailVerify     int8       `gorm:"column:emailVerify" json:"-"`
}

// IsInDarkRoom 判断用户当前是否拥有小黑屋权限:
// - 管理员始终可查看和管理小黑屋
// - 被管理员拉入(inDarkRoom==1)的用户常驻小黑屋,直到管理员移出
// - 自助进入的用户在 darkRoomUntil 到期前有效(12 小时后自动退出)
func (u User) IsInDarkRoom() bool {
	if u.Role == "admin" {
		return true
	}
	if u.InDarkRoom == 1 {
		return true
	}
	if u.DarkRoomUntil != nil && time.Now().Before(*u.DarkRoomUntil) {
		return true
	}
	return false
}

// FillDarkRoom 填充派生字段 darkRoomActive。
func (u User) FillDarkRoom() User {
	u.DarkRoomActive = u.IsInDarkRoom()
	return u
}

// MemberCard 成员墙展示用的安全字段(不含邮箱/密码)
type MemberCard struct {
	Id           int       `gorm:"column:id" json:"id"`
	NickName     string    `gorm:"column:nickName" json:"nickName"`
	HeadImageUri string    `gorm:"column:headImageUri" json:"headImageUri"`
	Tagline      string    `gorm:"column:tagline" json:"tagline"`
	Role         string    `gorm:"column:role" json:"role"`
	CreateTime   time.Time `gorm:"column:createTime" json:"createTime"`
}

func (User) TableName() string {
	return "happyblog_tblUser"
}

/**
 * 通过邮件地址获取单个用户的信息
 */
func (User) GetUserInfo(email string) (row User, err error) {
	err = ConnInstance.Where("accountEmail = ?", email).Find(&row).Error
	if err != nil {
		Logf("get user info err", "%v", err)
	}
	return row, err
}

/**
 * 通过主键获取单个用户
 */
func (User) GetUserById(id int) (row User, err error) {
	err = ConnInstance.First(&row, id).Error
	return
}

/**
 * 统计用户总数,用于首次初始化时判断是否需要创建默认管理员
 */
func (model User) Count() (total int64) {
	ConnInstance.Model(&model).Count(&total)
	return
}

/**
 * 创建用户
 */
func (model User) CreateUser(row User) (id int, err error) {
	now := time.Now()
	row.CreateTime = now
	row.UpdateTime = now
	if row.Role == "" {
		row.Role = "member"
	}
	err = ConnInstance.Model(&model).Create(&row).Error
	if err != nil {
		Logf("create user err", "%v", err)
	}
	return row.Id, err
}

/**
 * 获取全部用户列表
 */
func (model User) GetUserList() (rows []User, err error) {
	err = ConnInstance.Model(&model).Order("id ASC").Find(&rows).Error
	if err != nil {
		Logf("get user list err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDarkRoom()
	}
	return
}

// SetDarkRoomAdmin 管理员将用户拉入或移出小黑屋(移出时一并清除自助倒计时)。
func (model User) SetDarkRoomAdmin(id int, in bool) error {
	updates := map[string]interface{}{
		"updateTime": time.Now(),
	}
	if in {
		updates["inDarkRoom"] = 1
	} else {
		updates["inDarkRoom"] = 0
		updates["darkRoomUntil"] = nil
	}
	return ConnInstance.Model(&model).Where("id = ?", id).Updates(updates).Error
}

// EnterDarkRoomSelf 社员自助进入小黑屋,12 小时后自动退出。
func (model User) EnterDarkRoomSelf(id int) (*time.Time, error) {
	until := time.Now().Add(DarkRoomSelfDuration)
	err := ConnInstance.Model(&model).Where("id = ?", id).Updates(map[string]interface{}{
		"darkRoomUntil": &until,
		"updateTime":    time.Now(),
	}).Error
	if err != nil {
		return nil, err
	}
	return &until, nil
}

// UpdateLastLogin 记录最近登录时间
func (model User) UpdateLastLogin(id int) {
	ConnInstance.Model(&model).Where("id = ?", id).Update("lastLogin", time.Now())
}

// UpdateProfile 更新昵称 / 头像 / 一句话标签
func (model User) UpdateProfile(id int, nickname, headImageUri, tagline string) error {
	return ConnInstance.Model(&model).Where("id = ?", id).Updates(map[string]interface{}{
		"nickName":     nickname,
		"headImageUri": headImageUri,
		"tagline":      tagline,
		"updateTime":   time.Now(),
	}).Error
}

// UpdatePassword 更新密码哈希(已加盐 md5)
func (model User) UpdatePassword(id int, hashed string) error {
	return ConnInstance.Model(&model).Where("id = ?", id).Updates(map[string]interface{}{
		"accountPassword": hashed,
		"updateTime":      time.Now(),
	}).Error
}

// UpdateRole 修改角色
func (model User) UpdateRole(id int, role string) error {
	return ConnInstance.Model(&model).Where("id = ?", id).Update("role", role).Error
}

// DeleteUser 删除用户,并清理其活动报名、作品以及相关投票(单事务,避免孤儿数据)
func (model User) DeleteUser(id int) error {
	return ConnInstance.Transaction(func(tx *gorm.DB) error {
		var workIds []int
		if err := tx.Model(&ActivityWork{}).Where("userId = ?", id).Pluck("id", &workIds).Error; err != nil {
			return err
		}
		if len(workIds) > 0 {
			if err := tx.Where("workId IN ?", workIds).Delete(&ActivityVote{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("userId = ?", id).Delete(&ActivityVote{}).Error; err != nil {
			return err
		}
		if err := tx.Where("userId = ?", id).Delete(&ActivityWork{}).Error; err != nil {
			return err
		}
		if err := tx.Where("userId = ?", id).Delete(&ActivitySignup{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&model).Error
	})
}

// GetMemberCards 返回成员墙数据(只取公开字段),按加入时间正序
func (model User) GetMemberCards() (rows []MemberCard, err error) {
	err = ConnInstance.Model(&User{}).
		Select("id, nickName, headImageUri, tagline, role, createTime").
		Order("id ASC").
		Scan(&rows).Error
	if err != nil {
		Logf("get member cards err", "%v", err)
	}
	return
}

// GetUsersByRole 按角色获取用户列表(如通知所有管理员时使用)
func (model User) GetUsersByRole(role string) (rows []User, err error) {
	err = ConnInstance.Model(&User{}).Where("role = ?", role).Order("id ASC").Find(&rows).Error
	if err != nil {
		Logf("get users by role err", "%v", err)
	}
	return
}

// MigrateRoles 兼容旧库:早期版本没有 role 字段,把空角色视为管理员
func (model User) MigrateRoles() {
	ConnInstance.Model(&model).Where("role = ? OR role IS NULL", "").Update("role", "admin")
}
