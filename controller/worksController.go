package controller

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	lib "happyblog/library"
	. "happyblog/models"
)

// worksPerPage 读者端作品专区每页条数
const worksPerPage = 12

// homeWorksMonths 首页混合流里作品的时间窗口(月):只展示最近半年发布的作品
const homeWorksMonths = 6

// validHttpURL 判断是否为可访问的 http(s) 地址
func validHttpURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// scrubWorkAuthor 清除作品公开返回中作者与担保人信息的隐私字段
func scrubWorkAuthor(w Work) Work {
	if w.AuthorInfo != nil {
		w.AuthorInfo.AccountEmail = ""
		w.AuthorInfo.Role = ""
	}
	if w.GuarantorInfo != nil {
		w.GuarantorInfo.AccountEmail = ""
		w.GuarantorInfo.Role = ""
	}
	return w
}

func scrubWorkAuthors(rows []Work) []Work {
	for i := range rows {
		rows[i] = scrubWorkAuthor(rows[i])
	}
	return rows
}

// collectWorkReviewRecipients 按规则收集待审核/催审核邮件收件人(去重):
// - 无担保人:所有管理员
// - 有担保人:担保人 + 所有管理员
func collectWorkReviewRecipients(guarantor *User) []string {
	seen := map[string]struct{}{}
	recipients := make([]string, 0, 4)
	add := func(email string) {
		e := strings.ToLower(strings.TrimSpace(email))
		if e == "" {
			return
		}
		if _, ok := seen[e]; ok {
			return
		}
		seen[e] = struct{}{}
		recipients = append(recipients, e)
	}
	if guarantor != nil {
		add(guarantor.AccountEmail)
	}
	if admins, err := new(User).GetUsersByRole("admin"); err == nil {
		for _, a := range admins {
			add(a.AccountEmail)
		}
	}
	return recipients
}

// sendWorkReviewEmailsAsync 异步给收件人发送待审核/催审核邮件。
func sendWorkReviewEmailsAsync(conf map[string]string, recipients []string, workTitle, authorName, guarantorName, siteURL string, isRemind bool) {
	if len(recipients) == 0 || !lib.SMTPConfigured(conf) {
		return
	}
	// 复制一份配置 map,避免并发读写
	cfg := make(map[string]string, len(conf))
	for k, v := range conf {
		cfg[k] = v
	}
	go func() {
		for _, to := range recipients {
			if err := lib.SendWorkReviewNotify(cfg, to, workTitle, authorName, guarantorName, siteURL, isRemind); err != nil {
				lib.Logf("send work review notify err", "%v", fmt.Sprintf("to=%s work=%s remind=%v err=%v", to, workTitle, isRemind, err))
			}
		}
	}()
}

/**
 * Works 成员可见的作品专区列表(仅已通过审核的作品,分页 12 条)。
 */
func (PublicApi) Works(c *gin.Context) {
	page, _ := strconv.Atoi(c.Param("page"))
	if page < 1 {
		page = 1
	}
	rows, err := new(Work).GetApprovedWorksPage(page, worksPerPage)
	if err != nil {
		respFail(c, errCodeServer, "get works error")
		return
	}
	total, _ := new(Work).GetApprovedWorksTotal()
	respOK(c, gin.H{
		"list":     scrubWorkAuthors(rows),
		"total":    total,
		"page":     page,
		"pageSize": worksPerPage,
	})
}

/**
 * WorkInfo 成员可见的作品详情(仅已通过审核的作品)。
 */
func (PublicApi) WorkInfo(c *gin.Context) {
	workId, _ := strconv.Atoi(c.Param("id"))
	row, err := new(Work).GetApprovedWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "work not found")
		return
	}
	respOK(c, scrubWorkAuthor(row))
}

/**
 * MyWorks 成员自己的作品列表(含待审核/未通过)。
 */
func (ctrl MemberController) MyWorks(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	rows, err := new(Work).GetWorksByAuthor(u.Id)
	if err != nil {
		respFail(c, errCodeServer, "get works error")
		return
	}
	respOK(c, rows)
}

