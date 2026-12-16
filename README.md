<div align="center">

# 100ACG

**动漫社团的对外网站 —— 单个 Go 二进制,下载、运行、浏览器里完成安装即可。**

基于 [HappyBlog](https://github.com/swordphp/happyblog) 改造而来。无需外置数据库、无需 CGO、无需手写配置。默认用 SQLite(可选 MySQL/MariaDB),读者端与后台管理(Vue 3 + Element Plus)全部 `go:embed` 内嵌进二进制。

English · [中文](README.zh-CN.md)

[![license](https://img.shields.io/github/license/swordphp/100acg)](LICENSE)
[![stars](https://img.shields.io/github/stars/swordphp/100acg?style=social)](https://github.com/swordphp/100acg/stargazers)

</div>

## 这是什么 / What is this

100ACG 是一个动漫社团的对外网站,用于发布社团动态、成员介绍、作品文章等内容。它 fork 自 [HappyBlog](https://github.com/swordphp/happyblog),继承了后者的全部能力:

- **一个文件就能部署。** `CGO_ENABLED=0` 纯 Go 编译,交叉编译出 Linux / macOS / Windows(amd64 & arm64)单文件,前端经 `go:embed` 一并内嵌。
- **零数据库配置。** 内置纯 Go 的 SQLite,什么都不用装;以后需要再换 MySQL/MariaDB。
- **图形化安装向导。** 不用手写 YAML,填个表单自动生成密钥、建管理员,全程无需重启。
- **读者端 + 后台一套 SPA。** 全站 Vue 3,后台 Element Plus;支持 Markdown **和**富文本编辑;标签、专辑、相册、图片上传(本地/七牛)、RSS、对外只读 API。
- **中英双语界面。** 内置 vue-i18n 一键切换。

## 快速开始

### 方式一 —— 下载二进制(最简单)

从 [Releases](https://github.com/swordphp/100acg/releases/latest) 下载对应系统的压缩包,解压后运行:

```bash
./happyblog            # Windows: happyblog.exe
```

浏览器打开 http://localhost:8888 完成安装向导即可。

### 方式二 —— Docker(一行启动)

```bash
docker compose up -d
```

打开 http://localhost:8888。所有数据(SQLite 库、配置、上传、日志)持久化在命名卷里。想用 MySQL/MariaDB:`docker compose -f docker-compose.mysql.yml up -d`。

### 方式三 —— 源码构建

需要 Go 1.26+ 和 Node 22+(Node 仅用于构建前端,产物已提交在 `web/dist`):

```bash
make all               # 构建前端 + 编译二进制
./happyblog
```

## 部署

- **自己的 VPS(systemd)**:拷贝二进制,放入 [`deploy/happyblog.service`](deploy/happyblog.service),`systemctl enable --now happyblog`。完整步骤见 [deploy/](deploy/README.md)。
- **Render**:仓库自带 [`render.yaml`](render.yaml)。数据持久化需付费档(starter+),free 档适合试跑。
- **Railway**:仓库自带 [`railway.json`](railway.json);记得加一个挂载到 `/data` 的 Volume。见 [deploy/](deploy/README.md)。
- **Fly.io**:仓库自带 [`fly.toml`](fly.toml)。详见 [deploy/](deploy/README.md)。

端口默认 `:8888`,设置了 `PORT` 则用它(Render/Railway/Fly 会自动注入)。

## 功能

- 读者端双主题:**霓虹赛博(暗)** / **清爽日系(浅)**,右上角一键切换,选择保存在本地
- 社团成员注册:必须使用社团成员生成的**邀请码**;每人每天可生成 5 个,注册成功后即失效;成员可投稿、可评论。也可以直接在成员墙点「求 TA 拉我入伙」提交申请,对方同意并完成邮箱验证后成为社员
- 图片**浏览器直传七牛云**:上传与访问都不经过服务器(省隧道流量),后台可切回本地存储;超过 1MB 的图片上传前会在浏览器里自动压缩,服务端与七牛票据同时限制单张 ≤1MB
- **活动纵向时间轴**:近期预告 / 往期回顾,支持封面、地点与 Markdown 正文;在线报名、作品提交与成员投票,每件作品有独立详情落地页
- **成员墙**:趣味头像、外号(昵称)与一句话个人标签
- 文章支持 Markdown **或**富文本(Quill)编辑,草稿、独立页面、别名、SEO 字段;支持**公开 / 仅社团成员(默认)/ 私密**三种可见范围
- **相册**:扇形照片卡片展示,可创建独立相册,管理员也可在发文章时直接创建关联相册;成员在「我的空间 → 美图(可能)们」单独建相册,不用先写文章;相册与文章共用同一套标签(关联文章的相册自动跟随文章标签,独立相册从同一标签列表选择);图片比例不限,统一裁切填充不变形;详情页支持缩略图墙与灯箱浏览
- **社员作品专区**:成员可投稿图片集、视频(支持 B 站 / YouTube / Vimeo / mp4 直链)与音频,管理员审核通过后在作品区展示;历史作品支持用作者姓名展示,不要求作者有站点账号;没有归属账号的历史作品可由社员在作品卡上认领
- **首页混合流**:文章卡片、相册扇形卡与社员作品按时间混排;登录成员还能看到最近半年审核通过的作品(图片集用扇形卡,视频/音频用文章卡),第一页 20 条、之后每页 10 条
- 标签(多对多)、专辑(一对多)及文章计数实时维护
- 对外只读 API + RSS 2.0 订阅
- 读者端页头可配置 GitHub 链接
- 中英双语界面,持久化到 localStorage
- SQLite(默认)/ MySQL / MariaDB,自动建表迁移
- 视觉细节:拍立得相框、胶带贴纸、波浪分隔线、果冻回弹悬停、首页彩虹猫动画

## 对外 API

统一返回体:`{ "errNo": 0, "errMsg": "success", "data": ... }`,只暴露已发布 / 可见内容。文章与相册会按读者身份过滤:未登录仅能看到 `public`,登录成员可见 `public` + `member`,`private` 仅作者本人与管理员可见。作品专区与作品详情只对登录成员开放,匿名访问返回 401。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/feed/:page` | 首页混合流:可见文章、相册与近半年社员作品按时间混排(第一页 20 条,之后每页 10 条;作品仅登录成员可见) |
| GET | `/api/article/list/:page` | 可见文章分页(每页 10 条) |
| GET | `/api/article/info/:id` | 单篇可见文章(含标签、专辑、相册) |
| GET | `/api/works/:page` | 作品专区(仅登录成员;图片集 / 视频 / 音频,已审核通过) |
| GET | `/api/work/:id` | 作品详情(仅登录成员) |
| POST | `/api/member/work/claim` | 认领没有归属账号的历史作品(仅成员) |
| POST | `/api/auth/join-request` | 向某位成员提交入伙申请(公开) |
| GET | `/api/auth/join-verify` | 验证入伙邮件并登录 |
| GET | `/api/tags` | 全部标签 |
| GET | `/api/tag/:id/articles` | 某标签下的可见文章 |
| GET | `/api/albums/:page` | 公开专辑分页 |
| GET | `/api/album/:id` | 单个公开专辑及其文章 |
| GET | `/api/galleries` | 可见相册列表(可带 `?limit=` 限制条数) |
| GET | `/api/gallery/:id` | 单个可见相册(含图片) |
| GET | `/api/activities` | 活动列表(前端拆分为预告/回顾) |
| GET | `/api/activity/:id` | 单个活动详情(含作品与票数) |
| GET | `/api/activity-work/:id` | 单个活动作品详情(作品落地页) |
| GET | `/api/comments/article/:id` | 文章评论(文章不可见时返回空列表) |
| GET | `/api/members` | 成员墙(昵称/头像/一句话标签) |
| GET | `/api/rss` | RSS 2.0 订阅(仅公开文章) |

## 本地开发

```bash
cd web && npm run dev     # Vite 开发服务器 :5173(已代理 /api、/admin/api 到 :8888)
go run .                  # 后端 :8888
```

架构见 [设计文档](design.md)。欢迎提 issue 和 PR。

## 许可证

[MIT](LICENSE)
