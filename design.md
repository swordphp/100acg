# 100ACG 社团空间 · 设计文档

> 面向一个动漫社团的对外站点与成员社区:文章、相册、社员作品、活动报名/作品/投票、成员墙与邀请码。
> 单个 Go 二进制 + 内嵌 Vue SPA,SQLite 免安装,图片走七牛 CDN,生产部署在一台低功耗小主机上。

本文档描述**当前实现**,不是最初版本的设计稿。历史设计(单机博客、安装向导)仍保留为其中的基础设施部分。

---

## 1. 定位与范围

- 对外:未登录访客可以看公开文章、公开相册、活动与成员墙。
- 对内:持邀请码注册的社团成员可以写文章、建相册、投稿作品(图片集 / 视频 / 音频)、评论、报名活动、交作品、投票。
- 管理:管理员在 `/admin` 管理文章、标签、专辑、相册、活动、用户与站点配置。

非目标:多租户、全文搜索、评论楼中楼、实时通知。站点的约束是「小主机 + frp 隧道」,
因此所有设计都优先考虑**首屏体积、图片流量与运维简单**。

---

## 2. 总体架构

```
浏览器
   │
   ├── /                读者端 SPA (Vue 3, 轻量 CSS)
   ├── /member          成员中心 SPA
   ├── /admin           管理端 SPA (Vue 3 + Element Plus, 异步分包)
   ├── /spa/*           go:embed 进二进制的 web/dist
   │
   ▼
Gin HTTP 服务 (默认 :8888, FRP 反代)
   │
   ├── /api/*           读者公开接口 + 登录 / 注册 / 成员接口 / 上传票据
   ├── /admin/api/*     管理端接口 (会话 + 角色鉴权)
   ├── /assets/*        本地存储兜底时上传的图片
   ├── /api/install*    安装向导
   │
   ├── GORM ── SQLite (默认, 纯 Go, 无 CGO) / MySQL
   └── 七牛云 OSS + CDN (浏览器直传)
```

- **一套 SPA 覆盖读者端、成员中心与后台**,Vue Router 按路径分区;后台与富文本编辑器异步分包,
  避免把 Element Plus / Quill 塞进读者端首屏。
- 后端只输出 JSON 与内嵌静态资源,不做服务端模板。
- 启动时的初始化(`Bootstrap`)与包级 `init()` 解耦:未安装也能起服务进入安装向导。

### 2.1 部署形态

生产环境是一台迷你主机(`acg@192.168.137.2`),服务以 systemd 单元 `100acg` 运行:

