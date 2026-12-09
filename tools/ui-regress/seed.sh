#!/bin/bash
# 用法：seed.sh <服务二进制>
# 重建空用户库并灌数据：一个用户 dave + 用户排盘 + 游客排盘 + 一条考刻，让各标签页有内容可看。
set -u
BIN=$(readlink -f "$1") || exit 1
DIR=$(cd "$(dirname "$0")" && pwd)
WORK=${UI_WORK:-/tmp/tbui-work}
PORT=${UI_PORT:-3499}
pkill -x "$(basename "$BIN")"; sleep 0.5
rm -f "$WORK"/db/userdata.db*
"$DIR/start.sh" "$BIN" || exit 1
B=http://127.0.0.1:$PORT/api
curl -s -o /dev/null -XPOST $B/auth/user/register -H 'Content-Type: application/json' \
  -d '{"username":"dave","password":"pw-dave-1234","email":"d@x.co","birth_date":"1990-05-15","gender":"男"}'
UT=$(curl -s -XPOST $B/auth/user/login -H 'Content-Type: application/json' -d '{"username":"dave","password":"pw-dave-1234"}' \
  | python3 -c "import sys,json;print(json.load(sys.stdin)['data']['token'])")
for t in "$UT" ""; do
  curl -s -o /dev/null -w "%{http_code} " -XPOST $B/calculate ${t:+-H "Authorization: Bearer $t"} \
    -H 'Content-Type: application/json' -d '{"year":1990,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","age":30,"placeId":"beijing"}'
done
curl -s -o /dev/null -w "%{http_code}\n" -XPOST $B/calculation/calibrate -H 'Content-Type: application/json' \
  -d '{"year":1988,"month":6,"day":15,"hour":14,"minute":0,"gender":"男","fatherZodiac":"龙","motherZodiac":"鸡","placeId":"beijing"}'
sleep 1
