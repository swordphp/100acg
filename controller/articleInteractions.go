package controller

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	. "happyblog/models"
)

// 文章互动(点赞 / 点踩 / 礼物)的展示与写接口。

const interactionListLimit = 20

// ArticleReactionUserView 互动名单里的用户公开字段。
type ArticleReactionUserView struct {
	Id           int    `json:"id"`
	NickName     string `json:"nickName"`
	HeadImageUri string `json:"headImageUri"`
}

// ArticleGiftTypeView 某位送礼人的品类汇总。
type ArticleGiftTypeView struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// ArticleGifterView 送礼人及其礼物汇总。
type ArticleGifterView struct {
	ArticleReactionUserView
	GiftCount int64                 `json:"giftCount"`
	Gifts     []ArticleGiftTypeView `json:"gifts"`
}

// ArticleReactionsView 文章互动汇总:计数、当前用户选择与最近名单。
// 点踩只返回数量,永不返回点踩的人。
type ArticleReactionsView struct {
	LikeCount    int64                     `json:"likeCount"`
	DislikeCount int64                     `json:"dislikeCount"`
	GiftCount    int64                     `json:"giftCount"`
	GifterTotal  int64                     `json:"gifterTotal"`
	MyReaction   string                    `json:"myReaction"`
	Likers       []ArticleReactionUserView `json:"likers"`
	Gifters      []ArticleGifterView       `json:"gifters"`
}

// buildArticleReactions 组装文章互动数据,viewerId 为 0 时 myReaction 为空。
func buildArticleReactions(articleId, viewerId int) ArticleReactionsView {
	view := ArticleReactionsView{
		LikeCount:    new(ArticleReaction).CountByKind(articleId, ReactionLike),
		DislikeCount: new(ArticleReaction).CountByKind(articleId, ReactionDislike),
		GiftCount:    new(ArticleGift).CountByArticle(articleId),
		GifterTotal:  new(ArticleGift).CountGifters(articleId),
		Likers:       make([]ArticleReactionUserView, 0),
		Gifters:      make([]ArticleGifterView, 0),
	}
	if viewerId > 0 {
		view.MyReaction, _ = new(ArticleReaction).GetReactionKind(articleId, viewerId)
	}

	likers, _ := new(ArticleReaction).RecentLikers(articleId, interactionListLimit)
	for _, row := range likers {
		view.Likers = append(view.Likers, ArticleReactionUserView{
			Id:           row.Id,
			NickName:     row.NickName,
			HeadImageUri: row.HeadImageUri,
		})
	}

	gifters, _ := new(ArticleGift).RecentGifters(articleId, interactionListLimit)
	userIds := make([]int, 0, len(gifters))
	for _, row := range gifters {
		userIds = append(userIds, row.UserId)
	}
	typeRows, _ := new(ArticleGift).GiftTypeCountsByUsers(articleId, userIds)
	countByUser := make(map[int]map[string]int64, len(gifters))
	for _, row := range typeRows {
		if countByUser[row.UserId] == nil {
			countByUser[row.UserId] = make(map[string]int64)
		}
		countByUser[row.UserId][row.GiftType] = row.Count
	}
	for _, row := range gifters {
		gifts := make([]ArticleGiftTypeView, 0, len(ArticleGiftTypes))
		counts := countByUser[row.UserId]
		for _, giftType := range ArticleGiftTypes {
			if counts[giftType] > 0 {
				gifts = append(gifts, ArticleGiftTypeView{Type: giftType, Count: counts[giftType]})
			}
		}
		view.Gifters = append(view.Gifters, ArticleGifterView{
			ArticleReactionUserView: ArticleReactionUserView{
				Id:           row.UserId,
				NickName:     row.NickName,
				HeadImageUri: row.HeadImageUri,
			},
			GiftCount: row.GiftCount,
			Gifts:     gifts,
		})
	}
	return view
}

// ArticleReact 点赞 / 点踩 / 取消,返回更新后的完整互动数据。
func (ctrl MemberController) ArticleReact(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	if u.Id == 0 {
		respFail(c, errCodeAuth, "请先登录")
		return
	}
	articleId, _ := strconv.Atoi(c.DefaultPostForm("articleId", "0"))
	kind := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("kind", "")))
	if articleId <= 0 {
		respFail(c, errCodeParam, "文章不存在")
		return
	}
	if kind != "" && kind != ReactionLike && kind != ReactionDislike {
		respFail(c, errCodeParam, "无效的操作")
		return
	}
	article, err := new(Article).GetPublishedArticleInfo(currentArticleViewer(c), articleId)
	if err != nil || article.Id == 0 {
		respFail(c, errCodeNotFound, "文章不存在")
		return
	}
	if err := new(ArticleReaction).SetReaction(articleId, u.Id, kind); err != nil {
		respFail(c, errCodeServer, "操作失败,请重试")
		return
	}
	respOK(c, buildArticleReactions(articleId, u.Id))
}

// ArticleGift 赠送一份礼物,返回更新后的完整互动数据。
func (ctrl MemberController) ArticleGift(c *gin.Context) {
	u := ctrl.GetCacheUinfo(c)
	if u.Id == 0 {
		respFail(c, errCodeAuth, "请先登录")
		return
	}
	articleId, _ := strconv.Atoi(c.DefaultPostForm("articleId", "0"))
	giftType := strings.ToLower(strings.TrimSpace(c.DefaultPostForm("giftType", "")))
	if articleId <= 0 {
		respFail(c, errCodeParam, "文章不存在")
		return
	}
	if !ValidArticleGiftType(giftType) {
		respFail(c, errCodeParam, "无效的礼物")
		return
	}
	article, err := new(Article).GetPublishedArticleInfo(currentArticleViewer(c), articleId)
	if err != nil || article.Id == 0 {
		respFail(c, errCodeNotFound, "文章不存在")
		return
	}
	if err := new(ArticleGift).AddGift(articleId, u.Id, giftType); err != nil {
		respFail(c, errCodeServer, "送礼失败,请重试")
		return
	}
	respOK(c, buildArticleReactions(articleId, u.Id))
}
