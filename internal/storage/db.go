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

func userDatabaseDSN(path string) string {
	return withSQLiteOptions(path, "_busy_timeout=5000&_synchronous=NORMAL&_foreign_keys=on")
}

func ruleDatabaseDSN(path string) string {
	return withSQLiteOptions(path, "_busy_timeout=5000&_foreign_keys=on")
}

func ensureSuperadmin(db *sql.DB, adminPwd string) error {
	var existingSuper int
	if err := db.QueryRow("SELECT COUNT(*) FROM admin WHERE username = 'superadmin'").Scan(&existingSuper); err != nil {
		return fmt.Errorf("检查 superadmin 账号失败: %w", err)
	}
	if existingSuper != 0 {
		return nil
	}
	if len(adminPwd) < 6 {
		return fmt.Errorf("ADMIN_INITIAL_PASSWORD must contain at least 6 characters when no superadmin exists")
	}
	hash, err := HashPassword(adminPwd)
	if err != nil {
		return fmt.Errorf("生成初始管理员密码哈希失败: %w", err)
	}
	if _, err := db.Exec(`
		INSERT INTO admin (username, email, password_hash, role, permissions, is_active)
		VALUES ('superadmin', 'admin@tieban.com', ?, 'super', '["*"]', 1);
	`, hash); err != nil {
		return fmt.Errorf("创建初始 superadmin 账号失败: %w", err)
	}
	return nil
}

// InitDatabases 初始化双库连接池与内存缓存
// canonicalDBPath 把路径规整为绝对路径，并解析软链（文件尚不存在时解析其所在目录）。
func canonicalDBPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		return filepath.Join(dir, filepath.Base(abs))
	}
	return abs
}

// ensureDistinctDatabases 拒绝规则库与用户库指向同一个文件（写法不同、软链、硬链都算）。
// 两库同文件时，用户库的 user/admin 表（含口令哈希）会建进规则库文件：规则库是进 git 的公开文件，
// 管理端 SQL 控制台又只对规则库开放，等于把口令哈希暴露出去。
func ensureDistinctDatabases(mldataPath, userdataPath string) error {
	if canonicalDBPath(mldataPath) == canonicalDBPath(userdataPath) {
		return fmt.Errorf("MLDATA_PATH 与 USERDATA_PATH 不能指向同一个文件: %s", mldataPath)
	}
	a, errA := os.Stat(mldataPath)
	b, errB := os.Stat(userdataPath)
	if errA == nil && errB == nil && os.SameFile(a, b) {
		return fmt.Errorf("MLDATA_PATH 与 USERDATA_PATH 指向同一个文件（软链或硬链）: %s", mldataPath)
	}
	return nil
}

func InitDatabases(mldataPath, userdataPath string) error {
	CloseDatabases()
	initialized := false
	defer func() {
		if !initialized {
			CloseDatabases()
		}
	}()

	var err error
	if userdataPath == "" {
		userdataPath = filepath.Join("database", "userdata.db")
	}
	if mldataPath == "" {
		mldataPath = filepath.Join("database", "mldata.db")
	}
	if err := ensureDistinctDatabases(mldataPath, userdataPath); err != nil {
		return err
	}

	// 1. 初始化 userdata.db 连接池
	UserDB, err = sql.Open("sqlite", userDatabaseDSN(userdataPath))
	if err != nil {
		return fmt.Errorf("打开 userdata.db 失败: %w", err)
	}
	// 连接池内存与性能调优
	UserDB.SetMaxOpenConns(1)
	UserDB.SetMaxIdleConns(1)
	UserDB.SetConnMaxLifetime(10 * time.Minute)

	// WAL 是数据库级设置；连接级 PRAGMA 通过 DSN 应用于此连接池中的每个连接。
	var journalMode string
	if err := UserDB.QueryRow("PRAGMA journal_mode = WAL;").Scan(&journalMode); err != nil {
		return fmt.Errorf("设置 userdata.db WAL 模式失败: %w", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		return fmt.Errorf("userdata.db 未启用 WAL 模式，实际为 %q", journalMode)
	}

	// 全新安装时 userdata.db 为空库：先建 user/admin/usercs/othercs 基础表，再建索引。
	if err := ensureUserSchema(UserDB); err != nil {
		return err
	}

	// 确保 calibration_records 表存在；结构与线上既有库一致（created_at 无默认值，写入方必须显式给出）
	if _, err := UserDB.Exec(`
		CREATE TABLE IF NOT EXISTS calibration_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT NOT NULL,
			precise_time TEXT NOT NULL,
			adjust_value INTEGER,
			facts TEXT,
			confidence INTEGER,
			created_at TEXT NOT NULL,
			source TEXT DEFAULT 'system'
		);
	`); err != nil {
		return fmt.Errorf("创建 calibration_records 表失败: %w", err)
	}

	// 索引加固：提升并发查询与批量检索效率
	if _, err := UserDB.Exec("CREATE INDEX IF NOT EXISTS idx_usercs_username ON usercs(username);"); err != nil {
		return fmt.Errorf("创建 idx_usercs_username 索引失败: %w", err)
	}
	if _, err := UserDB.Exec("CREATE INDEX IF NOT EXISTS idx_othercs_session ON othercs(session_id);"); err != nil {
		return fmt.Errorf("创建 idx_othercs_session 索引失败: %w", err)
	}

	// 仅在没有 superadmin 时使用显式配置的引导密码；已有管理员凭据保持不变。
	adminPwd := strings.TrimSpace(os.Getenv("ADMIN_INITIAL_PASSWORD"))
	if err := ensureSuperadmin(UserDB, adminPwd); err != nil {
		return err
	}

	// 清理误写入 user 表的 superadmin 账号（确保双端隔离）
	if _, err := UserDB.Exec("DELETE FROM user WHERE username = 'superadmin'"); err != nil {
		return fmt.Errorf("清理 user 表中的 superadmin 账号失败: %w", err)
	}

	// 2. 初始化 mldata.db (只读规则条文库)
	TbDB, err = sql.Open("sqlite", ruleDatabaseDSN(mldataPath))
	if err != nil {
		return fmt.Errorf("打开 mldata.db 失败: %w", err)
	}
	TbDB.SetMaxOpenConns(10)
	TbDB.SetMaxIdleConns(5)
	TbDB.SetConnMaxLifetime(30 * time.Minute)

	// 规则库连接级配置由 DSN 应用于每个连接；启动时建立条文检索索引。
	if _, err := TbDB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_tb_data_no ON tb_data(tiaowen_no);"); err != nil {
		return fmt.Errorf("创建 idx_tb_data_no 索引失败: %w", err)
	}

	// 3. 预热只读规则与条文到超高速只读缓存 (零锁 O(1) 访问，CPU/内存极致优化)
	if err := InitCache(); err != nil {
		return fmt.Errorf("加载规则与条文缓存失败: %w", err)
	}
	initialized = true
	return nil
}

// CloseDatabases 安全关闭数据库连接池
func CloseDatabases() {
	if UserDB != nil {
		_ = UserDB.Close()
		UserDB = nil
	}
	if TbDB != nil {
		_ = TbDB.Close()
		TbDB = nil
	}
}
