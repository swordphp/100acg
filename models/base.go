package models

import (
    "crypto/md5"
    "fmt"
    "github.com/glebarez/sqlite"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    lib "happyblog/library"
    "log"
    "net/url"
    "strconv"
    "strings"
    "time"
)

var ConnInstance *gorm.DB //被初始化的数据库连接

/**
 * Connect 解析配置并初始化数据库连接.
 * 由 main / 安装流程在确认配置就绪后显式调用(替代原来的包级 init).
 * 根据 database.driver 选择后端:
 *   - sqlite (默认): 纯 Go 驱动(modernc.org/sqlite),数据落在本地单文件
 *   - mysql:         连接 MySQL / MariaDB
 */
func Connect(webConf map[string]string) error {
    driver := strings.ToLower(strings.TrimSpace(webConf["database.driver"]))
    if driver == "" {
        driver = "sqlite"
    }

    gormCfg := &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
    }

    var db *gorm.DB
    var err error

    switch driver {
    case "mysql", "mariadb":
        dbHost := webConf["database.hostname"]
        dbPort,_ := strconv.ParseInt(webConf["database.port"],10,32)
        dbUserName := webConf["database.username"]
        dbPassword := webConf["database.password"]
        dbName := webConf["database.dbname"]
        if dbName == "" {
            dbName = "happyblog"
        }
        loc := url.QueryEscape(webConf["timezone"])
        dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=%s",
            dbUserName, dbPassword, dbHost, dbPort, dbName, loc)
        db, err = gorm.Open(mysql.Open(dsn), gormCfg)
    default:
        //sqlite: database.sqlitepath 指定文件路径,缺省 ./happyblog.db
        dbPath := webConf["database.sqlitepath"]
        if dbPath == "" {
            dbPath = "./happyblog.db"
        }
        //开启 WAL + NORMAL 同步,机械盘/小内存下读写更稳、并发更好
        sep := "?"
        if strings.Contains(dbPath, "?") {
            sep = "&"
        }
        dsn := dbPath + sep + "_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)"
        db, err = gorm.Open(sqlite.Open(dsn), gormCfg)
    }

    if err != nil {
        return fmt.Errorf("DB CONNECT ERR ,driver:%s,err:%w", driver, err)
    }
    ConnInstance = db

    sqlDB, err := db.DB()
    if err != nil {
        return fmt.Errorf("GET SQL DB ERR: %w", err)
    }
    maxIdle,_ := strconv.Atoi(webConf["database.maxidel"])
    maxOpen,_ := strconv.Atoi(webConf["database.maxopen"])
    if maxIdle > 0 {
        sqlDB.SetMaxIdleConns(maxIdle)
    }
    if maxOpen > 0 {
        sqlDB.SetMaxOpenConns(maxOpen)
    }

    //自动建表(对 sqlite 首次运行尤其有用;对已存在的表只补缺失列,不破坏数据)
    autoMigrate(db)

    //兼容旧库:早期用户没有 role 字段,统一视为管理员
    (User{}).MigrateRoles()

    //首次运行(无任何用户)时,按配置创建一个默认管理员,方便开箱即用
    SeedAdmin(webConf)

    //首次运行(无任何文章)时,插入两篇示例文章,让读者端首页有内容可预览
    SeedArticles(webConf)
    return nil
}

/**
 * SeedAdmin 当用户表为空时,用配置里的 admin.email / admin.password 创建默认管理员
 * 密码存储为 md5(明文 + salt),与登录逻辑保持一致
 */
func SeedAdmin(webConf map[string]string) {
    email := strings.TrimSpace(webConf["admin.email"])
    password := webConf["admin.password"]
    if email == "" || password == "" {
        return
    }
    userModel := User{}
    if userModel.Count() > 0 {
        return
    }
    salt := webConf["salt"]
    saltPassword := fmt.Sprintf("%x", md5.Sum([]byte(password+salt)))
    nick := webConf["admin.nickname"]
    if nick == "" {
        nick = "admin"
    }
    _, err := userModel.CreateUser(User{
        AccountEmail:    email,
        AccountPassword: saltPassword,
        NickName:        nick,
        Role:            "admin",
        LastLogin:       time.Now(),
        EmailVerify:     1,
    })
    if err != nil {
        lib.Logf("seed admin err","%v",err)
    } else {
        log.Printf("seeded default admin user: %s", email)
    }
}

