package controller

import (
    "strings"

    "github.com/gin-gonic/gin"
    lib "happyblog/library"
)

type UploadController struct {
    controller
}

var CUpload UploadController

// 单张图片上传上限 1MiB:前端会先压缩,这里兜底防止绕过前端直传大图
const maxUploadImageBytes = 1 << 20

/**
 * Token 下发七牛直传票据与上传地址,供浏览器直接把文件传到七牛
 * (不经过本站后端,从而不消耗 frp 流量)。
 */
func (ctrl UploadController) Token(c *gin.Context) {
    driver := strings.ToLower(strings.TrimSpace(webConf["storage.driver"]))
    if driver != "qiniu" {
        respFail(c, errCodeParam, "当前存储不是七牛云,请在后台「系统配置」中选择 qiniu")
        return
    }
    if !lib.QiNiuUploader.Configured() {
        respFail(c, errCodeParam, "七牛云参数未配置")
        return
    }
    // 音频(翻唱等)体积远大于图片,单独下发限定前缀与大小的直传票据
    if strings.ToLower(c.DefaultQuery("kind", "")) == "audio" {
        const audioPrefix = "works/audio/"
        const audioMaxBytes = 10 << 20
        respOK(c, gin.H{
            "driver":     "qiniu",
            "kind":       "audio",
            "token":      lib.QiNiuUploader.GetUpTokenFor(audioPrefix, audioMaxBytes),
            "uploadHost": lib.QiNiuUploader.UpHost(),
            "domain":     lib.QiNiuUploader.Domain(),
            "prefix":     audioPrefix,
            "maxBytes":   audioMaxBytes,
        })
        return
    }
    respOK(c, gin.H{
        "driver":     "qiniu",
        "token":      lib.QiNiuUploader.GetUpToken(),
        "uploadHost": lib.QiNiuUploader.UpHost(),
        "domain":     lib.QiNiuUploader.Domain(),
        "pathTo":     webConf["qiniuoss.pathto"],
    })
}
