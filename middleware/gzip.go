package middleware

import (
    "compress/gzip"
    "net/http"
    "strings"
    "sync"

    "github.com/gin-gonic/gin"
)

// 前端主包和 CSS 在慢速隧道(100acg.cc 的 frp)上是首屏瓶颈,
// 这里对文本类响应做 gzip 压缩:JS/CSS/HTML/JSON 一般能压到 1/3 以下.

var gzipPool = sync.Pool{
    New: func() interface{} {
        w, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression)
        return w
    },
}

// Gzip 对可压缩的响应做 gzip 压缩(客户端支持且非 Range 请求时).
// 需在路由注册前 Use,才会作用于后续注册的所有路由.
func Gzip() gin.HandlerFunc {
    return func(c *gin.Context) {
        req := c.Request
        if req.Method == http.MethodHead ||
            req.Header.Get("Range") != "" ||
            req.Header.Get("Upgrade") != "" ||
            !acceptsGzip(req.Header.Get("Accept-Encoding")) {
            c.Next()
            return
        }

        gz := gzipPool.Get().(*gzip.Writer)
        gw := &gzipResponseWriter{ResponseWriter: c.Writer, gz: gz}
        c.Writer = gw
        defer func() {
            if gw.compressing {
                _ = gz.Close()
            }
            gzipPool.Put(gz)
            c.Writer = gw.ResponseWriter
        }()
        c.Next()
    }
}

func acceptsGzip(ae string) bool {
    for _, part := range strings.Split(ae, ",") {
        p := strings.TrimSpace(part)
        if p == "" {
            continue
        }
        // 处理 "gzip;q=0" 这种明确拒绝的情况
        if strings.HasPrefix(p, "gzip") {
            if strings.Contains(p, "q=0") && !strings.Contains(p, "q=0.") {
                return false
            }
            return true
        }
    }
    return false
}

func isCompressibleType(ct string) bool {
    ct = strings.ToLower(strings.TrimSpace(ct))
    if ct == "" {
        return false
    }
    switch {
    case strings.HasPrefix(ct, "text/"):
        return true
    case strings.Contains(ct, "javascript"),
        strings.Contains(ct, "json"),
        strings.Contains(ct, "xml"),
        strings.Contains(ct, "svg"),
        strings.Contains(ct, "application/wasm"):
        return true
    }
    return false
}

type gzipResponseWriter struct {
    gin.ResponseWriter
    gz          *gzip.Writer
    wroteHeader bool
    decided     bool
    compressing bool
    status      int
}

// decide 在拿到 Content-Type 后再决定是否压缩.
// gin 的 Render 会先调 Status(200) 再设置 Content-Type,
// 所以不能在第一次 WriteHeader 时就把"不压缩"定死.
func (w *gzipResponseWriter) decide() {
    if w.decided {
        return
    }
    h := w.Header()
    ct := h.Get("Content-Type")
    if ct == "" {
        // 还没设置 Content-Type,等第一次写正文时再判断
        return
    }
    w.decided = true
    if w.status == http.StatusOK &&
        h.Get("Content-Encoding") == "" &&
        isCompressibleType(ct) {
        w.compressing = true
        h.Del("Content-Length")
        h.Set("Content-Encoding", "gzip")
        h.Add("Vary", "Accept-Encoding")
        w.gz.Reset(w.ResponseWriter)
    }
}

func (w *gzipResponseWriter) WriteHeader(code int) {
    if w.wroteHeader {
        return
    }
    w.wroteHeader = true
    w.status = code
    w.decide()
    w.ResponseWriter.WriteHeader(code)
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
    if !w.wroteHeader {
        w.WriteHeader(http.StatusOK)
    } else {
        w.decide()
    }
    if w.compressing {
        return w.gz.Write(b)
    }
    return w.ResponseWriter.Write(b)
}

func (w *gzipResponseWriter) WriteString(s string) (int, error) {
    return w.Write([]byte(s))
}

func (w *gzipResponseWriter) Flush() {
    if w.compressing {
        _ = w.gz.Flush()
    }
    w.ResponseWriter.Flush()
}
