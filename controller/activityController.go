package controller

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

// 管理端:活动(时间轴)的增删改查

func (ctrl AdminApiController) Activities(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	const perPage = 20
	rows, err := new(Activity).GetActivitiesPage(page, perPage)
	if err != nil {
		respFail(c, errCodeServer, "get activities error")
		return
	}
	total, err := new(Activity).GetActivitiesTotal()
	if err != nil {
		respFail(c, errCodeServer, "get activities error")
		return
	}
	respOK(c, gin.H{"list": rows, "total": total, "page": page, "pageSize": perPage})
}

func (ctrl AdminApiController) ActivitySave(c *gin.Context) {
	var form struct {
		Id          int    `form:"id" json:"id"`
		Title       string `form:"title" json:"title"`
		Cover       string `form:"cover" json:"cover"`
		Summary     string `form:"summary" json:"summary"`
		Content     string `form:"content" json:"content"`
		Location    string `form:"location" json:"location"`
		Mode        string `form:"mode" json:"mode"`
		Status      string `form:"status" json:"status"`
		StartTime   string `form:"startTime" json:"startTime"`
		EndTime     string `form:"endTime" json:"endTime"`
		SignupStart string `form:"signupStart" json:"signupStart"`
		SignupEnd   string `form:"signupEnd" json:"signupEnd"`
		SubmitEnd   string `form:"submitEnd" json:"submitEnd"`
		VoteEnd     string `form:"voteEnd" json:"voteEnd"`
	}
	_ = c.ShouldBind(&form)

	title := strings.TrimSpace(form.Title)
	if title == "" {
		respFail(c, errCodeParam, "活动标题不能为空")
		return
	}
	start, err := parseActivityTime(strings.TrimSpace(form.StartTime))
	if err != nil {
		respFail(c, errCodeParam, "活动时间格式不正确")
		return
	}

	mode := strings.ToLower(strings.TrimSpace(form.Mode))
	if mode == "" {
		mode = ActivityModeWork
	}
	if mode != ActivityModeWork && mode != ActivityModeSimple {
		respFail(c, errCodeParam, "活动形式不正确")
		return
	}

	status := strings.ToLower(strings.TrimSpace(form.Status))
	if status == "" {
		status = ActivityStatusNormal
	}
	if status != ActivityStatusNormal && status != ActivityStatusFlaked && status != ActivityStatusPostponed {
		respFail(c, errCodeParam, "活动状态不正确")
		return
	}

	// 报名开始:留空则使用活动创建时间(由模型推导)
	var signupStart *time.Time
	if v := strings.TrimSpace(form.SignupStart); v != "" {
		t, err := parseActivityTime(v)
		if err != nil {
			respFail(c, errCodeParam, "报名开始时间格式不正确")
			return
		}
		signupStart = &t
	}
	signupEnd := start
	if v := strings.TrimSpace(form.SignupEnd); v != "" {
		t, err := parseActivityTime(v)
		if err != nil {
			respFail(c, errCodeParam, "报名截止时间格式不正确")
			return
		}
		signupEnd = t
	}
	if signupStart != nil && !signupEnd.After(*signupStart) {
		respFail(c, errCodeParam, "报名截止时间必须晚于报名开始时间")
		return
	}

	var endTime, submitEnd, voteEnd *time.Time
	if mode == ActivityModeSimple {
		// 仅报名活动:只保留报名期与活动开始/结束,不设作品提交与投票
		if v := strings.TrimSpace(form.EndTime); v != "" {
			t, err := parseActivityTime(v)
			if err != nil {
				respFail(c, errCodeParam, "活动结束时间格式不正确")
				return
			}
			if t.Before(start) {
				respFail(c, errCodeParam, "活动结束时间不能早于活动开始时间")
				return
			}
			endTime = &t
		}
	} else {
		// 作品征集活动:提交与投票截止按顺序兜底,保证阶段边界单调
		se := signupEnd.AddDate(0, 0, 7)
		if v := strings.TrimSpace(form.SubmitEnd); v != "" {
			t, err := parseActivityTime(v)
			if err != nil {
				respFail(c, errCodeParam, "作品提交截止时间格式不正确")
				return
			}
			se = t
		}
		ve := se.AddDate(0, 0, 7)
		if v := strings.TrimSpace(form.VoteEnd); v != "" {
			t, err := parseActivityTime(v)
			if err != nil {
				respFail(c, errCodeParam, "投票截止时间格式不正确")
				return
			}
			ve = t
		}
		if !se.After(signupEnd) {
			respFail(c, errCodeParam, "作品提交截止时间必须晚于报名截止时间")
			return
		}
		if !ve.After(se) {
			respFail(c, errCodeParam, "投票截止时间必须晚于作品提交截止时间")
			return
		}
		submitEnd = &se
		voteEnd = &ve
	}

	row := Activity{
		Id:          form.Id,
		Title:       title,
		Cover:       strings.TrimSpace(form.Cover),
		Summary:     strings.TrimSpace(form.Summary),
		Content:     form.Content,
		Location:    strings.TrimSpace(form.Location),
		Mode:        mode,
		Status:      status,
		StartTime:   start,
		EndTime:     endTime,
		SignupStart: signupStart,
		SignupEnd:   &signupEnd,
		SubmitEnd:   submitEnd,
		VoteEnd:     voteEnd,
	}
	if row.Id > 0 {
		if _, err := new(Activity).GetActivityById(row.Id); err != nil {
			respFail(c, errCodeNotFound, "活动不存在")
			return
		}
		if err := new(Activity).UpdateActivity(row); err != nil {
			respFail(c, errCodeServer, "保存失败: "+err.Error())
			return
		}
		respOK(c, nil)
		return
	}
	id, err := new(Activity).CreateActivity(row)
	if err != nil {
		respFail(c, errCodeServer, "保存失败: "+err.Error())
		return
	}
	respOK(c, gin.H{"id": id})
}

