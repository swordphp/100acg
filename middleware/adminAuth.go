package middleware

import (
    "github.com/gin-contrib/sessions"
    "github.com/gin-gonic/gin"
    "github.com/patrickmn/go-cache"
    "happyblog/models"
    "net/http"
    "strconv"
    "time"
)

var UserInfoCache *cache.Cache

/**
 * InitCache 初始化保存登录用户信息的全局缓存.
 * 由 main / 安装流程在配置就绪后显式调用(替代原来读取配置的包级 init).
 */
func InitCache(aliveSeconds int64) {
    if aliveSeconds <= 0 {
        aliveSeconds = 7200
    }
    UserInfoCache = cache.New(time.Duration(aliveSeconds)*time.Second, 600*time.Second)
}

/**
 * currentUser 从会话 + 缓存中取出当前登录用户.
 * 返回 (用户, 是否已登录). 未登录或会话失效时第二项为 false.
 */
func currentUser(c *gin.Context) (models.User, bool) {
    if UserInfoCache == nil {
        return models.User{}, false
    }
    session := sessions.Default(c)
    if session.Get("UserId") == nil {
        return models.User{}, false
    }
    userId, ok := session.Get("UserId").(int)
    if !ok {
        return models.User{}, false
    }
    v, found := UserInfoCache.Get("userInfo" + strconv.Itoa(userId))
    if !found {
        return models.User{}, false
    }
    u, ok := v.(models.User)
    if !ok {
        return models.User{}, false
    }
    //刷新缓存存在时间
    UserInfoCache.Set("userInfo"+strconv.Itoa(u.Id), u, 0)
    return u, true
}

/**
 * AdminAuth 管理接口鉴权:需要已登录且角色为 admin.
 * 仅挂在 /admin/api 需要登录的分组上(登录接口不经过它).
 */
func AdminAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        u, ok := currentUser(c)
        if !ok {
            session := sessions.Default(c)
            if session.Get("UserId") != nil {
                session.Delete("UserId")
                _ = session.Save()
            }
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errNo": 401, "errMsg": "not logged in"})
            return
        }
        if u.Role != "admin" {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"errNo": 403, "errMsg": "permission denied"})
            return
        }
        c.Next()
    }
}

/**
 * MemberAuth 成员接口鉴权:任意已登录用户即可(管理员也算成员).
 */
func MemberAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        if _, ok := currentUser(c); !ok {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errNo": 401, "errMsg": "not logged in"})
            return
        }
        c.Next()
    }
}