/**
 * MyWorkEdit 成员读取自己作品的编辑数据。
 */
func (ctrl MemberController) MyWorkEdit(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	workId, _ := strconv.Atoi(c.Param("id"))
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 || row.AuthorId != u.Id {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	respOK(c, gin.H{"work": row})
}

// parseWorkImages 解析前端提交的图片数组(JSON 字符串)
func parseWorkImages(raw string) (images []string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}, nil
	}
	var list []string
	if err = json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, err
	}
	images = make([]string, 0, len(list))
	for _, u := range list {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if !validHttpURL(u) || len(u) > 512 {
			return nil, errInvalidWorkImage
		}
		images = append(images, u)
	}
	if len(images) > 30 {
		return nil, errTooManyWorkImages
	}
	return images, nil
}

var (
	errInvalidWorkImage  = &workParamError{"图片地址不合法"}
	errTooManyWorkImages = &workParamError{"图片最多 30 张"}
)

type workParamError struct{ msg string }

func (e *workParamError) Error() string { return e.msg }

/**
 * SaveWork 成员投稿/修改作品。内容保存后一律回到待审核状态。
 */
func (ctrl MemberController) SaveWork(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))

	rawType := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("type", "")))
	if rawType != WorkTypeAudio && rawType != WorkTypeVideo && rawType != WorkTypeImages {
		respFail(c, errCodeParam, "请选择作品类型")
		return
	}
	articleTitle := strings.TrimSpace(c.DefaultPostForm("title", ""))
	if articleTitle == "" {
		respFail(c, errCodeParam, "请填写作品标题")
		return
	}
	if len([]rune(articleTitle)) > 200 {
		respFail(c, errCodeParam, "标题不能超过 200 字")
		return
	}
	description := strings.TrimSpace(c.PostForm("description"))
	if len([]rune(description)) > 5000 {
		respFail(c, errCodeParam, "作品介绍不能超过 5000 字")
		return
	}
	cover := strings.TrimSpace(c.PostForm("cover"))
	if cover != "" && (!validHttpURL(cover) || len(cover) > 512) {
		respFail(c, errCodeParam, "封面地址不合法")
		return
	}

	guarantorId, _ := strconv.Atoi(c.DefaultPostForm("guarantorId", "0"))
	selfApprove := strings.TrimSpace(c.DefaultPostForm("selfApprove", "0")) == "1"
	var guarantorUser *User
	if guarantorId > 0 {
		gu, gerr := new(User).GetUserById(guarantorId)
		if gerr != nil || gu.Id == 0 {
			respFail(c, errCodeParam, "所选担保人不存在")
			return
		}
		guarantorUser = &gu
	} else {
		guarantorId = 0
	}
	if selfApprove {
		// 自审自担保必须将担保人设为作者本人
		guarantorId = u.Id
		guarantorUser = &u
	}

	row := Work{
		Title:       articleTitle,
		Type:        rawType,
		Description: description,
		Cover:       cover,
		AudioUrl:    strings.TrimSpace(c.PostForm("audioUrl")),
		VideoUrl:    strings.TrimSpace(c.PostForm("videoUrl")),
		GuarantorId: guarantorId,
	}

	switch rawType {
	case WorkTypeAudio:
		if row.AudioUrl == "" {
			respFail(c, errCodeParam, "请先上传音频文件")
			return
		}
		if !validHttpURL(row.AudioUrl) || len(row.AudioUrl) > 512 {
			respFail(c, errCodeParam, "音频地址不合法")
			return
		}
		row.VideoUrl = ""
		row.Images = []string{}
	case WorkTypeVideo:
		if _, _, verr := ParseVideoLink(row.VideoUrl); verr != nil {
			respFail(c, errCodeParam, verr.Error())
			return
		}
		row.AudioUrl = ""
		row.Images = []string{}
	case WorkTypeImages:
		images, ierr := parseWorkImages(c.PostForm("images"))
		if ierr != nil {
			respFail(c, errCodeParam, ierr.Error())
			return
		}
		if len(images) == 0 {
			respFail(c, errCodeParam, "请至少上传一张图片")
			return
		}
		row.Images = images
		if row.Cover == "" {
			row.Cover = images[0]
		}
		row.AudioUrl = ""
		row.VideoUrl = ""
	}

	authorName := strings.TrimSpace(u.NickName)
	if authorName == "" {
		authorName = "社员"
	}
	guarantorName := ""
	if guarantorUser != nil {
		guarantorName = strings.TrimSpace(guarantorUser.NickName)
		if guarantorName == "" {
			guarantorName = "社员"
		}
	}
	siteURL := strings.TrimSpace(webConf["siteurl"])

	if workId > 0 {
		existing, err := new(Work).GetWorkInfo(workId)
		if err != nil || existing.Id == 0 || existing.AuthorId != u.Id {
			respFail(c, errCodeNotFound, "作品不存在")
			return
		}
		row.Id = workId
		new(Work).UpdateWork(row)
		if selfApprove {
			new(Work).GuaranteeReviewWork(workId, WorkStatusApproved, "社员自审担保发布", u.Id)
			respOK(c, gin.H{"workId": workId, "status": WorkStatusApproved, "guarantorId": u.Id})
			return
		}
		sendWorkReviewEmailsAsync(webConf, collectWorkReviewRecipients(guarantorUser), row.Title, authorName, guarantorName, siteURL, false)
		respOK(c, gin.H{"workId": workId, "status": WorkStatusPending, "guarantorId": guarantorId})
		return
	}

	row.AuthorId = u.Id
	if selfApprove {
		row.Status = WorkStatusApproved
		row.ReviewerId = u.Id
		row.ReviewNote = "社员自审担保发布"
	}
	newWorkId := new(Work).CreateWork(row)
	if newWorkId == 0 {
		respFail(c, errCodeServer, "投稿失败,请稍后再试")
		return
	}
	if selfApprove {
		respOK(c, gin.H{"workId": newWorkId, "status": WorkStatusApproved, "guarantorId": u.Id})
		return
	}
	sendWorkReviewEmailsAsync(webConf, collectWorkReviewRecipients(guarantorUser), row.Title, authorName, guarantorName, siteURL, false)
	respOK(c, gin.H{"workId": newWorkId, "status": WorkStatusPending, "guarantorId": guarantorId})
}

