#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
100ACG 数据库每日备份

做四件事:
  1. 用 SQLite 在线备份 API 把正在使用的 happyblog.db 快照到本地(WAL 里的数据一并落盘);
  2. gzip 压缩,本地保留最近 7 份;
  3. 上传到七牛云存储桶(默认 100acg,华南-广东 / upload-z2)的 backup/db/ 前缀下;
  4. 云端同样只留最近 7 份,更早的删掉。

AK / SK 不写在脚本里,运行时从站点配置 configs/webconfig.yaml 的 qiniuoss 段读取。
桶是私有的:对象没有公开访问地址,要下载得在七牛控制台或用带签名的链接。

用法:
    python3 backup_db.py            # 正常备份
    python3 backup_db.py --local    # 只做本地快照,不上传(排查用)

环境变量(都有默认值,一般不用改):
    ACBG_DB         数据库路径           默认 /data/100acg/happyblog.db
    ACBG_CONF       站点配置文件         默认 /data/100acg/configs/webconfig.yaml
    ACBG_LOCAL_DIR  本地备份目录         默认 /data/100acg/backups/db
    ACBG_BUCKET     七牛存储桶           默认 100acg
    ACBG_ZONE       七牛机房             默认 ZoneHuanan(华南-广东)
    ACBG_PREFIX     云端前缀             默认 backup/db/
    ACBG_KEEP       保留份数             默认 7
    ACBG_LOG        日志文件             默认 /data/100acg/backups/backup.log
