package library

import (
    "bytes"
    "context"
    "errors"
    "strings"
    "time"

    "github.com/qiniu/api.v7/v7/auth/qbox"
    "github.com/qiniu/api.v7/v7/storage"
)

type QiNiuUpload struct {
    bucket       string
    ak           string
    sk           string
    upToken      string
    tokenMakeTime time.Time
    zone         *storage.Region
    https        bool
    useCdnDomain bool
    pathTo       string
    domain       string
}

var QiNiuUploader = new(QiNiuUpload)

// Configured 判断七牛云参数是否已配置完整
func (uploadObj *QiNiuUpload) Configured() bool {
    return uploadObj.ak != "" && uploadObj.sk != "" && uploadObj.bucket != ""
}

/**
 * getToken 获取上传票据(2 小时有效,缓存复用)
 */
func (uploadObj *QiNiuUpload) getToken() (upToken string) {
    if uploadObj.upToken != "" && time.Since(uploadObj.tokenMakeTime) < 2*time.Hour {
        return uploadObj.upToken
    }
    putPolicy := storage.PutPolicy{Scope: uploadObj.bucket}
    putPolicy.Expires = 7200 // 上传票据两小时有效
    putPolicy.FsizeLimit = 1 << 20 // 单张图片上限 1MiB,前后端口径一致
    mac := qbox.NewMac(uploadObj.ak, uploadObj.sk)
    uploadObj.upToken = putPolicy.UploadToken(mac)
    uploadObj.tokenMakeTime = time.Now()
    return uploadObj.upToken
}

// GetUpToken 对外暴露上传票据(供浏览器直传使用)
func (uploadObj *QiNiuUpload) GetUpToken() string {
    return uploadObj.getToken()
}

// UpHost 返回七牛上传地址(按机房)
func (uploadObj *QiNiuUpload) UpHost() string {
    switch uploadObj.zone {
    case &storage.ZoneHuadong:
        return "upload-z0.qiniup.com"
    case &storage.ZoneHuabei:
        return "upload-z1.qiniup.com"
    case &storage.ZoneHuanan:
        return "upload-z2.qiniup.com"
    case &storage.ZoneBeimei:
        return "upload-na0.qiniup.com"
    case &storage.ZoneXinjiapo:
        return "upload-as0.qiniup.com"
    default:
        return "upload.qiniup.com"
    }
}

// Domain 返回图片访问域名前缀(以 / 结尾)
func (uploadObj *QiNiuUpload) Domain() string {
    d := uploadObj.domain
    if d != "" && !strings.HasSuffix(d, "/") {
        d += "/"
    }
    return d
}

/**
 * 用于解析配置文件里面的地域
 */
func getZone(zone string) (region *storage.Region, err error) {
    switch zone {
    case "ZoneHuanan":
        region = &storage.ZoneHuanan
    case "ZoneHuadong":
        region = &storage.ZoneHuadong
    case "ZoneHuabei":
        region = &storage.ZoneHuabei
    case "ZoneBeimei":
        region = &storage.ZoneBeimei
    case "ZoneXinjiapo":
        region = &storage.ZoneXinjiapo
    default:
        region = &storage.ZoneHuadong
        err = errors.New("zone string error")
    }
    return
}

/**
 * 将文件上传到七牛云存储(后端转发方式)
 */
func (uploadObj *QiNiuUpload) UpLoadFile(filename string, data []byte, dataLen int64) (distName string, err error) {    cfg := storage.Config{}
    cfg.Zone = uploadObj.zone
    cfg.UseHTTPS = uploadObj.https
    cfg.UseCdnDomains = false
    ret := storage.PutRet{}
    formUploader := storage.NewFormUploader(&cfg)
    upToken := uploadObj.getToken()
    filename = uploadObj.pathTo + filename
    distName = ""
    putExtra := storage.PutExtra{}
    err = formUploader.Put(context.Background(),
        &ret, upToken, filename, bytes.NewReader(data), dataLen, &putExtra)
    distName = ret.Key
    return
}

// ListKeys 列出桶内全部对象 key(供迁移到其他存储使用).
func (uploadObj *QiNiuUpload) ListKeys() (keys []string, err error) {
    if !uploadObj.Configured() {
        return nil, errors.New("七牛参数未配置")
    }
    cfg := storage.Config{}
    cfg.Zone = uploadObj.zone
    cfg.UseHTTPS = uploadObj.https
    cfg.UseCdnDomains = false
    mac := qbox.NewMac(uploadObj.ak, uploadObj.sk)
    bucketManager := storage.NewBucketManager(mac, &cfg)
    marker := ""
    for {
        entries, _, nextMarker, hasNext, listErr := bucketManager.ListFiles(uploadObj.bucket, "", "", marker, 1000)
        if listErr != nil {
            return keys, listErr
        }
        for _, entry := range entries {
            keys = append(keys, entry.Key)
        }
        if !hasNext || nextMarker == "" {
            break
        }
        marker = nextMarker
    }
    return keys, nil
}
