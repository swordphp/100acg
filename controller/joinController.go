package controller

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	lib "happyblog/library"
	"happyblog/middleware"
	. "happyblog/models"
)

// joinTokenTTL 入伙验证邮件中的链接有效期
const joinTokenTTL = 72 * time.Hour

// joinSubmitCooldown 同一邮箱两次提交申请的最小间隔
const joinSubmitCooldown = 30 * time.Second

// joinSubmitLimiter 记录邮箱上次提交申请的时间,避免被连续提交。
var joinSubmitLimiter = struct {
	sync.Mutex
	last map[string]time.Time
}{last: map[string]time.Time{}}

func allowJoinSubmit(email string) bool {
	joinSubmitLimiter.Lock()
	defer joinSubmitLimiter.Unlock()
	now := time.Now()
	if last, ok := joinSubmitLimiter.last[email]; ok && now.Sub(last) < joinSubmitCooldown {
		return false
	}
	joinSubmitLimiter.last[email] = now
	for k, v := range joinSubmitLimiter.last {
		if now.Sub(v) > 24*time.Hour {
			delete(joinSubmitLimiter.last, k)
		}
	}
	return true
}

func newJoinToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

/**
 * SubmitJoinRequest 在成员墙向某位成员提交入伙申请。
 * 只保存邮箱与密码摘要,等被点名的成员同意后再发验证邮件。
 */
func (ctrl AuthController) SubmitJoinRequest(c *gin.Context) {
	var form struct {
		Email        string `form:"email" json:"email"`
		Password     string `form:"password" json:"password"`
		TargetUserId int    `form:"targetUserId" json:"targetUserId"`
	}
	_ = c.ShouldBind(&form)
	email := strings.ToLower(strings.TrimSpace(form.Email))
	if !validEmail(email) {
		respFail(c, errCodeParam, "邮箱格式不正确")
		return
	}
	if len(form.Password) < 6 {
		respFail(c, errCodeParam, "密码至少 6 位")
		return
	}
	if form.TargetUserId <= 0 {
		respFail(c, errCodeParam, "请选择要拉你入伙的成员")
		return
	}
	target, err := new(User).GetUserById(form.TargetUserId)
	if err != nil || target.Id == 0 {
		respFail(c, errCodeNotFound, "成员不存在")
		return
	}
	if existing, _ := new(User).GetUserInfo(email); existing.Id != 0 {
		respFail(c, errCodeParam, "该邮箱已注册")
		return
	}
	if active, _ := new(JoinRequest).HasActiveJoinRequest(email); active {
		respFail(c, errCodeParam, "该邮箱已有待处理的申请,请等待对方回应")
		return
	}
	if !allowJoinSubmit(email) {
		respFail(c, errCodeParam, "提交太频繁,请稍后再试")
		return
	}

	passwordHash := fmt.Sprintf("%x", md5.Sum([]byte(form.Password+webConf["salt"])))
	joinId, err := new(JoinRequest).CreateJoinRequest(JoinRequest{
		Email:        email,
		PasswordHash: passwordHash,
		TargetUserId: target.Id,
	})
	if err != nil {
		respFail(c, errCodeServer, "提交申请失败,请稍后再试")
		return
	}
	respOK(c, gin.H{"id": joinId, "submitted": true})
}

/**
 * VerifyJoinRequest 使用邮件中的一次性令牌完成入伙,验证通过后直接登录。
 */
func (ctrl AuthController) VerifyJoinRequest(c *gin.Context) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		token = strings.TrimSpace(c.PostForm("token"))
	}
	if token == "" {
		respFail(c, errCodeParam, "验证链接无效,请让邀请人重新发送")
		return
	}
	user, err := new(JoinRequest).VerifyJoinRequest(hashResetToken(token))
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailTaken):
			respFail(c, errCodeParam, "该邮箱已被注册,请联系管理员")
		case errors.Is(err, ErrJoinTokenInvalid):
			respFail(c, errCodeParam, "验证链接无效或已过期,请让邀请人重新发送")
		default:
			respFail(c, errCodeServer, "验证失败,请稍后再试")
		}
		return
	}
	session := sessions.Default(c)
	session.Set("UserId", user.Id)
	_ = session.Save()
	middleware.UserInfoCache.Set("userInfo"+strconv.Itoa(user.Id), user, 0)
	respOK(c, user)
}

/**
 * JoinRequests 当前成员收到的求入伙申请(含历史记录)。
 */
func (ctrl MemberController) JoinRequests(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	rows, err := new(JoinRequest).ListJoinRequestsByTarget(u.Id)
	if err != nil {
		respFail(c, errCodeServer, "加载申请失败")
		return
	}
	respOK(c, rows)
}

/**
 * ApproveJoinRequest 同意入伙申请并发送验证邮件。
 * 已同意的申请可以再次调用,用于重发验证邮件。
 */
func (ctrl MemberController) ApproveJoinRequest(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	row, err := new(JoinRequest).GetJoinRequestForTarget(id, u.Id)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "申请不存在")
		return
	}
	if row.Status == JoinStatusVerified || row.Status == JoinStatusRejected {
		respFail(c, errCodeParam, "该申请已处理")
		return
	}
	if existing, _ := new(User).GetUserInfo(row.Email); existing.Id != 0 {
		respFail(c, errCodeParam, "该邮箱已注册,无法重复创建账号")
		return
	}

	conf := make(map[string]string, len(webConf))
	for k, v := range webConf {
		conf[k] = v
	}
	if !lib.SMTPConfigured(conf) {
		respFail(c, errCodeParam, "邮件服务尚未配置,暂时无法发送验证邮件")
		return
	}

	token, err := newJoinToken()
	if err != nil {
		respFail(c, errCodeServer, "生成验证链接失败,请稍后再试")
		return
	}
	expires := time.Now().Add(joinTokenTTL)
	affected, err := new(JoinRequest).ApproveJoinRequest(row.Id, u.Id, hashResetToken(token), expires)
	if err != nil || affected == 0 {
		respFail(c, errCodeParam, "该申请已处理")
		return
	}

	link := siteBaseURL(c) + "/join-verify?token=" + token
	inviter := u.NickName
	to := row.Email
	go func() {
		if err := lib.SendJoinVerification(conf, to, inviter, link, int(joinTokenTTL.Hours())); err != nil {
			lib.Logf("send join verification err", "%v", err)
		}
	}()
	respOK(c, gin.H{"sent": true})
}

/**
 * RejectJoinRequest 拒绝入伙申请。
 */
func (ctrl MemberController) RejectJoinRequest(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	affected, err := new(JoinRequest).RejectJoinRequest(id, u.Id)
	if err != nil {
		respFail(c, errCodeServer, "操作失败,请稍后再试")
		return
	}
	if affected == 0 {
		respFail(c, errCodeParam, "该申请已处理")
		return
	}
	respOK(c, gin.H{"rejected": true})
}
