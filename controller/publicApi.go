package controller

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

// PublicApi 提供面向读者(无需登录)的只读接口,仅暴露已发布/公开内容
type PublicApi struct{}

// feedItem 首页混合流条目:文章、相册或作品,前端按 type 渲染不同卡片。
type feedItem struct {
	Type       string    `json:"type"`
	Id         int       `json:"id"`
	UpdateTime time.Time `json:"updateTime"`
	Article    *Article  `json:"article,omitempty"`
	Gallery    *Gallery  `json:"gallery,omitempty"`
	Work       *Work     `json:"work,omitempty"`
}

// feedWorkImages 混合流里作品最多带几张图片(首页扇形卡片只展示前 6 张)
const feedWorkImages = 6

// feedWorkBriefLen 混合流里作品简介最多保留的字符数
const feedWorkBriefLen = 200

// trimWorkForFeed 精简首页作品数据:限制图片数量与简介长度,减少首屏流量。
func trimWorkForFeed(w Work) Work {
	if len(w.Images) > feedWorkImages {
		w.Images = w.Images[:feedWorkImages]
	}
	if runes := []rune(w.Description); len(runes) > feedWorkBriefLen {
		w.Description = string(runes[:feedWorkBriefLen]) + "…"
	}
	return w
}

/**
 * Feed 返回首页混合流:可见文章、可见相册与近半年社员作品按时间倒序混排。
 * 第一页展示 20 条,之后每页 10 条;作品仅登录成员可见,匿名读者拿到的仍是纯文章/相册流。
 */
func (PublicApi) Feed(c *gin.Context) {
	page, _ := strconv.Atoi(c.Param("page"))
	if page < 1 {
		page = 1
	}
	if page > 50 {
		page = 50
	}
	const perPage = 10
	const firstPagePerPage = 20
	size := perPage
	offset := 0
	if page == 1 {
		size = firstPagePerPage
	} else {
		offset = firstPagePerPage + (page-2)*perPage
	}
	// 各数据源都从头取到本页末尾,合并排序后再切出当前页
	limit := offset + size + 1

	viewer := currentArticleViewer(c)
	articles, _ := new(Article).GetPublishedArticlesForFeed(viewer, limit)
	galleries, _ := new(Gallery).GetGalleriesForViewer(viewer, limit)

	items := make([]feedItem, 0, len(articles)+len(galleries))
	for i := range articles {
		a := scrubArticleAuthor(articles[i])
		items = append(items, feedItem{Type: "article", Id: a.Id, UpdateTime: a.UpdateTime, Article: &a})
	}
	for i := range galleries {
		g := galleries[i]
		items = append(items, feedItem{Type: "gallery", Id: g.Id, UpdateTime: g.UpdateTime, Gallery: &g})
	}
	// 社员作品只混入登录成员的首页,且只取最近半年发布的
	if viewer.LoggedIn {
		since := time.Now().AddDate(0, -homeWorksMonths, 0)
		works, _ := new(Work).GetRecentApprovedWorks(since, limit)
		for i := range works {
			w := trimWorkForFeed(scrubWorkAuthor(works[i]))
			items = append(items, feedItem{Type: "work", Id: w.Id, UpdateTime: w.CreateTime, Work: &w})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if !items[i].UpdateTime.Equal(items[j].UpdateTime) {
			return items[i].UpdateTime.After(items[j].UpdateTime)
		}
		if items[i].Type != items[j].Type {
			return items[i].Type < items[j].Type
		}
		return items[i].Id > items[j].Id
	})

	start := offset
	if start > len(items) {
		start = len(items)
	}
	end := start + size
	if end > len(items) {
		end = len(items)
	}
	respOK(c, gin.H{
		"items":   items[start:end],
		"page":    page,
		"perPage": size,
		"hasMore": len(items) > end,
	})
}

/**
 * Notices 返回读者端公告列表(仅已发布且对当前读者可见的公告,每页 10 条)。
 */
