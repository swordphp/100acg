package controller

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	lib "happyblog/library"
	. "happyblog/models"
)

// htmlTagRe 用于从富文本正文中剥离 HTML 标签,生成纯文本简介
var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

type AdminApiController struct {
	controller
}

var CAdminApi AdminApiController

/**
 * GetSettingInfo 获取指定的配置项信息
 */
func (ctrl AdminApiController) GetSettingInfo(c *gin.Context) {
	settingId, _ := strconv.Atoi(c.DefaultQuery("id", "0"))
	info, _ := new(Setting).GetConfigInfo(settingId)
	respOK(c, info)
}

/**
 * SettingAdd 添加新的配置项
 */
func (ctrl AdminApiController) SettingAdd(c *gin.Context) {
	setting := new(Setting)
	if err := c.ShouldBind(setting); err != nil {
		respFail(c, errCodeParam, "参数错误: "+err.Error())
		return
	}
	rowId, err := setting.CreateConfig(*setting)
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, gin.H{"rowId": rowId})
}

/**
 * SettingSave 修改已有的配置项
 */
func (ctrl AdminApiController) SettingSave(c *gin.Context) {
	setting := new(Setting)
	if err := c.ShouldBind(setting); err != nil {
		respFail(c, errCodeParam, "参数错误: "+err.Error())
		return
	}
	if _, err := setting.UpdateConfigInfo(*setting); err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, nil)
}

/**
 * Upload 上传图片,按配置选择本地磁盘或七牛云存储(后端转发),返回可访问 URL。
 * 说明:浏览器直传走 /api/upload/token,此接口作为兜底保留。
 */
func (ctrl AdminApiController) Upload(c *gin.Context) {
	uploadFile, err := c.FormFile("file")
	if err != nil {
		respFail(c, errCodeParam, "no file uploaded")
		return
	}
	if uploadFile.Size > maxUploadImageBytes {
		respFail(c, errCodeParam, "图片不能超过 1MB,请压缩后再上传")
		return
	}
	fileHandle, err := uploadFile.Open()
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	defer fileHandle.Close()

	rawName, _ := c.GetPostForm("filename")
	hashed := fmt.Sprintf("%x", md5.Sum([]byte(rawName)))
	ext := ""
	if i := strings.LastIndex(uploadFile.Filename, "."); i >= 0 {
		ext = uploadFile.Filename[i:]
	}
	filename := hashed + ext

	buf := bytes.NewBuffer(nil)
	if _, err := io.Copy(buf, fileHandle); err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}

	//按配置选择存储后端,默认本地磁盘;qiniu 走七牛云
	driver := strings.ToLower(strings.TrimSpace(webConf["storage.driver"]))
	var viewUrl string
	var upErr error
	if driver == "qiniu" {
		var upName string
		upName, upErr = lib.QiNiuUploader.UpLoadFile(filename, buf.Bytes(), uploadFile.Size)
		if upErr == nil {
			viewUrl = webConf["fileviewurlpre"] + upName
		}
	} else {
		var upName string
		upName, upErr = lib.LocalUploader.UpLoadFile(filename, buf.Bytes())
		if upErr == nil {
			viewUrl = lib.LocalUploader.ViewUrl(upName)
		}
	}
	if upErr != nil {
		log.Println(upErr)
		respFail(c, errCodeServer, upErr.Error())
		return
	}
	respOK(c, gin.H{"viewUrl": viewUrl})
}

/**
 * ArticleRemove 删除文章,并清理其专辑关联、计数与评论。
 */
func (ctrl AdminApiController) ArticleRemove(c *gin.Context) {
	articleId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	respOK(c, gin.H{"affectRows": removeArticleWithRelations(articleId)})
}

/**
 * NoticeRemove 删除公告,并清理其评论与互动数据。
 */
