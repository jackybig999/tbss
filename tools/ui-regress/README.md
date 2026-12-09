# 浏览器回归脚本（Chromium + CDP）

用真实浏览器检查前端改动有没有改坏页面：控制台报错、全局符号表、后台各标签页可见文本、验算页、数据库浏览器、
脚本加载竞态、改密后续期提示、出生日期下方的历法/夏令时提示。**不进默认 `go test`**（要 Chromium 与 node，耗时较长），改前端后手动跑。

## 依赖
`chromium`（默认 `/usr/bin/chromium`）、`node`（≥ 22，用内置 `WebSocket` 与 `fetch`）、`python3`、`curl`，以及已编译的服务二进制。

## 环境变量（都有默认值）
| 变量 | 默认 | 含义 |
|---|---|---|
| `UI_WORK` | `/tmp/tbui-work` | 工作目录：放库副本、浏览器配置、服务日志。**不能有 `public/` 子目录**，这样测到的才是嵌入的前端资源 |
| `UI_PORT` / `UI_BASE` | `3499` / `http://127.0.0.1:3499` | 服务端口与地址 |
| `UI_ADMIN_PW` | `Admin-Init-1` | 测试库里超管的初始密码（只用于这个一次性库，不要填真实密码） |
| `UI_ADMIN_NEW_PW` | `Admin-New-2` | `pwchange.mjs` 改密后的新密码 |
| `UI_JWT_SECRET` | 固定的测试值 | 一次性库用，不要用线上密钥 |
| `UI_CHROMIUM`、`UI_CDP_PORT` | `/usr/bin/chromium`、各脚本自带端口 | 浏览器路径与调试端口 |

## 用法
```bash
go build -o /tmp/server_new ./cmd/server           # 二进制名即进程名，start.sh 用 pkill -x 精确匹配
tools/ui-regress/run.sh /tmp/server_new /tmp/after.json   # 重建库、灌数据、跑 ui.mjs，结果写 json
# 前后对比：先用改动前的二进制（git stash 或旧提交构建）跑一次得到 before.json，再 diff
tools/ui-regress/start.sh /tmp/server_new          # 只启动服务（供下面单项脚本用）
node tools/ui-regress/race.mjs                     # 延迟 admin-panel.js 3 秒，已登录管理员不能被踢回登录框
node tools/ui-regress/pwchange.mjs                 # 改密后续期，应弹“密码已变更”并退出（会真的改掉测试库超管密码，重新 seed 复位）
node tools/ui-regress/hint.mjs                     # 出生日期/时间下方的提示（农历、闰月标签、夏令时换算示例）
```
对比两份 `ui.mjs` 输出前，先归一化时间戳、游客哈希与 JWT，再 diff；除脚本列表（拆分文件时才会变）外应零差异。

## 踩过的坑
- 杀进程用 `pkill -x 进程名`；`pkill -f <含自身命令行的串>` 会把执行它的 shell 一起杀掉（退出码 144）。
- 页面弹 alert/confirm 会阻塞 CDP，脚本须自动处理 `Page.javascriptDialogOpening`（ui.mjs、pwchange.mjs 已处理）。
- 每次先杀残留的 chromium 与旧服务，否则端口和用户目录被占用。
- `names.json` 由 `gen-names.mjs` 从 `cmd/server/public/js/*.js` 的顶层声明生成（run.sh 自动生成到 `$UI_WORK`），新增脚本函数不用手改。
