package library

import (
    "bytes"
    "context"
    "fmt"
    "net/url"
    "strings"
    "sync"
    "time"

    "github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
)

// R2Upload Cloudflare R2 对象存储(S3 兼容).
// 上传走 S3 预签名 PUT,浏览器直传,不经过小主机;存储与下载均无出网费用.
type R2Upload struct {
    accountId string
    endpoint  string
    ak        string
    sk        string
    bucket    string
    publicURL string
    pathTo    string

    mu     sync.Mutex
    client *minio.Client
}

var R2Uploader = new(R2Upload)

// Configure 写入 R2 配置;热加载后重建客户端.
func (uploadObj *R2Upload) Configure(accountId, endpoint, ak, sk, bucket, publicURL, pathTo string) {
    uploadObj.mu.Lock()
    defer uploadObj.mu.Unlock()
    uploadObj.accountId = strings.TrimSpace(accountId)
    uploadObj.endpoint = strings.TrimSpace(endpoint)
    uploadObj.ak = strings.TrimSpace(ak)
    uploadObj.sk = strings.TrimSpace(sk)
    uploadObj.bucket = strings.TrimSpace(bucket)
    uploadObj.publicURL = strings.TrimSpace(publicURL)
    uploadObj.pathTo = strings.TrimSpace(pathTo)
    uploadObj.client = nil
}

// Configured 判断 R2 参数是否已配置完整.
func (uploadObj *R2Upload) Configured() bool {
    return uploadObj.ak != "" && uploadObj.sk != "" && uploadObj.bucket != "" &&
        (uploadObj.endpoint != "" || uploadObj.accountId != "")
}

// PathTo 返回对象 key 前缀(自动补斜杠,已带则原样).
func (uploadObj *R2Upload) PathTo() string {
    p := strings.TrimSpace(uploadObj.pathTo)
    if p == "" {
        return ""
    }
    p = strings.TrimPrefix(p, "/")
    if !strings.HasSuffix(p, "/") {
        p += "/"
    }
    return p
}

// PublicURL 返回对象的公开访问地址(publicURL 需以 / 结尾,未带会自动补齐).
func (uploadObj *R2Upload) PublicURL(key string) string {
    base := uploadObj.publicURL
    if base == "" {
        return ""
    }
    if !strings.HasSuffix(base, "/") {
        base += "/"
    }
    return base + strings.TrimPrefix(key, "/")
}

func (uploadObj *R2Upload) getClient() (*minio.Client, error) {
    uploadObj.mu.Lock()
    defer uploadObj.mu.Unlock()
    if uploadObj.client != nil {
        return uploadObj.client, nil
    }
    if !uploadObj.Configured() {
        return nil, fmt.Errorf("R2 参数未配置")
    }
    endpoint := uploadObj.endpoint
    if endpoint == "" {
        endpoint = "https://" + uploadObj.accountId + ".r2.cloudflarestorage.com"
    }
    if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
        endpoint = u.Host
    }
    endpoint = strings.TrimRight(endpoint, "/")

    client, err := minio.New(endpoint, &minio.Options{
        Creds:        credentials.NewStaticV4(uploadObj.ak, uploadObj.sk, ""),
        Secure:       true,
        Region:       "auto",
        BucketLookup: minio.BucketLookupPath,
    })
    if err != nil {
        return nil, err
    }
    uploadObj.client = client
    return client, nil
}

// PresignPost 生成浏览器直传用的 POST 表单策略:
// 固定对象 key、Content-Type,并限制文件大小(与前端 1MB 压缩口径一致).
func (uploadObj *R2Upload) PresignPost(key string, expiry time.Duration, contentType string, maxSize int64) (string, map[string]string, error) {
    client, err := uploadObj.getClient()
    if err != nil {
        return "", nil, err
    }
    policy := minio.NewPostPolicy()
    _ = policy.SetBucket(uploadObj.bucket)
    _ = policy.SetKey(key)
    _ = policy.SetExpires(time.Now().Add(expiry))
    if contentType != "" {
        _ = policy.SetContentType(contentType)
    }
    if maxSize > 0 {
        _ = policy.SetContentLengthRange(1, maxSize)
    }
    u, fields, err := client.PresignedPostPolicy(context.Background(), policy)
    if err != nil {
        return "", nil, err
    }
    return u.String(), fields, nil
}

// PutObject 由后端上传一个对象(转发兜底与迁移使用).
func (uploadObj *R2Upload) PutObject(key string, data []byte, contentType string) error {
    client, err := uploadObj.getClient()
    if err != nil {
        return err
    }
    if contentType == "" {
        contentType = ContentTypeByKey(key)
    }
    _, err = client.PutObject(context.Background(), uploadObj.bucket, key,
        bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: contentType})
    return err
}

// GetObject 读取对象内容(迁移校验使用).
func (uploadObj *R2Upload) GetObject(key string) ([]byte, error) {
    client, err := uploadObj.getClient()
    if err != nil {
        return nil, err
    }
    obj, err := client.GetObject(context.Background(), uploadObj.bucket, key, minio.GetObjectOptions{})
    if err != nil {
        return nil, err
    }
    defer obj.Close()
    buf := bytes.NewBuffer(nil)
    if _, err := buf.ReadFrom(obj); err != nil {
        return nil, err
    }
    return buf.Bytes(), nil
}

// Stat 判断对象是否已存在.
func (uploadObj *R2Upload) Stat(key string) (bool, error) {
    client, err := uploadObj.getClient()
    if err != nil {
        return false, err
    }
    _, err = client.StatObject(context.Background(), uploadObj.bucket, key, minio.StatObjectOptions{})
    if err == nil {
        return true, nil
    }
    return false, err
}

// ListKeys 列出桶内全部对象 key(迁移使用).
func (uploadObj *R2Upload) ListKeys(prefix string) ([]string, error) {
    client, err := uploadObj.getClient()
    if err != nil {
        return nil, err
    }
    keys := make([]string, 0, 128)
    for obj := range client.ListObjects(context.Background(), uploadObj.bucket,
        minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
        if obj.Err != nil {
            return keys, obj.Err
        }
        keys = append(keys, obj.Key)
    }
    return keys, nil
}
