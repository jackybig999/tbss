#!/bin/bash
# 用法：run.sh <服务二进制> <输出.json>
# 重建库、灌数据、跑 ui.mjs（采集控制台报错、全局符号表、各标签页文本、验算页与 DB 浏览器）。
# 前后对比：对改动前后的两个二进制各跑一次，再 diff 两个 json（先归一化时间戳/哈希，见 README.md）。
set -u
DIR=$(cd "$(dirname "$0")" && pwd)
pkill -x chromium; sleep 1
"$DIR/seed.sh" "$1" || exit 1
WORK=${UI_WORK:-/tmp/tbui-work}
node "$DIR/gen-names.mjs" > "$WORK/names.json" || exit 1
cd "$DIR" && timeout 200 node ui.mjs "$2" "$WORK/names.json"
pkill -x chromium
