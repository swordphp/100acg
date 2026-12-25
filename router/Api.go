package router

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"happyblog/controller"
	lib "happyblog/library"
	"happyblog/middleware"
)

// InstallRouter 注册安装向导接口,未安装时也可访问
func InstallRouter(router *gin.Engine) {
	router.GET("/api/install/status", controller.CInstall.Status)
	router.POST("/api/install", controller.CInstall.Install)
}

// ApiRouter 注册读者端公开接口、认证、成员与上传接口
func ApiRouter(router *gin.Engine) {
	// 与后台共用同一套会话 cookie(签名密钥一致)
	secret := lib.SessionSecret()
	store := cookie.NewStore([]byte(secret))
	sessionMW := sessions.Sessions("happyBlogSession", store)

	apiGroup := router.Group("/api", middleware.APIInstalledGuard())
	{
		// 文章接口需要读取会话以判断读者身份(成员/作者/管理员),从而实现可见范围过滤
		article := apiGroup.Group("/article/", sessionMW)
		{
			articleApi := new(controller.ArticleApi)
			article.GET("info/:id", articleApi.ArticleInfo)
			article.GET("list/:page", articleApi.ArticleList)
		}

		publicApi := new(controller.PublicApi)
		pub := apiGroup.Group("", sessionMW)
		{
			pub.GET("/siteinfo", publicApi.SiteInfo)
			pub.GET("/notices/:page", publicApi.Notices)
			// 作品专区仅登录成员可见
			pub.GET("/works/:page", middleware.MemberAuth(), publicApi.Works)
			pub.GET("/work/:id", middleware.MemberAuth(), publicApi.WorkInfo)
			pub.GET("/feed/:page", publicApi.Feed)
			pub.GET("/tags", publicApi.Tags)
			pub.GET("/tag/:id/articles", publicApi.TagArticles)
			pub.GET("/albums/:page", publicApi.Albums)
			pub.GET("/album/:id", publicApi.AlbumInfo)
			pub.GET("/galleries", publicApi.Galleries)
			pub.GET("/gallery/:id", publicApi.GalleryInfo)
			pub.GET("/activities", publicApi.Activities)
			pub.GET("/activity/:id", publicApi.ActivityInfo)
			pub.GET("/activity-cover/:name", publicApi.ActivityCover)
			pub.GET("/activity-work/:id", publicApi.ActivityWorkInfo)
			pub.GET("/members", publicApi.Members)

			//RSS 订阅(匿名,仅公开文章)
			pub.GET("/rss", controller.CRss.Rss)

			//文章评论(公开只读,但会校验文章对当前读者的可见性)
			pub.GET("/comments/article/:id", controller.CComment.ListByArticle)
		}

		//认证:登录 / 退出 / 当前用户 / 邀请码注册(公开,需已安装)
		auth := apiGroup.Group("/auth", sessionMW)
		{
			auth.POST("/login", controller.CAuth.Login)
			auth.POST("/logout", controller.CAuth.Logout)
			auth.GET("/me", controller.CAuth.Me)
			auth.POST("/register", controller.CAuth.Register)
			auth.POST("/join-request", controller.CAuth.SubmitJoinRequest)
			auth.GET("/join-verify", controller.CAuth.VerifyJoinRequest)
			auth.POST("/forgot-password", controller.CAuth.ForgotPassword)
			auth.POST("/reset-password", controller.CAuth.ResetPassword)

			//以下需登录
			authMember := auth.Group("", middleware.MemberAuth())
			{
				authMember.POST("/profile", controller.CAuth.UpdateProfile)
				authMember.POST("/password", controller.CAuth.UpdatePassword)
			}
		}

		//成员接口(需登录)
		member := apiGroup.Group("/member", sessionMW, middleware.MemberAuth())
		{
			member.GET("/articles", controller.CMember.MyArticles)
			member.GET("/works", controller.CMember.MyWorks)
			member.GET("/work/edit/:id", controller.CMember.MyWorkEdit)
			member.POST("/work/save", controller.CMember.SaveWork)
			member.POST("/work/remove", controller.CMember.RemoveWork)
			member.POST("/work/claim", controller.CMember.ClaimWork)
			member.GET("/works/guarantee", controller.CMember.GuaranteeWorks)
			member.POST("/work/guarantee-review", controller.CMember.GuaranteeReview)
			member.POST("/work/remind", controller.CMember.RemindWork)
			member.GET("/darkroom/status", controller.CMember.DarkRoomStatus)
			member.POST("/darkroom/enter", controller.CMember.DarkRoomEnter)
			member.GET("/darkroom/works/:page", controller.CMember.DarkRoomWorks)
			member.GET("/darkroom/work/:id", controller.CMember.DarkRoomWorkInfo)
			member.GET("/join-requests", controller.CMember.JoinRequests)
			member.POST("/join-approve", controller.CMember.ApproveJoinRequest)
			member.POST("/join-reject", controller.CMember.RejectJoinRequest)
			member.GET("/article/edit/:id", controller.CMember.MyArticleEdit)
			member.POST("/article/save", controller.CMember.SaveArticle)
			member.POST("/article/remove", controller.CMember.RemoveArticle)
			member.GET("/tags", controller.CMember.Tags)
			member.GET("/avatar-presets", controller.CMember.AvatarPresets)
			member.GET("/galleries", controller.CMember.MyGalleries)
			member.GET("/gallery/:id", controller.CMember.MyGalleryEdit)
			member.POST("/gallery/save", controller.CMember.SaveGallery)
			member.POST("/gallery/remove", controller.CMember.RemoveGallery)
			member.GET("/invites", controller.CMember.Invites)
			member.POST("/invite/generate", controller.CMember.GenerateInvite)
			member.POST("/comment/add", controller.CMember.AddComment)
			member.POST("/comment/remove", controller.CMember.RemoveComment)

			//文章互动:点赞 / 点踩 / 送礼物
			member.POST("/article/react", controller.CMember.ArticleReact)
			member.POST("/article/gift", controller.CMember.ArticleGift)

			//成员上传兜底(七牛直传失败时使用)
			member.POST("/upload", controller.CMember.UploadImage)

			//活动参与:报名 / 作品 / 投票
			member.GET("/activity/:id", controller.CMember.ActivityState)
			member.POST("/activity/signup", controller.CMember.ActivitySignup)
			member.POST("/activity/cancel-signup", controller.CMember.ActivityCancelSignup)
			member.POST("/activity/work/save", controller.CMember.ActivityWorkSave)
			member.POST("/activity/work/remove", controller.CMember.ActivityWorkRemove)
			member.POST("/activity/vote", controller.CMember.ActivityVote)
		}

		//七牛直传票据(需登录)
		upload := apiGroup.Group("/upload", sessionMW, middleware.MemberAuth())
		{
			upload.GET("/token", controller.CUpload.Token)
		}
	}
}