"""

import base64
import datetime
import gzip
import hashlib
import hmac
import json
import os
import re
import shutil
import sqlite3
import sys
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

DB_PATH = os.environ.get("ACBG_DB", "/data/100acg/happyblog.db")
CONF_PATH = os.environ.get("ACBG_CONF", "/data/100acg/configs/webconfig.yaml")
LOCAL_DIR = os.environ.get("ACBG_LOCAL_DIR", "/data/100acg/backups/db")
BUCKET = os.environ.get("ACBG_BUCKET", "100acg")
ZONE = os.environ.get("ACBG_ZONE", "ZoneHuanan")
PREFIX = os.environ.get("ACBG_PREFIX", "backup/db/")
KEEP = int(os.environ.get("ACBG_KEEP", "7"))
LOG_PATH = os.environ.get("ACBG_LOG", "/data/100acg/backups/backup.log")

# 七牛各机房的上传入口
UP_HOSTS = {
    "ZoneHuadong": "upload-z0.qiniup.com",
    "ZoneHuabei": "upload-z1.qiniup.com",
    "ZoneHuanan": "upload-z2.qiniup.com",
    "ZoneBeimei": "upload-na0.qiniup.com",
    "ZoneXinjiapo": "upload-as0.qiniup.com",
}

BACKUP_NAME_RE = re.compile(r"^happyblog-(\d{8})\.db\.gz$")


def log(message: str) -> None:
    """同时写日志文件和标准输出,systemd 里两边都能看到。"""
    line = f"[{datetime.datetime.now():%Y-%m-%d %H:%M:%S}] {message}"
    print(line, flush=True)
    try:
        os.makedirs(os.path.dirname(LOG_PATH), exist_ok=True)
        with open(LOG_PATH, "a", encoding="utf-8") as fh:
            fh.write(line + "\n")
    except OSError as exc:  # 日志写不进去不影响备份本身
        print(f"日志写入失败: {exc}", file=sys.stderr)


def fail(message: str) -> None:
    log("ERROR " + message)
    sys.exit(1)


def urlsafe_b64(data: bytes) -> str:
    """七牛的签名用 URL 安全的 base64,并保留 padding。"""
    return base64.urlsafe_b64encode(data).decode()


def load_qiniu_conf() -> tuple[str, str]:
    """从站点配置里取 AK / SK;配置缺失直接失败,避免静默跳过上传。"""
    try:
        import yaml  # 站点依赖里已有 PyYAML
    except ImportError:  # 极端情况下退回极简解析
        return load_qiniu_conf_by_hand()
    with open(CONF_PATH, encoding="utf-8") as fh:
        conf = yaml.safe_load(fh) or {}
    section = conf.get("qiniuoss") or conf.get("qiniuOSS") or {}
    ak = str(section.get("ak") or "").strip()
    sk = str(section.get("sk") or "").strip()
    if not ak or not sk:
        fail(f"配置 {CONF_PATH} 里没有 qiniuoss.ak / qiniuoss.sk")
    return ak, sk


def load_qiniu_conf_by_hand() -> tuple[str, str]:
    """不依赖 PyYAML 时的兜底:只解析 qiniuoss 段里的 ak / sk。"""
    ak = sk = ""
    in_section = False
    with open(CONF_PATH, encoding="utf-8") as fh:
        for raw in fh:
            if re.match(r"^\S", raw):
                in_section = raw.strip().lower().startswith("qiniuoss:")
                continue
            if not in_section:
                continue
            matched = re.match(r"^\s+(ak|sk)\s*:\s*(.+?)\s*$", raw)
            if matched:
                value = matched.group(2).strip().strip("'\"")
                if matched.group(1) == "ak":
                    ak = value
                else:
                    sk = value
    if not ak or not sk:
        fail(f"配置 {CONF_PATH} 里没有 qiniuoss.ak / qiniuoss.sk")
    return ak, sk


def sign_qbox(ak: str, sk: str, path: str) -> str:
    """管理类接口(QBox)的签名:对 "路径\\n" 做 HMAC-SHA1。"""
    digest = hmac.new(sk.encode(), (path + "\n").encode(), hashlib.sha1).digest()
    return f"QBox {ak}:{urlsafe_b64(digest)}"


def upload_token(ak: str, sk: str, key: str) -> str:
    """上传凭证 = ak:sign:编码后的策略;签名对「编码后的策略」再算一次 HMAC。"""
    policy = {
        "scope": f"{BUCKET}:{key}",
        "deadline": int(time.time()) + 3600,
        "insertOnly": 0,  # 同一天重跑允许覆盖
    }
    encoded = urlsafe_b64(json.dumps(policy, separators=(",", ":")).encode())
    digest = hmac.new(sk.encode(), encoded.encode(), hashlib.sha1).digest()
    return f"{ak}:{urlsafe_b64(digest)}:{encoded}"


def snapshot_db(target: str) -> None:
    """用 SQLite 在线备份 API 取一致性快照,服务不用停机。"""
    src = sqlite3.connect(f"file:{DB_PATH}?mode=ro", uri=True, timeout=30)
    try:
        dst = sqlite3.connect(target)
        try:
            src.backup(dst)
        finally:
            dst.close()
    finally:
        src.close()
    check = sqlite3.connect(f"file:{target}?mode=ro", uri=True)
    try:
        status = check.execute("pragma integrity_check").fetchone()[0]
    finally:
        check.close()
    if status != "ok":
        fail(f"备份文件完整性检查失败: {status}")


def upload_object(ak: str, sk: str, key: str, file_path: str) -> None:
    """表单上传到七牛;失败抛异常,由调用方决定是否算本次备份失败。"""
    host = UP_HOSTS.get(ZONE, UP_HOSTS["ZoneHuanan"])
    token = upload_token(ak, sk, key)
    boundary = uuid.uuid4().hex
    with open(file_path, "rb") as fh:
        payload = fh.read()
    parts = [
        f"--{boundary}\r\nContent-Disposition: form-data; name=\"token\"\r\n\r\n{token}\r\n".encode(),
        f"--{boundary}\r\nContent-Disposition: form-data; name=\"key\"\r\n\r\n{key}\r\n".encode(),
        (
            f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; "
            f"filename=\"{os.path.basename(file_path)}\"\r\n"
            f"Content-Type: application/gzip\r\n\r\n"
        ).encode() + payload + b"\r\n",
        f"--{boundary}--\r\n".encode(),
    ]
    request = urllib.request.Request(
        f"https://{host}/",
        data=b"".join(parts),
        method="POST",
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
    )
    with urllib.request.urlopen(request, timeout=120) as response:
        body = response.read().decode(errors="replace")
    if response.status != 200 or "\"key\"" not in body:
        raise RuntimeError(f"上传失败 HTTP {response.status}: {body[:200]}")


def stat_object(ak: str, sk: str, key: str) -> int:
    """上传后核对云端文件大小,避免「以为传上去了」。"""
    entry = urlsafe_b64(f"{BUCKET}:{key}".encode())
    path = f"/stat/{entry}"
    request = urllib.request.Request(
        "https://rs.qiniu.com" + path, headers={"Authorization": sign_qbox(ak, sk, path)}
    )
    with urllib.request.urlopen(request, timeout=30) as response:
        return int(json.loads(response.read().decode()).get("fsize", -1))


def list_remote(ak: str, sk: str) -> list[str]:
    """列出 backup/db/ 前缀下的所有对象名,自动翻页。"""
    keys: list[str] = []
    marker = ""
    while True:
        query = f"bucket={urllib.parse.quote(BUCKET)}&prefix={urllib.parse.quote(PREFIX)}&limit=1000"
        if marker:
            query += f"&marker={urllib.parse.quote(marker)}"
        path = f"/list?{query}"
        request = urllib.request.Request(
            "https://rsf.qiniu.com" + path, headers={"Authorization": sign_qbox(ak, sk, path)}
        )
        with urllib.request.urlopen(request, timeout=60) as response:
            data = json.loads(response.read().decode())
        keys.extend(item.get("key", "") for item in data.get("items") or [])
        marker = data.get("marker") or ""
        if not marker:
            return keys


def delete_remote(ak: str, sk: str, key: str) -> None:
    entry = urlsafe_b64(f"{BUCKET}:{key}".encode())
    path = f"/delete/{entry}"
    request = urllib.request.Request(
        "https://rs.qiniu.com" + path,
        method="POST",
        headers={"Authorization": sign_qbox(ak, sk, path)},
    )
    with urllib.request.urlopen(request, timeout=30):
        pass


def prune_remote(ak: str, sk: str) -> None:
    """云端只保留最近 KEEP 个每日备份;文件名不是本脚本产物的不动。"""
    ours = []
    for key in list_remote(ak, sk):
        name = key.rsplit("/", 1)[-1]
        if BACKUP_NAME_RE.match(name):
            ours.append(name)
    ours.sort(reverse=True)
    for name in ours[KEEP:]:
        try:
            delete_remote(ak, sk, PREFIX + name)
            log(f"云端删除过期备份 {PREFIX}{name}")
        except (urllib.error.URLError, OSError, RuntimeError) as exc:
            log(f"云端删除失败 {PREFIX}{name}: {exc}")


def prune_local() -> None:
    names = sorted(
        (name for name in os.listdir(LOCAL_DIR) if BACKUP_NAME_RE.match(name)), reverse=True
    )
    for name in names[KEEP:]:
        try:
            os.remove(os.path.join(LOCAL_DIR, name))
            log(f"本地删除过期备份 {name}")
        except OSError as exc:
            log(f"本地删除失败 {name}: {exc}")


def main() -> None:
    local_only = "--local" in sys.argv
    if not os.path.exists(DB_PATH):
        fail(f"数据库不存在: {DB_PATH}")

    os.makedirs(LOCAL_DIR, exist_ok=True)
    today = datetime.date.today().strftime("%Y%m%d")
    name = f"happyblog-{today}.db.gz"
    target = os.path.join(LOCAL_DIR, name)
    temp_db = os.path.join(tempfile.gettempdir(), f"happyblog-backup-{os.getpid()}.db")

    started = time.time()
    log(f"开始备份 {DB_PATH} -> {target}")
    try:
        snapshot_db(temp_db)
        with open(temp_db, "rb") as src, gzip.open(target, "wb", compresslevel=9) as dst:
            shutil.copyfileobj(src, dst)
    finally:
        if os.path.exists(temp_db):
            os.remove(temp_db)

    size = os.path.getsize(target)
    log(f"本地快照完成 {name} ({size / 1024:.0f} KB, 耗时 {time.time() - started:.1f}s)")
    prune_local()

    if local_only:
        log("--local 模式,跳过七牛上传")
        return

    ak, sk = load_qiniu_conf()
    key = PREFIX + name
    # 白天陆续有写入,压缩包比运行中的库小是正常的;这里只保证传上去的和本地一致
    upload_object(ak, sk, key, target)
    remote_size = stat_object(ak, sk, key)
    if remote_size != size:
        fail(f"云端文件大小不一致: 本地 {size} / 云端 {remote_size}")
    log(f"上传完成 {BUCKET}:{key} ({remote_size} 字节)")
    prune_remote(ak, sk)
    log(f"备份结束,本地保留 {KEEP} 份,云端保留 {KEEP} 份")


if __name__ == "__main__":
    main()
