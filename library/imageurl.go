package library

import (
    "strconv"
    "strings"
)

// ThumbURL 为本站七牛 CDN 上的图片生成指定宽度的缩略图地址(七牛图片处理参数).
// 外链(如 picsum)和本地 /assets 图片没有图片处理能力,返回空串,由调用方回退到原图.
func ThumbURL(url string, width int) string {
    domain := QiNiuUploader.Domain()
    if url == "" || domain == "" || width <= 0 || !strings.HasPrefix(url, domain) {
        return ""
    }
    sep := "?"
    if strings.Contains(url, "?") {
        sep = "&"
    }
    return url + sep + "imageView2/2/w/" + strconv.Itoa(width)
}
