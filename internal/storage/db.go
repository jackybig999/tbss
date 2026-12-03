package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var (
	// UserDB 用户管理与测算历史数据库 (userdata.db)
	UserDB *sql.DB
	// TbDB 规则与条文加密数据库 (mldata.db)
	TbDB *sql.DB
)

func withSQLiteOptions(path, options string) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return path + separator + options
}

// InitDatabases 初始化双库连接池与内存缓存
func InitDatabases(mldataPath, userdataPath string) error {
	var err error
	if userdataPath == "" {
		userdataPath = filepath.Join("database", "userdata.db")
	}
	if mldataPath == "" {
		mldataPath = filepath.Join("database", "mldata.db")
	}

	// 1. 初始化 userdata.db 连接池
	UserDB, err = sql.Open("sqlite", withSQLiteOptions(userdataPath, "_busy_timeout=5000&_synchronous=NORMAL"))
	if err != nil {
		return fmt.Errorf("打开 userdata.db 失败: %w", err)
	}
	// 连接池内存与性能调优
	UserDB.SetMaxOpenConns(20)
	UserDB.SetMaxIdleConns(5)
	UserDB.SetConnMaxLifetime(10 * time.Minute)

	// WAL 是数据库级设置；busy_timeout 与 synchronous 通过 DSN 应用于连接池中的每条连接。
	_, _ = UserDB.Exec("PRAGMA journal_mode = WAL;")

	// 确保 calibration_records 表存在
	_, _ = UserDB.Exec(`
		CREATE TABLE IF NOT EXISTS calibration_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT,
			precise_time TEXT,
			adjust_value REAL,
			confidence REAL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)

	// 索引加固：提升并发查询与批量检索效率
	_, _ = UserDB.Exec("CREATE INDEX IF NOT EXISTS idx_usercs_username ON usercs(username);")
	_, _ = UserDB.Exec("CREATE INDEX IF NOT EXISTS idx_othercs_session ON othercs(session_id);")

	// 仅在没有 superadmin 时使用显式配置的引导密码；已有管理员凭据保持不变。
	adminPwd := strings.TrimSpace(os.Getenv("ADMIN_INITIAL_PASSWORD"))
	var existingSuper int
	if err := UserDB.QueryRow("SELECT COUNT(*) FROM admin WHERE username = 'superadmin'").Scan(&existingSuper); err != nil {
		return fmt.Errorf("检查 superadmin 账号失败: %w", err)
	}
	if existingSuper == 0 {
		if len(adminPwd) < 6 {
			return fmt.Errorf("ADMIN_INITIAL_PASSWORD must contain at least 6 characters when no superadmin exists")
		}
		hash, err := HashPassword(adminPwd)
		if err != nil {
			return fmt.Errorf("生成初始管理员密码哈希失败: %w", err)
		}
		if _, err := UserDB.Exec(`
			INSERT INTO admin (username, email, password_hash, role, permissions, is_active)
			VALUES ('superadmin', 'admin@tieban.com', ?, 'super', '["*"]', 1);
		`, hash); err != nil {
			return fmt.Errorf("创建初始 superadmin 账号失败: %w", err)
		}
	}

	// 清理误写入 user 表的 superadmin 账号（确保双端隔离）
	_, _ = UserDB.Exec("DELETE FROM user WHERE username = 'superadmin'")

	// 2. 初始化 mldata.db (只读规则条文库)
	TbDB, err = sql.Open("sqlite", mldataPath)
	if err != nil {
		return fmt.Errorf("打开 mldata.db 失败: %w", err)
	}
	TbDB.SetMaxOpenConns(10)
	TbDB.SetMaxIdleConns(5)
	TbDB.SetConnMaxLifetime(30 * time.Minute)

	// 只读库繁忙超时加固与条文索引保护
	_, _ = TbDB.Exec("PRAGMA busy_timeout = 5000;")
	_, _ = TbDB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_tb_data_no ON tb_data(tiaowen_no);")

	// 3. 预热只读规则与条文到超高速只读缓存 (零锁 O(1) 访问，CPU/内存极致优化)
	return InitCache()
}

// CloseDatabases 安全关闭数据库连接池
func CloseDatabases() {
	if UserDB != nil {
		_ = UserDB.Close()
	}
	if TbDB != nil {
		_ = TbDB.Close()
	}
}
