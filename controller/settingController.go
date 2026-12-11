package controller

import (
    "strings"

    "github.com/gin-gonic/gin"
    lib "happyblog/library"
    . "happyblog/models"
)

type SettingController struct {
    controller
}

var CSetting SettingController

/**
 * Settings 返回按分组组织的配置项。
 */
func (ctrl SettingController) Settings(c *gin.Context) {
    configs, _ := new(Setting).GetConfigs()
    respOK(c, configs)
}

/**
 * SiteConfigGet 返回站点基础信息(名称/简介/地址/GitHub 链接),供后台「设置」展示。
 */
func (ctrl SettingController) SiteConfigGet(c *gin.Context) {
    respOK(c, gin.H{
        "sitename":   webConf["sitename"],
        "sitedesc":   webConf["sitedesc"],
        "siteurl":    webConf["siteurl"],
        "github":     webConf["github"],
        "githubshow": webConf["githubshow"],
    })
}

/**
 * SiteConfigSave 修改站点基础信息:写回配置文件并刷新内存,无需重启即生效。
 */
func (ctrl SettingController) SiteConfigSave(c *gin.Context) {
    sitename := strings.TrimSpace(c.PostForm("sitename"))
    if sitename == "" {
        respFail(c, errCodeParam, "网站名称不能为空")
        return
    }
    githubShow := "0"
    if c.PostForm("githubshow") == "1" {
        githubShow = "1"
    }
    if err := lib.UpdateSiteConfig(sitename, c.PostForm("siteurl"), c.PostForm("sitedesc"),
        strings.TrimSpace(c.PostForm("github")), githubShow); err != nil {
        respFail(c, errCodeServer, "保存失败: "+err.Error())
        return
    }
    //重新加载配置并刷新各控制器共享的 webConf
    if conf, err := lib.LoadConfig(); err == nil {
        Setup(conf)
    }
    respOK(c, nil)
}

/**
 * SysConfigGet 返回系统配置(存储 / 七牛 / 邮件 / 关于),密码类字段不外泄,只返回是否已设置。
 */
func (ctrl SettingController) SysConfigGet(c *gin.Context) {
    respOK(c, gin.H{
        "storageDriver":  webConf["storage.driver"],
        "fileviewurlpre": webConf["fileviewurlpre"],
        "qiniu": gin.H{
            "bucket":       webConf["qiniuoss.bucket"],
            "ak":           webConf["qiniuoss.ak"],
            "skSet":        webConf["qiniuoss.sk"] != "",
            "zone":         webConf["qiniuoss.zone"],
            "https":        webConf["qiniuoss.https"],
            "usecdndomain": webConf["qiniuoss.usecdndomain"],
            "pathto":       webConf["qiniuoss.pathto"],
        },
        "r2": gin.H{
            "accountid":    webConf["r2.accountid"],
            "endpoint":     webConf["r2.endpoint"],
            "bucket":       webConf["r2.bucket"],
            "accesskeyid":  webConf["r2.accesskeyid"],
            "secretSet":    webConf["r2.secretaccesskey"] != "",
            "publicurlpre": webConf["r2.publicurlpre"],
            "pathto":       webConf["r2.pathto"],
        },
        "smtp": gin.H{
            "host":     webConf["smtp.host"],
            "port":     webConf["smtp.port"],
            "user":     webConf["smtp.user"],
            "from":     webConf["smtp.from"],
            "fromname": webConf["smtp.fromname"],
            "secure":   webConf["smtp.secure"],
            "passSet":  webConf["smtp.password"] != "",
        },
        "about": webConf["about"],
    })
}

/**
 * SysConfigSave 保存系统配置(存储 / 七牛 / 邮件 / 关于)到配置文件并热加载。
 * 七牛 sk 与 smtp 密码为空时不覆盖原值。
 */
func (ctrl SettingController) SysConfigSave(c *gin.Context) {
    updates := map[string]string{}

    for _, k := range []string{"storageDriver", "fileviewurlpre", "about"} {
        if v, ok := c.GetPostForm(k); ok {
            key := k
            if k == "storageDriver" {
                key = "storage.driver"
            }
            updates[key] = strings.TrimSpace(v)
        }
    }
    for _, k := range []string{"bucket", "ak", "zone", "https", "usecdndomain", "pathto"} {
        if v, ok := c.GetPostForm("qiniu." + k); ok {
            updates["qiniuoss."+k] = strings.TrimSpace(v)
        }
    }
    if v, ok := c.GetPostForm("qiniu.sk"); ok && strings.TrimSpace(v) != "" {
        updates["qiniuoss.sk"] = strings.TrimSpace(v)
    }
    for _, k := range []string{"accountid", "endpoint", "bucket", "accesskeyid", "publicurlpre", "pathto"} {
        if v, ok := c.GetPostForm("r2." + k); ok {
            updates["r2."+k] = strings.TrimSpace(v)
        }
    }
    if v, ok := c.GetPostForm("r2.secretaccesskey"); ok && strings.TrimSpace(v) != "" {
        updates["r2.secretaccesskey"] = strings.TrimSpace(v)
    }
    for _, k := range []string{"host", "port", "user", "from", "fromname", "secure"} {
        if v, ok := c.GetPostForm("smtp." + k); ok {
            updates["smtp."+k] = strings.TrimSpace(v)
        }
    }
    if v, ok := c.GetPostForm("smtp.password"); ok && v != "" {
        updates["smtp.password"] = v
    }

    if err := lib.UpdateSystemConfig(updates); err != nil {
        respFail(c, errCodeServer, "保存失败: "+err.Error())
        return
    }
    if conf, err := lib.LoadConfig(); err == nil {
        lib.ConfigureStorage(conf)
        Setup(conf)
    }
    respOK(c, nil)
}
