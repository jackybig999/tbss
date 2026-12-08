# 铁板神数系统

Go 单体 HTTP 服务，提供铁板神数排盘、考刻、条文检索、用户与管理功能。规则和条文数据位于 `database/mldata.db`；用户及业务记录使用 `database/userdata.db`。本地用户数据库及 SQLite sidecar 不纳入 Git。

## 构建与运行

要求 Go 1.27.1 或更新版本。

```sh
export JWT_SECRET="$(openssl rand -hex 32)"
export ADMIN_INITIAL_PASSWORD='choose-a-unique-password'
go build ./...
go run ./cmd/server
```

服务默认监听 `3456` 端口。可通过 `PORT` 设置端口。

### 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DB_DIR` | `database` | 数据库默认目录；单独指定路径时优先使用对应的 `MLDATA_PATH` 或 `USERDATA_PATH`。 |
| `MLDATA_PATH` | `$DB_DIR/mldata.db` | 规则与条文数据库路径。 |
| `USERDATA_PATH` | `$DB_DIR/userdata.db` | 账号与业务记录数据库路径。 |
| `REQUEST_BODY_LIMIT_BYTES` | `65536` | HTTP 请求体最大字节数，必须为正整数。 |
| `CALCULATION_RATE_LIMIT` | `15` | 单个 TCP 对端在限流窗口内允许的测算请求数，必须为正整数。 |
| `CALCULATION_RATE_WINDOW_SECONDS` | `60` | 测算限流窗口秒数，范围为 1 到 86400。 |
| `CORS_ALLOWED_ORIGINS` | 空 | 允许跨域的精确 Origin 列表，多个值用逗号分隔；默认不授权跨域来源。 |

`JWT_SECRET` 至少需要 32 字节，并须在重启间保持稳定；更换后现有 Token 会失效。只有数据库尚无 `superadmin` 时才需要 `ADMIN_INITIAL_PASSWORD`（至少 6 个字符）；现有管理员密码不会被启动过程重置。若旧数据库使用过内置初始口令，请在对外部署前通过密码修改接口轮换。

## 部署（Linux 服务器一键安装）

发布流程：本地打 tag 并推送，GitHub Actions（`.github/workflows/release.yml`）跑测试、交叉编译 linux/amd64 与 arm64，把二进制、规则库和 `install.sh` 发布到 Releases。

```sh
git tag v1.0.0 && git push origin v1.0.0
```

服务器上安装或升级（需要 root 与 systemd）：

```sh
curl -fsSL https://github.com/jackybig999/tbss/releases/latest/download/install.sh | sudo bash
```

脚本会校验 SHA256、创建 `tbss` 系统用户、生成随机 `JWT_SECRET` 与超级管理员初始密码（只显示一次）、安装 systemd 服务并等待 `/health` 就绪。再次运行即升级：只替换程序、规则库和十四表，`userdata.db` 与 `/etc/tbss/tbss.env` 不动，升级前自动备份用户库到 `/var/lib/tbss/backup/`（保留最近 5 份）。

| 项 | 路径 |
| --- | --- |
| 程序 | `/opt/tbss/tbss` |
| 数据 | `/var/lib/tbss`（`mldata.db`、`liunian_14biao/`、`userdata.db`） |
| 配置 | `/etc/tbss/tbss.env`（权限 0600） |
| 服务 | `systemctl status tbss`；日志 `journalctl -u tbss -f` |

卸载：`sudo bash install.sh uninstall`（保留数据）或加 `--purge`（连数据一并删除）。服务是明文 HTTP，对外开放请放在 Caddy / Nginx 的 HTTPS 反向代理之后。私有仓库无法匿名下载，请用 `gh release download` 取包，解压后运行其中的 `install.sh`。

## 测试

```sh
go test -v ./cmd/server
go test ./...
```

`go test -v ./cmd/server` 包含 13 个经典命例回归，其中包括 13 个经典命例的完整回测。

## 版本

唯一版本来源为 Git tag，格式为 `vMAJOR.MINOR.PATCH`。正式构建须从 tag 注入版本信息；`cmd/server/main.go` 中的展示常量不代表发布版本。
