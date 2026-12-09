package library

import (
    "crypto/rand"
    "fmt"
    "math/big"
    "sync"
    "time"
)

// 注册验证码:内存存储,10 分钟有效,发送冷却 60 秒,最多尝试 5 次。
const (
    codeTTL         = 10 * time.Minute
    codeCooldown    = 60 * time.Second
    codeMaxAttempts = 5
)

type codeEntry struct {
    code     string
    expires  time.Time
    attempts int
    lastSent time.Time
}

var (
    codeMu    sync.Mutex
    codeStore = map[string]*codeEntry{}
)

// GenerateCode 生成 6 位数字验证码
func GenerateCode() string {
    n, err := rand.Int(rand.Reader, big.NewInt(1000000))
    if err != nil {
        return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
    }
    return fmt.Sprintf("%06d", n.Int64())
}

// CanSendCode 判断是否冷却结束、可以(重新)发送验证码
func CanSendCode(email string) bool {
    codeMu.Lock()
    defer codeMu.Unlock()
    e, ok := codeStore[email]
    if !ok {
        return true
    }
    return time.Since(e.lastSent) >= codeCooldown
}

// StoreCode 保存邮箱对应的验证码
func StoreCode(email, code string) {
    codeMu.Lock()
    defer codeMu.Unlock()
    codeStore[email] = &codeEntry{code: code, expires: time.Now().Add(codeTTL), lastSent: time.Now()}
}

// VerifyCode 校验验证码;成功后由调用方 ClearCode
func VerifyCode(email, code string) bool {
    codeMu.Lock()
    defer codeMu.Unlock()
    e, ok := codeStore[email]
    if !ok {
        return false
    }
    if time.Now().After(e.expires) {
        delete(codeStore, email)
        return false
    }
    e.attempts++
    if code == "" || e.code != code || e.attempts > codeMaxAttempts {
        return false
    }
    return true
}

// ClearCode 清除邮箱验证码(注册成功后)
func ClearCode(email string) {
    codeMu.Lock()
    defer codeMu.Unlock()
    delete(codeStore, email)
}