func (PublicApi) Notices(c *gin.Context) {
	page, _ := strconv.Atoi(c.Param("page"))
	if page < 1 {
		page = 1
	}
	viewer := currentArticleViewer(c)
	notices, err := new(Article).GetNoticeList(viewer, page)
	if err != nil {
		respFail(c, errCodeServer, "get notice list error")
		return
	}
	total, _ := new(Article).GetNoticeTotal(viewer)
	respOK(c, gin.H{
		"list":     scrubArticleAuthors(notices),
		"total":    total,
		"page":     page,
		"pageSize": 10,
	})
}

/**
 * SiteInfo 返回站点基本信息,供读者端 SPA 渲染页头与标题。
 * github 仅在后台开启「展示」时才返回具体值,否则为空字符串。
 */
func (PublicApi) SiteInfo(c *gin.Context) {
	github := ""
	if webConf["githubshow"] == "1" {
		github = webConf["github"]
	}
	respOK(c, gin.H{
		"sitename": webConf["sitename"],
		"sitedesc": webConf["sitedesc"],
		"siteurl":  webConf["siteurl"],
		"github":   github,
		"about":    webConf["about"],
	})
}

/**
 * Tags 返回全部标签。
 */
func (PublicApi) Tags(c *gin.Context) {
	tags, err := new(Tags).GetAllTags()
	if err != nil {
		respFail(c, errCodeServer, "get tags error")
		return
	}
	respOK(c, tags)
}

/**
 * TagArticles 返回某标签下的已发布文章。
 */
func (PublicApi) TagArticles(c *gin.Context) {
	tagId, _ := strconv.Atoi(c.Param("id"))
	if tagId == 0 {
		respFail(c, errCodeParam, "tag id is required")
		return
	}
	articleIds := new(RelationArticleTags).GetArticleIdsByTagId(tagId)
	articles, _ := new(Article).GetPublishedArticlesByIds(currentArticleViewer(c), articleIds)
	respOK(c, scrubArticleAuthors(articles))
}

/**
 * Albums 返回公开专辑列表。
 */
func (PublicApi) Albums(c *gin.Context) {
	page, _ := strconv.Atoi(c.Param("page"))
	if page < 1 {
		page = 1
	}
	albums, err := new(Album).GetPublicAlbumList(page)
	if err != nil {
		respFail(c, errCodeServer, "get albums error")
		return
	}
	respOK(c, albums)
}

/**
 * AlbumInfo 返回单个公开专辑及其下已发布文章。
 */
func (PublicApi) AlbumInfo(c *gin.Context) {
	albumId, _ := strconv.Atoi(c.Param("id"))
	album, err := new(Album).GetAlbumInfoView(albumId)
	if err != nil || album.Id == 0 {
		respFail(c, errCodeNotFound, "album not found")
		return
	}
	articleIds := new(RelationArticleAlbums).GetArticleIdsByAlbumId(albumId)
	articles, _ := new(Article).GetPublishedArticlesByIds(currentArticleViewer(c), articleIds)
	respOK(c, gin.H{"album": album, "articles": scrubArticleAuthors(articles)})
}

/**
 * Activities 返回全部活动(读者端按活动时间拆分为预告/回顾)。
 * 每条附带当前阶段与阶段时间,供列表展示日期和进度。
 */
func (PublicApi) Activities(c *gin.Context) {
	rows, err := new(Activity).GetActivities()
	if err != nil {
		respFail(c, errCodeServer, "get activities error")
		return
	}
	respOK(c, buildActivityList(rows, time.Now()))
}

/**
 * ActivityCover 为没有上传配图的活动生成一张渐变封面,风格与演示活动一致。
 * 以活动 ID 稳定选取配色,便于缓存。
 */