/**
 * GuaranteeWorks 列出指定由当前社员担任担保人且待审核的作品。
 */
func (ctrl MemberController) GuaranteeWorks(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	rows, err := new(Work).GetGuaranteeWorks(u.Id)
	if err != nil {
		respFail(c, errCodeServer, "get guarantee works error")
		return
	}
	respOK(c, scrubWorkAuthors(rows))
}

/**
 * GuaranteeReview 社员担保审核作品(含作者本人自审自担保、指定担保人审核、管理员兜底)。
 */
func (ctrl MemberController) GuaranteeReview(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	status := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("status", "")))
	note := strings.TrimSpace(c.DefaultPostForm("note", ""))
	if status != WorkStatusApproved && status != WorkStatusRejected {
		respFail(c, errCodeParam, "审核状态不正确")
		return
	}
	if status == WorkStatusRejected && note == "" {
		respFail(c, errCodeParam, "请填写不通过的原因")
		return
	}
	if len([]rune(note)) > 500 {
		respFail(c, errCodeParam, "审核意见不能超过 500 字")
		return
	}
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	allowed := row.AuthorId == u.Id || row.GuarantorId == u.Id || u.Role == "admin"
	if !allowed {
		respFail(c, errCodeParam, "你不是该作品的作者、指定担保人或管理员")
		return
	}
	if row.AuthorId == u.Id && status == WorkStatusApproved && note == "" {
		note = "社员自审担保发布"
	}
	respOK(c, gin.H{"affectRows": new(Work).GuaranteeReviewWork(workId, status, note, u.Id)})
}

