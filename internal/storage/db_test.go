package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func newAdminTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("关闭内存 SQLite 失败: %v", err)
		}
	})
	if _, err := db.Exec(`CREATE TABLE admin (
		username TEXT PRIMARY KEY,
		email TEXT,
		password_hash TEXT,
		role TEXT,
		permissions TEXT,
		is_active INTEGER
	)`); err != nil {
		t.Fatalf("创建管理员测试表失败: %v", err)
	}
	return db
}

func TestEnsureSuperadminRequiresPasswordWhenMissing(t *testing.T) {
	db := newAdminTestDB(t)
	if err := ensureSuperadmin(db, ""); err == nil {
		t.Fatal("空管理员表未配置引导密码时应失败")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM admin").Scan(&count); err != nil {
		t.Fatalf("查询管理员数量失败: %v", err)
	}
	if count != 0 {
		t.Fatalf("失败分支不应创建管理员，实际数量 %d", count)
	}
}

func TestEnsureSuperadminCreatesAndPreservesExisting(t *testing.T) {
	db := newAdminTestDB(t)
	const password = "test-bootstrap-password"
	if err := ensureSuperadmin(db, password); err != nil {
		t.Fatalf("创建初始管理员失败: %v", err)
	}
	var hash string
	if err := db.QueryRow("SELECT password_hash FROM admin WHERE username = 'superadmin'").Scan(&hash); err != nil {
		t.Fatalf("读取初始管理员密码哈希失败: %v", err)
	}
	if !CheckPasswordHash(password, hash) {
		t.Fatal("初始管理员密码哈希无法验证")
	}
	if err := ensureSuperadmin(db, ""); err != nil {
		t.Fatalf("已有管理员时不应要求引导密码: %v", err)
	}
	var preservedHash string
	if err := db.QueryRow("SELECT password_hash FROM admin WHERE username = 'superadmin'").Scan(&preservedHash); err != nil {
		t.Fatalf("复查管理员密码哈希失败: %v", err)
	}
	if preservedHash != hash {
		t.Fatal("已有管理员凭据被覆盖")
	}
}

func TestDatabaseForeignKeysApplyToEveryConnection(t *testing.T) {
	tests := []struct {
		name string
		dsn  func(string) string
	}{
		{name: "user", dsn: userDatabaseDSN},
		{name: "rules", dsn: ruleDatabaseDSN},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "db.sqlite")
			db, err := sql.Open("sqlite", test.dsn(path))
			if err != nil {
				t.Fatalf("打开测试 SQLite 失败: %v", err)
			}
			db.SetMaxOpenConns(2)
			defer func() {
				if err := db.Close(); err != nil {
					t.Errorf("关闭测试 SQLite 失败: %v", err)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			first, err := db.Conn(ctx)
			if err != nil {
				t.Fatalf("打开第一个连接失败: %v", err)
			}
			defer first.Close()
			second, err := db.Conn(ctx)
			if err != nil {
				t.Fatalf("打开第二个连接失败: %v", err)
			}
			defer second.Close()
			for index, conn := range []*sql.Conn{first, second} {
				var enabled int
				if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&enabled); err != nil {
					t.Fatalf("读取第 %d 个连接 foreign_keys 失败: %v", index+1, err)
				}
				if enabled != 1 {
					t.Fatalf("第 %d 个连接 foreign_keys=%d，期望 1", index+1, enabled)
				}
			}
		})
	}
}

func TestDeleteUserByIdRollsBackWhenRecordCleanupFails(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	oldDB := UserDB
	UserDB = db
	t.Cleanup(func() {
		UserDB = oldDB
		if err := db.Close(); err != nil {
			t.Errorf("关闭内存 SQLite 失败: %v", err)
		}
	})
	if _, err := db.Exec(`CREATE TABLE user (id INTEGER PRIMARY KEY, username TEXT);
		CREATE TABLE usercs (id INTEGER PRIMARY KEY, username TEXT);
		INSERT INTO user (id, username) VALUES (7, 'alice');
		INSERT INTO usercs (id, username) VALUES (9, 'alice');
		CREATE TRIGGER reject_usercs_delete BEFORE DELETE ON usercs
		BEGIN SELECT RAISE(ABORT, 'forced cleanup failure'); END;`); err != nil {
		t.Fatalf("创建删除事务测试数据失败: %v", err)
	}
	if err := DeleteUserById("7"); err == nil {
		t.Fatal("关联记录删除失败时应返回错误")
	}
	var users, records int
	if err := db.QueryRow("SELECT COUNT(*) FROM user WHERE id = 7").Scan(&users); err != nil {
		t.Fatalf("检查用户记录失败: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM usercs WHERE username = 'alice'").Scan(&records); err != nil {
		t.Fatalf("检查测算记录失败: %v", err)
	}
	if users != 1 || records != 1 {
		t.Fatalf("事务失败后数据未完整回滚: users=%d records=%d", users, records)
	}
}

func TestInitCacheReturnsRuleRowScanError(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("打开内存 SQLite 失败: %v", err)
	}
	oldDB := TbDB
	TbDB = db
	t.Cleanup(func() {
		TbDB = oldDB
		if err := db.Close(); err != nil {
			t.Errorf("关闭内存 SQLite 失败: %v", err)
		}
	})
	if _, err := db.Exec(`CREATE TABLE tb_rule (
		id INTEGER, category TEXT, subcategory TEXT, rule_key TEXT, rule_data TEXT,
		description TEXT, priority TEXT, created_at TEXT
	);
	INSERT INTO tb_rule VALUES (1, 'test', '', 'key', '{}', '', 'not-an-integer', '');`); err != nil {
		t.Fatalf("创建规则扫描错误测试数据失败: %v", err)
	}
	if err := InitCache(); err == nil {
		t.Fatal("规则行 Scan 失败时 InitCache 应返回错误")
	}
}
