package storage

import (
	"database/sql"
	"fmt"
)

// userSchema 是 userdata.db 的基础表结构，全部为 IF NOT EXISTS：
// 已有数据库不受影响，全新安装（没有预置 userdata.db）也能启动。
const userSchema = `
CREATE TABLE IF NOT EXISTS user (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    username    TEXT UNIQUE NOT NULL,
    real_name   TEXT,
    birth_date  TEXT NOT NULL,
    gender      TEXT NOT NULL CHECK(gender IN ('男', '女')),
    email       TEXT NOT NULL,
    phone       TEXT,
    password_hash TEXT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_username ON user(username);
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_email ON user(email);
CREATE TABLE IF NOT EXISTS admin (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    username    TEXT UNIQUE NOT NULL,
    email       TEXT NOT NULL,
    phone       TEXT,
    password_hash TEXT NOT NULL,
    role        TEXT NOT NULL DEFAULT 'level3' CHECK(role IN ('super', 'manager', 'level1', 'level2', 'level3')),
    permissions TEXT DEFAULT '[]',
    created_by  INTEGER,
    is_active   INTEGER DEFAULT 1,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_admin_username ON admin(username);
CREATE UNIQUE INDEX IF NOT EXISTS idx_admin_email ON admin(email);
CREATE TABLE IF NOT EXISTS usercs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    username    TEXT NOT NULL,
    birth_date  TEXT NOT NULL,
    birth_time  TEXT NOT NULL,
    gender      TEXT NOT NULL,
    sizhu       TEXT,
    gua_name    TEXT,
    yuan_tang   INTEGER,
    huang_ji    INTEGER,
    tiaowen_nos TEXT,
    result_json TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_usercs_created ON usercs(created_at);
CREATE TABLE IF NOT EXISTS othercs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id  TEXT NOT NULL,
    birth_date  TEXT NOT NULL,
    birth_time  TEXT NOT NULL,
    gender      TEXT NOT NULL,
    sizhu       TEXT,
    gua_name    TEXT,
    yuan_tang   INTEGER,
    huang_ji    INTEGER,
    tiaowen_nos TEXT,
    result_json TEXT,
    ip_hash     TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_othercs_created ON othercs(created_at);
CREATE TRIGGER IF NOT EXISTS trg_user_updated_at
AFTER UPDATE ON user
FOR EACH ROW
BEGIN
    UPDATE user SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS trg_admin_updated_at
AFTER UPDATE ON admin
FOR EACH ROW
BEGIN
    UPDATE admin SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;
`

func ensureUserSchema(db *sql.DB) error {
	if _, err := db.Exec(userSchema); err != nil {
		return fmt.Errorf("创建 userdata 基础表失败: %w", err)
	}
	return nil
}
