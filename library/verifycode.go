package library

import (
    "crypto/rand"
    "math/big"
    "strings"
    "sync"
    "time"
)

// 注册验证口令:用动漫角色名代替纯数字。
// 每次从名单中随机取两个角色,形如「古河渚×康娜」。
const (
    codeTTL         = 10 * time.Minute
    codeCooldown    = 60 * time.Second
    codeMaxAttempts = 5
)

// animeNames 角色名取自社团指定的作品,尽量选两三个字、好输入的名字。
var animeNames = []string{
    "坂本",                                   // 在下坂本，有何贵干？
    "芙蕾雅", "米拉洁",                         // 超时空要塞Δ
    "水野茜", "小太郎",                          // 月色真美
    "古河渚", "朋也",                            // CLANNAD
    "桐乃", "黑猫",                              // 我的妹妹不可能那么可爱
    "有栖", "未乃爱",                            // 动画同好会
    "千户", "尤莉",                              // 少女终末旅行
    "夏娜", "悠二",                              // 灼眼的夏娜
    "小叽", "秀树",                              // 人形电脑天使心
    "美琴", "黑子",                              // 某科学的电磁炮
    "宫园薰", "公生",                            // 四月是你的谎言
    "千纱", "耕平",                              // 碧蓝之海
    "奈绪", "有宇",                              // Charlotte
    "阿尼亚", "黄昏",                            // 间谍过家家
    "久美子", "丽奈",                            // 吹响吧上低音号
    "惠惠", "芸芸",                              // 为美好的世界献上爆焰！
    "炭治郎", "祢豆子",                          // 鬼灭之刃
    "托尔", "康娜",                              // 小林家的龙女仆
}

const codeSeparator = "×"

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

func randomIndex(n int) int {
    v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
    if err != nil {
        return int(time.Now().UnixNano() % int64(n))
    }
    return int(v.Int64())
}

// GenerateCode 生成「角色A×角色B」形式的验证口令
func GenerateCode() string {
    i := randomIndex(len(animeNames))
    j := randomIndex(len(animeNames))
    if j == i {
        j = (j + 1) % len(animeNames)
    }
    return animeNames[i] + codeSeparator + animeNames[j]
}

// normalizeCode 去掉空格与常见分隔符,允许用户用空格/斜杠等输入
func normalizeCode(s string) string {
    s = strings.TrimSpace(s)
    replacer := strings.NewReplacer(
        " ", "", "\t", "", "\r", "", "\n", "",
        "×", "", "x", "", "X", "", "*", "", "·", "", "・", "", "、", "", ",", "", "，", "",
        "/", "", "+", "", "和", "",
    )
    return replacer.Replace(s)
}

// CanSendCode 判断是否冷却结束、可以(重新)发送验证口令
func CanSendCode(email string) bool {
    codeMu.Lock()
    defer codeMu.Unlock()
    e, ok := codeStore[email]
    if !ok {
        return true
    }
    return time.Since(e.lastSent) >= codeCooldown
}

// StoreCode 保存邮箱对应的验证口令
func StoreCode(email, code string) {
    codeMu.Lock()
    defer codeMu.Unlock()
    codeStore[email] = &codeEntry{code: code, expires: time.Now().Add(codeTTL), lastSent: time.Now()}
}

// VerifyCode 校验验证口令;成功后由调用方 ClearCode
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
    if normalizeCode(code) == "" ||
        normalizeCode(code) != normalizeCode(e.code) ||
        e.attempts > codeMaxAttempts {
        return false
    }
    return true
}

// ClearCode 清除邮箱验证口令(注册成功后)
func ClearCode(email string) {
    codeMu.Lock()
    defer codeMu.Unlock()
    delete(codeStore, email)
}
