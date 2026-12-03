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

服务默认监听 `3456` 端口。可通过 `PORT` 设置端口；数据库路径可通过 `MLDATA_PATH` 与 `USERDATA_PATH` 设置。
`JWT_SECRET` 至少需要 32 字节，并须在重启间保持稳定；更换后现有 Token 会失效。只有数据库尚无 `superadmin` 时才需要 `ADMIN_INITIAL_PASSWORD`（至少 6 个字符）；现有管理员密码不会被启动过程重置。若旧数据库使用过内置初始口令，请在对外部署前通过密码修改接口轮换。

## 测试

```sh
go test -v ./cmd/server
go test ./...
```

`go test -v ./cmd/server` 包含 13 个经典命例回归，其中包括 13 个经典命例的完整回测。

## 版本

唯一版本来源为 Git tag，格式为 `vMAJOR.MINOR.PATCH`。正式构建须从 tag 注入版本信息；`cmd/server/main.go` 中的展示常量不代表发布版本。
