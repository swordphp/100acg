package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	. "happyblog/library"
)

// 求入伙申请状态:pending(待处理) | approved(已同意,等邮箱验证) |
// verified(验证完成,账号已创建) | rejected(已拒绝)
const (
	JoinStatusPending  = "pending"
	JoinStatusApproved = "approved"
	JoinStatusVerified = "verified"
	JoinStatusRejected = "rejected"
)

// 求入伙相关业务错误
var (
	ErrJoinNotFound     = errors.New("申请不存在")
	ErrJoinProcessed    = errors.New("该申请已处理")
	ErrJoinTokenInvalid = errors.New("验证链接无效或已过期")
)

// JoinRequest 求入伙申请。
// 申请人在成员墙点击某位成员后填写邮箱与密码;被点名的成员同意后,
// 系统向该邮箱发送验证链接,验证通过才真正创建社员账号。
type JoinRequest struct {
	Id           int        `gorm:"primaryKey" json:"id"`
	Email        string     `gorm:"column:email;size:160;index" json:"email"`
	PasswordHash string     `gorm:"column:passwordHash;size:64" json:"-"`
	TargetUserId int        `gorm:"column:targetUserId;index" json:"targetUserId"`
	Status       string     `gorm:"column:status;size:16;default:pending;index" json:"status"`
	TokenHash    string     `gorm:"column:tokenHash;size:64;index" json:"-"`
	TokenExpires *time.Time `gorm:"column:tokenExpires" json:"tokenExpires"`
	CreateTime   time.Time  `gorm:"column:createTime" json:"createTime"`
	UpdateTime   time.Time  `gorm:"column:updateTime" json:"updateTime"`
	ApprovedTime *time.Time `gorm:"column:approvedTime" json:"approvedTime"`
	VerifiedTime *time.Time `gorm:"column:verifiedTime" json:"verifiedTime"`
}

func (JoinRequest) TableName() string {
	return "happyblog_tblJoinRequest"
}

// HasActiveJoinRequest 邮箱是否已有待处理或已同意未验证的申请。
func (model JoinRequest) HasActiveJoinRequest(email string) (bool, error) {
	var total int64
	err := ConnInstance.Model(&model).
		Where("email = ? AND status IN ?", email, []string{JoinStatusPending, JoinStatusApproved}).
		Count(&total).Error
	return total > 0, err
}

// CreateJoinRequest 新建一条待处理申请。
func (model JoinRequest) CreateJoinRequest(row JoinRequest) (int, error) {
	now := time.Now()
	row.Status = JoinStatusPending
	row.TokenHash = ""
	row.TokenExpires = nil
	row.ApprovedTime = nil
	row.VerifiedTime = nil
	row.CreateTime = now
	row.UpdateTime = now
	if err := ConnInstance.Create(&row).Error; err != nil {
		return 0, err
	}
	return row.Id, nil
}

// ListJoinRequestsByTarget 返回某成员收到的入伙申请,待处理的排在最前。
func (model JoinRequest) ListJoinRequestsByTarget(targetId int) (rows []JoinRequest, err error) {
	err = ConnInstance.
		Where("targetUserId = ?", targetId).
		Order("CASE status WHEN 'pending' THEN 0 WHEN 'approved' THEN 1 ELSE 2 END, id DESC").
		Limit(50).
		Find(&rows).Error
	if err != nil {
		Logf("list join requests err", "%v", err)
	}
	return
}

// GetJoinRequestForTarget 取某条申请,并校验它属于当前成员。
func (model JoinRequest) GetJoinRequestForTarget(id, targetId int) (row JoinRequest, err error) {
	err = ConnInstance.Where("id = ? AND targetUserId = ?", id, targetId).First(&row).Error
	return
}

// ApproveJoinRequest 同意申请(已同意的可重新生成令牌用于重发邮件)。
func (model JoinRequest) ApproveJoinRequest(id, targetId int, tokenHash string, expires time.Time) (affectRows int64, err error) {
	now := time.Now()
	db := ConnInstance.Model(&model).
		Where("id = ? AND targetUserId = ? AND status IN ?", id, targetId, []string{JoinStatusPending, JoinStatusApproved}).
		Updates(map[string]interface{}{
			"status":       JoinStatusApproved,
			"tokenHash":    tokenHash,
			"tokenExpires": &expires,
			"approvedTime": &now,
			"updateTime":   now,
		})
	if db.Error != nil {
		Logf("approve join request err", "%v", db.Error)
		return 0, db.Error
	}
	return db.RowsAffected, nil
}

// RejectJoinRequest 拒绝申请,只能拒绝待处理的申请。
func (model JoinRequest) RejectJoinRequest(id, targetId int) (affectRows int64, err error) {
	db := ConnInstance.Model(&model).
		Where("id = ? AND targetUserId = ? AND status = ?", id, targetId, JoinStatusPending).
		Updates(map[string]interface{}{
			"status":     JoinStatusRejected,
			"updateTime": time.Now(),
		})
	if db.Error != nil {
		Logf("reject join request err", "%v", db.Error)
		return 0, db.Error
	}
	return db.RowsAffected, nil
}

// VerifyJoinRequest 使用邮件中的一次性令牌创建社员账号,并把申请标记为已验证。
// 邮箱在验证前被注册、链接过期或已使用时都会返回错误。
func (model JoinRequest) VerifyJoinRequest(tokenHash string) (user User, err error) {
	now := time.Now()
	err = ConnInstance.Transaction(func(tx *gorm.DB) error {
		var req JoinRequest
		if err := tx.Where("tokenHash = ? AND status = ? AND tokenExpires > ?", tokenHash, JoinStatusApproved, now).
			First(&req).Error; err != nil {
			return ErrJoinTokenInvalid
		}
		var emailCount int64
		if err := tx.Model(&User{}).Where("accountEmail = ?", req.Email).Count(&emailCount).Error; err != nil {
			return err
		}
		if emailCount > 0 {
			return ErrEmailTaken
		}
		nickname := strings.TrimSpace(strings.Split(req.Email, "@")[0])
		if nickname == "" {
			nickname = "新社员"
		}
		user = User{
			AccountEmail:    req.Email,
			AccountPassword: req.PasswordHash,
			NickName:        nickname,
			Role:            "member",
			EmailVerify:     1,
			CreateTime:      now,
			UpdateTime:      now,
			LastLogin:       now,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if err := tx.Model(&JoinRequest{}).Where("id = ?", req.Id).Updates(map[string]interface{}{
			"status":       JoinStatusVerified,
			"tokenHash":    "",
			"tokenExpires": nil,
			"verifiedTime": &now,
			"updateTime":   now,
		}).Error; err != nil {
			return err
		}
		return nil
	})
	return user, err
}
