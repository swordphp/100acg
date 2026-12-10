package controller

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

// MyGalleries 当前成员自己的相册列表(含关联文章的相册,便于查看)。
func (ctrl MemberController) MyGalleries(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	rows, err := new(Gallery).GetGalleriesByAuthor(u.Id)
	if err != nil {
		respFail(c, errCodeServer, "加载相册失败")
		return
	}
	respOK(c, rows)
}

// MyGalleryEdit 当前成员单个相册的编辑数据(仅本人或管理员)。
func (ctrl MemberController) MyGalleryEdit(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.Param("id"))
	row, _ := new(Gallery).GetGalleryInfo(id)
	if row.Id == 0 || (row.AuthorId != u.Id && u.Role != "admin") {
		respFail(c, errCodeNotFound, "相册不存在或无权访问")
		return
	}
	respOK(c, row)
}

// SaveGallery 成员新建/更新自己的独立相册(关联文章的相册请到文章编辑页修改)。
func (ctrl MemberController) SaveGallery(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		respFail(c, errCodeParam, "请填写相册标题")
		return
	}
	if len([]rune(title)) > 120 {
		respFail(c, errCodeParam, "相册标题过长(最多 120 字)")
		return
	}
	description := strings.TrimSpace(c.PostForm("description"))
	if len([]rune(description)) > 500 {
		respFail(c, errCodeParam, "相册简介过长(最多 500 字)")
		return
	}
	urls := parseGalleryImages(c.PostForm("images"))
	if len(urls) == 0 {
		respFail(c, errCodeParam, "请至少添加一张图片")
		return
	}

	if id > 0 {
		existing, _ := new(Gallery).GetGalleryInfo(id)
		if existing.Id == 0 || (existing.AuthorId != u.Id && u.Role != "admin") {
			respFail(c, errCodeNotFound, "相册不存在或无权修改")
			return
		}
		if existing.ArticleId != 0 {
			respFail(c, errCodeParam, "该相册关联在文章下,请到文章编辑页修改")
			return
		}
	}

	row := Gallery{
		Id:          id,
		Title:       title,
		Description: description,
		ArticleId:   0,
		AuthorId:    u.Id,
		Visibility:  NormalizeVisibility(c.DefaultPostForm("visibility", VisibilityMember)),
	}
	galleryId, err := new(Gallery).SaveGallery(row, urls)
	if err != nil {
		respFail(c, errCodeServer, "保存相册失败,请稍后再试")
		return
	}
	if raw, ok := c.GetPostForm("tagIds"); ok {
		if err := new(Gallery).ReplaceTags(galleryId, parseGalleryTagIds(raw)); err != nil {
			respFail(c, errCodeServer, "保存相册标签失败")
			return
		}
	}
	respOK(c, gin.H{"galleryId": galleryId})
}

// RemoveGallery 成员删除自己的独立相册(关联文章的相册请到文章编辑页处理)。
func (ctrl MemberController) RemoveGallery(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
	row, _ := new(Gallery).GetGalleryInfo(id)
	if row.Id == 0 || (row.AuthorId != u.Id && u.Role != "admin") {
		respFail(c, errCodeNotFound, "相册不存在或无权删除")
		return
	}
	if row.ArticleId != 0 {
		respFail(c, errCodeParam, "该相册关联在文章下,请到文章编辑页处理")
		return
	}
	new(Gallery).RemoveGallery(id)
	respOK(c, gin.H{"ok": true})
}