- 二进制:`/opt/100acg/happyblog`,工作目录 `/data/100acg`
- 配置:`/data/100acg/configs/webconfig.yaml`
- SQLite:`/data/100acg/happyblog.db`
- 对外经 SakuraFrp 隧道暴露,桌面端通常通过 SSH 隧道 `127.0.0.1:18080` 访问
- 发布方式:本地 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build`(前端先 `npm run build`)
  → `scp` 到服务器 → `sudo install` → `systemctl restart 100acg`

因为前端已 `go:embed`,**发布一个二进制就等于发布整个站点**;`web/dist` 必须提交进仓库。

---

## 3. 技术栈

| 层 | 选型 |
| --- | --- |
| 语言 / 框架 | Go 1.26 + Gin |
| ORM / 数据库 | GORM v2;SQLite(`glebarez/sqlite`,默认)/ MySQL / MariaDB |
| 配置 | Viper,`configs/webconfig.yaml` |
| 会话 | `gin-contrib/sessions`(cookie store)+ 用户信息内存缓存 |
| 前端 | Vite + Vue 3 `<script setup>` + Vue Router + Pinia |
| 后台 UI | Element Plus(仅管理端) |
| 富文本 | Quill(按需加载) |
| Markdown | `marked`(编辑预览与读者端渲染) |
| 国际化 | vue-i18n 中 / 英,localStorage 持久化 |
| 图片 | 七牛云对象存储 + CDN;本地磁盘为兜底 |
| RSS | `gorilla/feeds` |
| 日志 | logrus + 轮转 |

---

## 4. 目录结构

```
100acg/
├── main.go                 入口:装配路由、监听端口
├── embed.go                go:embed web/dist
├── router/                 Static / Install / Admin / Api / Spa 路由注册
├── controller/             控制器 + response.go(respOK/respFail)
│   ├── articleApi.go       读者端文章接口、可见性过滤入口
│   ├── publicApi.go        公开接口:feed、相册、活动、成员…
│   ├── worksController.go  社员作品投稿、审核与作品专区接口
│   ├── galleryController.go           相册保存、文章内嵌相册同步、公开相册接口
│   ├── memberGalleryController.go     成员独立相册管理
│   ├── memberController.go            成员中心:我的文章、标签、头像预设…
│   ├── adminApiController.go          后台接口、文章保存核心逻辑
│   └── uploadController.go            七牛直传票据
├── models/                 模型与查询;base.go 选库、AutoMigrate
├── library/                配置、安装、七牛上传、预置头像清单、工具
├── middleware/             会话用户缓存、成员鉴权、gzip、访问日志
├── web/
│   ├── src/
│   │   ├── views/reader    首页 feed、文章、相册、活动、作品、成员墙、关于
│   │   ├── views/member    个人资料、写文章、美图(可能)们、我的作品
│   │   ├── views/admin     后台各管理页(含作品审核)
│   │   ├── components      GalleryFanCard、连击卡片、主题/语言切换…
│   │   ├── utils/qiniu.js        浏览器直传七牛
│   │   ├── utils/imageCompress.js 前端图片压缩(≤1MB)
│   │   ├── api/index.js    统一接口层(axios)
│   │   ├── i18n            zh.js / en.js
│   │   └── styles/reader.css
│   └── dist/               构建产物(提交)
├── tools/import*           历史活动 / 公告 / 作品导入工具(数据文件不进仓库)
├── createTable.sql         人工可读的 MySQL 建表参考
└── configs/                webconfig 模板与语言文件
```

---

## 5. 安装与启动

1. 启动时检查 `configs/webconfig.yaml` 是否存在。
2. **未安装**:照常起服务;SPA 请求 `/api/install/status` 后进入安装向导。
3. `POST /api/install` 写配置(生成 salt / session secret)→ `LoadConfig` → `Bootstrap`:
   连库、`AutoMigrate`、建运行目录、初始化存储与会话缓存、seed 管理员与示例内容,无需重启。
4. **已安装**:`main` 直接 `Bootstrap` 后进入正常路由。

数据表全部由 GORM `AutoMigrate` 维护;`createTable.sql` 仅作为 MySQL 的参考 DDL。

---

## 6. 数据模型

| 模型 | 表 | 说明 |
| --- | --- | --- |
| User | `happyblog_tblUser` | 成员/管理员;密码 `md5(明文 + salt)`;昵称、头像、一句话标签 |
| Article | `happyblog_tblArticle` | 文章:正文(Markdown/HTML)、简介、别名、独立页面、评论开关、`visibility` |
| Tags | `happyblog_tblTag` | 全站唯一标签表,文章与相册共用 |
| Album | `happyblog_tblAlbum` | **专辑**(文章合集),与照片无关 |
| Gallery | `happyblog_tblGallery` | **相册**(照片集合);`articleId=0` 为独立相册,`>0` 挂在文章下 |
| GalleryImage | `happyblog_tblGalleryImage` | 相册图片:`galleryId`、`url`、`sort` |
| GalleryTag | `happyblog_tblGalleryTag` | 相册 ↔ 标签 关联 |
| Work | `happyblog_tblWork` | 社员作品:`type`(images / audio / video)、图片数组、音频/视频地址、`authorName`(历史作者)、审核状态与意见、`claimTime`(认领时间) |
| JoinRequest | `happyblog_tblJoinRequest` | 求入伙申请:邮箱、密码摘要、被点名成员、状态、一次性验证令牌 |
| Comment | `happyblog_tblComment` | 文章评论 |
| ArticleReaction | `happyblog_tblArticleReaction` | 文章点赞 / 点踩,每人每篇一条,`like` / `dislike` 互斥 |
| ArticleGift | `happyblog_tblArticleGift` | 文章礼物,每送一次一条,记录礼物品类 |
| Activity | `happyblog_tblActivity` | 活动:`mode`(work 作品征集 / simple 仅报名)、报名开始/截止、提交/投票截止、开始/结束时间、Markdown 正文 |
| ActivitySignup | `happyblog_tblActivitySignup` | 活动报名,每人每活动一条 |
| ActivityWork | `happyblog_tblActivityWork` | 活动作品,每人每活动一件,含封面、链接、介绍 |
| ActivityVote | `happyblog_tblActivityVote` | 每人每活动一票,可改投,不能投自己 |
| InviteCode | `happyblog_tblInviteCode` | 注册邀请码,创建者每天上限 5 个,注册成功即失效 |
| RelationArticleTags | `happyblog_tblTagRe` | 文章 ↔ 标签 关联 |
| RelationArticleAlbums | `happyblog_tblAlbumRe` | 文章 ↔ 专辑 关联 |
| Setting | `happyblog_settings` | 后台可编辑的分组键值配置 |

命名注意:**相册(Gallery)= 照片;专辑(Album)= 文章合集**。代码注释里仍残留少量「图集」旧称。

### 6.1 文章可见性

`visibility` 取值 `public | member | private`,空值按 `member` 处理(`IFNULL(NULLIF(...))` 兜底旧数据):

| 读者 | 可见范围 |
| --- | --- |
| 未登录 | `public` |
| 已登录成员 | `public` + `member` |
| 作者本人 / 管理员 | 全部,含 `private` |

所有公开查询(文章列表、详情、feed、标签、RSS、评论列表)统一经过 `ArticleViewer` 过滤,
避免某个接口漏掉条件。**关联文章的相册可见性跟随文章**,并在查询时要求文章已发布。

### 6.2 标签与相册的关系

- 文章与相册都从同一张标签表 `happyblog_tblTag` 取标签,标签只在后台统一维护。
- 关联文章的相册**不单独选标签**:文章保存时把文章标签同步给相册;清空文章标签也会清空相册标签。
- 独立相册在成员「美图(可能)们」或后台相册页从同一标签列表中选择。

### 6.3 文章互动

- 点赞 / 点踩需要登录,每人每篇只保留一条,互斥且可取消;文章详情返回**点赞人**名单,
  点踩只返回数量,永不返回点踩的人。
- 礼物需要登录,免费、可重复赠送;每送一次写一条记录,右侧操作条累计实际份数,
  底部按人汇总礼物品类(如 🌸×3)。删除文章时互动记录一并清理。

### 6.4 社员作品

- 作品分三类:`images`(图片集,1–30 张)、`audio`(音频,七牛直传)、`video`(外链)。
- 视频链接统一由 `models.ParseVideoLink` 解析:B 站(BV / av 号)、YouTube、Vimeo 与 mp4/webm
  直链返回站内 `videoEmbed`,其余站点直接拒绝;`b23.tv` 短链不支持。
- 投稿后状态为 `pending`;管理员审核为 `approved`(通过)或 `rejected`(不通过,必须填原因)。
  作者修改作品后重新回到 `pending`。
- 作品专区 `/works`、作品详情 `/work/:id` 仅登录成员可见,匿名访问返回 401。
- 首页混合流对登录成员额外混入**最近半年**(按 `createTime`)的已通过作品:图片集走相册扇形卡,
  视频/音频走文章式卡片;单条作品最多带 6 张图与 200 字简介,控制首屏流量。匿名读者的 feed
  不包含作品。
- 历史导入作品没有站点账号,用 `authorName` 展示作者姓名;作者信息返回前统一清空邮箱与角色。
- **作品认领**:`authorId=0` 的已通过作品视为无主,作品列表与详情返回 `claimable=true`。
  社员在作品卡或详情页确认「我用社员身份担保，这作品是俺的」后,`ClaimWork` 以
  `WHERE authorId = 0` 条件更新把作品归到当前账号,作者显示改为认领人昵称,并记录 `claimTime`。
  条件更新保证并发认领只有一人成功;已归属作品不再显示认领入口。

### 6.5 求入伙申请

- 成员墙每张卡片有「求 TA 拉我入伙」按钮,访客填写邮箱与密码即可提交,头像使用默认(空)。
- 申请写入 `happyblog_tblJoinRequest`,只保存 `md5(密码 + salt)` 摘要,不保存明文密码。
- 只有被点名的成员能在个人中心看到并处理:同意后向申请邮箱发送 72 小时有效的一次性验证链接;
  拒绝则结束该申请。已同意的申请可重发邮件。
- 验证链接只保存 SHA-256 摘要;验证通过时在事务里创建 `User`(角色 member、`emailVerify=1`、
  昵称取邮箱前缀、默认头像),并把申请标记为 `verified`,同时写入会话直接登录。
- 邮箱已注册、已有待处理/待验证申请、30 秒内重复提交会被拦截;验证链接过期、已使用或邮箱在
  验证前被注册都会失败。

---

## 7. 接口设计

统一返回体:

```json
{ "errNo": 0, "errMsg": "success", "data": {} }
```

`errNo`:0 成功,10 参数错误,401 未登录,404 不存在,500 服务端错误。

### 7.1 公开 / 读者

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/feed/:page` | 首页混合流:文章、相册与近半年社员作品按时间混排;第一页 20 条,之后每页 10 条;作品仅登录成员可见 |
| GET | `/api/article/list/:page` | 文章分页 |
| GET | `/api/article/info/:id` | 文章详情(含标签、专辑、本文相册、互动计数与名单) |
| GET | `/api/tags` / `/api/tag/:id/articles` | 标签与标签下文章 |
| GET | `/api/albums/:page` / `/api/album/:id` | 专辑(文章合集) |
| GET | `/api/galleries` / `/api/gallery/:id` | 相册列表 / 详情(含图片、标签) |
| GET | `/api/works/:page` / `/api/work/:id` | 作品专区 / 作品详情(**仅登录成员**,仅展示已通过审核的作品) |
| POST | `/api/auth/join-request` | 向某位成员提交入伙申请(公开) |
| GET | `/api/auth/join-verify` | 验证入伙邮件,创建账号并登录 |
| GET | `/api/activities` / `/api/activity/:id` | 活动列表 / 详情(含作品与票数) |
| GET | `/api/activity-work/:id` | 作品落地页 |
| GET | `/api/comments/article/:id` | 文章评论 |
| GET | `/api/members` | 成员墙 |
| GET | `/api/rss` | RSS 2.0(仅公开文章) |

