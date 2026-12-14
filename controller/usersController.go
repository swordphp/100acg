package controller

import (
    "crypto/md5"
    "fmt"
    "strings"
    "unicode/utf8"

    "github.com/gin-gonic/gin"
    . "happyblog/models"
)

type UserController struct {
    controller
}

var CUsers UserController

/**
 * Users 返回用户列表。
 */
func (ctrl UserController) Users(c *gin.Context) {
    users, err := new(User).GetUserList()
    if err != nil {
        respFail(c, errCodeServer, err.Error())
        return
    }
    respOK(c, users)
}

/**
 * UserCreate 管理员创建账号:邮箱、密码、昵称、角色。
 * 头像留空,前端按昵称首字显示默认头像.
 */
func (ctrl UserController) UserCreate(c *gin.Context) {
    var form struct {
        Email    string `form:"email" json:"email"`
        Password string `form:"password" json:"password"`
        Nickname string `form:"nickname" json:"nickname"`
        Role     string `form:"role" json:"role"`
    }
    _ = c.ShouldBind(&form)

    email := strings.TrimSpace(form.Email)
    if !validEmail(email) {
        respFail(c, errCodeParam, "邮箱格式不正确")
        return
    }
    if len(form.Password) < 6 {
        respFail(c, errCodeParam, "密码至少 6 位")
        return
    }
    role := strings.ToLower(strings.TrimSpace(form.Role))
    if role == "" {
        role = "member"
    }
    if role != "admin" && role != "member" {
        respFail(c, errCodeParam, "角色只能是 admin 或 member")
        return
    }
    if existing, _ := new(User).GetUserInfo(email); existing.Id != 0 {
        respFail(c, errCodeParam, "该邮箱已注册")
        return
    }
    nickname := strings.TrimSpace(form.Nickname)
    if nickname == "" {
        nickname = strings.Split(email, "@")[0]
    }
    if utf8.RuneCountInString(nickname) > 32 {
        respFail(c, errCodeParam, "昵称最多 32 个字")
        return
    }
    hashed := fmt.Sprintf("%x", md5.Sum([]byte(form.Password+webConf["salt"])))
    id, err := new(User).CreateUser(User{
        AccountEmail:    email,
        AccountPassword: hashed,
        NickName:        nickname,
        Role:            role,
        EmailVerify:     1,
    })
    if err != nil {
        respFail(c, errCodeServer, "创建用户失败: "+err.Error())
        return
    }
    user, err := new(User).GetUserById(id)
    if err != nil {
        respFail(c, errCodeServer, err.Error())
        return
    }
    respOK(c, user)
}
