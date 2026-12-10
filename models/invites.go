package models

import (
	"crypto/rand"
	"errors"
	"fmt"
	. "happyblog/library"
	"math/big"
	"time"

	"gorm.io/gorm"
)

// InviteDailyLimit 每个成员每天最多生成的邀请码数量
const InviteDailyLimit = 5

// 邀请码相关的业务错误
var (
	ErrInviteInvalid    = errors.New("邀请码无效或已被使用")
	ErrInviteDailyLimit = errors.New("今日邀请码已用完")
	ErrEmailTaken       = errors.New("该邮箱已注册")
)

// InviteCode 社团成员生成的注册邀请码。注册成功后 used 置 1,不可再次使用。
type InviteCode struct {
	Id         int        `gorm:"primaryKey" json:"id"`
	Code       string     `gorm:"column:code;size:16;uniqueIndex" json:"code"`
	CreatorId  int        `gorm:"column:creatorId;index" json:"creatorId"`
	Used       int8       `gorm:"column:used;default:0" json:"used"`
	UsedBy     int        `gorm:"column:usedBy;default:0" json:"usedBy"`
	CreateTime time.Time  `gorm:"column:createTime" json:"createTime"`
	UsedTime   *time.Time `gorm:"column:usedTime" json:"usedTime"`
}

func (InviteCode) TableName() string {
	return "happyblog_tblInviteCode"
}

// inviteCharset 去掉容易混淆的 0/O/1/I,便于口头传递
const inviteCharset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randomInviteCode() (string, error) {
	out := make([]byte, 8)
	max := big.NewInt(int64(len(inviteCharset)))
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = inviteCharset[n.Int64()]
	}
	return string(out), nil
}

func dayStart(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// CountToday 统计某成员今天已生成的邀请码数量
func (model InviteCode) CountToday(creatorId int) int64 {
	now := time.Now()
	start := dayStart(now)
	var total int64
	ConnInstance.Model(&model).
		Where("creatorId = ? AND createTime >= ? AND createTime < ?", creatorId, start, start.Add(24*time.Hour)).
		Count(&total)
	return total
}

// CreateFor 为成员生成一个邀请码,受每日数量限制
func (model InviteCode) CreateFor(creatorId int) (InviteCode, error) {
	var out InviteCode
	now := time.Now()
	start := dayStart(now)
	err := ConnInstance.Transaction(func(tx *gorm.DB) error {
		var today int64
		if err := tx.Model(&InviteCode{}).
			Where("creatorId = ? AND createTime >= ? AND createTime < ?", creatorId, start, start.Add(24*time.Hour)).
			Count(&today).Error; err != nil {
			return err
		}
		if today >= InviteDailyLimit {
			return ErrInviteDailyLimit
		}
		// 极小概率的编码冲突:重试几次
		for i := 0; i < 6; i++ {
			code, err := randomInviteCode()
			if err != nil {
				return err
			}
			row := InviteCode{Code: code, CreatorId: creatorId, CreateTime: now}
			if err := tx.Create(&row).Error; err != nil {
				continue
			}
			out = row
			return nil
		}
		return fmt.Errorf("生成邀请码失败,请重试")
	})
	return out, err
}

// ListByCreator 返回成员自己生成的邀请码(最近的在前)
func (model InviteCode) ListByCreator(creatorId int) (rows []InviteCode, err error) {
	err = ConnInstance.Where("creatorId = ?", creatorId).Order("id DESC").Limit(50).Find(&rows).Error
	if err != nil {
		Logf("list invite codes err", "%v", err)
	}
	return
}

// RegisterWithInvite 在一个事务里消费邀请码并创建成员账号。
// 邀请码必须存在且未使用;邮箱必须未被占用。
func RegisterWithInvite(code string, row User) (User, error) {
	now := time.Now()
	err := ConnInstance.Transaction(func(tx *gorm.DB) error {
		var emailCount int64
		if err := tx.Model(&User{}).Where("accountEmail = ?", row.AccountEmail).Count(&emailCount).Error; err != nil {
			return err
		}
		if emailCount > 0 {
			return ErrEmailTaken
		}

		res := tx.Model(&InviteCode{}).
			Where("code = ? AND used = 0", code).
			Updates(map[string]interface{}{"used": 1, "usedTime": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrInviteInvalid
		}

		row.Role = "member"
		row.EmailVerify = 1
		row.CreateTime = now
		row.UpdateTime = now
		row.LastLogin = now
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return tx.Model(&InviteCode{}).Where("code = ?", code).Update("usedBy", row.Id).Error
	})
	if err != nil {
		return User{}, err
	}
	return row, nil
}
