package controller

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

type CommentController struct {
	controller
}

var CComment CommentController

// 评论作者的公开展示信息(不包含邮箱等隐私字段)
type commentUserView struct {
	NickName     string `json:"nickName"`
	HeadImageUri string `json:"headImageUri"`
}

type commentView struct {
	Id         int             `json:"id"`
	UserId     int             `json:"userId"`
	Content    string          `json:"content"`
	CreateTime time.Time       `json:"createTime"`
	UserInfo   commentUserView `json:"userInfo"`
}

// ListByArticle 获取某篇文章的评论(公开,无需登录)
func (ctrl CommentController) ListByArticle(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if id == 0 {
		respOK(c, []commentView{})
		return
	}
	rows, err := new(Comment).GetByArticle(id)
	if err != nil {
		respFail(c, errCodeServer, err.Error())
		return
	}
	// 文章不可见(草稿/私密且无权访问)时,不返回评论,避免泄露文章存在
	art, _ := new(Article).GetPublishedArticleInfo(currentArticleViewer(c), id)
	if art.Id == 0 {
		respOK(c, []commentView{})
		return
	}
	out := make([]commentView, 0, len(rows))
	for _, r := range rows {
		out = append(out, commentView{
			Id:         r.Id,
			UserId:     r.UserId,
			Content:    r.Content,
			CreateTime: r.CreateTime,
			UserInfo:   commentUserView{NickName: r.UserInfo.NickName, HeadImageUri: r.UserInfo.HeadImageUri},
		})
	}
	respOK(c, out)
}