func (ctrl AdminApiController) NoticeRemove(c *gin.Context) {
	articleId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	existing, _ := new(Article).GetArticleInfo(articleId)
	if existing.Id == 0 || NormalizeArticleType(existing.ArticleType) != ArticleTypeNotice {
		respFail(c, errCodeNotFound, "公告不存在")
		return
	}
	respOK(c, gin.H{"affectRows": removeArticleWithRelations(articleId)})
}

/**
 * NoticePin 设置/取消公告置顶。
 */
func (ctrl AdminApiController) NoticePin(c *gin.Context) {
	articleId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	pinned, _ := strconv.Atoi(c.DefaultPostForm("pinned", "0"))
	existing, _ := new(Article).GetArticleInfo(articleId)
	if existing.Id == 0 || NormalizeArticleType(existing.ArticleType) != ArticleTypeNotice {
		respFail(c, errCodeNotFound, "公告不存在")
		return
	}
	if pinned != 0 {
		pinned = 1
	}
	if err := new(Article).UpdatePinned(articleId, int8(pinned)); err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, gin.H{"pinned": pinned})
}

/**
 * removeArticleWithRelations 删除文章并清理专辑关联、计数、评论、互动与图集。
 */
func removeArticleWithRelations(articleId int) int64 {
	rowAffect := new(Article).RemoveRow(articleId)

	//删除专辑关联并减少计数
	relationAlbum := new(RelationArticleAlbums)
	if albumId := relationAlbum.GetBelongAlbumByArticleId(articleId); albumId != 0 {
		relationAlbum.RemoveRowByArticleId(articleId)
		new(Album).UpdateAlbumArticleTotal(albumId, -1)
	}
	//删除该文章下的评论
	new(Comment).RemoveByArticle(articleId)
	//删除该文章的互动记录
	new(ArticleReaction).RemoveByArticle(articleId)
	new(ArticleGift).RemoveByArticle(articleId)
	//删除该文章关联的图集
	new(Gallery).DeleteByArticle(articleId)
	return rowAffect
}

/**
 * SettingRemove 根据 ID 删除一条配置项。
 */
func (ctrl AdminApiController) SettingRemove(c *gin.Context) {
	settingId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	rowAffect := new(Setting).RemoveRow(settingId)
	respOK(c, gin.H{"affectRows": rowAffect})
}

/**
 * TagAdd 新增标签。
 */
func (ctrl AdminApiController) TagAdd(c *gin.Context) {
	tagName, _ := c.GetPostForm("tagName")
	if strings.TrimSpace(tagName) == "" {
		respFail(c, errCodeParam, "tagName is empty")
		return
	}
	tagId, err := new(Tags).AddTag(tagName)
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, gin.H{"tagName": tagName, "tagId": tagId})
}

/**
 * TagRemove 根据标签 ID 删除标签(同时清理文章关联)。
 */
func (ctrl AdminApiController) TagRemove(c *gin.Context) {
	tagId, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	if tagId == 0 {
		respFail(c, errCodeParam, "id is required")
		return
	}
	affect := new(Tags).RemoveTagById(tagId)
	respOK(c, gin.H{"affectRows": affect})
}

/**
 * ArticleSave 管理员新建/更新文章。
 */
func (ctrl AdminApiController) ArticleSave(c *gin.Context) {
	articleId, err := saveArticleCore(c, ctrl.GetCacheUinfo(c), true, ArticleTypeArticle)
	if err != nil {
		respFail(c, errCodeParam, err.Error())
		return
	}
	respOK(c, gin.H{"articleId": articleId})
}

/**
 * NoticeSave 管理员新建/更新公告(仅公告类型)。
 */
func (ctrl AdminApiController) NoticeSave(c *gin.Context) {
	articleId, err := saveArticleCore(c, ctrl.GetCacheUinfo(c), true, ArticleTypeNotice)
	if err != nil {
		respFail(c, errCodeParam, err.Error())
		return
	}
	respOK(c, gin.H{"articleId": articleId})
}

/**
 * saveArticleCore 新建或更新文章的核心逻辑,供管理员与成员共用。
 * allowOthers=false 时只允许修改本人的文章。
 * articleType 为 article(普通文章)或 notice(公告),由调用方决定,不信任表单。
 * id 为 0 表示新建;albumId 为 -1 表示无专辑。
 */
