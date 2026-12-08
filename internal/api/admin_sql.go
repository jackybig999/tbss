package api

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"tbgo/internal/storage"
	"time"
)

// 管理端 SQL 控制台只读化（L0 §11.6、§10）。
//
// 旧实现只对不以 SELECT 开头的语句做关键字黑名单，因此 `SELECT 1; DELETE FROM user`
// 会整条放行并真的删库；`PRAGMA user_version=…` 之类的写入型 PRAGMA 也能执行。
// 现在分三层：
//  1. 库边界（最重要）：SQL 控制台只对规则库 mldata 开放（见 consoleDB）。用户库含口令哈希，
//     而 SQLite 有 sqlite_dbpage 这类虚表能直接读出原始页，语句文本里不必出现任何表名或列名；
//     本项目锁定的 modernc 驱动又没有暴露授权器（authorizer），无法在语句层可靠拦截，
//     所以只能从“哪个库可以查”上设界，不依赖对 SQL 文本的过滤。
//  2. 语句层：只允许单条 SELECT / WITH / EXPLAIN（后接 SELECT / WITH）/ 只读 PRAGMA 白名单；
//  3. 连接层：专用连接上 `PRAGMA query_only=1`，用完无条件丢弃连接。

// consoleDB 返回 SQL 控制台允许查询的数据库；只有规则库（公开的规则与条文，本就进 git）可查。
// 用户库（含口令哈希）不开放，名字不认识的也不开放。
func consoleDB(name string) (*sql.DB, bool) {
	switch strings.ToLower(name) {
	case "mldata", "mldata.db", "ml_data", "tb_data":
		return storage.TbDB, storage.TbDB != nil
	}
	return nil, false
}

