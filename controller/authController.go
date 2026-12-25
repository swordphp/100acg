package controller

import (
	"crypto/md5"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"happyblog/middleware"
	. "happyblog/models"
)

type AuthController struct {
	controller
}

var CAuth AuthController

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

/**
 * performLogin 校验账号密码并写入会话 + 缓存,供各登录入口复用。
 */
func performLogin(c *gin.Context, email, password string) (User, error) {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return User{}, fmt.Errorf("请输入邮箱和密码")
	}
	saltPassword := fmt.Sprintf("%x", md5.Sum([]byte(password+webConf["salt"])))
	userInfo, err := new(User).GetUserInfo(email)
	if err != nil {
		return User{}, err
	}
	if userInfo.Id == 0 || userInfo.AccountPassword != saltPassword {
		return User{}, fmt.Errorf("邮箱或密码错误")
	}
	if userInfo.EmailVerify != 1 {
		return User{}, fmt.Errorf("账号邮箱未验证")
	}
	session := sessions.Default(c)
	session.Set("UserId", userInfo.Id)
	_ = session.Save()
	middleware.UserInfoCache.Set("userInfo"+strconv.Itoa(userInfo.Id), userInfo, 0)
	new(User).UpdateLastLogin(userInfo.Id)
	return userInfo, nil
}

// Login 通用登录(管理员 / 成员共用),返回用户信息(含 role)
func (ctrl AuthController) Login(c *gin.Context) {
	var form struct {
		Email    string `form:"email" json:"email"`
		Password string `form:"password" json:"password"`
	}
	_ = c.ShouldBind(&form)
	u, err := performLogin(c, form.Email, form.Password)
	if err != nil {
		respFail(c, errCodeParam, err.Error())
		return
	}
	respOK(c, u)
}

// Logout 退出登录
func (ctrl AuthController) Logout(c *gin.Context) {
	session := sessions.Default(c)
	if session.Get("UserId") != nil {
		if uid, ok := session.Get("UserId").(int); ok && middleware.UserInfoCache != nil {
			middleware.UserInfoCache.Delete("userInfo" + strconv.Itoa(uid))
		}
		session.Delete("UserId")
		_ = session.Save()
	}
	respOK(c, nil)
}

// Me 返回当前登录用户(未登录时 user 为 null)
func (ctrl AuthController) Me(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	if u.Id == 0 {
		respOK(c, gin.H{"user": nil})
		return
	}
	if fresh, err := new(User).GetUserById(u.Id); err == nil && fresh.Id != 0 {
		u = fresh
	}
	respOK(c, gin.H{"user": u.FillDarkRoom()})
}

// Register 邀请码注册(创建 member 账号并自动登录)。
// 没有有效邀请码不能注册;邀请码注册成功后立即失效。
func (ctrl AuthController) Register(c *gin.Context) {
	var form struct {
		Email      string `form:"email" json:"email"`
		InviteCode string `form:"inviteCode" json:"inviteCode"`
		Password   string `form:"password" json:"password"`
		Nickname   string `form:"nickname" json:"nickname"`
	}
	_ = c.ShouldBind(&form)
	email := strings.TrimSpace(form.Email)
	if !validEmail(email) {
		respFail(c, errCodeParam, "邮箱格式不正确")
		return
	}
	if len(form.Password) < 6 {
		respFail(c, errCodeParam, "密码至少 6 位")
		return
	}
	inviteCode := strings.ToUpper(strings.TrimSpace(form.InviteCode))
	if inviteCode == "" {
		respFail(c, errCodeParam, "请填写邀请码")
		return
	}
	if existing, _ := new(User).GetUserInfo(email); existing.Id != 0 {
		respFail(c, errCodeParam, "该邮箱已注册")
		return
	}
	nickname := strings.TrimSpace(form.Nickname)
	if nickname == "" {
		nickname = strings.Split(email, "@")[0]
	}
	saltPassword := fmt.Sprintf("%x", md5.Sum([]byte(form.Password+webConf["salt"])))
	user, err := RegisterWithInvite(inviteCode, User{
		AccountEmail:    email,
		AccountPassword: saltPassword,
		NickName:        nickname,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInviteInvalid):
			respFail(c, errCodeParam, "邀请码无效或已被使用")
		case errors.Is(err, ErrEmailTaken):
			respFail(c, errCodeParam, "该邮箱已注册")
		default:
			respFail(c, errCodeServer, "注册失败,请稍后再试")
		}
		return
	}
	session := sessions.Default(c)
	session.Set("UserId", user.Id)
	_ = session.Save()
	middleware.UserInfoCache.Set("userInfo"+strconv.Itoa(user.Id), user, 0)
	respOK(c, user)
}

// UpdateProfile 修改昵称 / 头像(需登录)
func (ctrl AuthController) UpdateProfile(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	if u.Id == 0 {
		respFail(c, errCodeAuth, "请先登录")
		return
	}
	var form struct {
		NickName     string `form:"nickname" json:"nickname"`
		HeadImageUri string `form:"headImageUri" json:"headImageUri"`
		Tagline      string `form:"tagline" json:"tagline"`
	}
	_ = c.ShouldBind(&form)
	nickname := strings.TrimSpace(form.NickName)
	if nickname == "" {
		respFail(c, errCodeParam, "昵称不能为空")
		return
	}
	tagline := strings.TrimSpace(form.Tagline)
	if utf8.RuneCountInString(tagline) > 60 {
		respFail(c, errCodeParam, "一句话标签最多 60 个字")
		return
	}
	if err := new(User).UpdateProfile(u.Id, nickname, strings.TrimSpace(form.HeadImageUri), tagline); err != nil {
		respFail(c, errCodeServer, "保存失败")
		return
	}
	nu, _ := new(User).GetUserById(u.Id)
	middleware.UserInfoCache.Set("userInfo"+strconv.Itoa(u.Id), nu, 0)
	respOK(c, nu)
}

// UpdatePassword 修改密码(需登录)
func (ctrl AuthController) UpdatePassword(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	if u.Id == 0 {
		respFail(c, errCodeAuth, "请先登录")
		return
	}
	var form struct {
		OldPassword string `form:"oldPassword" json:"oldPassword"`
		NewPassword string `form:"newPassword" json:"newPassword"`
	}
	_ = c.ShouldBind(&form)
	if len(form.NewPassword) < 6 {
		respFail(c, errCodeParam, "新密码至少 6 位")
		return
	}
	fresh, _ := new(User).GetUserById(u.Id)
	oldHash := fmt.Sprintf("%x", md5.Sum([]byte(form.OldPassword+webConf["salt"])))
	if fresh.AccountPassword != oldHash {
		respFail(c, errCodeParam, "原密码错误")
		return
	}
	newHash := fmt.Sprintf("%x", md5.Sum([]byte(form.NewPassword+webConf["salt"])))
	if err := new(User).UpdatePassword(u.Id, newHash); err != nil {
		respFail(c, errCodeServer, "修改失败")
		return
	}
	respOK(c, nil)
}