func saveArticleCore(c *gin.Context, actor User, allowOthers bool, articleType string) (articleId int, err error) {
	articleType = NormalizeArticleType(articleType)
	articleId, _ = strconv.Atoi(c.DefaultPostForm("id", "0"))
	pubStatus, _ := strconv.ParseInt(c.PostForm("pubStatus"), 0, 8)
	independPage, _ := strconv.ParseInt(c.PostForm("independPage"), 0, 8)
	// 评论开关:普通文章缺省开启,公告缺省关闭,兼容旧表单
	allowCommentDefault := "1"
	if articleType == ArticleTypeNotice {
		allowCommentDefault = "0"
	}
	allowComment, _ := strconv.ParseInt(c.DefaultPostForm("allowComment", allowCommentDefault), 0, 8)
	if allowComment != 0 {
		allowComment = 1
	}

	articleModel := new(Article)
	articleModel.Content = c.PostForm("content")
	//内容格式:markdown(默认)或 html(富文本编辑器)
	contentType := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("contentType", "markdown")))
	if contentType != "html" {
		contentType = "markdown"
	}
	articleModel.ContentType = contentType
	articleModel.PubStatus = int8(pubStatus)
	articleModel.IndependPage = int8(independPage)
	// 可见范围:公告默认公开,普通文章默认「仅社团成员」,未知值同样按 member 处理
	visibilityDefault := VisibilityMember
	if articleType == ArticleTypeNotice {
		visibilityDefault = VisibilityPublic
	}
	visibility := NormalizeVisibility(c.DefaultPostForm("visibility", visibilityDefault))
	articleModel.AllowComment = int8(allowComment)
	articleModel.Visibility = visibility
	articleModel.ArticleType = articleType
	if articleType == ArticleTypeNotice {
		// 公告不参与独立页
		articleModel.IndependPage = 0
		pinned, _ := strconv.ParseInt(c.DefaultPostForm("pinned", "0"), 0, 8)
		if pinned != 0 {
			pinned = 1
		}
		articleModel.Pinned = int8(pinned)
	}
	articleModel.Title = c.DefaultPostForm("title", "no title")
	articleModel.Keywords = c.DefaultPostForm("keywords", "")
	articleModel.Brief = c.DefaultPostForm("describe", "")
	if articleModel.Brief == "" {
		//简介为空时,截取正文前 200 字作为简介;富文本先去掉 HTML 标签
		briefSrc := articleModel.Content
		if contentType == "html" {
			briefSrc = htmlTagRe.ReplaceAllString(briefSrc, "")
		}
		articleModel.Brief = lib.MakeBrief(briefSrc, 200)
	}
	articleModel.Headimage = c.DefaultPostForm("headimage", "")
	articleModel.Uri = c.DefaultPostForm("uri", "")

	albumId, _ := strconv.Atoi(c.PostForm("albumId"))
	if articleType == ArticleTypeNotice {
		// 公告不归属任何专辑
		albumId = -1
	}
	albumModel := new(Album)
	relationAlbum := new(RelationArticleAlbums)

	if articleId != 0 {
		//更新:先校验归属,再按新专辑调整归属与计数
		existing, gerr := new(Article).GetArticleInfo(articleId)
		if gerr != nil || existing.Id == 0 {
			return 0, fmt.Errorf("文章不存在")
		}
		if !allowOthers && existing.AuthorId != actor.Id {
			return 0, fmt.Errorf("无权修改他人的文章")
		}
		// 不允许在公告与普通文章之间互相转换,避免内容出现在错误的列表里
		if NormalizeArticleType(existing.ArticleType) != articleType {
			return 0, fmt.Errorf("文章类型不匹配")
		}
		originAlbumId := relationAlbum.GetBelongAlbumByArticleId(articleId)
		articleModel.Id = articleId
		articleModel.AuthorId = existing.AuthorId
		articleModel.UpdateArticleRow(*articleModel)
		if albumId != -1 {
			_ = relationAlbum.UpdateRowByArticleId(articleId, albumId)
			if albumId != originAlbumId {
				if originAlbumId != 0 {
					albumModel.UpdateAlbumArticleTotal(originAlbumId, -1)
				}
				albumModel.UpdateAlbumArticleTotal(albumId, 1)
			}
		} else if originAlbumId != 0 {
			//albumId == -1:移除专辑归属
			relationAlbum.RemoveRowByArticleId(articleId)
			albumModel.UpdateAlbumArticleTotal(originAlbumId, -1)
		}
	} else {
		//新建
		articleModel.AuthorId = actor.Id
		articleId = articleModel.CreateArticleRow(*articleModel)
		if albumId != -1 {
			_ = relationAlbum.UpdateRowByArticleId(articleId, albumId)
			albumModel.UpdateAlbumArticleTotal(albumId, 1)
		}
	}

	// 公告不参与标签、图集、专辑,只保存正文本身
	if articleType != ArticleTypeNotice {
		//处理标签关联:tags 为逗号分隔的标签 ID;提交空值表示清空标签
		if tagsStr, ok := c.GetPostForm("tags"); ok {
			tagIds := make([]int, 0)
			for _, s := range strings.Split(tagsStr, ",") {
				if id, _ := strconv.Atoi(s); id != 0 {
					tagIds = append(tagIds, id)
				}
			}
			new(RelationArticleTags).Relations(tagIds, articleId)
		}

		//同步文章关联的图集(创建/更新/删除),可见范围跟随文章
		saveGalleryForArticle(c, articleModel.AuthorId, articleId, articleModel.Title, visibility)
	}
	return articleId, nil
}

