#!/usr/bin/env bash
# 铁板神数系统 一键安装 / 升级 / 卸载（Linux + systemd）
#
#   安装或升级到最新发布：
#     curl -fsSL https://github.com/jackybig999/tbss/releases/latest/download/install.sh | sudo bash
#   指定版本：
#     curl -fsSL .../install.sh | sudo TBSS_VERSION=v1.0.0 bash
#   卸载（保留数据）/ 连数据一起删除：
#     sudo bash install.sh uninstall
#     sudo bash install.sh uninstall --purge
#
# 布局：程序 /opt/tbss/tbss；数据 /var/lib/tbss（mldata.db、liunian_14biao/、userdata.db）；
#       配置 /etc/tbss/tbss.env（0600，含 JWT_SECRET）；服务 tbss.service。
# 升级只替换程序、规则库与十四表；用户库 userdata.db 和 tbss.env 不动，升级前先做一份备份。
#
# 可用环境变量：TBSS_VERSION（默认最新）、TBSS_PORT（仅首次生成配置时生效，默认 3456）、
#   TBSS_SRC_DIR（从已解压的发布目录安装，不联网；默认自动识别脚本所在目录）、
#   TBSS_PREFIX / TBSS_DATA / TBSS_ENV_FILE（改路径）、
#   TBSS_SKIP_SERVICE=1（只部署文件，不建用户、不管理 systemd；用于容器或测试）。
set -euo pipefail

REPO="${TBSS_REPO:-jackybig999/tbss}"
PREFIX="${TBSS_PREFIX:-/opt/tbss}"
DATA="${TBSS_DATA:-/var/lib/tbss}"
ENV_FILE="${TBSS_ENV_FILE:-/etc/tbss/tbss.env}"
SVC_USER="tbss"
UNIT="/etc/systemd/system/tbss.service"
SKIP_SERVICE="${TBSS_SKIP_SERVICE:-0}"

say()  { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[警告]\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31m[错误]\033[0m %s\n' "$*" >&2; exit 1; }

need() { command -v "$1" >/dev/null 2>&1 || die "缺少命令：$1"; }

rand_hex() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }

require_root() { [ "$(id -u)" -eq 0 ] || die "请用 root 运行（前面加 sudo）"; }

stop_service() {
  [ "$SKIP_SERVICE" = 1 ] && return 0
  systemctl is-active --quiet tbss 2>/dev/null && systemctl stop tbss || true
}

do_uninstall() {
  require_root
  purge=0; [ "${1:-}" = "--purge" ] && purge=1
  if [ "$SKIP_SERVICE" != 1 ]; then
    systemctl disable --now tbss 2>/dev/null || true
    rm -f "$UNIT"
    systemctl daemon-reload || true
  fi
  rm -rf "$PREFIX"
  if [ "$purge" = 1 ]; then
    rm -rf "$DATA" "$(dirname "$ENV_FILE")"
    [ "$SKIP_SERVICE" != 1 ] && id "$SVC_USER" >/dev/null 2>&1 && userdel "$SVC_USER" || true
    say "已卸载并删除全部数据"
  else
    say "已卸载程序与服务；数据保留在 $DATA，配置保留在 $ENV_FILE"
  fi
}

# 定位发布内容：优先 TBSS_SRC_DIR / 脚本所在目录（已解压的发布包），否则联网下载。
locate_release() {
  src="${TBSS_SRC_DIR:-}"
  if [ -z "$src" ]; then
    # curl | bash 时没有脚本文件（BASH_SOURCE 为空），不做本地识别，避免误把当前目录当发布包。
    if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
      here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
      if [ -x "$here/tbss" ] && [ -d "$here/database" ]; then src="$here"; fi
    fi
  fi
  if [ -n "$src" ]; then
    [ -x "$src/tbss" ] && [ -f "$src/database/mldata.db" ] || die "$src 不是有效的发布目录（缺 tbss 或 database/mldata.db）"
    SRC="$src"; VERSION_SHOWN="本地目录 $src"
    return
  fi

  need curl; need tar; need sha256sum
  case "$(uname -m)" in
    x86_64|amd64)  arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) die "不支持的 CPU 架构：$(uname -m)（仅 amd64 / arm64）" ;;
  esac
  [ "$(uname -s)" = Linux ] || die "仅支持 Linux"

  ver="${TBSS_VERSION:-}"
  if [ -z "$ver" ]; then
    # 跟随 /releases/latest 的跳转取最新 tag，不依赖 API，不受限流影响。
    final="$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")" \
      || die "无法获取最新版本（仓库是否为私有？私有仓库请用 gh release download 取包后解压运行其中的 install.sh）"
    ver="${final##*/}"
  fi
  case "$ver" in v[0-9]*) ;; *) die "版本号应形如 v1.2.3，实际为：$ver" ;; esac

  name="tbss-${ver}-linux-${arch}.tar.gz"
  base="https://github.com/$REPO/releases/download/$ver"
  tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
  say "下载 $ver ($arch)"
  curl -fL --retry 3 -o "$tmp/$name" "$base/$name" || die "下载失败：$base/$name"
  curl -fsSL --retry 3 -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" || die "下载 SHA256SUMS 失败"
  (cd "$tmp" && grep " $name\$" SHA256SUMS | sha256sum -c -) || die "SHA256 校验失败，已中止"
  tar -C "$tmp" -xzf "$tmp/$name"
  SRC="$tmp/${name%.tar.gz}"; VERSION_SHOWN="$ver"
  [ -x "$SRC/tbss" ] || die "发布包内容异常"
}

