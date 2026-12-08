package api

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCheckAdminReadOnlySQL(t *testing.T) {
	allowed := []string{
		"SELECT 1",
		"  select * from usercs  ;",
		"WITH x AS (SELECT 1 AS a) SELECT a FROM x",
		"EXPLAIN QUERY PLAN SELECT 1",
		"SELECT replace(username, 'a', 'b') FROM usercs", // 函数名 replace 不应被误杀
		"PRAGMA table_info(user)",
		"pragma main.table_info(user)",
		"PRAGMA table_list",
		"PRAGMA user_version",
		"PRAGMA foreign_key_list(user)",
	}
	for _, q := range allowed {
		if _, err := checkAdminReadOnlySQL(q); err != nil {
			t.Errorf("应允许 %q: %v", q, err)
		}
	}
	denied := []string{
		"",
		"   ;  ",
		"DELETE FROM user",
		"DROP TABLE user",
		"UPDATE user SET username='x'",
		"INSERT INTO user(username) VALUES('x')",
		"ATTACH DATABASE '/tmp/x.db' AS e",
		"VACUUM",
		"SELECT 1; DELETE FROM user", // 旧实现的绕过：SELECT 开头的多语句
		"select 1 ; drop table user",
		"SELECT 1;SELECT 2",
		"PRAGMA user_version=777", // 写入型 PRAGMA
		"PRAGMA user_version = 777",
		"PRAGMA user_version(777)", // 括号写法同样会写入
		"PRAGMA writable_schema=1",
		"PRAGMA writable_schema", // 不在白名单
		"PRAGMA application_id(1)",
		"PRAGMA journal_mode=DELETE",
		"PRAGMA table_info(",
		"PRAGMA table_info()",
		"PRAGMA wal_checkpoint(TRUNCATE)",
	}
	for _, q := range denied {
		if _, err := checkAdminReadOnlySQL(q); err == nil {
			t.Errorf("应拒绝 %q", q)
		}
	}
}

func openAdminSQLTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1) // 强制所有调用复用同一条连接，才能测出 query_only 是否被恢复
	if _, err := db.Exec(`CREATE TABLE user(id INTEGER PRIMARY KEY, username TEXT); INSERT INTO user(username) VALUES('a'),('b')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRunAdminReadOnlyQueryBlocksWrites(t *testing.T) {
	db := openAdminSQLTestDB(t)
	ctx := context.Background()

	rows, _, err := runAdminReadOnlyQuery(ctx, db, "SELECT count(*) AS n FROM user")
	if err != nil || len(rows) != 1 || rows[0]["n"] != int64(2) {
		t.Fatalf("读查询异常: rows=%v err=%v", rows, err)
	}

	// 即使语句层被绕过（这里直接调用执行层），连接层的 query_only 也必须拦住写入。
	for _, q := range []string{
		"WITH x AS (SELECT 1) DELETE FROM user",
		"DELETE FROM user",
		"PRAGMA user_version=777",
		"DROP TABLE user",
	} {
		if _, _, err := runAdminReadOnlyQuery(ctx, db, q); err == nil {
			// 个别语句可能在 Query 阶段不报错但也不生效，下面用数据核对。
			t.Logf("%q 未报错（需确认数据未变）", q)
		}
	}
	var n, uv int
	if err := db.QueryRow("SELECT count(*) FROM user").Scan(&n); err != nil || n != 2 {
		t.Fatalf("数据被改动: n=%d err=%v", n, err)
	}
	if err := db.QueryRow("PRAGMA user_version").Scan(&uv); err != nil || uv != 0 {
		t.Fatalf("user_version 被改动: %d err=%v", uv, err)
	}
}

// 管理端查询结束后，连接放回连接池时必须已恢复可写，否则其他业务写入会失败。
func TestRunAdminReadOnlyQueryRestoresWritableConnection(t *testing.T) {
	db := openAdminSQLTestDB(t)
	if _, _, err := runAdminReadOnlyQuery(context.Background(), db, "SELECT 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO user(username) VALUES('c')"); err != nil {
		t.Fatalf("查询之后连接仍是只读: %v", err)
	}
}

func TestRunAdminReadOnlyQueryRowCap(t *testing.T) {
	db := openAdminSQLTestDB(t)
	rows, truncated, err := runAdminReadOnlyQuery(context.Background(), db,
		"WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c WHERE x<20000) SELECT x FROM c")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != adminSQLMaxRows || !truncated {
		t.Fatalf("应截断为 %d 行且 truncated=true，实际 %d 行 truncated=%v", adminSQLMaxRows, len(rows), truncated)
	}
	rows, truncated, err = runAdminReadOnlyQuery(context.Background(), db, "SELECT 1")
	if err != nil || len(rows) != 1 || truncated {
		t.Fatalf("小结果不应标记截断: rows=%d truncated=%v err=%v", len(rows), truncated, err)
	}
}

// 回归（reviewer 发现）：EXPLAIN 会在 prepare 阶段执行 PRAGMA 开关，必须只允许接 SELECT / WITH。
func TestCheckAdminReadOnlySQLExplain(t *testing.T) {
	for _, q := range []string{
		"EXPLAIN SELECT 1",
		"explain query plan select * from usercs",
		"EXPLAIN WITH x AS (SELECT 1) SELECT * FROM x",
	} {
		if _, err := checkAdminReadOnlySQL(q); err != nil {
			t.Errorf("应允许 %q: %v", q, err)
		}
	}
	for _, q := range []string{
		"EXPLAIN",
		"EXPLAIN QUERY PLAN",
		"EXPLAIN PRAGMA foreign_keys=0",
		"EXPLAIN PRAGMA ignore_check_constraints=1",
		"EXPLAIN PRAGMA writable_schema=1",
		"EXPLAIN PRAGMA query_only=0",
		"EXPLAIN QUERY PLAN PRAGMA query_only=0",
		"EXPLAIN DELETE FROM user",
		"EXPLAIN VACUUM",
	} {
		if _, err := checkAdminReadOnlySQL(q); err == nil {
			t.Errorf("应拒绝 %q", q)
		}
	}
}

func TestMaskSensitiveRowByValue(t *testing.T) {
	hash := "$2a$10$" + strings.Repeat("a", 53) // 60 字符，bcrypt 形态
	row := map[string]any{"x": hash, "name": "ok", "n": int64(7), "short": "$2a$10$abc"}
	maskSensitiveRow(row)
	if row["x"] != maskedValue {
		t.Errorf("bcrypt 形态的值应脱敏: %v", row["x"])
	}
	if row["name"] != "ok" || row["n"] != int64(7) || row["short"] != "$2a$10$abc" {
		t.Errorf("无关字段被误改: %v", row)
	}
}
