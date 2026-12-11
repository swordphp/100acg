package library

import (
    "crypto/rand"
    "encoding/hex"
    "errors"
    "os"
    "strings"

    yaml "gopkg.in/yaml.v2"
)

// InstallForm 安装向导提交的表单
type InstallForm struct {
    SiteName string `json:"sitename"`
    SiteURL  string `json:"siteurl"`
    SiteDesc string `json:"sitedesc"`

    DBDriver   string `json:"dbDriver"` // sqlite | mysql
    SQLitePath string `json:"sqlitePath"`
    DBHost     string `json:"dbHost"`
    DBPort     string `json:"dbPort"`
    DBName     string `json:"dbName"`
    DBUser     string `json:"dbUser"`
    DBPassword string `json:"dbPassword"`

    AdminEmail    string `json:"adminEmail"`
    AdminPassword string `json:"adminPassword"`
    AdminNickname string `json:"adminNickname"`
}

// Validate 校验安装表单的必填项
func (f InstallForm) Validate() error {
    if strings.TrimSpace(f.SiteName) == "" {
        return errors.New("站点名称不能为空")
    }
    if strings.TrimSpace(f.AdminEmail) == "" || strings.TrimSpace(f.AdminPassword) == "" {
        return errors.New("管理员邮箱与密码不能为空")
    }
    driver := strings.ToLower(strings.TrimSpace(f.DBDriver))
    if driver == "mysql" || driver == "mariadb" {
        if f.DBHost == "" || f.DBName == "" || f.DBUser == "" {
            return errors.New("MySQL 连接信息不完整")
        }
    }
    return nil
}

func randomHex(n int) string {
    b := make([]byte, n)
    if _, err := rand.Read(b); err != nil {
        return "happyblog-fallback-secret"
    }
    return hex.EncodeToString(b)
}

// RandomHex 导出的随机十六进制字符串生成器
func RandomHex(n int) string {
    return randomHex(n)
}

// fallbackSessionSecret 未安装时的临时会话密钥.
// 必须在进程内固定:ApiRouter 与 AdminRouter 各建一次会话存储,
// 若每次调用都随机生成,两端 cookie 将互不兼容(读者端登录后后台 401).
var fallbackSessionSecret = randomHex(32)

/**
 * SessionSecret 返回会话 cookie 的签名密钥.
 * 优先用配置里的 sessionsecret,其次 salt,未安装时回退到进程内固定的临时密钥.
 */
func SessionSecret() string {
    conf, _ := ReadWebConfig()
    c := *conf
    s := c["sessionsecret"]
    if s == "" {
        s = c["salt"]
    }
    if s == "" {
        s = fallbackSessionSecret
    }
    return s
}

/**
 * WriteWebConfig 根据安装表单生成 configs/webconfig.yaml.
 * salt 与 sessionsecret 自动生成随机值,无需用户填写.
 */
func WriteWebConfig(f InstallForm) error {
    driver := strings.ToLower(strings.TrimSpace(f.DBDriver))
    if driver == "" {
        driver = "sqlite"
    }
    sqlitePath := f.SQLitePath
    if sqlitePath == "" {
        sqlitePath = "./happyblog.db"
    }
    port := f.DBPort
    if port == "" {
        port = "3306"
    }
    nickname := f.AdminNickname
    if nickname == "" {
        nickname = "admin"
    }

    cfg := map[string]interface{}{
        "sitename":      f.SiteName,
        "siteurl":       f.SiteURL,
        "sitedesc":      f.SiteDesc,
        "github":        "",
        "githubshow":    "0",
        "language":      "cn",
        "salt":          randomHex(16),
        "sessionsecret": randomHex(32),
        "sessionalive":  "7200",
        "database": map[string]interface{}{
            "driver":     driver,
            "sqlitepath": sqlitePath,
            "port":       port,
            "hostname":   f.DBHost,
            "dbname":     f.DBName,
            "username":   f.DBUser,
            "password":   f.DBPassword,
            "maxidel":    10,
            "maxopen":    20,
        },
        "admin": map[string]interface{}{
            "email":    f.AdminEmail,
            "password": f.AdminPassword,
            "nickname": nickname,
        },
        "timezone": "Asia/Shanghai",
        "accesslog": map[string]interface{}{
            "logfile": "./log",
            "logname": "access.log",
        },
        "servicelog": map[string]interface{}{
            "logfile": "./log",
            "logname": "service.log",
        },
        "storage": map[string]interface{}{
            "driver":      "local",
            "localpath":   "./assets/uploads",
            "localurlpre": "/assets/uploads/",
        },
        "fileviewurlpre": "",
        "qiniuoss": map[string]interface{}{
            "bucket":       "happyblog",
            "ak":           "",
            "sk":           "",
            "https":        "1",
            "zone":         "ZoneHuanan",
            "usecdndomain": "0",
            "pathto":       "",
        },
        "r2": map[string]interface{}{
            "accountid":       "",
            "endpoint":        "",
            "accesskeyid":     "",
            "secretaccesskey": "",
            "bucket":          "",
            "publicurlpre":    "",
            "pathto":          "",
        },
        "smtp": map[string]interface{}{
            "host":     "",
            "port":     "465",
            "user":     "",
            "password": "",
            "from":     "",
            "fromname": "",
            "secure":   "1",
        },
        "about": "",
    }

    data, err := yaml.Marshal(cfg)
    if err != nil {
        return err
    }
    if err := os.MkdirAll(configDir, 0755); err != nil {
        return err
    }
    return os.WriteFile(ConfigFilePath(), data, 0644)
}