write_env_if_missing() {
  NEW_ADMIN_PW=""
  [ -f "$ENV_FILE" ] && return 0
  port="${TBSS_PORT:-3456}"
  case "$port" in ''|*[!0-9]*) die "TBSS_PORT 必须是数字" ;; esac
  NEW_ADMIN_PW="$(rand_hex 9)"
  mkdir -p "$(dirname "$ENV_FILE")"
  umask 077
  cat > "$ENV_FILE" <<EOT
PORT=$port
DB_DIR=$DATA
JWT_SECRET=$(rand_hex 32)
ADMIN_INITIAL_PASSWORD=$NEW_ADMIN_PW
EOT
  chmod 600 "$ENV_FILE"
}

write_unit() {
  cat > "$UNIT" <<EOT
[Unit]
Description=铁板神数系统
After=network.target

[Service]
User=$SVC_USER
Group=$SVC_USER
WorkingDirectory=$DATA
EnvironmentFile=$ENV_FILE
ExecStart=$PREFIX/tbss
Restart=on-failure
RestartSec=3
TimeoutStopSec=15
LimitNOFILE=65536
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=$DATA

[Install]
WantedBy=multi-user.target
EOT
}

do_install() {
  require_root
  [ "$SKIP_SERVICE" = 1 ] || { need systemctl; [ -d /run/systemd/system ] || die "未检测到 systemd；容器/无 systemd 环境请设 TBSS_SKIP_SERVICE=1 只部署文件"; }
  need od; need install

  locate_release

  say "停止旧服务（如有）并备份用户库"
  stop_service
  mkdir -p "$PREFIX" "$DATA"
  if [ -f "$DATA/userdata.db" ]; then
    mkdir -p "$DATA/backup"
    ts="$(date +%Y%m%d-%H%M%S)"
    for f in "$DATA"/userdata.db "$DATA"/userdata.db-wal "$DATA"/userdata.db-shm; do
      [ -f "$f" ] && cp -p "$f" "$DATA/backup/$(basename "$f").$ts"
    done
    # 只留最近 5 份备份，防止无限增长
    { ls -1t "$DATA"/backup/userdata.db.* 2>/dev/null || true; } | tail -n +6 | xargs -r rm -f
  fi

  say "部署程序与规则库"
  install -m 0755 "$SRC/tbss" "$PREFIX/tbss"
  install -m 0644 "$SRC/database/mldata.db" "$DATA/mldata.db"
  rm -rf "$DATA/liunian_14biao"
  cp -r "$SRC/database/liunian_14biao" "$DATA/liunian_14biao"

  write_env_if_missing

  if [ "$SKIP_SERVICE" = 1 ]; then
    say "已部署文件（TBSS_SKIP_SERVICE=1，未创建用户和服务）"
    say "手动启动：set -a; . $ENV_FILE; set +a; cd $DATA && $PREFIX/tbss"
    return
  fi

  id "$SVC_USER" >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin "$SVC_USER"
  chown -R "$SVC_USER:$SVC_USER" "$DATA"
  chown -R root:root "$PREFIX"
  write_unit
  systemctl daemon-reload
  systemctl enable tbss >/dev/null
  systemctl restart tbss

  port="$(grep -E '^PORT=' "$ENV_FILE" | head -1 | cut -d= -f2)"; port="${port:-3456}"
  say "等待服务就绪（端口 $port）"
  ok=0
  for _ in $(seq 1 30); do
    if curl -fsS "http://127.0.0.1:$port/health" >/dev/null 2>&1; then ok=1; break; fi
    sleep 1
  done
  if [ "$ok" != 1 ]; then
    journalctl -u tbss -n 30 --no-pager || true
    die "服务未在 30 秒内就绪，上面是最近日志"
  fi

  say "安装完成：$VERSION_SHOWN"
  echo "    访问        http://<服务器IP>:$port        管理后台 /admin"
  if [ -n "$NEW_ADMIN_PW" ]; then
    echo "    超级管理员  superadmin"
    echo "    初始密码    $NEW_ADMIN_PW    （只显示这一次；登录后请立即在后台修改）"
  else
    echo "    沿用已有配置与用户库，管理员密码不变"
  fi
  echo "    查看日志    journalctl -u tbss -f"
  echo "    数据备份    $DATA/backup/"
  warn "服务是明文 HTTP。对外开放请放在 Caddy/Nginx 反向代理（HTTPS）之后，并只放行 80/443。"
}

case "${1:-install}" in
  install)   do_install ;;
  uninstall) shift; do_uninstall "${1:-}" ;;
  *) die "用法：install.sh [install | uninstall [--purge]]" ;;
esac