// ruleDBHasAccountTables 运行时再确认一次：规则库里不能有 user / admin 表。
// 启动时已拒绝两库同文件，这里是纵深防御（例如运行期间被人手工往规则库里建了账号表）。
func ruleDBHasAccountTables(ctx context.Context, db *sql.DB) bool {
	var n int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE lower(name) IN ('user','admin')`).Scan(&n)
	return err != nil || n > 0 // 查不了也按“有”处理，宁可拒绝
}

const (
	adminSQLTimeout = 10 * time.Second
	adminSQLMaxRows = 5000
)

// 只读 PRAGMA 白名单：true 表示允许带一个括号参数（如 table_info(user)），false 表示不带参数。
var readOnlyPragmas = map[string]bool{
	"table_info": true, "table_xinfo": true, "table_list": false,
	"index_list": true, "index_info": true, "index_xinfo": true,
	"foreign_key_list": true, "database_list": false,
	"user_version": false, "schema_version": false, "application_id": false,
	"encoding": false, "page_count": false, "page_size": false, "freelist_count": false,
	"foreign_keys": false, "journal_mode": false, "compile_options": false,
}

// sensitiveColumns 是后台任何查询结果里都不回显的列（口令哈希）。
var sensitiveColumns = map[string]bool{"password_hash": true}

const maskedValue = "***"

// maskSensitiveRow 把敏感列的值替换成 ***（按列名，不区分大小写），并把形如 bcrypt 哈希
// （$2a$/$2b$/$2y$ 开头）的字符串值一并替换。
//
// 注意：这只是“表浏览 / 无意中 SELECT *”场景下的兜底，不是安全边界——对结果做 hex()、substr()、
// 字符串拼接后就认不出来了。真正的边界是 checkAdminReadOnlySQL 对账号表的整体拒绝。
func maskSensitiveRow(row map[string]any) {
	for k, v := range row {
		if sensitiveColumns[strings.ToLower(k)] {
			row[k] = maskedValue
			continue
		}
		if str, ok := v.(string); ok && looksLikeBcrypt(str) {
			row[k] = maskedValue
		}
	}
}

func looksLikeBcrypt(s string) bool {
	return len(s) >= 59 && len(s) <= 60 && (strings.HasPrefix(s, "$2a$") || strings.HasPrefix(s, "$2b$") || strings.HasPrefix(s, "$2y$"))
}

var errAdminSQLDenied = errors.New("仅允许单条只读查询：SELECT / WITH / EXPLAIN / 只读 PRAGMA")

// checkAdminReadOnlySQL 在语句层拒绝多语句与写入型语句。返回去掉尾部分号后的语句。
func checkAdminReadOnlySQL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSpace(strings.TrimRight(s, "; \t\r\n"))
	if s == "" {
		return "", errors.New("缺少 SQL 语句")
	}
	if strings.Contains(s, ";") {
		return "", errAdminSQLDenied // 多语句；字符串字面量里的分号也一并拒绝，宁严勿松
	}
	fields := strings.Fields(strings.ToUpper(s))
	switch fields[0] {
	case "SELECT", "WITH":
		return s, nil
	case "EXPLAIN":
		// EXPLAIN 在 prepare 阶段就会执行 PRAGMA 开关（如 EXPLAIN PRAGMA foreign_keys=0），
		// 所以后面只允许接 SELECT / WITH。
		rest := fields[1:]
		if len(rest) >= 2 && rest[0] == "QUERY" && rest[1] == "PLAN" {
			rest = rest[2:]
		}
		if len(rest) > 0 && (rest[0] == "SELECT" || rest[0] == "WITH") {
			return s, nil
		}
		return "", errAdminSQLDenied
	}
	if !strings.HasPrefix(fields[0], "PRAGMA") {
		return "", errAdminSQLDenied
	}
	// PRAGMA name | PRAGMA name(arg)；任何 “=” 或不在白名单内的名字都拒绝。
	body := strings.TrimSpace(s[len("PRAGMA"):])
	if strings.Contains(body, "=") {
		return "", errAdminSQLDenied
	}
	name, arg := body, ""
	if i := strings.Index(body, "("); i >= 0 {
		if !strings.HasSuffix(body, ")") {
			return "", errAdminSQLDenied
		}
		name, arg = strings.TrimSpace(body[:i]), strings.TrimSpace(body[i+1:len(body)-1])
		if arg == "" {
			return "", errAdminSQLDenied
		}
	}
	name = strings.ToLower(name)
	if i := strings.Index(name, "."); i >= 0 { // main.table_info
		name = name[i+1:]
	}
	allowArg, ok := readOnlyPragmas[name]
	if !ok || (arg != "" && !allowArg) {
		return "", errAdminSQLDenied
	}
	return s, nil
}

// runAdminReadOnlyQuery 在专用连接上以 query_only 模式执行查询，最多返回 adminSQLMaxRows 行，
// 超出时 truncated 为 true。
//
// 执行结束后无条件丢弃这条连接（而不是放回连接池）：query_only 之外的会话级开关
// （如 foreign_keys、ignore_check_constraints）即使被某条语句改动，也不会泄漏给后续业务请求。
func runAdminReadOnlyQuery(parent context.Context, db *sql.DB, query string) (result []map[string]any, truncated bool, err error) {
	ctx, cancel := context.WithTimeout(parent, adminSQLTimeout)
	defer cancel()

	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, false, err
	}
	defer conn.Close()
	defer func() { _ = conn.Raw(func(any) error { return driver.ErrBadConn }) }() // 先于 Close 执行：丢弃连接

	if _, err := conn.ExecContext(ctx, "PRAGMA query_only = 1"); err != nil {
		return nil, false, fmt.Errorf("无法启用只读模式: %w", err)
	}

	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	result = []map[string]any{}
	for rows.Next() {
		if len(result) >= adminSQLMaxRows {
			truncated = true
			break
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, false, fmt.Errorf("读取查询结果失败: %w", err)
		}
		row := make(map[string]any, len(cols))
		for i, name := range cols {
			if b, ok := vals[i].([]byte); ok {
				row[name] = string(b)
			} else {
				row[name] = vals[i]
			}
		}
		maskSensitiveRow(row)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	return result, truncated, nil
}
