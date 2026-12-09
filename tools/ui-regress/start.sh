#!/bin/bash
# 用法：start.sh <服务二进制>
# 在“没有磁盘 public 目录”的工作目录 $UI_WORK 里用库副本启动服务，这样测到的是嵌入的前端资源（和发布产物一致）。
# 规则库与十四表从仓库 database/ 复制，用户库每次由 seed.sh 重建为空库。
set -u
BIN=$(readlink -f "$1") || exit 1
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
WORK=${UI_WORK:-/tmp/tbui-work}
PORT=${UI_PORT:-3499}
ADMIN_PW=${UI_ADMIN_PW:-Admin-Init-1}
mkdir -p "$WORK/db"
[ -f "$WORK/db/mldata.db" ] || cp "$ROOT/database/mldata.db" "$WORK/db/mldata.db"
[ -d "$WORK/db/liunian_14biao" ] || cp -r "$ROOT/database/liunian_14biao" "$WORK/db/liunian_14biao"
pkill -x "$(basename "$BIN")"; sleep 0.5      # 用 -x 精确进程名；pkill -f 会匹配到自己的命令行而把本 shell 杀掉
cd "$WORK" || exit 1
JWT_SECRET=${UI_JWT_SECRET:-0123456789abcdef0123456789abcdef} PORT=$PORT DB_DIR="$WORK/db" \
  ADMIN_INITIAL_PASSWORD="$ADMIN_PW" CALCULATION_RATE_LIMIT=1000 \
  nohup "$BIN" > "$WORK/server.log" 2>&1 &
for _ in $(seq 1 40); do
  curl -sf -o /dev/null "http://127.0.0.1:$PORT/admin" && exit 0
  sleep 0.5
done
echo "启动失败"; tail -5 "$WORK/server.log"; exit 1
