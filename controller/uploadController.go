package controller

import (
    "strings"
    "time"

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
 * Token 下发云端直传信息,供浏览器把文件直接传到对象存储
 * (不经过本站后端,从而不消耗 frp 流量)。
 *
 *   - qiniu: 返回上传票据 + 上传地址,前端用 FormData 直传;
 *   - r2:    服务端生成对象 key 与 S3 预签名 PUT 地址,前端直接 PUT;
 *   - local: 不支持直传,前端会回退到后端转发上传。
 */
func (ctrl UploadController) Token(c *gin.Context) {
    driver := strings.ToLower(strings.TrimSpace(webConf["storage.driver"]))
    name := c.Query("name")

    switch driver {
    case "r2":
        if !lib.R2Uploader.Configured() {
            respFail(c, errCodeParam, "R2 参数未配置")
            return
        }
        key := lib.ObjectKey(name)
        contentType := lib.ContentTypeByKey(key)
        uploadURL, fields, err := lib.R2Uploader.PresignPost(key, 15*time.Minute, contentType, maxUploadImageBytes)
        if err != nil {
            respFail(c, errCodeServer, "生成 R2 上传地址失败: "+err.Error())
            return
        }
        respOK(c, gin.H{
            "driver":    "r2",
            "key":       key,
            "uploadUrl": uploadURL,
            "fields":    fields,
            "url":       lib.R2Uploader.PublicURL(key),
        })
    case "qiniu":
        if !lib.QiNiuUploader.Configured() {
            respFail(c, errCodeParam, "七牛云参数未配置")
            return
        }
        respOK(c, gin.H{
            "driver":     "qiniu",
            "token":      lib.QiNiuUploader.GetUpToken(),
            "uploadHost": lib.QiNiuUploader.UpHost(),
            "domain":     lib.QiNiuUploader.Domain(),
            "pathTo":     webConf["qiniuoss.pathto"],
        })
    default:
        respFail(c, errCodeParam, "当前存储不支持浏览器直传")
    }
}