/**
 * RemindWork 作者手动催审核(超过 12 小时未审核且距离上次催审满 12 小时)。
 * 无担保人 -> 发给所有管理员；有担保人 -> 发给担保人 + 所有管理员。
 */
func (ctrl MemberController) RemindWork(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 || row.AuthorId != u.Id {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	if row.Status != WorkStatusPending {
		respFail(c, errCodeParam, "只有待审核的作品可以催审核")
		return
	}
	if !row.CanRemind {
		msg := "提交未满 12 小时，暂不可催审核"
		if row.RemindAvailableAt != nil {
			msg = fmt.Sprintf("暂不可催审核，请于 %s 后再试", row.RemindAvailableAt.Format("2006-01-02 15:04"))
		}
		respFail(c, errCodeParam, msg)
		return
	}
	if !lib.SMTPConfigured(webConf) {
		respFail(c, errCodeServer, "邮件服务未配置，请联系管理员")
		return
	}

	var guarantor *User
	guarantorName := ""
	if row.GuarantorId > 0 {
		if gu, gerr := new(User).GetUserById(row.GuarantorId); gerr == nil && gu.Id > 0 {
			guarantor = &gu
			guarantorName = strings.TrimSpace(gu.NickName)
			if guarantorName == "" {
				guarantorName = "社员"
			}
		}
	}
	recipients := collectWorkReviewRecipients(guarantor)
	if len(recipients) == 0 {
		respFail(c, errCodeServer, "没有找到可通知的担保人或管理员邮箱")
		return
	}

	now := time.Now()
	new(Work).TouchWorkRemind(workId, now)
	authorName := strings.TrimSpace(u.NickName)
	if authorName == "" {
		authorName = "社员"
	}
	siteURL := strings.TrimSpace(webConf["siteurl"])
	sendWorkReviewEmailsAsync(webConf, recipients, row.Title, authorName, guarantorName, siteURL, true)
	respOK(c, gin.H{"reminded": true, "sentCount": len(recipients), "lastRemindAt": now})
}

/**
 * RemoveWork 成员删除自己的作品。
 */
func (ctrl MemberController) RemoveWork(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 || row.AuthorId != u.Id {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	respOK(c, gin.H{"affectRows": new(Work).RemoveWork(workId)})
}

/**
 * ClaimWork 社员认领没有归属账号的历史作品。
 * 条件更新保证多人同时认领时只有第一个人成功。
 */
func (ctrl MemberController) ClaimWork(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	if workId <= 0 {
		respFail(c, errCodeParam, "作品不存在")
		return
	}
	row, err := new(Work).GetApprovedWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在或尚未通过审核")
		return
	}
	if row.AuthorId != 0 {
		respFail(c, errCodeParam, "这部作品已经被认领了")
		return
	}
	nickname := strings.TrimSpace(u.NickName)
	if nickname == "" {
		nickname = "社员"
	}
	if affected := new(Work).ClaimWork(workId, u.Id, nickname); affected == 0 {
		respFail(c, errCodeParam, "这部作品已经被认领了")
		return
	}
	respOK(c, gin.H{"claimed": true, "workId": workId})
}

/**
 * Works 后台作品列表,支持 status=pending|approved|rejected|all 过滤。
 */
func (ctrl AdminApiController) Works(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	status := strings.ToLower(strings.TrimSpace(c.DefaultQuery("status", "pending")))
	rows, err := new(Work).GetAdminWorksPage(status, page)
	if err != nil {
		respFail(c, errCodeServer, "get works error")
		return
	}
	total, _ := new(Work).GetAdminWorksTotal(status)
	respOK(c, gin.H{
		"list":     rows,
		"total":    total,
		"page":     page,
		"pageSize": 20,
		"status":   status,
	})
}

/**
 * WorkInfo 后台查看任意状态的作品详情。
 */
func (ctrl AdminApiController) WorkInfo(c *gin.Context) {
	workId, _ := strconv.Atoi(c.Param("id"))
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	respOK(c, row)
}

/**
 * WorkReview 管理员审核作品:approved 通过 / rejected 不通过。
 * 不通过时必须填写原因,方便作者修改后重新投稿。
 */
func (ctrl AdminApiController) WorkReview(c *gin.Context) {
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	status := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("status", "")))
	note := strings.TrimSpace(c.DefaultPostForm("note", ""))
	if status != WorkStatusApproved && status != WorkStatusRejected {
		respFail(c, errCodeParam, "审核状态不正确")
		return
	}
	if status == WorkStatusRejected && note == "" {
		respFail(c, errCodeParam, "请填写不通过的原因")
		return
	}
	if len([]rune(note)) > 500 {
		respFail(c, errCodeParam, "审核意见不能超过 500 字")
		return
	}
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	u := ctrl.GetCacheUinfo(c)
	respOK(c, gin.H{"affectRows": new(Work).ReviewWork(workId, status, note, u.Id)})
}

