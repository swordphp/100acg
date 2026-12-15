package controller

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	lib "happyblog/library"
	. "happyblog/models"
)

const (
	passwordResetTTL      = 30 * time.Minute
	passwordResetCooldown = 60 * time.Second
)

// passwordResetLimiter 记录每个邮箱上次发送重置邮件的时间,避免被连续轰炸。
var passwordResetLimiter = struct {
	sync.Mutex
	last map[string]time.Time
}{last: map[string]time.Time{}}

func allowPasswordResetSend(email string) bool {
	passwordResetLimiter.Lock()
	defer passwordResetLimiter.Unlock()
	now := time.Now()
	if last, ok := passwordResetLimiter.last[email]; ok && now.Sub(last) < passwordResetCooldown {
		return false
	}
	passwordResetLimiter.last[email] = now
	// 顺带清理一天前的记录,避免 map 无限增长。
	for k, v := range passwordResetLimiter.last {
		if now.Sub(v) > 24*time.Hour {
			delete(passwordResetLimiter.last, k)
		}
	}
	return true
}

func hashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// siteBaseURL 返回站点根地址:优先取后台配置,未配置时按当前请求推断。
func siteBaseURL(c *gin.Context) string {
	if base := strings.TrimSpace(webConf["siteurl"]); base != "" {
		return strings.TrimRight(base, "/")
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if proto := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	}
	return scheme + "://" + c.Request.Host
}

/**
 * ForgotPassword 发送找回密码邮件。
 * 无论邮箱是否存在都返回同样的成功提示,避免暴露账号是否注册。
 */
func (ctrl AuthController) ForgotPassword(c *gin.Context) {
	var form struct {
		Email string `form:"email" json:"email"`
	}
	_ = c.ShouldBind(&form)
	email := strings.TrimSpace(form.Email)
	if !validEmail(email) {
		respFail(c, errCodeParam, "邮箱格式不正确")
		return
	}

	userInfo, _ := new(User).GetUserInfo(email)
	if userInfo.Id == 0 || userInfo.EmailVerify != 1 {
		respOK(c, gin.H{"sent": true})
		return
	}
	if !allowPasswordResetSend(email) {
		// 冷却期内重复请求也返回成功,避免前端重试造成体验问题。
		respOK(c, gin.H{"sent": true})
		return
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		respFail(c, errCodeServer, "生成重置链接失败,请稍后再试")
		return
	}
	token := hex.EncodeToString(raw)
	if err := new(PasswordReset).CreatePasswordReset(userInfo.Id, hashResetToken(token), time.Now().Add(passwordResetTTL)); err != nil {
		respFail(c, errCodeServer, "生成重置链接失败,请稍后再试")
		return
	}

	link := siteBaseURL(c) + "/reset-password?token=" + token
	conf := make(map[string]string, len(webConf))
	for k, v := range webConf {
		conf[k] = v
	}
	go func() {
		if err := lib.SendPasswordReset(conf, email, link, int(passwordResetTTL.Minutes())); err != nil {
			lib.Logf("send password reset err", "%v", err)
		}
	}()
	new(PasswordReset).CleanExpiredPasswordResets()
	respOK(c, gin.H{"sent": true})
}

/**
 * ResetPassword 使用邮件中的一次性令牌设置新密码。
 */
func (ctrl AuthController) ResetPassword(c *gin.Context) {
	var form struct {
		Token    string `form:"token" json:"token"`
		Password string `form:"password" json:"password"`
	}
	_ = c.ShouldBind(&form)
	token := strings.TrimSpace(form.Token)
	if token == "" {
		respFail(c, errCodeParam, "重置链接无效,请重新申请")
		return
	}
	if len(form.Password) < 6 {
		respFail(c, errCodeParam, "密码至少 6 位")
		return
	}
	row, err := new(PasswordReset).GetValidPasswordReset(hashResetToken(token))
	if err != nil || row.Id == 0 {
		respFail(c, errCodeParam, "重置链接无效或已过期,请重新申请")
		return
	}
	userInfo, err := new(User).GetUserById(row.UserId)
	if err != nil || userInfo.Id == 0 {
		respFail(c, errCodeParam, "账号不存在")
		return
	}
	hashed := fmt.Sprintf("%x", md5.Sum([]byte(form.Password+webConf["salt"])))
	if err := new(User).UpdatePassword(userInfo.Id, hashed); err != nil {
		respFail(c, errCodeServer, "重置失败,请稍后再试")
		return
	}
	if err := new(PasswordReset).MarkPasswordResetUsed(row.Id); err != nil {
		lib.Logf("mark password reset used err", "%v", err)
	}
	new(PasswordReset).CleanExpiredPasswordResets()
	respOK(c, nil)
}
