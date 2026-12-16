# 部署 / Deploy

单文件二进制可以直接跑,也可以用下面任意一种托管方式。程序监听端口默认 `:8888`,若设置了 `PORT` 环境变量则用它(PaaS 会自动注入);设置 `HOST` 可只绑定指定网卡(如 `127.0.0.1`)。

## 0. 小主机生产部署(100acg.cc)

适用于 `docs/minipc-server.md` 描述的小主机(Ubuntu 24.04,用户 `acg`,数据盘 `/data`,SakuraFrp 隧道 `100acg.cc → 127.0.0.1:8080`)。

- **服务单元**:[`100acg.service`](100acg.service)(监听 `127.0.0.1:8080`,工作目录 `/data/100acg`)
- **一键部署**:在仓库根目录运行
  ```powershell
  powershell -ExecutionPolicy Bypass -File deploy\deploy-to-minipc.ps1
  ```
  脚本会交叉编译 Linux 二进制、停掉占用 8080 的临时静态页、上传并启动 systemd 服务。

手动步骤等价于:

```bash
# 本机交叉编译
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o build/happyblog .

# 上传
scp build/happyblog acg@192.168.137.2:/tmp/happyblog
scp deploy/100acg.service acg@192.168.137.2:/tmp/100acg.service

# 服务器上安装
ssh acg@192.168.137.2
sudo mkdir -p /opt/100acg /data/100acg && sudo chown -R acg:acg /data/100acg
sudo pkill -f "http.server 8080" || true          # 停掉旧的临时静态页
sudo install -o acg -g acg -m 0755 /tmp/happyblog /opt/100acg/happyblog
sudo install -m 0644 /tmp/100acg.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now 100acg
```

首次访问 `https://100acg.cc` 会进入安装向导(数据/SQLite/日志都落在 `/data/100acg`)。安装后到后台「设置 → 系统配置」填写七牛与 SMTP。日志:`journalctl -u 100acg -n 50 --no-pager`。

> 注意:程序内置 SQLite 已开启 WAL + `synchronous=NORMAL`,适合机械盘。

### 0.1 每日数据库备份(本地 7 份 + 七牛 7 份)

小主机上跑一个 systemd timer,每天凌晨 3:30 把数据库快照、压缩、推到七牛存储桶 `100acg`(华南-广东),本地和云端各保留最近 7 份。

- **脚本**:[`backup_db.py`](backup_db.py) —— 用 SQLite 在线备份 API 取一致性快照(服务不用停),`pragma integrity_check` 通过后 gzip,再表单上传并回查云端文件大小。
- **定时**:[`100acg-backup.service`](100acg-backup.service) + [`100acg-backup.timer`](100acg-backup.timer)(`OnCalendar=*-*-* 03:30:00`,`Persistent=true`,关机错过会在开机后补跑)。
- **七牛的 AK/SK 不写进脚本**:运行时从 `/data/100acg/configs/webconfig.yaml` 的 `qiniuoss.ak / qiniuoss.sk` 读取,和站点共用一套密钥。

安装:

```bash
sudo install -d -o acg -g acg /data/100acg/scripts /data/100acg/backups/db
sudo install -m 0755 deploy/backup_db.py /data/100acg/scripts/backup_db.py
sudo install -m 0644 deploy/100acg-backup.service deploy/100acg-backup.timer /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now 100acg-backup.timer
```

手动跑一次 / 查看状态:

```bash
sudo systemctl start 100acg-backup.service
systemctl list-timers 100acg-backup.timer
journalctl -u 100acg-backup.service -n 30 --no-pager
```

产物:

| 位置 | 内容 |
| --- | --- |
| `/data/100acg/backups/db/happyblog-YYYYMMDD.db.gz` | 本地快照,保留 7 份 |
| `100acg:backup/db/happyblog-YYYYMMDD.db.gz` | 云端副本,保留 7 份 |
| `/data/100acg/backups/backup.log` | 运行日志 |

还原(停服务后覆盖回去,再把 `-wal` / `-shm` 删掉):

```bash
sudo systemctl stop 100acg
gunzip -c /data/100acg/backups/db/happyblog-20261216.db.gz > /tmp/restore.db
sudo install -o acg -g acg -m 0644 /tmp/restore.db /data/100acg/happyblog.db
sudo rm -f /data/100acg/happyblog.db-wal /data/100acg/happyblog.db-shm
sudo systemctl start 100acg
```

> 桶是私有的,匿名访问会返回 `401 download token not specified`;从云端取回备份请在七牛控制台下载,或自己生成带签名的链接。脚本默认不加密,所以别把桶改成公开读。

## 1. systemd(自己的 VPS / 服务器)

见 [happyblog.service](happyblog.service),文件顶部有完整安装步骤。要点:

```bash
sudo useradd --system --home /opt/happyblog --shell /usr/sbin/nologin happyblog
sudo mkdir -p /opt/happyblog && sudo cp happyblog /opt/happyblog/
sudo chown -R happyblog:happyblog /opt/happyblog
sudo cp deploy/happyblog.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now happyblog
```

数据全部落在 `/opt/happyblog`。生产环境建议前面挂 Nginx/Caddy 反代 + HTTPS。

## 2. Render

仓库里有 [`render.yaml`](../render.yaml) Blueprint,点 README 的 **Deploy to Render** 按钮即可。

- 用 Dockerfile 构建,工作目录 `/data` 挂在持久盘上。
- **持久盘需要付费实例(starter+)**;free 实例没有磁盘,重新部署会丢数据,只适合试跑。
- 端口走 Render 注入的 `$PORT`,无需手动配。

## 3. Railway

仓库里有 [`railway.json`](../railway.json)(Dockerfile 构建 + 启动命令)。Railway 的一键按钮需要你**在 Railway 后台先把本仓库发布成一个 Template**(拿到形如 `https://railway.com/deploy/xxxx` 的链接后,替换掉 README 里按钮的占位 URL)。部署时:

- 新建服务 → 从本仓库部署(会自动读 `railway.json` 用 Dockerfile 构建)。
- **加一个 Volume,挂载路径填 `/data`**(SQLite 库等数据持久化在这里)。
- 端口走 Railway 注入的 `PORT`,程序已支持。

## 4. Fly.io

仓库里有 [`fly.toml`](../fly.toml)(Dockerfile 构建 + 挂载卷 `/data`)。Fly 是命令行部署:

```bash
fly auth login
fly launch --copy-config --no-deploy          # 用本仓库的 fly.toml;app 名被占用就改
fly volumes create happyblog_data --region sin --size 1   # region 要和 fly.toml 的 primary_region 一致
fly deploy
fly open                                        # 打开后完成安装向导
```

数据持久化在挂载卷 `/data`;端口走 `fly.toml` 里的 `internal_port = 8888`。`fly.toml` 默认 `min_machines_running = 0`(闲时休眠、省额度),想避免冷启动改成 `1`。

> 说明:Render 的 `render.yaml`、Railway 的 `railway.json`、Fly 的 `fly.toml` 我都配好了;但**发布 Railway 模板**、**选 Render 付费档开持久盘**、以及 **Fly 的 `fly launch` / 建卷**都需要你用自己的账号在命令行或网页上点,这些没法代劳。
