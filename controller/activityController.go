package controller

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

// 管理端:活动(时间轴)的增删改查

func (ctrl AdminApiController) Activities(c *gin.Context) {
	rows, err := new(Activity).GetActivities()
	if err != nil {
		respFail(c, errCodeServer, "get activities error")
		return
	}
	respOK(c, rows)
}

func (ctrl AdminApiController) ActivitySave(c *gin.Context) {
	var form struct {
		Id        int    `form:"id" json:"id"`
		Title     string `form:"title" json:"title"`
		Cover     string `form:"cover" json:"cover"`
		Summary   string `form:"summary" json:"summary"`
		Content   string `form:"content" json:"content"`
		Location  string `form:"location" json:"location"`
		StartTime string `form:"startTime" json:"startTime"`
		SignupEnd string `form:"signupEnd" json:"signupEnd"`
		SubmitEnd string `form:"submitEnd" json:"submitEnd"`
		VoteEnd   string `form:"voteEnd" json:"voteEnd"`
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

	// 三个截止时间按顺序兜底:报名截止→作品提交截止→投票截止,保证阶段边界单调
	signupEnd := start
	if v := strings.TrimSpace(form.SignupEnd); v != "" {
		t, err := parseActivityTime(v)
		if err != nil {
			respFail(c, errCodeParam, "报名截止时间格式不正确")
			return
		}
		signupEnd = t
	}
	submitEnd := signupEnd.AddDate(0, 0, 7)
	if v := strings.TrimSpace(form.SubmitEnd); v != "" {
		t, err := parseActivityTime(v)
		if err != nil {
			respFail(c, errCodeParam, "作品提交截止时间格式不正确")
			return
		}
		submitEnd = t
	}
	voteEnd := submitEnd.AddDate(0, 0, 7)
	if v := strings.TrimSpace(form.VoteEnd); v != "" {
		t, err := parseActivityTime(v)
		if err != nil {
			respFail(c, errCodeParam, "投票截止时间格式不正确")
			return
		}
		voteEnd = t
	}
	if !submitEnd.After(signupEnd) {
		respFail(c, errCodeParam, "作品提交截止时间必须晚于报名截止时间")
		return
	}
	if !voteEnd.After(submitEnd) {
		respFail(c, errCodeParam, "投票截止时间必须晚于作品提交截止时间")
		return
	}

	row := Activity{
		Id:        form.Id,
		Title:     title,
		Cover:     strings.TrimSpace(form.Cover),
		Summary:   strings.TrimSpace(form.Summary),
		Content:   form.Content,
		Location:  strings.TrimSpace(form.Location),
		StartTime: start,
		SignupEnd: &signupEnd,
		SubmitEnd: &submitEnd,
		VoteEnd:   &voteEnd,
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
// signup(报名中) / submit(作品提交中) / vote(投票中) / ended(已结束)
func activityPhase(a Activity, now time.Time) string {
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

func activityWorkToView(row ActivityWork, votes int64) activityWorkView {
	return activityWorkView{
		Id:         row.Id,
		Title:      row.Title,
		Cover:      row.Cover,
		Link:       row.Link,
		Content:    row.Content,
		CreateTime: row.CreateTime,
		UpdateTime: row.UpdateTime,
		Author: activityAuthorView{
			Id:           row.UserId,
			NickName:     row.UserInfo.NickName,
			HeadImageUri: row.UserInfo.HeadImageUri,
		},
		Votes: votes,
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