### 7.2 认证与成员

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/auth/register` | 邀请码注册并登录 |
| POST | `/api/auth/login` / `logout` | 登录 / 退出 |
| GET | `/api/auth/me` | 当前用户 |
| POST | `/api/auth/profile` / `password` | 改资料(昵称、头像、标签)/ 改密码 |
| GET | `/api/member/tags` | 可用标签 |
| GET | `/api/member/avatar-presets` | 预置头像列表(七牛 `avatars/anime/` 前缀) |
| GET/POST | `/api/member/galleries`、`/gallery/:id`、`/gallery/save`、`/gallery/remove` | 成员相册(美图(可能)们) |
| GET/POST | `/api/member/works`、`/work/edit/:id`、`/work/save`、`/work/remove` | 我的作品:列表、编辑回显、投稿/修改、删除 |
| POST | `/api/member/work/claim` | 认领没有归属账号的历史作品 |
| GET/POST | `/api/member/join-requests`、`/join-approve`、`/join-reject` | 求入伙申请:列表、同意(发验证邮件)、拒绝 |
| POST | `/api/member/article/save`、`remove` | 我的文章 |
| POST | `/api/member/article/react` | 点赞 / 点踩 / 取消,返回最新互动数据 |
| POST | `/api/member/article/gift` | 赠送礼物,返回最新互动数据 |
| POST | `/api/member/upload` | 成员图片上传兜底(七牛直传失败时) |
| GET | `/api/member/invites`、`POST /invite/generate` | 邀请码 |
| GET | `/api/upload/token` | 七牛直传票据(成员可用) |
| POST | `/api/activity/signup` 等 | 报名、作品、投票 |

### 7.3 管理端(`/admin/api`,会话 + 管理员角色)

文章、标签、专辑、相册、活动、用户、系统配置、站点信息、图片转发的完整增删改查。
作品审核:`GET /admin/api/works`(按状态过滤)、`GET /admin/api/work/:id`、
`POST /admin/api/work/review`(通过 / 不通过 + 意见)、`POST /admin/api/work/remove`。
文章保存走统一的 `saveArticleCore`,成员与管理端复用同一套校验与副作用(标签、专辑计数、相册同步)。

---

## 8. 图片存储与上传

### 8.1 直传七牛

1. 前端 `uploadImage(file)` 先调 `/api/upload/token` 拿票据、上传地址与 CDN 域名。
2. 浏览器用 `FormData` 直接 POST 到七牛上传域名,**不经过小主机**,不消耗 frp 流量。
3. 失败时回退到后端转发上传(`/admin/api/upload`),本地存储模式也走这里。

七牛票据由 `library/qiniuupload.go` 生成,缓存 2 小时,并带 `fsizeLimit = 1MiB`。

### 8.2 前端压缩

`web/src/utils/imageCompress.js`:

- 原图 ≤1MB 原样上传;超过则用 canvas 重编码,最长边 2560,质量 0.85→0.55 逐级下降,
  必要时继续缩尺寸,直到 ≤1MiB;PNG/WebP 优先输出 WebP(保留透明通道)。
- 压缩不到 1MB、或 GIF/SVG 这类无法安全重编码的格式超过 1MB,直接报错,不发请求。
- 后端转发上传同样校验 1MiB,防止绕过前端。

### 8.3 预置头像

- 仓库根目录的 `anime_avatars_100px/` 由一次性脚本上传到七牛 `avatars/anime/<文件名>`。
- `library/anime_avatars.go` 内嵌文件名清单;`/api/member/avatar-presets` 结合 CDN 域名返回完整 URL。
- 成员在个人资料页可从预置头像中点选,或上传本地图片并用内置裁剪框拖动/缩放后上传。

### 8.4 缩略图

- 相册图片走七牛图片处理:后端 `library.ThumbURL` 为本站 CDN 图片生成
  `?imageView2/2/w/480` 地址,随相册 JSON 以 `thumbUrl` 返回;外链和本地图片该字段为空。
- `GalleryFanCard` 与相册详情页的缩略图墙优先使用 `thumbUrl`,灯箱仍加载原图,
  首页与相册页的图片流量因此降到原来的几分之一。
- 外链(如 picsum)不做处理,前端自动回退到原图地址。

---

## 9. 前端设计

### 9.1 读者端

- 首页 `/api/feed/:page` 混合流:文章卡固定 154px 行高,相册卡跨两行(约 2 倍高),
  `grid-auto-flow: dense` 回填充空隙。第一页取 20 条,之后每页 10 条;翻页按累计偏移切分,
  不会重复或遗漏。
- 登录成员的首页还会混入最近半年审核通过的作品:图片集复用相册扇形卡(悬停显示标题、作者、
  张数),视频/音频用与文章卡同款布局,只多一个类型徽标。匿名访客的 feed 不含作品。
- 相册以扇形卡片 `GalleryFanCard` 展示前 6 张,统一 `object-fit: cover`,不等比图片不变形;
  卡片加载 480px 缩略图。
- 相册详情页:标签胶囊、缩略图墙(缩略图)、灯箱(原图,方向键 / Esc)。
- 双主题(霓虹暗色 / 清爽浅色)与中英切换,存 localStorage。
- 成员墙每张卡片右上角浮着「求 TA 拉我入伙」:点击弹出邮箱 + 密码表单,提交后申请进入被点名
  成员的个人中心;弹窗使用通用 `BaseModal`,与作品认领确认共用。
- 文章可见性在前端只影响显隐,真正的约束在服务端。

### 9.2 成员中心

- 顶部导航与读者端统一(首页、活动、相册、专辑、成员墙、关于、GitHub);登录后右侧显示
  后台 / 我的空间 / 退出。会员中心页头另提供「美图(可能)们」与「年纪大了就是爱感性」
  (写文章)入口。
- 个人资料页左侧锚点子导航(个人资料 / 修改密码 / 邀请码 / 我的文章),只做页内定位;
  桌面吸顶,移动端变横向条。
- 头像:预置头像选择 + 上传裁剪(圆形取景、拖动平移、滑杆缩放,导出 320×320 JPEG)。
- 写文章页**只发布文章**:相册统一在「美图(可能)们」创建,页面仅保留入口提示。
- 美图(可能)们:独立相册的创建、编辑、排序、删除、标签、可见范围;关联文章的相册只读。
- 求入伙申请:个人中心单独一栏,按状态展示待处理 / 待邮箱验证 / 已入伙 / 已拒绝;
  待处理的提供「拉兄弟一把」「阁下是哪位」,已同意的提供「重发验证邮件」。

### 9.3 管理端

- Element Plus 与它的样式只在进入 `/admin` 时动态加载(`adminUi.js`),读者端首屏不携带,
  冷启动因此少约 300KB;`el-config-provider` 也随管理端布局挂载。
- Element Plus,菜单:仪表盘、文章、标签、专辑、相册、活动、用户、设置。
- 文章编辑器支持 Markdown / 富文本切换、头图、专辑、标签、可见范围、评论开关。
- 管理员可在文章编辑器内顺手创建关联相册(成员侧不提供该入口)。

### 9.4 国际化与主题

- `web/src/i18n/{zh,en}.js` 覆盖界面文案,不翻译内容。
- 主题通过 `html[data-theme]` + CSS 变量切换,组件统一使用 `--fg / --card / --border / --accent` 等变量。

### 9.5 作品专区

- `/works`:仅登录成员可进,卡片网格展示封面(图片集取第一张)、类型徽标、标题、作者与日期;
  无主作品卡片右上角显示「认领」,确认担保文案后直接归属当前社员。
- `/work/:id`:作品标题、作者、类型徽标与 `WorkMedia`(图片集格子 / 音频播放器 / 视频 iframe),
  下方是 Markdown 作品介绍;无主作品在头部显示认领按钮。
- 成员中心「我的作品」支持投稿、编辑、删除;编辑图片集上限 30 张,音频上限 10MB(七牛直传),
  视频只收可解析的外链。
- 管理端作品页默认展示待审核,可通过 / 不通过(必须填原因),也可直接删除。

---

## 10. 活动:报名、作品、投票

活动分两种形式,由 `mode` 区分:

- `work`(作品征集):报名期 → 征集期 → 投票期。
- `simple`(仅报名参与):报名期 → 活动开始/结束,适用于户外活动、观影会等,不启用作品与投票。

`status` 由管理员设置:`normal` 正常流转;`flaked`(被鸽了)、`postponed`(无限延期)
为锁定状态,阶段不再随时间流转,也不能报名、投稿或投票,时间线卡片右上角显示红色印章。

1. **报名期**:登录成员报名,提交截止前且未交作品(或仅报名活动在报名截止前)可以取消。
2. **提交期**(仅 work):每人每活动一件作品(标题、封面、链接、介绍),提交后可修改,拿到票或截止后锁定。
3. **投票期**(仅 work):每人每活动一票,可改投,不能投自己;票数最高者标记为「票选第一」。
4. 每件作品有独立落地页 `/activity-work/:id`,便于分享。
5. 历史活动迁移:作品可用 `authorName` 直接展示作者姓名(不要求站点账号),
   `baseVotes` 记录迁移前的票数,展示时与站内投票相加;导入作品使用负 `userId`,
   避免与成员作品争用「每人一件」的唯一键。迁移作品的封面图上传七牛,
   以 CDN 地址保存。

时间字段:`signupStart`(留空取创建时间)、`signupEnd`(留空取活动开始)、`submitEnd`/`voteEnd`
(仅 work,按 7 天兜底)、`startTime`、`endTime`(simple 的活动结束,留空等于开始)。

状态由时间推导,不额外存状态机字段:
`upcoming`(报名未开始) / `signup` / `submit` / `vote` / `waiting`(报名结束待开始,simple) /
`ongoing`(进行中,simple) / `ended`。

读者端活动和详情接口附带 `phase` 与 `stages`(每段的起止时间),前端据此渲染阶段进度条;
活动详情页同时突出展示活动开始日期与地点,simple 活动额外展示结束时间。

---

## 11. 关键设计决策

- **单二进制 + 内嵌前端**:下载即运行;`web/dist` 提交进仓库,无 Node 环境也能 `go build`。
- **SQLite 默认 + 纯 Go 驱动**:免外置数据库、免 CGO,交叉编译简单。
- **图片直传 + CDN**:小主机与 frp 隧道不适合扛图片流量,上传与访问都绕开主机。
- **前端压缩到 1MB**:兼顾画质、上传速度与首页加载;服务端票据与转发接口双重兜底。
- **管理端依赖按路由加载**:Element Plus 只在 `/admin` 首次进入时注册,Quill 由 Rollup 自动分包,
  两者都不再进入读者端入口;首屏冷启动从约 551KB 降到约 205KB。
- **图片缩略图**:列表和缩略图墙用 480px 缩略图,灯箱才拉原图,七牛 CDN 流量随之下降。
- **可见性集中在查询层**:`ArticleViewer` + `visibilityCond`,避免接口各自为政。
- **相册与文章共用标签**:减少一套标签管理;关联相册自动继承文章标签。
- **成员与管理员共用保存逻辑**:`saveArticleCore` 统一校验与副作用,差异只在权限。
- **首页混合流用 dense 网格**:保持时间序的同时减少空洞;窄屏退化为单列。
- **作品只混入登录成员的 feed**:作品是社员内容,匿名首页不暴露;只取最近半年,并对图片数量与
  简介长度做裁剪,避免首屏流量被作品图集拉高。
- **首页第一页 20 条、之后每页 10 条**:首屏一次给足内容,减少翻页;后续页保持轻量。
- **入伙先由成员同意,再用邮箱验证**:申请阶段不建账号;验证通过才创建 `User` 并登录,
  避免无效账号堆积,也让被点名的成员承担第一道把关。
- **作品认领直接归属**:按需求不做冒领复核,用条件更新保证并发安全;归属后作者显示改为认领人昵称。

---

## 12. 已知限制与后续方向

- 相册标签不进公开的标签聚合页(标签页目前只列文章)。
- 作品不参与标签、专辑与 RSS,只在作品专区与首页混合流中出现。
- 首页相册卡不显示标签;相册标签只在详情页、成员列表与后台可见。
- 预置头像清单内嵌在二进制里,新增头像需要重新发布。
- 图片压缩会移除 EXIF(含拍摄方向),必要时可改为保留方向处理后压缩。
- 静态资源目前由 Go 直接托管,后续可整体上七牛/对象存储进一步降低隧道流量。
