package models

import (
	"time"
)

// PasswordReset 邮箱找回密码的一次性令牌。
// 只保存令牌的 SHA-256 摘要,数据库泄漏时也无法直接使用。
type PasswordReset struct {
	Id         int       `gorm:"primaryKey" json:"id"`
	UserId     int       `gorm:"column:userId;index" json:"userId"`
	TokenHash  string    `gorm:"column:tokenHash;size:64;index" json:"-"`
	ExpiresAt  time.Time `gorm:"column:expiresAt" json:"expiresAt"`
	Used       int8      `gorm:"column:used;default:0" json:"used"`
	CreateTime time.Time `gorm:"column:createTime" json:"createTime"`
}

func (PasswordReset) TableName() string {
	return "happyblog_tblPasswordReset"
}

// CreatePasswordReset 为指定用户创建令牌,并作废该用户之前未使用的令牌。
func (PasswordReset) CreatePasswordReset(userId int, tokenHash string, expires time.Time) error {
	if err := ConnInstance.Where("userId = ? AND used = 0", userId).
		Delete(&PasswordReset{}).Error; err != nil {
		return err
	}
	return ConnInstance.Create(&PasswordReset{
		UserId:     userId,
		TokenHash:  tokenHash,
		ExpiresAt:  expires,
		CreateTime: time.Now(),
	}).Error
}

// GetValidPasswordReset 按令牌摘要查找未使用且未过期的记录。
func (PasswordReset) GetValidPasswordReset(tokenHash string) (row PasswordReset, err error) {
	err = ConnInstance.Where("tokenHash = ? AND used = 0 AND expiresAt > ?", tokenHash, time.Now()).
		First(&row).Error
	return
}

// MarkPasswordResetUsed 将令牌标记为已使用,保证一次性。
func (PasswordReset) MarkPasswordResetUsed(id int) error {
	return ConnInstance.Model(&PasswordReset{}).Where("id = ?", id).
		Updates(map[string]interface{}{"used": 1}).Error
}

// CleanExpiredPasswordResets 清理过期记录,避免表无限增长。
func (PasswordReset) CleanExpiredPasswordResets() {
	_ = ConnInstance.Where("expiresAt <= ? OR used = 1", time.Now()).
		Delete(&PasswordReset{}).Error
}

// DeletePasswordResetsByUser 作废指定用户的全部找回密码令牌(管理员重置密码时使用)。
func (PasswordReset) DeletePasswordResetsByUser(userId int) error {
	return ConnInstance.Where("userId = ?", userId).Delete(&PasswordReset{}).Error
}
