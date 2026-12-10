package controller

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	lib "happyblog/library"
	. "happyblog/models"
)

// 单个图集最多保存的图片数量,避免误传超大列表
const maxGalleryImages = 60

// parseGalleryImages 解析图集图片地址:
// 前端传 JSON 数组字符串;也兼容换行/逗号分隔的旧格式。
func parseGalleryImages(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var arr []string
	if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &arr); err != nil {
			return nil
		}
	} else {
		arr = strings.FieldsFunc(raw, func(r rune) bool {
			return r == '\n' || r == '\r' || r == ','
		})
	}
	out := make([]string, 0, len(arr))
	seen := make(map[string]bool, len(arr))
	for _, u := range arr {
		u = strings.TrimSpace(u)
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		out = append(out, u)
		if len(out) >= maxGalleryImages {
			break
		}
	}
	return out
}

// parseGalleryTagIds 解析相册标签 ID:兼容 JSON 数组、逗号分隔与空格分隔。
func parseGalleryTagIds(raw string) []int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var ids []int
	if strings.HasPrefix(raw, "[") {
		_ = json.Unmarshal([]byte(raw), &ids)
	} else {
		for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\n' || r == '\r'
		}) {
			if id, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
				ids = append(ids, id)
			}
		}
	}
	out := make([]int, 0, len(ids))
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
		if len(out) >= 20 {
			break
		}
	}
	return out
}

// syncGalleryTagsForArticle 让文章关联的相册直接使用文章标签,避免相册再单独维护一套标签。
func syncGalleryTagsForArticle(articleId int) {
	gallery, _ := new(Gallery).GetGalleryByArticleId(articleId)
	if gallery.Id == 0 {
		return
	}
	tagIds := make([]int, 0)
	for _, rel := range new(RelationArticleTags).GetArticleTags([]int{articleId}) {
		tagIds = append(tagIds, rel.TagId)
	}
	if err := new(Gallery).ReplaceTags(gallery.Id, tagIds); err != nil {
		lib.Logf("sync article gallery tags err", "%v", err)
	}
}

// saveGalleryForArticle 在文章保存后同步其关联图集:
//   - 表单未提交图集字段时,只同步可见范围;
//   - 标题与图片都为空时删除关联图集;
//   - 否则新建或更新图集,可见范围跟随文章。
func saveGalleryForArticle(c *gin.Context, articleAuthorId int, articleId int, articleTitle string, visibility string) {
	galleryModel := new(Gallery)
	rawTitle, hasTitle := c.GetPostForm("galleryTitle")
	rawImages, hasImages := c.GetPostForm("galleryImages")
	if !hasTitle && !hasImages {
		galleryModel.SyncArticleVisibility(articleId, visibility)
		syncGalleryTagsForArticle(articleId)
		return
	}

	existing, _ := galleryModel.GetGalleryByArticleId(articleId)
	urls := parseGalleryImages(rawImages)
	if !hasImages && existing.Id != 0 {
		// 只改了标题等字段时保留原有图片
		for _, img := range existing.Images {
			urls = append(urls, img.Url)
		}
	}
	title := strings.TrimSpace(rawTitle)
	if title == "" && len(urls) == 0 {
		if existing.Id != 0 {
			galleryModel.RemoveGallery(existing.Id)
		}
		return
	}
	if len(urls) == 0 && existing.Id == 0 {
		return
	}
	if title == "" {
		title = strings.TrimSpace(articleTitle)
		if title == "" {
			title = "图集"
		}
	}
	description := existing.Description
	if v, ok := c.GetPostForm("galleryDescription"); ok {
		description = v
	}
	authorId := existing.AuthorId
	if authorId == 0 {
		authorId = articleAuthorId
	}
	row := Gallery{
		Id:          existing.Id,
		Title:       title,
		Description: description,
		ArticleId:   articleId,
		AuthorId:    authorId,
		Visibility:  visibility,
	}
	galleryId, err := galleryModel.SaveGallery(row, urls)
	if err != nil {
		lib.Logf("save article gallery err", "%v", err)
		return
	}
	if galleryId > 0 {
		syncGalleryTagsForArticle(articleId)
	}
}

// GalleryList 后台图集列表。
func (ctrl AdminApiController) GalleryList(c *gin.Context) {
	rows, err := new(Gallery).GetAllGalleries()
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	respOK(c, rows)
}

// GalleryInfo 后台单个图集详情。
func (ctrl AdminApiController) GalleryInfo(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	row, _ := new(Gallery).GetGalleryInfo(id)
	if row.Id == 0 {
		respFail(c, errCodeNotFound, "图集不存在")
		return
	}
	respOK(c, row)
}

// GallerySave 后台新建或更新独立图集(id 为 0 表示新建)。
// 关联文章的图集由文章编辑页维护,这里也允许指定 articleId,可见范围始终跟随文章。
func (ctrl AdminApiController) GallerySave(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		respFail(c, errCodeParam, "请填写图集标题")
		return
	}
	articleId, _ := strconv.Atoi(c.DefaultPostForm("articleId", "0"))
	visibility := NormalizeVisibility(c.DefaultPostForm("visibility", VisibilityMember))
	authorId := ctrl.GetCacheUinfo(c).Id
	if articleId > 0 {
		article, _ := new(Article).GetArticleInfo(articleId)
		if article.Id == 0 {
			respFail(c, errCodeParam, "关联文章不存在")
			return
		}
		visibility = article.Visibility
		if article.AuthorId != 0 {
			authorId = article.AuthorId
		}
	}
	row := Gallery{
		Id:          id,
		Title:       title,
		Description: c.PostForm("description"),
		ArticleId:   articleId,
		AuthorId:    authorId,
		Visibility:  visibility,
	}
	galleryId, err := new(Gallery).SaveGallery(row, parseGalleryImages(c.PostForm("images")))
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	if raw, ok := c.GetPostForm("tagIds"); ok && articleId == 0 {
		if err := new(Gallery).ReplaceTags(galleryId, parseGalleryTagIds(raw)); err != nil {
			respFail(c, errCodeServer, "保存相册标签失败")
			return
		}
	}
	if articleId > 0 {
		syncGalleryTagsForArticle(articleId)
	}
	respOK(c, gin.H{"galleryId": galleryId})
}

// GalleryRemove 后台删除图集。
func (ctrl AdminApiController) GalleryRemove(c *gin.Context) {
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	if id == 0 {
		respFail(c, errCodeParam, "参数错误")
		return
	}
	new(Gallery).RemoveGallery(id)
	respOK(c, gin.H{"ok": true})
}

// Galleries 返回当前读者可见的图集列表(limit 可选,默认全部)。
func (PublicApi) Galleries(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "0"))
	if limit < 0 {
		limit = 0
	}
	if limit > maxGalleryImages {
		limit = maxGalleryImages
	}
	rows, err := new(Gallery).GetGalleriesForViewer(currentArticleViewer(c), limit)
	if err != nil {
		respFail(c, errCodeServer, "get galleries error")
		return
	}
	respOK(c, rows)
}

// GalleryInfo 返回当前读者可见的单个图集。
func (PublicApi) GalleryInfo(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	row, err := new(Gallery).GetGalleryForViewer(currentArticleViewer(c), id)
	if err != nil || row.Id == 0 {
		respFail(c, errCodeNotFound, "gallery not found")
		return
	}
	respOK(c, row)
}
