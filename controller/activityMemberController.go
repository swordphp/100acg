package controller

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

// 活动参与:报名 / 作品提交 / 投票。所有写操作都在服务端复核阶段与归属,
// 不能只依赖前端按钮的可见性。

const (
	maxWorkTitleRunes   = 100
	maxWorkContentRunes = 5000
)

// httpURL 判断是否为可点击的 http(s) 链接
func httpURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// mediaURL 允许 http(s) 图片地址或站内相对路径
func mediaURL(s string) bool {
	if strings.HasPrefix(s, "/") {
		return true
	}
	return httpURL(s)
}

// loadActivity 读取活动,不存在时直接写出错误响应
func loadActivity(c *gin.Context, activityId int) (Activity, bool) {
	if activityId <= 0 {
		respFail(c, errCodeParam, "活动不存在")
		return Activity{}, false
	}
	activity, err := new(Activity).GetActivityById(activityId)
	if err != nil || activity.Id == 0 {
		respFail(c, errCodeNotFound, "活动不存在")
		return Activity{}, false
	}
	return activity, true
}

// ActivityState 当前成员在某个活动下的报名 / 作品 / 投票状态与可执行操作
func (ctrl MemberController) ActivityState(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	activityId, _ := strconv.Atoi(c.Param("id"))
	activity, ok := loadActivity(c, activityId)
	if !ok {
		return
	}
	signup, _ := new(ActivitySignup).Get(activityId, u.Id)
	work, _ := new(ActivityWork).GetByActivityAndUser(activityId, u.Id)
	vote, _ := new(ActivityVote).Get(activityId, u.Id)

	now := time.Now()
	var workView interface{} = nil
	var workVotes int64
	if work.Id > 0 {
		workVotes = new(ActivityVote).CountByWork(work.Id)
		full, _ := new(ActivityWork).GetById(work.Id)
		workView = activityWorkToView(full, workVotes)
	}

	signedUp := signup.Id > 0
	locked := activity.IsLocked()
	canSignup := !locked && !signedUp && !now.Before(activity.SignupStartTime()) && !now.After(activity.SignupDeadline())
	canCancelSignup := !locked && signedUp && work.Id == 0 && !now.After(activity.SignupDeadline())
	canSubmitWork := !locked && signedUp && !now.After(activity.SubmitDeadline()) && (work.Id == 0 || workVotes == 0)
	canRemoveWork := !locked && work.Id > 0 && workVotes == 0 && !now.After(activity.SubmitDeadline())
	canVote := !locked && !now.Before(activity.SubmitDeadline()) && !now.After(activity.VoteDeadline())
	// 仅报名活动不设作品与投票
	if activity.IsSimple() {
		canSubmitWork = false
		canRemoveWork = false
		canVote = false
	}

	respOK(c, gin.H{
		"signedUp":      signedUp,
		"signupTime":    signup.CreateTime,
		"work":          workView,
		"voteWorkId":    vote.WorkId,
		"phase":         activityPhase(activity, now),
		"mode":          activity.NormalizedMode(),
		"canSignup":     canSignup,
		"canCancel":     canCancelSignup,
		"canSubmitWork": canSubmitWork,
		"canRemoveWork": canRemoveWork,
		"canVote":       canVote,
	})
}

// ActivitySignup 报名参加活动(报名截止前,且不能重复报名)
func (ctrl MemberController) ActivitySignup(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	activityId, _ := strconv.Atoi(c.DefaultPostForm("activityId", "0"))
	activity, ok := loadActivity(c, activityId)
	if !ok {
		return
	}
	if activity.IsLocked() {
		respFail(c, errCodeParam, "该活动已锁定,不再接受报名")
		return
	}
	if time.Now().Before(activity.SignupStartTime()) {
		respFail(c, errCodeParam, "报名尚未开始")
		return
	}
	if time.Now().After(activity.SignupDeadline()) {
		respFail(c, errCodeParam, "报名已截止")
		return
	}
	if existing, _ := new(ActivitySignup).Get(activityId, u.Id); existing.Id > 0 {
		respFail(c, errCodeParam, "你已报名该活动")
		return
	}
	if err := new(ActivitySignup).Create(activityId, u.Id); err != nil {
		// 并发重复点击:唯一键兜底后再确认一次
		if existing, _ := new(ActivitySignup).Get(activityId, u.Id); existing.Id > 0 {
			respFail(c, errCodeParam, "你已报名该活动")
			return
		}
		respFail(c, errCodeServer, "报名失败,请稍后再试")
		return
	}
	respOK(c, gin.H{"signupCount": new(ActivitySignup).CountByActivity(activityId)})
}

// ActivityCancelSignup 取消报名(报名截止前,且尚未提交作品)
func (ctrl MemberController) ActivityCancelSignup(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	activityId, _ := strconv.Atoi(c.DefaultPostForm("activityId", "0"))
	activity, ok := loadActivity(c, activityId)
	if !ok {
		return
	}
	signup, _ := new(ActivitySignup).Get(activityId, u.Id)
	if signup.Id == 0 {
		respFail(c, errCodeParam, "你尚未报名该活动")
		return
	}
	if activity.IsLocked() {
		respFail(c, errCodeParam, "该活动已锁定,无法取消报名")
		return
	}
	if time.Now().After(activity.SignupDeadline()) {
		respFail(c, errCodeParam, "报名已截止,无法取消")
		return
	}
	if work, _ := new(ActivityWork).GetByActivityAndUser(activityId, u.Id); work.Id > 0 {
		respFail(c, errCodeParam, "已提交作品,无法取消报名")
		return
	}
	if _, err := new(ActivitySignup).Remove(activityId, u.Id); err != nil {
		respFail(c, errCodeServer, "取消失败,请稍后再试")
		return
	}
	respOK(c, gin.H{"signupCount": new(ActivitySignup).CountByActivity(activityId)})
}