/**
 * SeedArticles 当文章表为空时插入两篇示例文章(已发布),
 * 让全新站点的读者端首页有内容可预览。已有文章则跳过。
 */
func SeedArticles(webConf map[string]string) {
    articleModel := Article{}
    if total, _ := articleModel.GetArticlesTotal(); total > 0 {
        return
    }
    authorId := 0
    if email := strings.TrimSpace(webConf["admin.email"]); email != "" {
        if u, err := (User{}).GetUserInfo(email); err == nil {
            authorId = u.Id
        }
    }

    samples := []Article{
        {
            Title:     "欢迎来到 100ACG",
            Uri:       "welcome",
            Brief:     "100ACG 是一个不走寻常路的动漫社团,一起追番、观影、创作、逛展。",
            PubStatus: 1,
            AuthorId:  authorId,
            Content:   sampleWelcome,
        },
        {
            Title:     "新人入社指南",
            Uri:       "join-guide",
            Brief:     "从注册验证到发帖、评论、参加活动,新成员看这一篇就够了。",
            PubStatus: 1,
            AuthorId:  authorId,
            Content:   sampleJoinGuide,
        },
    }
    for _, a := range samples {
        articleModel.CreateArticleRow(a)
    }
    log.Printf("seeded %d sample articles", len(samples))
}

// SEED_CONTENT_PLACEHOLDER

const sampleWelcome = `# 欢迎来到 100ACG

> 只有叔木有妹,只有基木有宅,木有活动室,活动毛的 100℃ 动漫社。

我们是 **100ACG**,一个不走寻常路的动漫社团。这里没有刻意的营业,只有一群真的喜欢动画、漫画、游戏和同人创作的人。

## 我们做什么

- **一起追番**:每季新番试看、完结讨论
- **观影活动**:经典老番、剧场版、冷门佳作轮着放
- **创作交流**:同人图、剪辑、手书、cos、安科安价
- **漫展出没**:组队逛展、约拍、拼车
- **日常闲聊**:补番推荐、资源互助、梗图斗图

## 怎么加入

1. 点击右上角「加入我们」注册账号
2. 查收邮件,记住里面给出的**两个动漫角色名**
3. 回到注册页填写角色名、设置密码
4. 登录后在「我的空间」里写下头像和一句话标签
5. 去「活动」看看最近有什么安排

## 一点小规矩

- 尊重彼此的喜好,不拉踩、不引战
- 转载注明出处,同人创作注明原作
- 社团活动以官方通知为准

欢迎回家。100℃ 的热爱,不降温。
`

const sampleJoinGuide = `# 新人入社指南

刚注册完不知道从哪开始?按这份指南走一遍就熟了。

## 1. 完成注册与验证

在「加入我们」填写邮箱后,会收到一封邮件,里面是**两个动漫角色名**(例如「古河渚×康娜」)。回到注册页按顺序填写即可,10 分钟内有效。

> 没收到?先看垃圾邮件;仍然没有就联系管理员。

## 2. 完善你的名片

登录后进入「我的空间」:

- 上传头像
- 起一个社团里叫得响的外号(昵称)
- 写一句「一句话标签」,会展示在「成员墙」

## 3. 发帖与投稿

「我的空间 → 写文章」支持 **Markdown** 和富文本两种编辑方式。

- 图片直接上传到七牛云,不占社团服务器流量
- 草稿可以随时保存,发布后会出现在首页
- 转载内容请注明出处,同人作品请注明原作

## 4. 评论互动

文章底部可以评论。请保持友善:

- 不拉踩、不引战、不剧透未播出内容
- 对事不对人

## 5. 参加活动

「活动」页会列出近期预告和往期回顾。看到感兴趣的直接按活动说明报名/到场即可。

## 6. 遇到问题

- 收不到验证邮件:检查垃圾箱,确认邮箱填写正确
- 忘记密码:联系管理员重置
- 其他问题:在社团群里 @ 管理员

欢迎加入 100ACG。
`

/**
 * 自动迁移所有数据模型,保证各数据库下表结构存在
 */
func autoMigrate(db *gorm.DB) {
    err := db.AutoMigrate(
        &User{},
        &Article{},
        &Album{},
        &Tags{},
        &Setting{},
        &Comment{},
        &Activity{},
        &RelationArticleAlbums{},
        &RelationArticleTags{},
    )
    if err != nil {
        lib.Logf("auto migrate err","%v",err)
    }
}