func (ctrl AdminApiController) ActivityRemove(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	if id <= 0 {
		respFail(c, errCodeParam, "参数错误")
		return
	}
	if err := new(Activity).RemoveActivity(id); err != nil {
		respFail(c, errCodeServer, "删除失败: "+err.Error())
		return
	}
	respOK(c, nil)
}

// parseActivityTime 兼容前端 datetime 输入与 RFC3339
func parseActivityTime(s string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	var lastErr error
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		} else {
			lastErr = err
		}
	}
	return time.Time{}, lastErr
}

// ---------- 活动参与(报名 / 作品 / 投票)的公共视图与阶段判断 ----------

type activityAuthorView struct {
	Id           int    `json:"id"`
	NickName     string `json:"nickName"`
	HeadImageUri string `json:"headImageUri"`
}

type activityWorkView struct {
	Id         int                `json:"id"`
	Title      string             `json:"title"`
	Cover      string             `json:"cover"`
	Link       string             `json:"link"`
	Content    string             `json:"content"`
	CreateTime time.Time          `json:"createTime"`
	UpdateTime time.Time          `json:"updateTime"`
	Author     activityAuthorView `json:"author"`
	Votes      int64              `json:"votes"`
}

// activityPhase 返回活动当前所处阶段:
// upcoming(报名未开始) / signup(报名中) / submit(征集中) / vote(投票中) /
// waiting(报名结束待开始,仅报名活动) / ongoing(进行中,仅报名活动) / ended(已结束)
func activityPhase(a Activity, now time.Time) string {
	// 管理员标记为「被鸽了 / 无限延期」后,阶段不再随时间流转。
	if a.IsLocked() {
		return a.NormalizedStatus()
	}
	if now.Before(a.SignupStartTime()) {
		return "upcoming"
	}
	if a.IsSimple() {
		if !now.After(a.SignupDeadline()) {
			return "signup"
		}
		if now.Before(a.StartTime) {
			return "waiting"
		}
		if !now.After(a.ActivityEnd()) {
			return "ongoing"
		}
		return "ended"
	}
	if now.After(a.VoteDeadline()) {
		return "ended"
	}
	if !now.Before(a.SubmitDeadline()) {
		return "vote"
	}
	if !now.After(a.SignupDeadline()) {
		return "signup"
	}
	return "submit"
}