/**
 * WorkRemove 管理员删除作品。
 */
func (ctrl AdminApiController) WorkRemove(c *gin.Context) {
	workId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	row, err := new(Work).GetWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	respOK(c, gin.H{"affectRows": new(Work).RemoveWork(workId)})
}

// freshMember 总是从数据库读取最新用户信息,避免小黑屋状态因 session 缓存滞后。
func (ctrl MemberController) freshMember(c *gin.Context) User {
	u := ctrl.GetCacheUinfo(c)
	if u.Id == 0 {
		return User{}
	}
	if fresh, err := new(User).GetUserById(u.Id); err == nil && fresh.Id != 0 {
		return fresh.FillDarkRoom()
	}
	return u.FillDarkRoom()
}

// DarkRoomStatus 返回当前登录社员的小黑屋状态。
func (ctrl MemberController) DarkRoomStatus(c *gin.Context) {
	u := ctrl.freshMember(c)
	respOK(c, gin.H{
		"active":        u.IsInDarkRoom(),
		"adminForced":   u.InDarkRoom == 1,
		"isAdmin":       u.Role == "admin",
		"darkRoomUntil": u.DarkRoomUntil,
	})
}

// DarkRoomEnter 社员自助进入小黑屋,12 小时后自动退出。
func (ctrl MemberController) DarkRoomEnter(c *gin.Context) {
	u := ctrl.freshMember(c)
	until, err := new(User).EnterDarkRoomSelf(u.Id)
	if err != nil {
		respFail(c, errCodeServer, "进入失败,请稍后再试")
		return
	}
	respOK(c, gin.H{
		"active":        true,
		"adminForced":   u.InDarkRoom == 1,
		"isAdmin":       u.Role == "admin",
		"darkRoomUntil": until,
	})
}

// DarkRoomWorks 小黑屋作品列表(仅小黑屋成员与管理员可见;普通成员返回 404 隐藏存在性)。
func (ctrl MemberController) DarkRoomWorks(c *gin.Context) {
	u := ctrl.freshMember(c)
	if !u.IsInDarkRoom() {
		respFail(c, errCodeNotFound, "not found")
		return
	}
	page, _ := strconv.Atoi(c.Param("page"))
	if page < 1 {
		page = 1
	}
	rows, err := new(Work).GetDarkRoomWorksPage(page, worksPerPage)
	if err != nil {
		respFail(c, errCodeServer, "get works error")
		return
	}
	total, _ := new(Work).GetDarkRoomWorksTotal()
	respOK(c, gin.H{
		"list":     rows,
		"total":    total,
		"page":     page,
		"pageSize": worksPerPage,
	})
}

// DarkRoomWorkInfo 小黑屋作品详情(匿名脱敏;普通成员返回 404 隐藏存在性)。
func (ctrl MemberController) DarkRoomWorkInfo(c *gin.Context) {
	u := ctrl.freshMember(c)
	if !u.IsInDarkRoom() {
		respFail(c, errCodeNotFound, "not found")
		return
	}
	workId, _ := strconv.Atoi(c.Param("id"))
	row, err := new(Work).GetDarkRoomWorkInfo(workId)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "not found")
		return
	}
	respOK(c, row)
}
