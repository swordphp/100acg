# 小主机服务器环境说明

> 记录时间：2026-12-09
> 适用对象：锐捷 RG-Rain305W 小主机（Ubuntu 24.04.5 LTS）
> 本文档描述服务器基础设施，与博客项目本身无关，后续开发社团网站时可直接参考。

---

## 1. 概览

| 项目 | 内容 |
|---|---|
| 主机 | 锐捷 RG-Rain305W |
| CPU | Intel Pentium 4405U（双核四线程） |
| 内存 | 4 GB 板载 |
| 系统盘 | 32 GB eMMC |
| 数据盘 | 320 GB 机械硬盘（ext4，挂载 `/data`） |
| 操作系统 | Ubuntu 24.04.5 LTS Server |
| 内核 | 6.8.0-155-generic |
| 时区 | Asia/Shanghai |
| 用途 | 自建服务（Go 应用 + SQLite），对外提供社团网站 |
| 公网域名 | `100acg.cc` |

---

## 2. 网络拓扑

小主机所在环境无法通过办公网络准入，因此**不接办公网**，而是通过两层链路联网：

```
                    ┌──────────────┐
   移动数据(4G/5G)  │   OPPO 手机   │
   ────────────────►│  USB 网络共享 │
                    └──────┬───────┘
                           │ USB (rndis_host)
                           ▼
   ┌──────────────┐   ┌──────────────┐
   │  Windows PC  │   │    小主机     │
   │  Wi-Fi 办公网 │   │  Ubuntu 24.04│
   │      │       │   │              │
   │      ▼       │   │              │
   │  USB 网卡     │───│ enp2s0       │  ← 管理链路（网线直连）
   │ 192.168.137.1│   │ 192.168.137.2│
   └──────────────┘   └──────────────┘
       Windows ICS 共享（备用出口）
```

### 2.1 管理链路

- 网线：Windows 电脑的 USB 网卡 ↔ 小主机板载网卡 `enp2s0`
- 小主机静态地址 `192.168.137.2/24`，网关 `192.168.137.1`（Windows ICS 网段）
- 这条链路只用于 SSH 管理，出口优先级最低

### 2.2 外网出口

| 优先级 | 接口 | 方式 | 路由 metric |
|---|---|---|---|
| 主 | 手机 USB 共享（`enx<MAC>`） | DHCP，动态 IP | 100 |
| 备 | `enp2s0` + Windows ICS | 静态，预留 | 1000 |

- **主出口是手机移动数据**，已确认手机未连办公 Wi-Fi，隧道流量不经过公司网络
- 手机共享网卡的 MAC 每次连接都可能变，因此 netplan 用**驱动名 `rndis_host` 匹配**，不写死接口名
- **DNS 必须用公共 DNS**（223.5.5.5 / 119.29.29.29），因为 ICS 自带的 DNS 代理被 Windows 防火墙拦截（网络类型为「公用」）

### 2.3 netplan 配置

文件：`/etc/netplan/01-netcfg.yaml`

```yaml
network:
  version: 2
  renderer: networkd
  ethernets:
    enp2s0:
      dhcp4: false
      addresses: [192.168.137.2/24]
      routes:
        - to: default
          via: 192.168.137.1
          metric: 1000
      nameservers:
        addresses: [223.5.5.5, 119.29.29.29]
      optional: true
    phone-tether:
      match:
        driver: rndis_host
      dhcp4: true
      dhcp4-overrides:
        route-metric: 100
      optional: true
```

修改后执行 `sudo netplan apply`（注意：会短暂断开 SSH）。

---

## 3. 访问方式

```bash
ssh acg@192.168.137.2
```

- 用户名 `acg`
- 已配置本机 ED25519 公钥，**免密登录**
- **已开启免密 sudo**（`/etc/sudoers.d/010-acg-nopasswd`），后续维护无需反复输密码

---

## 4. 磁盘布局

| 挂载点 | 设备 | 容量 | 说明 |
|---|---|---|---|
| `/` | `/dev/ubuntu-vg/ubuntu-lv` | 27 G | 原为 13.6 G，已用 LVM 空闲空间扩展 |
| `/data` | `/dev/sda1` | 293 G | 机械硬盘，ext4，fstab 用 `nofail` |

- 扩展根分区：`lvextend -l +100%FREE /dev/ubuntu-vg/ubuntu-lv` + 在线 `resize2fs`
- 数据盘写入 `/etc/fstab` 使用 UUID 挂载，带 `nofail`，机械盘缺失时系统仍可启动

**建议**：应用数据、SQLite 数据库文件、上传文件都放 `/data`，不要放 `/tmp` 或 `/home`。

---

## 5. 已安装软件

| 软件 | 说明 |
|---|---|
| curl / wget / git / rsync | 基础工具 |
| htop / lm-sensors / smartmontools | 监控与磁盘健康 |
| python3 | 用于临时静态服务 |
| acme.sh 3.1.8 | Let's Encrypt 证书签发与续期 |
| natfrp-service (SakuraFrp) | 内网穿透客户端 |

