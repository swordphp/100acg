package controller

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	lib "happyblog/library"
	. "happyblog/models"
)

type MemberController struct {
	controller
}

var CMember MemberController

// MyArticles 当前成员自己的文章列表
func (ctrl MemberController) MyArticles(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	rows, err := new(Article).GetArticlesByAuthor(u.Id)
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, rows)
}

// MyArticleEdit 当前成员单篇文章的编辑数据(仅本人或管理员)
func (ctrl MemberController) MyArticleEdit(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.Param("id"))
	info, _ := new(Article).GetArticleInfo(id)
	if info.Id == 0 || (info.AuthorId != u.Id && u.Role != "admin") {
		respFail(c, errCodeNotFound, "文章不存在或无权访问")
		return
	}
	relationAlbumId := new(RelationArticleAlbums).GetBelongAlbumByArticleId(id)
	albumsList, _ := new(Album).GetAlbumList(-1)
	tags, _ := new(Tags).GetAllTags()
	relationTagsMap := CArticle.mapRelationTags(new(RelationArticleTags).GetArticleTags([]int{id}), tags)
	_, relationTagsIds := CArticle.getTagStrAndIds(relationTagsMap[id])
	gallery, _ := new(Gallery).GetGalleryByArticleId(id)
	respOK(c, gin.H{
		"articleInfo":     info,
		"albumsList":      albumsList,
		"tagsList":        tags,
		"relationTagsIds": relationTagsIds,
		"relationAlbumId": relationAlbumId,
		"gallery":         gallery,
	})
}

// SaveArticle 成员新建/更新自己的文章(归属校验)
func (ctrl MemberController) SaveArticle(c *gin.Context) {
	id, err := saveArticleCore(c, ctrl.GetCacheUinfo(c), false, ArticleTypeArticle)
	if err != nil {
		respFail(c, errCodeParam, err.Error())
		return
	}
	respOK(c, gin.H{"articleId": id})
}

// RemoveArticle 成员删除自己的文章(本人或管理员)
func (ctrl MemberController) RemoveArticle(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	info, _ := new(Article).GetArticleInfo(id)
	if info.Id == 0 || (info.AuthorId != u.Id && u.Role != "admin") {
		respFail(c, errCodeNotFound, "文章不存在或无权删除")
		return
	}
	new(Article).RemoveRow(id)
	relationAlbum := new(RelationArticleAlbums)
	if albumId := relationAlbum.GetBelongAlbumByArticleId(id); albumId != 0 {
		relationAlbum.RemoveRowByArticleId(id)
		new(Album).UpdateAlbumArticleTotal(albumId, -1)
	}
	new(Comment).RemoveByArticle(id)
	new(ArticleReaction).RemoveByArticle(id)
	new(ArticleGift).RemoveByArticle(id)
	new(Gallery).DeleteByArticle(id)
	respOK(c, gin.H{"ok": true})
}

// Tags 可用标签列表(供成员发帖时选择)
func (ctrl MemberController) Tags(c *gin.Context) {
	tags, _ := new(Tags).GetAllTags()
	respOK(c, tags)
}

// AvatarPresets 预置动漫头像列表,图片存放在七牛 avatars/anime/ 前缀下。
func (ctrl MemberController) AvatarPresets(c *gin.Context) {
	domain := lib.QiNiuUploader.Domain()
	urls := make([]string, 0, len(lib.AnimeAvatarFiles))
	if domain != "" {
		for _, f := range lib.AnimeAvatarFiles {
			urls = append(urls, domain+"avatars/anime/"+f)
		}
	}
	respOK(c, gin.H{"urls": urls})
}

// UploadImage 成员上传图片:复用管理端上传逻辑,但只要求登录(不要求管理员),
// 作为浏览器直传七牛失败时的兜底,避免普通成员拿到 401/403。
func (ctrl MemberController) UploadImage(c *gin.Context) {
	CAdminApi.Upload(c)
}

// Invites 当前成员自己生成的邀请码与今日剩余额度
func (ctrl MemberController) Invites(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	codes, err := new(InviteCode).ListByCreator(u.Id)
	if err != nil {
		respFail(c, errCodeServer, "加载邀请码失败")
		return
	}
	remaining := InviteDailyLimit - int(new(InviteCode).CountToday(u.Id))
	if remaining < 0 {
		remaining = 0
	}
	respOK(c, gin.H{
		"limit":     InviteDailyLimit,
		"remaining": remaining,
		"codes":     codes,
	})
}

// GenerateInvite 生成一个新的注册邀请码(每天最多 InviteDailyLimit 个)
func (ctrl MemberController) GenerateInvite(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	row, err := new(InviteCode).CreateFor(u.Id)
	if err != nil {
		if errors.Is(err, ErrInviteDailyLimit) {
			respFail(c, errCodeParam, "每个成员每天最多生成 5 个邀请码")
			return
		}
		respFail(c, errCodeServer, "生成邀请码失败,请稍后再试")
		return
	}
	remaining := InviteDailyLimit - int(new(InviteCode).CountToday(u.Id))
	if remaining < 0 {
		remaining = 0
	}
	respOK(c, gin.H{
		"code":      row,
		"limit":     InviteDailyLimit,
		"remaining": remaining,
	})
}

// AddComment 发表评论(需登录)
func (ctrl MemberController) AddComment(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	articleId, _ := strconv.Atoi(c.DefaultPostForm("articleId", "0"))
	content := strings.TrimSpace(c.PostForm("content"))
	if articleId == 0 || content == "" {
		respFail(c, errCodeParam, "参数错误")
		return
	}
	if len([]rune(content)) > 1000 {
		respFail(c, errCodeParam, "评论内容过长(最多 1000 字)")
		return
	}
	art, _ := new(Article).GetPublishedArticleInfo(currentArticleViewer(c), articleId)
	if art.Id == 0 {
		respFail(c, errCodeNotFound, "文章不存在或未发布")
		return
	}
	if art.AllowComment == 0 {
		respFail(c, errCodeParam, "该文章已关闭评论")
		return
	}
	id, err := new(Comment).Create(Comment{ArticleId: articleId, UserId: u.Id, Content: content})
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, gin.H{"id": id})
}

// RemoveComment 删除评论(本人或管理员)
func (ctrl MemberController) RemoveComment(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	cm, _ := new(Comment).GetById(id)
	if cm.Id == 0 {
		respFail(c, errCodeNotFound, "评论不存在")
		return
	}
	if cm.UserId != u.Id && u.Role != "admin" {
		respFail(c, errCodeAuth, "无权删除该评论")
		return
	}
	new(Comment).Remove(id)
	respOK(c, nil)
}