// activityStageView 活动阶段:报名 / 征集 / 投票,或报名 / 活动进行。
type activityStageView struct {
	Key   string    `json:"key"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// buildActivityStages 生成活动时间轴(进度条)所需阶段。
func buildActivityStages(a Activity, now time.Time) []activityStageView {
	signup := activityStageView{Key: "signup", Start: a.SignupStartTime(), End: a.SignupDeadline()}
	if a.IsSimple() {
		stages := []activityStageView{}
		// 历史活动没有单独配置报名时间且已经结束,报名阶段没有实际信息,只展示活动本身。
		hasSignupConfig := a.SignupStart != nil || a.SignupEnd != nil
		if hasSignupConfig || !now.After(a.ActivityEnd()) {
			stages = append(stages, signup)
		}
		return append(stages, activityStageView{Key: "event", Start: a.StartTime, End: a.ActivityEnd()})
	}
	return []activityStageView{
		signup,
		{Key: "submit", Start: a.SignupDeadline(), End: a.SubmitDeadline()},
		{Key: "vote", Start: a.SubmitDeadline(), End: a.VoteDeadline()},
	}
}

// activityListView 读者端活动列表:附带当前阶段与阶段时间,便于展示日期和进度。
type activityListView struct {
	Activity
	Phase  string              `json:"phase"`
	Stages []activityStageView `json:"stages"`
}

// activityCoverURL 返回活动自动封面的地址:没有上传配图时按活动 ID 生成同风格渐变图。
func activityCoverURL(id int) string {
	return fmt.Sprintf("/api/activity-cover/%d.svg", id)
}

// withActivityCover 为没有配图的活动补一张自动生成的封面(仅用于读者端展示)。
func withActivityCover(a Activity) Activity {
	if strings.TrimSpace(a.Cover) == "" && a.Id > 0 {
		a.Cover = activityCoverURL(a.Id)
	}
	return a
}

// buildActivityList 为活动列表补充阶段信息。
func buildActivityList(rows []Activity, now time.Time) []activityListView {
	out := make([]activityListView, 0, len(rows))
	for _, row := range rows {
		row = withActivityCover(row)
		out = append(out, activityListView{
			Activity: row,
			Phase:    activityPhase(row, now),
			Stages:   buildActivityStages(row, now),
		})
	}
	return out
}

func activityWorkToView(row ActivityWork, votes int64) activityWorkView {
	author := activityAuthorView{
		Id:           row.UserId,
		NickName:     row.UserInfo.NickName,
		HeadImageUri: row.UserInfo.HeadImageUri,
	}
	// 历史活动作品没有站点账号,直接使用迁移时记录的作者姓名。
	if row.AuthorName != "" {
		author = activityAuthorView{Id: 0, NickName: row.AuthorName}
	}
	if row.BaseVotes > 0 {
		votes += int64(row.BaseVotes)
	}
	return activityWorkView{
		Id:         row.Id,
		Title:      row.Title,
		Cover:      row.Cover,
		Link:       row.Link,
		Content:    row.Content,
		CreateTime: row.CreateTime,
		UpdateTime: row.UpdateTime,
		Author:     author,
		Votes:      votes,
	}
}

// buildActivityWorks 返回活动作品(含安全作者信息与票数),按票数倒序、同票按提交先后。
func buildActivityWorks(activityId int) ([]activityWorkView, error) {
	rows, err := new(ActivityWork).ListByActivity(activityId)
	if err != nil {
		return nil, err
	}
	counts, err := new(ActivityVote).CountsByActivity(activityId)
	if err != nil {
		return nil, err
	}
	out := make([]activityWorkView, 0, len(rows))
	for _, row := range rows {
		out = append(out, activityWorkToView(row, counts[row.Id]))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Votes != out[j].Votes {
			return out[i].Votes > out[j].Votes
		}
		return out[i].Id < out[j].Id
	})
	return out, nil
}