### apt 源

已切换为清华镜像（`/etc/apt/sources.list.d/ubuntu.sources`）：

```
https://mirrors.tuna.tsinghua.edu.cn/ubuntu/
```

---

## 6. SakuraFrp 内网穿透

### 6.1 安装信息

| 项目 | 值 |
|---|---|
| systemd 服务 | `natfrp.service` |
| 运行用户 | `natfrp`（nologin 系统用户） |
| 配置文件 | `/etc/natfrp/config.json`（含访问密钥、远程管理密钥） |
| 程序目录 | `/home/natfrp/`（`natfrp-service` + `frpc`） |
| WebUI | `127.0.0.1:7102`（仅本机） |

管理入口：

- 隧道管理：https://www.natfrp.com/tunnel/
- 远程管理与启动：https://www.natfrp.com/remote/v2

### 6.2 当前隧道

| 项目 | 值 |
|---|---|
| 隧道 ID | `30107629` |
| 类型 | HTTPS |
| 绑定域名 | `100acg.cc` |
| 本地后端 | `127.0.0.1:8080` |
| 节点 | `frp-few.com`（36.235.182.225） |
| 开机自启 | 已开启（`config.json` 的 `auto_start_tunnels`） |

### 6.3 DNS

在阿里云（hichina DNS）配置了一条 CNAME：

```
100acg.cc  →  frp-few.com
```

节点域名必须与隧道所在节点一致；换节点就要同步改这条 CNAME。

---

## 7. HTTPS 证书

### 7.1 为什么不能靠 natfrp 自动签

SakuraFrp 的「自动 HTTPS」只对**它自己的 `nyat.app` 子域名**下发真证书。使用**自定义域名**时，选「自动」只会让 frpc 现场生成一张**自签证书**，浏览器会报证书错误。

因此必须自己提供证书文件。

### 7.2 签发方式

- 工具：**acme.sh 3.1.8**
- CA：**Let's Encrypt**
- 验证方式：**DNS-01**，通过阿里云 RAM AccessKey 自动写入 `_acme-challenge` TXT 记录
- 密钥长度：ec-384
- 覆盖域名：`100acg.cc`、`*.100acg.cc`（泛域名，以后加子域无需重签）

签发命令（密钥从 `~/.aliyun.env` 读取）：

```bash
. ~/.aliyun.env; export Ali_Key Ali_Secret
~/.acme.sh/acme.sh --issue --dns dns_ali \
  -d 100acg.cc -d "*.100acg.cc" \
  --keylength ec-384 --dnssleep 30
```

> 注意：阿里云 RAM 用户必须被授予 `AliyunDNSFullAccess`，否则会报
> `Forbidden.RAM` / `alidns:DescribeDomainRecords` 拒绝。

### 7.3 证书落地位置（关键坑）

frpc 的工作目录**不是** `/etc/natfrp`，而是：

```
/etc/natfrp/FrpcWorkingDirectory
```

（launcher 把配置里的占位符当成字面量，直接创建了这个同名目录。）

证书必须放到这里：

| 文件 | 权限 | 属主 |
|---|---|---|
| `/etc/natfrp/FrpcWorkingDirectory/100acg.cc.crt` | 600 | `natfrp:natfrp` |
| `/etc/natfrp/FrpcWorkingDirectory/100acg.cc.key` | 600 | `natfrp:natfrp` |

`.crt` 必须是**完整证书链**（fullchain）。

**判断是否生效**，看 `journalctl -u natfrp.service`：

- 成功：`已为 100acg.cc 加载证书 [CN = 100acg.cc, 2026-12-09 - 2027-03-09]`
- 失败：`已为 100acg.cc 生成自签证书` ← 说明证书文件没放对位置

### 7.4 自动续期

- cron（acg 用户）：`17 3 * * * /home/acg/.acme.sh/acme.sh --cron --home /home/acg/.acme.sh`
- 续期成功后触发 `--reloadcmd` → `/home/acg/sync-natfrp-cert.sh`
- 该脚本负责：拷贝证书到 `FrpcWorkingDirectory` → 重启 `natfrp.service`

同步脚本内容：

```bash
#!/bin/bash
set -e
SRC=/home/acg/certs
DST=/etc/natfrp/FrpcWorkingDirectory
DOMAIN=100acg.cc

sudo install -d -o natfrp -g natfrp -m 755 "$DST"
sudo install -o natfrp -g natfrp -m 600 "$SRC/$DOMAIN.crt" "$DST/$DOMAIN.crt"
sudo install -o natfrp -g natfrp -m 600 "$SRC/$DOMAIN.key" "$DST/$DOMAIN.key"
sudo systemctl restart natfrp.service
```