func (PublicApi) ActivityCover(c *gin.Context) {
	name := strings.TrimSuffix(c.Param("name"), ".svg")
	id, err := strconv.Atoi(name)
	if err != nil || id <= 0 {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", []byte(activityCoverSVG(id)))
}

// activityCoverSVG 生成与演示封面同款的渐变图(800x450,无文字)。
func activityCoverSVG(id int) string {
	palettes := [][2]string{
		{"#ff2e88", "#7c3aed"},
		{"#22d3ee", "#2563eb"},
		{"#f59e0b", "#ef4444"},
		{"#34d399", "#0ea5e9"},
	}
	decos := []string{
		`<circle cx="640" cy="90" r="170" fill="#fff" opacity=".13"/><circle cx="120" cy="390" r="130" fill="#fff" opacity=".09"/>`,
		`<circle cx="690" cy="360" r="90" fill="#fff" opacity=".12"/>`,
		`<circle cx="400" cy="330" r="180" fill="#fde68a" opacity=".55"/><circle cx="400" cy="330" r="120" fill="#fff" opacity=".18"/>`,
		`<circle cx="130" cy="110" r="55" fill="#fff" opacity=".18"/>`,
	}
	p := palettes[id%len(palettes)]
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="800" height="450" viewBox="0 0 800 450"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs><rect width="800" height="450" fill="url(#g)"/>%s<rect x="24" y="24" width="752" height="402" rx="18" fill="none" stroke="#fff" stroke-opacity=".22" stroke-width="2"/></svg>`, p[0], p[1], decos[id%len(decos)])
}

/**
 * ActivityInfo 返回单个活动详情:报名人数、作品(含票数)、阶段与截止时间。
 * 公开接口不返回成员邮箱等隐私字段。
 */
func (PublicApi) ActivityInfo(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		respFail(c, errCodeParam, "活动不存在")
		return
	}
	activity, err := new(Activity).GetActivityById(id)
	if err != nil || activity.Id == 0 {
		respFail(c, errCodeNotFound, "活动不存在")
		return
	}
	now := time.Now()
	phase := activityPhase(activity, now)
	works := make([]activityWorkView, 0)
	var voteTotal int64
	if !activity.IsSimple() {
		works, err = buildActivityWorks(id)
		if err != nil {
			respFail(c, errCodeServer, "加载作品失败")
			return
		}
		voteTotal = 0
		for _, w := range works {
			voteTotal += w.Votes
		}
	}
	winnerWorkId := 0
	if !activity.IsSimple() && phase == "ended" && len(works) > 0 && works[0].Votes > 0 {
		winnerWorkId = works[0].Id
	}
	respOK(c, gin.H{
		"activity": withActivityCover(activity),
		"deadlines": gin.H{
			"signupEnd": activity.SignupDeadline(),
			"submitEnd": activity.SubmitDeadline(),
			"voteEnd":   activity.VoteDeadline(),
		},
		"mode":         activity.NormalizedMode(),
		"stages":       buildActivityStages(activity, now),
		"signupStart":  activity.SignupStartTime(),
		"activityEnd":  activity.ActivityEnd(),
		"phase":        phase,
		"signupCount":  new(ActivitySignup).CountByActivity(id),
		"voteTotal":    voteTotal,
		"works":        works,
		"winnerWorkId": winnerWorkId,
	})
}

/**
 * ActivityWorkInfo 返回单个活动作品的完整详情(公开),用于作品落地页。
 * 仅包含安全的作者信息,不返回成员邮箱等隐私字段。
 */
func (PublicApi) ActivityWorkInfo(c *gin.Context) {
	workId, _ := strconv.Atoi(c.Param("id"))
	if workId <= 0 {
		respFail(c, errCodeParam, "作品不存在")
		return
	}
	work, err := new(ActivityWork).GetById(workId)
	if err != nil || work.Id == 0 {
		respFail(c, errCodeNotFound, "作品不存在")
		return
	}
	activity, err := new(Activity).GetActivityById(work.ActivityId)
	if err != nil || activity.Id == 0 {
		respFail(c, errCodeNotFound, "活动不存在")
		return
	}
	votes := new(ActivityVote).CountByWork(work.Id)
	phase := activityPhase(activity, time.Now())
	winnerWorkId := 0
	if phase == "ended" {
		works, _ := buildActivityWorks(activity.Id)
		if len(works) > 0 && works[0].Votes > 0 {
			winnerWorkId = works[0].Id
		}
	}
	respOK(c, gin.H{
		"work":     activityWorkToView(work, votes),
		"activity": withActivityCover(activity),
		"phase":    phase,
		"isWinner": winnerWorkId == work.Id,
	})
}

/**
 * Members 返回成员墙数据(昵称/头像/一句话标签),不含邮箱等隐私字段。
 */
func (PublicApi) Members(c *gin.Context) {
	rows, err := new(User).GetMemberCards()
	if err != nil {
		respFail(c, errCodeServer, "get members error")
		return
	}
	respOK(c, rows)
}
