package migration

import (
    "fmt"
    "io"
    "net/http"
    "net/url"
    "strings"
    "sync"
    "time"

    lib "happyblog/library"
    "happyblog/models"
)

// R2Result 迁移结果汇总。
type R2Result struct {
    Listed   int
    Copied   int
    Skipped  int
    Failed   int
    Bytes    int64
    DBRows   int64
    FailedKs []string
}

// MigrateToR2 把七牛桶里的全部对象复制到 R2,并把数据库里的图片地址改写为 R2 公开域名。
// dryRun 只统计与下载校验,不写入 R2、不改数据库、不切换存储驱动。
func MigrateToR2(conf map[string]string, dryRun bool, switchDriver bool, workers int) (*R2Result, error) {
    oldDomain := lib.QiNiuUploader.Domain()
    newDomain := lib.R2Uploader.PublicURL("")
    if !lib.QiNiuUploader.Configured() {
        return nil, fmt.Errorf("七牛参数未配置,无法读取旧桶")
    }
    if !lib.R2Uploader.Configured() {
        return nil, fmt.Errorf("R2 参数未配置,先在后台「系统配置」填写")
    }
    if oldDomain == "" {
        return nil, fmt.Errorf("fileviewurlpre(旧图片域名)为空")
    }
    if newDomain == "" {
        return nil, fmt.Errorf("r2.publicurlpre(新图片域名)为空")
    }
    if workers <= 0 {
        workers = 4
    }

    keys, err := lib.QiNiuUploader.ListKeys()
    if err != nil {
        return nil, fmt.Errorf("列出七牛对象失败: %w", err)
    }

    res := &R2Result{Listed: len(keys)}
    client := &http.Client{Timeout: 90 * time.Second}
    jobs := make(chan string)
    var wg sync.WaitGroup
    var mu sync.Mutex

    copyOne := func(key string) {
        if dryRun {
            return
        }
        if ok, _ := lib.R2Uploader.Stat(key); ok {
            mu.Lock()
            res.Skipped++
            mu.Unlock()
            return
        }
        data, err := downloadWithRetry(client, oldDomain+escapeKeyPath(key))
        if err != nil {
            mu.Lock()
            res.FailedKs = append(res.FailedKs, key)
            res.Failed++
            mu.Unlock()
            fmt.Printf("FAIL %s: %v\n", key, err)
            return
        }
        if err := lib.R2Uploader.PutObject(key, data, lib.ContentTypeByKey(key)); err != nil {
            mu.Lock()
            res.FailedKs = append(res.FailedKs, key)
            res.Failed++
            mu.Unlock()
            fmt.Printf("FAIL %s: %v\n", key, err)
            return
        }
        mu.Lock()
        res.Copied++
        res.Bytes += int64(len(data))
        mu.Unlock()
        fmt.Printf("OK   %s (%d bytes)\n", key, len(data))
    }

    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for key := range jobs {
                copyOne(key)
            }
        }()
    }
    for _, key := range keys {
        jobs <- key
    }
    close(jobs)
    wg.Wait()

    if !dryRun && res.Failed == 0 && res.Listed > 0 {
        rows, err := rewriteDatabase(oldDomain, newDomain)
        if err != nil {
            return res, fmt.Errorf("改写数据库图片地址失败: %w", err)
        }
        res.DBRows = rows
        if switchDriver {
            if err := lib.UpdateSystemConfig(map[string]string{"storage.driver": "r2"}); err != nil {
                return res, fmt.Errorf("切换存储驱动失败: %w", err)
            }
        }
    }
    return res, nil
}

// downloadWithRetry 从旧 CDN 下载对象,失败重试 3 次。
func downloadWithRetry(client *http.Client, u string) ([]byte, error) {
    var lastErr error
    for i := 0; i < 3; i++ {
        resp, err := client.Get(u)
        if err != nil {
            lastErr = err
            time.Sleep(2 * time.Second)
            continue
        }
        body, readErr := io.ReadAll(resp.Body)
        _ = resp.Body.Close()
        if resp.StatusCode == http.StatusOK && readErr == nil {
            return body, nil
        }
        if readErr != nil {
            lastErr = readErr
        } else {
            lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
        }
        time.Sleep(2 * time.Second)
    }
    return nil, lastErr
}

// escapeKeyPath 逐段转义对象 key,保留 / 分隔。
func escapeKeyPath(key string) string {
    parts := strings.Split(key, "/")
    for i := range parts {
        parts[i] = url.PathEscape(parts[i])
    }
    return strings.Join(parts, "/")
}

// rewriteDatabase 把各表图片字段里的旧域名前缀替换成新域名前缀。
func rewriteDatabase(oldPrefix, newPrefix string) (int64, error) {
    cols := []struct{ table, column string }{
        {"happyblog_tblGalleryImage", "url"},
        {"happyblog_tblArticle", "headimage"},
        {"happyblog_tblArticle", "content"},
        {"happyblog_tblUser", "headImageUri"},
        {"happyblog_tblActivity", "cover"},
        {"happyblog_tblActivity", "content"},
        {"happyblog_tblActivityWork", "cover"},
        {"happyblog_tblActivityWork", "content"},
        {"happyblog_tblComment", "content"},
    }
    var total int64
    for _, c := range cols {
        sql := fmt.Sprintf("UPDATE %s SET %s = REPLACE(%s, ?, ?) WHERE %s LIKE ?", c.table, c.column, c.column, c.column)
        tx := models.ConnInstance.Exec(sql, oldPrefix, newPrefix, "%"+oldPrefix+"%")
        if tx.Error != nil {
            return total, fmt.Errorf("%s.%s: %w", c.table, c.column, tx.Error)
        }
        if tx.RowsAffected > 0 {
            fmt.Printf("DB   %s.%s rows=%d\n", c.table, c.column, tx.RowsAffected)
            total += tx.RowsAffected
        }
    }
    return total, nil
}
