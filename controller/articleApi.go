package controller

import (
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

type ArticleApi struct{}

// currentArticleViewer 根据会话解析当前读者身份,用于文章可见范围过滤。
// 未接入会话中间件或未登录时按匿名读者处理。
func currentArticleViewer(c *gin.Context) ArticleViewer {
	if _, ok := c.Get(sessions.DefaultKey); !ok {
		return ArticleViewer{}
	}
	u := (controller{}).GetCacheUinfo(c)
	if u.Id == 0 {
		return ArticleViewer{}
	}
	return ArticleViewer{LoggedIn: true, UserId: u.Id, IsAdmin: u.Role == "admin"}
}

type ResArticle struct {
	ArticleInfo Article              `json:"articleInfo"`
	Tags        []Tags               `json:"tags"`
	Album       *Album               `json:"album"`
	Galleries   []Gallery            `json:"galleries"`
	Reactions   ArticleReactionsView `json:"reactions"`
}

/**
 * ArticleInfo 返回单篇已发布文章的详情(含标签与所属专辑)。
 */
func (api ArticleApi) ArticleInfo(c *gin.Context) {
	articleId, _ := strconv.Atoi(c.Param("id"))
	viewer := currentArticleViewer(c)
	//公开接口只返回已发布且对当前读者可见的文章,草稿/私密内容不可见
	articleInfo, err := new(Article).GetPublishedArticleInfo(viewer, articleId)
	if err != nil || articleInfo.Id == 0 {
		respFail(c, errCodeNotFound, "article not found")
		return
	}
	resp := ResArticle{ArticleInfo: scrubArticleAuthor(articleInfo)}
	resp.Tags = api.getTagsByArticleId([]int{articleId})
	resp.Album, _ = api.getAlbumInfoByArticleId(articleId)
	resp.Galleries, _ = new(Gallery).GetGalleriesByArticleForViewer(viewer, articleId)
	resp.Reactions = buildArticleReactions(articleId, viewer.UserId)
	respOK(c, resp)
}

/**
 * ArticleList 返回已发布文章的分页列表。
 */
func (ArticleApi) ArticleList(c *gin.Context) {
	page, _ := strconv.Atoi(c.Param("page"))
	if page < 1 {
		page = 1
	}
	articleList, err := new(Article).GetArticleListView(currentArticleViewer(c), page)
	if err != nil {
		respFail(c, errCodeServer, "get article list error")
		return
	}
	respOK(c, scrubArticleAuthors(articleList))
}

// getTagsByArticleId 通过文章 ID 取其标签
func (ArticleApi) getTagsByArticleId(ids []int) []Tags {
	articleTags := new(RelationArticleTags).GetArticleTags(ids)
	if articleTags == nil {
		return nil
	}
	tagIds := make([]int, len(articleTags))
	for k, info := range articleTags {
		tagIds[k] = info.TagId
	}
	tags, _ := new(Tags).GetTagsByIds(tagIds)
	return tags
}

// getAlbumInfoByArticleId 通过文章 ID 取其所属专辑,无归属时返回占位专辑
func (ArticleApi) getAlbumInfoByArticleId(id int) (*Album, error) {
	defaultAlbum := Album{Id: 0, AlbumName: "无专辑信息"}
	relationId := new(RelationArticleAlbums).GetBelongAlbumByArticleId(id)
	if relationId == 0 {
		return &defaultAlbum, nil
	}
	info, _ := new(Album).GetAlbumInfoView(relationId)
	if info.Id == 0 {
		return &defaultAlbum, nil
	}
	return &info, nil
}

// scrubArticleAuthor 清除公开返回中作者信息的隐私字段(邮箱、角色)
func scrubArticleAuthor(a Article) Article {
	a.AuthorInfo.AccountEmail = ""
	a.AuthorInfo.Role = ""
	return a
}

// scrubArticleAuthors 批量清除作者隐私字段
func scrubArticleAuthors(rows []Article) []Article {
	for i := range rows {
		rows[i] = scrubArticleAuthor(rows[i])
	}
	return rows
}