// ActivityWorkSave 提交或更新自己的作品(需已报名,且在作品提交截止前)
func (ctrl MemberController) ActivityWorkSave(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	activityId, _ := strconv.Atoi(c.DefaultPostForm("activityId", "0"))
	activity, ok := loadActivity(c, activityId)
	if !ok {
		return
	}
	if activity.IsSimple() {
		respFail(c, errCodeParam, "该活动仅需报名,无需提交作品")
		return
	}
	if activity.IsLocked() {
		respFail(c, errCodeParam, "该活动已锁定,不能提交作品")
		return
	}
	signup, _ := new(ActivitySignup).Get(activityId, u.Id)
	if signup.Id == 0 {
		respFail(c, errCodeParam, "请先报名该活动")
		return
	}
	if time.Now().After(activity.SubmitDeadline()) {
		respFail(c, errCodeParam, "作品提交已截止")
		return
	}

	title := strings.TrimSpace(c.PostForm("title"))
	cover := strings.TrimSpace(c.PostForm("cover"))
	link := strings.TrimSpace(c.PostForm("link"))
	content := strings.TrimSpace(c.PostForm("content"))
	if title == "" {
		respFail(c, errCodeParam, "请填写作品标题")
		return
	}
	if len([]rune(title)) > maxWorkTitleRunes {
		respFail(c, errCodeParam, "作品标题过长(最多 100 字)")
		return
	}
	if cover != "" && (len(cover) > 500 || !mediaURL(cover)) {
		respFail(c, errCodeParam, "封面地址不正确")
		return
	}
	if link != "" && (len(link) > 500 || !httpURL(link)) {
		respFail(c, errCodeParam, "作品链接需为 http/https 地址")
		return
	}
	if len([]rune(content)) > maxWorkContentRunes {
		respFail(c, errCodeParam, "作品介绍过长(最多 5000 字)")
		return
	}

	existing, _ := new(ActivityWork).GetByActivityAndUser(activityId, u.Id)
	if existing.Id > 0 && new(ActivityVote).CountByWork(existing.Id) > 0 {
		respFail(c, errCodeParam, "作品已获得投票,不能再修改")
		return
	}

	saved, err := new(ActivityWork).SaveForUser(ActivityWork{
		ActivityId: activityId,
		UserId:     u.Id,
		Title:      title,
		Cover:      cover,
		Link:       link,
		Content:    content,
	})
	if err != nil {
		respFail(c, errCodeServer, "保存作品失败,请稍后再试")
		return
	}
	votes := new(ActivityVote).CountByWork(saved.Id)
	respOK(c, activityWorkToView(saved, votes))
}

// ActivityWorkRemove 删除自己的作品(作品提交截止前,且尚未获得投票)
func (ctrl MemberController) ActivityWorkRemove(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	activityId, _ := strconv.Atoi(c.DefaultPostForm("activityId", "0"))
	activity, ok := loadActivity(c, activityId)
	if !ok {
		return
	}
	if activity.IsSimple() {
		respFail(c, errCodeParam, "该活动不设作品")
		return
	}
	if activity.IsLocked() {
		respFail(c, errCodeParam, "该活动已锁定,不能删除作品")
		return
	}
	work, _ := new(ActivityWork).GetByActivityAndUser(activityId, u.Id)
	if work.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	if time.Now().After(activity.SubmitDeadline()) {
		respFail(c, errCodeParam, "作品提交已截止,不能删除")
		return
	}
	if new(ActivityVote).CountByWork(work.Id) > 0 {
		respFail(c, errCodeParam, "作品已获得投票,不能删除")
		return
	}
	if err := new(ActivityWork).Remove(work.Id); err != nil {
		respFail(c, errCodeServer, "删除失败,请稍后再试")
		return
	}
	respOK(c, nil)
}

// ActivityVote 给活动中的作品投票。每人每活动一票,可改投;不能投自己的作品。
func (ctrl MemberController) ActivityVote(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	activityId, _ := strconv.Atoi(c.DefaultPostForm("activityId", "0"))
	workId, _ := strconv.Atoi(c.DefaultPostForm("workId", "0"))
	activity, ok := loadActivity(c, activityId)
	if !ok {
		return
	}
	if activity.IsSimple() {
		respFail(c, errCodeParam, "该活动不设投票")
		return
	}
	if activity.IsLocked() {
		respFail(c, errCodeParam, "该活动已锁定,不能投票")
		return
	}
	now := time.Now()
	if now.Before(activity.SubmitDeadline()) {
		respFail(c, errCodeParam, "投票尚未开始")
		return
	}
	if now.After(activity.VoteDeadline()) {
		respFail(c, errCodeParam, "投票已结束")
		return
	}
	if workId <= 0 {
		respFail(c, errCodeParam, "请选择要投票的作品")
		return
	}
	work, err := new(ActivityWork).GetById(workId)
	if err != nil || work.Id == 0 || work.ActivityId != activityId {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	if work.UserId == u.Id {
		respFail(c, errCodeParam, "不能给自己的作品投票")
		return
	}
	if err := new(ActivityVote).Cast(activityId, workId, u.Id); err != nil {
		respFail(c, errCodeServer, "投票失败,请稍后再试")
		return
	}
	respOK(c, gin.H{"voteTotal": new(ActivityVote).CountByActivity(activityId)})
}
