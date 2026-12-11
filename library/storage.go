package library

import (
    "crypto/rand"
    "encoding/hex"
    "mime"
    "path/filepath"
    "strconv"
    "strings"
    "time"
)

// StorageDriver 当前启用的存储后端: local | qiniu | r2,由配置热加载时写入.
var StorageDriver = "local"

// storagePathTo 当前后端的对象 key 前缀(如 uploads/),由 ConfigureStorage 写入.
var storagePathTo = ""

// StoragePathTo 返回当前存储后端的对象前缀(已规范为以 / 结尾,可为空).
func StoragePathTo() string {
    p := strings.TrimSpace(storagePathTo)
    if p == "" {
        return ""
    }
    p = strings.TrimPrefix(p, "/")
    if !strings.HasSuffix(p, "/") {
        p += "/"
    }
    return p
}

// FileURL 按当前存储后端拼出对象的对外访问地址.
func FileURL(key string) string {
    key = strings.TrimPrefix(key, "/")
    switch StorageDriver {
    case "qiniu":
        return QiNiuUploader.Domain() + key
    case "r2":
        return R2Uploader.PublicURL(key)
    default:
        return LocalUploader.ViewUrl(key)
    }
}

// ObjectKey 生成上传对象 key:前缀 + yyyyMM/<时间戳>-<随机><扩展名>.
func ObjectKey(name string) string {
    ext := strings.ToLower(filepath.Ext(name))
    b := make([]byte, 4)
    _, _ = rand.Read(b)
    return StoragePathTo() + time.Now().Format("200601") + "/" +
        strconv.FormatInt(time.Now().UnixMilli(), 10) + "-" + hex.EncodeToString(b) + ext
}

// ContentTypeByKey 按扩展名猜 Content-Type,用于直传/迁移时写入对象元数据.
func ContentTypeByKey(key string) string {
    ext := strings.ToLower(filepath.Ext(key))
    if ct := mime.TypeByExtension(ext); ct != "" {
        return ct
    }
    switch ext {
    case ".jpg", ".jpeg":
        return "image/jpeg"
    case ".png":
        return "image/png"
    case ".webp":
        return "image/webp"
    case ".gif":
        return "image/gif"
    case ".svg":
        return "image/svg+xml"
    }
    return "application/octet-stream"
}