/**
 * UpdateSiteConfig 仅更新站点基础信息(名称/地址/简介/GitHub 链接),保留配置其余部分
 * (salt、sessionsecret、数据库、管理员等均不动)。供后台「设置」实时修改。
 */
func UpdateSiteConfig(sitename, siteurl, sitedesc, github, githubShow string) error {
    data, err := os.ReadFile(ConfigFilePath())
    if err != nil {
        return err
    }
    cfg := map[string]interface{}{}
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return err
    }
    cfg["sitename"] = sitename
    cfg["siteurl"] = siteurl
    cfg["sitedesc"] = sitedesc
    cfg["github"] = github
    cfg["githubshow"] = githubShow
    out, err := yaml.Marshal(cfg)
    if err != nil {
        return err
    }
    return os.WriteFile(ConfigFilePath(), out, 0644)
}

/**
 * ConfigureStorage 用配置初始化本地与七牛云上传器.
 * 在配置加载或安装完成后调用.
 */
func ConfigureStorage(conf map[string]string) {
    LocalUploader.saveDir = conf["storage.localpath"]
    if LocalUploader.saveDir == "" {
        LocalUploader.saveDir = "./assets/uploads"
    }
    LocalUploader.urlPre = conf["storage.localurlpre"]
    if LocalUploader.urlPre == "" {
        LocalUploader.urlPre = "/assets/uploads/"
    }
    if !strings.HasSuffix(LocalUploader.urlPre, "/") {
        LocalUploader.urlPre += "/"
    }

    QiNiuUploader.ak = conf["qiniuoss.ak"]
    QiNiuUploader.sk = conf["qiniuoss.sk"]
    QiNiuUploader.bucket = conf["qiniuoss.bucket"]
    if zoneInfo, err := getZone(conf["qiniuoss.zone"]); err == nil {
        QiNiuUploader.zone = zoneInfo
    }
    QiNiuUploader.https = conf["qiniuoss.https"] == "1"
    QiNiuUploader.useCdnDomain = conf["qiniuoss.usecdndomain"] == "1"
    QiNiuUploader.pathTo = conf["qiniuoss.pathto"]
    QiNiuUploader.domain = conf["fileviewurlpre"]

    R2Uploader.Configure(conf["r2.accountid"], conf["r2.endpoint"], conf["r2.accesskeyid"],
        conf["r2.secretaccesskey"], conf["r2.bucket"], conf["r2.publicurlpre"], conf["r2.pathto"])

    StorageDriver = strings.ToLower(strings.TrimSpace(conf["storage.driver"]))
    if StorageDriver == "" {
        StorageDriver = "local"
    }
    switch StorageDriver {
    case "qiniu":
        storagePathTo = conf["qiniuoss.pathto"]
    case "r2":
        storagePathTo = conf["r2.pathto"]
    default:
        storagePathTo = ""
    }
}

/**
 * EnsureRuntimeDirs 创建运行期需要的目录(日志目录、本地上传目录).
 */
func EnsureRuntimeDirs(conf map[string]string) error {    dirs := []string{}
    if lf := conf["servicelog.logfile"]; lf != "" {
        dirs = append(dirs, lf)
    }
    if lf := conf["accesslog.logfile"]; lf != "" {
        dirs = append(dirs, lf)
    }
    uploadDir := conf["storage.localpath"]
    if uploadDir == "" {
        uploadDir = "./assets/uploads"
    }
    dirs = append(dirs, uploadDir)

    for _, d := range dirs {
        if err := os.MkdirAll(d, 0755); err != nil {
            return err
        }
    }
    return nil
}

/**
 * UpdateSystemConfig 按「点号路径」更新系统配置(存储/七牛/邮件等),保留其余配置段。
 * 例如 key "qiniuoss.ak" 会写入嵌套的 qiniuoss.ak。
 */
func UpdateSystemConfig(updates map[string]string) error {
    data, err := os.ReadFile(ConfigFilePath())
    if err != nil {
        return err
    }
    root := map[interface{}]interface{}{}
    if err := yaml.Unmarshal(data, &root); err != nil {
        return err
    }
    for key, val := range updates {
        setNestedConfig(root, strings.Split(key, "."), val)
    }
    out, err := yaml.Marshal(root)
    if err != nil {
        return err
    }
    return os.WriteFile(ConfigFilePath(), out, 0644)
}

// setNestedConfig 在嵌套 map 中按路径写入字符串值,自动创建中间节点
func setNestedConfig(cur map[interface{}]interface{}, parts []string, val string) {
    for i, p := range parts {
        if i == len(parts)-1 {
            cur[p] = val
            return
        }
        child, ok := cur[p].(map[interface{}]interface{})
        if !ok {
            child = map[interface{}]interface{}{}
            cur[p] = child
        }
        cur = child
    }
}