手动触发一次同步：`/home/acg/sync-natfrp-cert.sh`

---

## 8. 当前站点状态

临时静态页，用于占位：

| 项目 | 值 |
|---|---|
| 目录 | `/tmp/www/` |
| 文件 | `index.html`、`logo.png` |
| 服务 | `python3 -m http.server 8080 --bind 127.0.0.1` |
| 访问 | https://100acg.cc |

⚠️ **临时性质**：该服务不是 systemd 服务，**小主机重启后消失**，`/tmp` 也可能被清理。

页面内容：社团 logo + 一句话介绍，深色背景粉色卡片，移动端自适应。

---

## 9. 已知问题与排查

| 现象 | 原因 | 处理 |
|---|---|---|
| `http://100acg.cc` 返回 503 | 只建了 HTTPS 隧道，没有 HTTP 隧道 | 隧道设置里打开「创建 HTTP 重定向」，或手动访问 https:// |
| `www.100acg.cc` 打不开 | 没有该子域的解析记录 | 阿里云加 CNAME：`www` → `frp-few.com`，隧道绑定域名里加 `www.100acg.cc` |
| 浏览器提示证书错误 | frpc 用了自签证书 | 检查证书是否在 `FrpcWorkingDirectory`，看日志是「加载」还是「生成自签」 |
| 小主机重启后没有网 | netplan 配置丢失 / 手机未插 | 检查 `/etc/netplan/01-netcfg.yaml`；重插手机 USB |
| DNS 解析失败但能 ping 通 | 用了 ICS 的 DNS 代理 | 改用 223.5.5.5 / 119.29.29.29 |
| 隧道不在线 | 未启动或未设开机自启 | 到 https://www.natfrp.com/remote/v2 启动，并勾选自启 |

常用排查命令：

```bash
ip -br a; ip r                      # 网卡与路由
systemctl status natfrp.service     # 隧道服务
journalctl -u natfrp.service -n 30  # 隧道日志
sudo ss -ltnp                       # 本地监听端口
curl -I https://100acg.cc           # 外网连通性
```

---

## 10. 待办与后续

- [ ] 用 Go 应用替换临时静态服务（监听 `127.0.0.1:8080`，隧道不用改）
- [ ] 把服务做成 systemd 单元，实现开机自启
- [ ] 应用数据放 `/data`，SQLite 建议开启 WAL 模式、`synchronous=NORMAL`
- [ ] 考虑给 `www.100acg.cc` 加解析与绑定
- [ ] 轮换阿里云 AccessKey（当前密钥曾在聊天中明文出现过）

---

## 11. 凭据存放位置

> 本文档**不记录任何明文密钥**，仅说明位置。

| 凭据 | 位置 | 权限 |
|---|---|---|
| 阿里云 RAM AccessKey | `~/.aliyun.env`（acg 用户） | 600 |
| 同上（acme.sh 副本） | `~/.acme.sh/account.conf` | 600 |
| SakuraFrp 访问密钥 / 远程管理密钥 | `/etc/natfrp/config.json` | 600 |
| natfrp WebUI 密码 | `/etc/natfrp/config.json`（`webui_pass`） | 600 |
| SSH 私钥 | 本地 Windows 用户 `~/.ssh/` | — |

建议：阿里云 RAM 用户只授权 `AliyunDNSFullAccess`，不要给更多权限。

---

## 12. 数据库每日备份

2026-12-16 起，小主机每天自动备份 SQLite 数据库，本地与七牛各留 7 份。

| 项目 | 值 |
|---|---|
| 定时 | `100acg-backup.timer`，每天 03:30（`Persistent=true`，关机错过会补跑） |
| 服务 | `100acg-backup.service`（oneshot，`User=acg`） |
| 脚本 | `/data/100acg/scripts/backup_db.py`（仓库 `deploy/backup_db.py`） |
| 本地 | `/data/100acg/backups/db/happyblog-YYYYMMDD.db.gz`，保留 7 份 |
| 云端 | 七牛桶 `100acg`（华南-广东）前缀 `backup/db/`，保留 7 份 |
| 日志 | `/data/100acg/backups/backup.log` |

- 七牛 AK/SK 运行时从 `/data/100acg/configs/webconfig.yaml` 的 `qiniuoss` 段读取，**脚本和 systemd unit 里都没有密钥**。
- 桶是**私有**的，匿名访问返回 `401 download token not specified`；取回备份请用七牛控制台或带签名的链接。
- 快照走 SQLite 在线备份 API，备份时站点不用停；上传后会回查云端文件大小是否与本地一致。

常用命令：

```bash
systemctl list-timers 100acg-backup.timer       # 下次运行时间
sudo systemctl start 100acg-backup.service      # 立刻备份一次
journalctl -u 100acg-backup.service -n 30 --no-pager
```

还原步骤见仓库 `deploy/README.md` 的「0.1 每日数据库备份」。