// UserDarkRoom 管理员将社员拉入或移出小黑屋(in=1 拉入 / in=0 移出)。
func (ctrl AdminApiController) UserDarkRoom(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	inVal := strings.TrimSpace(c.DefaultPostForm("in", ""))
	if id == 0 || (inVal != "0" && inVal != "1") {
		respFail(c, errCodeParam, "参数错误")
		return
	}
	if err := new(User).SetDarkRoomAdmin(id, inVal == "1"); err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, gin.H{"inDarkRoom": inVal == "1"})
}

/**
 * UserRole 管理员调整用户角色(member/admin)。
 */
func (ctrl AdminApiController) UserRole(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	role := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("role", "")))
	if id == 0 || (role != "admin" && role != "member") {
		respFail(c, errCodeParam, "参数错误")
		return
	}
	if err := new(User).UpdateRole(id, role); err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, nil)
}

/**
 * UserResetPassword 管理员将指定用户密码重置为统一的初始密码。
 * 同时作废该用户尚未使用的找回密码令牌。
 */
func (ctrl AdminApiController) UserResetPassword(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	if id == 0 {
		respFail(c, errCodeParam, "参数错误")
		return
	}
	user, err := new(User).GetUserById(id)
	if err != nil || user.Id == 0 {
		respFail(c, errCodeParam, "用户不存在")
		return
	}
	hashed := fmt.Sprintf("%x", md5.Sum([]byte(defaultResetPassword+webConf["salt"])))
	if err := new(User).UpdatePassword(id, hashed); err != nil {
		respFail(c, errCodeServer, "重置密码失败")
		return
	}
	if err := new(PasswordReset).DeletePasswordResetsByUser(id); err != nil {
		lib.Logf("clear password reset err", "%v", err)
	}
	respOK(c, nil)
}

const defaultResetPassword = "100acg.cc"

/**
 * UserRemove 管理员删除用户(不能删除自己)。
 */
func (ctrl AdminApiController) UserRemove(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	me := ctrl.GetCacheUinfo(c)
	if id == 0 || id == me.Id {
		respFail(c, errCodeParam, "不能删除自己")
		return
	}
	if err := new(User).DeleteUser(id); err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, nil)
}
