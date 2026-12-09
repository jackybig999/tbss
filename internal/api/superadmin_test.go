package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"tbgo/internal/storage"

	_ "modernc.org/sqlite"
)

// 测试夹具：临时 userdata 库（只含 admin 表）+ 完整路由。
type superFixture struct {
	router http.Handler
	tokens map[string]string
	hash   string // 夹具里所有账号共用的真实 bcrypt 哈希，签发令牌时用来写入密码指纹
}

func newSuperFixture(t *testing.T) *superFixture {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "u.db"))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	hash, err := storage.HashPassword("fixture-pw") // 真实 bcrypt 形态（60 字符），脱敏测试才有意义
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE admin (
			id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE NOT NULL, email TEXT NOT NULL, phone TEXT,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'level3' CHECK(role IN ('super','manager','level1','level2','level3')),
			permissions TEXT DEFAULT '[]', created_by INTEGER, is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP);
		CREATE TABLE user (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE NOT NULL, password_hash TEXT);
		INSERT INTO user(id,username,password_hash) VALUES (9,'someuser',?);
		CREATE TABLE tiangan (id INTEGER PRIMARY KEY, name TEXT);
		INSERT INTO tiangan(id,name) VALUES (1,'jia');
		INSERT INTO admin(id,username,email,password_hash,role,is_active) VALUES
			(1,'superadmin','a@x.co',?,'super',1),
			(2,'manager01','b@x.co',?,'manager',1),
			(3,'supertwo','c@x.co',?,'super',1),
			(4,'oldsuper','d@x.co',?,'super',0);`, hash, hash, hash, hash, hash); err != nil {
		t.Fatal(err)
	}
	rules, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	rules.SetMaxOpenConns(1)
	if _, err := rules.Exec(`CREATE TABLE tb_rule (id INTEGER PRIMARY KEY, rule_key TEXT); INSERT INTO tb_rule VALUES (1,'k')`); err != nil {
		t.Fatal(err)
	}
	oldUser, oldTb := storage.UserDB, storage.TbDB
	storage.UserDB, storage.TbDB = db, rules
	t.Cleanup(func() { storage.UserDB, storage.TbDB = oldUser, oldTb; db.Close(); rules.Close() })
	if err := storage.SetJWTSecret(strings.Repeat("k", 32)); err != nil {
		t.Fatal(err)
	}
	tok := func(id int64, name, typ, role string) string {
		s, err := storage.GenerateToken(id, name, typ, role, "", hash)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	return &superFixture{
		hash:   hash,
		router: SetupRouterWithOptions("", authFlowRouterOptions()),
		tokens: map[string]string{
			"super":       tok(1, "superadmin", "admin", "super"),
			"super2":      tok(3, "supertwo", "admin", "super"),
			"manager":     tok(2, "manager01", "admin", "manager"),
			"user":        tok(9, "someuser", "user", "user"),
			"stale-super": tok(2, "manager01", "admin", "super"), // 令牌说 super，库里已是 manager（被降级）
			"inactive":    tok(4, "oldsuper", "admin", "super"),  // 库里 is_active=0
		},
	}
}

func (f *superFixture) do(method, path, token, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+f.tokens[token])
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestSuperAdminOnlyRoutes(t *testing.T) {
	f := newSuperFixture(t)
	routes := []struct{ method, path, body string }{
		{"GET", "/api/admin/admins", ""},
		{"POST", "/api/admin/admins", `{"username":"newadmin1","password":"secret1","email":"n@x.co","role":"level1"}`},
		{"PATCH", "/api/admin/admins/2/role", `{"role":"super"}`},
		{"DELETE", "/api/admin/admins/2", ""},
		{"GET", "/api/admin/db/databases", ""},
		{"GET", "/api/admin/db/tables/userdata", ""},
		{"GET", "/api/admin/db/data/userdata/admin", ""},
		{"POST", "/api/admin/db/sql/userdata", `{"sql":"SELECT 1"}`},
		{"PATCH", "/api/admin/db/update/userdata/admin/2", `{"role":"super"}`},
		{"DELETE", "/api/admin/db/delete/userdata/admin/2", ""},
	}
	for _, r := range routes {
		if code, _ := f.do(r.method, r.path, "", r.body); code != http.StatusUnauthorized {
			t.Errorf("%s %s 无令牌: %d，期望 401", r.method, r.path, code)
		}
		for _, who := range []string{"manager", "user", "stale-super", "inactive"} {
			if code, _ := f.do(r.method, r.path, who, r.body); code != http.StatusForbidden {
				t.Errorf("%s %s 以 %s 访问: %d，期望 403", r.method, r.path, who, code)
			}
		}
	}
	// 越权提升的原始场景：普通管理员把自己改成 super——必须失败且库里角色不变。
	if code, _ := f.do("PATCH", "/api/admin/admins/2/role", "manager", `{"role":"super"}`); code != http.StatusForbidden {
		t.Errorf("普通管理员改角色: %d，期望 403", code)
	}
	var role string
	if err := storage.UserDB.QueryRow(`SELECT role FROM admin WHERE id=2`).Scan(&role); err != nil || role != "manager" {
		t.Errorf("manager01 角色被改动: %q err=%v", role, err)
	}
	// 超级管理员仍可正常访问
	for _, r := range []struct{ method, path, body string }{
		{"GET", "/api/admin/admins", ""},
		{"GET", "/api/admin/db/databases", ""},
		{"POST", "/api/admin/db/sql/mldata", `{"sql":"SELECT 1 AS one"}`},
	} {
		if code, _ := f.do(r.method, r.path, "super", r.body); code != http.StatusOK {
			t.Errorf("超级管理员 %s %s: %d，期望 200", r.method, r.path, code)
		}
	}
	// 普通管理员的其他后台功能不受影响
	if code, _ := f.do("GET", "/api/admin/records/user", "manager", ""); code == http.StatusForbidden || code == http.StatusUnauthorized {
		t.Errorf("普通管理员访问 /system-arch 被误拦: %d", code)
	}
}

func TestAdminManagementGuards(t *testing.T) {
	f := newSuperFixture(t)
	if code, _ := f.do("POST", "/api/admin/admins", "super", `{"username":"newadmin1","password":"secret1","email":"n@x.co","role":"root"}`); code != http.StatusBadRequest {
		t.Errorf("创建无效角色: %d，期望 400", code)
	}
	if code, _ := f.do("PATCH", "/api/admin/admins/2/role", "super", `{"role":"bogus"}`); code != http.StatusBadRequest {
		t.Errorf("改为无效角色: %d，期望 400", code)
	}
	if code, _ := f.do("PATCH", "/api/admin/admins/2/role", "super", `{"role":"level1"}`); code != http.StatusOK {
		t.Errorf("正常改角色: %d，期望 200", code)
	}
	// 不能改自己的角色 / 删自己（supertwo 的 id=3）
	if code, _ := f.do("PATCH", "/api/admin/admins/3/role", "super2", `{"role":"level1"}`); code != http.StatusForbidden {
		t.Errorf("改自己角色: %d，期望 403", code)
	}
	if code, _ := f.do("DELETE", "/api/admin/admins/3", "super2", ""); code != http.StatusForbidden {
		t.Errorf("删自己: %d，期望 403", code)
	}
	// 默认超级管理员（id=1）不可改不可删，即使是另一个超级管理员
	if code, _ := f.do("PATCH", "/api/admin/admins/1/role", "super2", `{"role":"level1"}`); code != http.StatusForbidden {
		t.Errorf("改默认超管角色: %d，期望 403", code)
	}
	if code, _ := f.do("DELETE", "/api/admin/admins/1", "super2", ""); code != http.StatusForbidden {
		t.Errorf("删默认超管: %d，期望 403", code)
	}
}

func TestPasswordHashNeverReturned(t *testing.T) {
	f := newSuperFixture(t)
	// 表浏览与 SQL 控制台（SELECT *）：列保留，值脱敏。
	code, out := f.do("GET", "/api/admin/db/data/userdata/admin", "super", "")
	if code != http.StatusOK {
		t.Fatalf("表浏览 %d", code)
	}
	for _, row := range out["data"].([]any) {
		if row.(map[string]any)["password_hash"] != maskedValue {
			t.Errorf("表浏览泄露口令哈希: %v", row)
		}
	}
	if code, _ := f.do("POST", "/api/admin/db/sql/userdata", "super", `{"sql":"SELECT * FROM admin"}`); code != http.StatusForbidden {
		t.Errorf("SQL 控制台读取 admin 表: %d，期望 403", code)
	}
	// 显式点名该列（含别名、函数包装）直接拒绝。
	for _, q := range []string{
		"SELECT password_hash FROM admin",
		"SELECT PASSWORD_HASH AS x FROM admin",
		"SELECT hex(password_hash) FROM admin",
		"SELECT substr(password_hash,1,10) FROM admin",
	} {
		body, _ := json.Marshal(map[string]string{"sql": q})
		if code, _ := f.do("POST", "/api/admin/db/sql/userdata", "super", string(body)); code != http.StatusForbidden {
			t.Errorf("%q: %d，期望 403", q, code)
		}
	}
}

// 回归（reviewer 发现）：SQLite 对整数列做亲和性比较，'01'、'1.0'、'1e0'、' 1' 都等于 1。
// 路径里的 id 必须严格解析为规范整数，否则能绕过“默认超管不可删 / 不能改自己”。
func TestAdminIDMustBeCanonicalInteger(t *testing.T) {
	f := newSuperFixture(t)
	for _, id := range []string{"01", "1.0", "1e0", "%201", "+1", "0", "-1", "abc", "1;"} {
		if code, _ := f.do("DELETE", "/api/admin/admins/"+id, "super2", ""); code != http.StatusBadRequest {
			t.Errorf("DELETE /admins/%s: %d，期望 400", id, code)
		}
		if code, _ := f.do("PATCH", "/api/admin/admins/"+id+"/role", "super2", `{"role":"level1"}`); code != http.StatusBadRequest {
			t.Errorf("PATCH /admins/%s/role: %d，期望 400", id, code)
		}
	}
	// 本人 id=3 的各种写法同样不能绕过“不能改自己”
	for _, id := range []string{"03", "3.0", "3e0"} {
		if code, _ := f.do("PATCH", "/api/admin/admins/"+id+"/role", "super2", `{"role":"level1"}`); code != http.StatusBadRequest {
			t.Errorf("PATCH /admins/%s/role（本人）: %d，期望 400", id, code)
		}
	}
	var n int
	if err := storage.UserDB.QueryRow(`SELECT count(*) FROM admin WHERE id IN (1,3) AND role='super'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("默认超管或本人被改动: 仍为 super 的数量=%d err=%v", n, err)
	}
}

// 回归（reviewer 复核，高危）：sqlite_dbpage 之类的虚表能在 query_only 下读出用户库的原始页
// （口令哈希明文在其中），语句里不必出现任何表名或列名；驱动又没有授权器。
// 所以边界设在“哪个库可查”：SQL 控制台只对规则库开放，用户库一律不开放。
func TestSQLConsoleOnlyOpenForRuleDatabase(t *testing.T) {
	f := newSuperFixture(t)
	queries := []string{
		"SELECT 1 AS one",
		"SELECT hex(data) FROM sqlite_dbpage",
		"SELECT * FROM admin",
		"SELECT name FROM sqlite_master",
	}
	// 用户库的各种叫法（含大小写）和不认识的库名：全部拒绝，且不会因查询内容而异。
	for _, name := range []string{"userdata", "USERDATA", "user_data", "cs_data", "userdata.db", "nonexistent", "tb_Data/../userdata"} {
		for _, q := range queries {
			body, _ := json.Marshal(map[string]string{"sql": q})
			code, out := f.do("POST", "/api/admin/db/sql/"+name, "super", string(body))
			want := http.StatusForbidden
			if strings.Contains(name, "/") {
				want = http.StatusNotFound // 带 / 的名字匹配不上 :db 路由参数，根本到不了处理函数
			}
			if code != want {
				t.Errorf("库 %q 查询 %q: %d，期望 %d", name, q, code, want)
			}
			if _, leaked := out["data"]; leaked {
				t.Errorf("库 %q 查询 %q: 响应里不应出现 data", name, q)
			}
		}
	}
	// 规则库的各种叫法可用。
	for _, name := range []string{"mldata", "mldata.db", "ml_data", "tb_data", "tb_Data"} {
		if code, _ := f.do("POST", "/api/admin/db/sql/"+name, "super", `{"sql":"SELECT rule_key FROM tb_rule"}`); code != http.StatusOK {
			t.Errorf("规则库 %q: %d，期望 200", name, code)
		}
	}
	// 在规则库上，多语句与写入型语句仍被拒。
	for _, q := range []string{"SELECT 1; DELETE FROM tb_rule", "DELETE FROM tb_rule", "WITH x AS (SELECT 1) DELETE FROM tb_rule"} {
		body, _ := json.Marshal(map[string]string{"sql": q})
		if code, _ := f.do("POST", "/api/admin/db/sql/mldata", "super", string(body)); code == http.StatusOK {
			t.Errorf("规则库上 %q 不应成功", q)
		}
	}
	var n int
	if err := storage.TbDB.QueryRow(`SELECT count(*) FROM tb_rule`).Scan(&n); err != nil || n != 1 {
		t.Errorf("规则库被改动: n=%d err=%v", n, err)
	}
}

// 回归（reviewer 复审）：通用库编辑器不能绕开 /admin/admins* 的守卫去改写管理员表。
func TestGenericEditorCannotRewriteAdminTable(t *testing.T) {
	f := newSuperFixture(t)
	for _, c := range []struct{ method, path, body string }{
		{"PATCH", "/api/admin/db/update/userdata/admin/1", `{"role":"level3"}`},
		{"PATCH", "/api/admin/db/update/userdata/admin/3", `{"is_active":0}`},
		{"PATCH", "/api/admin/db/update/userdata/admin/3", `{"password_hash":"x"}`},
		{"DELETE", "/api/admin/db/delete/userdata/admin/1", ""},
		{"DELETE", "/api/admin/db/delete/userdata/admin/3", ""},
	} {
		if code, _ := f.do(c.method, c.path, "super2", c.body); code != http.StatusForbidden {
			t.Errorf("%s %s: %d，期望 403", c.method, c.path, code)
		}
	}
	var n int
	if err := storage.UserDB.QueryRow(`SELECT count(*) FROM admin WHERE id IN (1,3) AND role='super' AND is_active=1`).Scan(&n); err != nil || n != 2 {
		t.Errorf("管理员表被通用编辑器改动: 数量=%d err=%v", n, err)
	}
	// 任何表都不能改 password_hash；id 字段名不区分大小写地忽略（不能改主键）。
	if code, _ := f.do("PATCH", "/api/admin/db/update/userdata/user/1", "super", `{"password_hash":"x"}`); code != http.StatusForbidden {
		t.Errorf("改 user.password_hash: %d，期望 403", code)
	}
	if code, _ := f.do("PATCH", "/api/admin/db/update/userdata/tiangan/1", "super", `{"ID":5,"name":"yi"}`); code != http.StatusOK {
		t.Errorf("正常更新: %d，期望 200", code)
	}
	var id int
	var name string
	if err := storage.UserDB.QueryRow(`SELECT id, name FROM tiangan`).Scan(&id, &name); err != nil || id != 1 || name != "yi" {
		t.Errorf("主键被改或更新未生效: id=%d name=%q err=%v", id, name, err)
	}
	// 记录 id 也必须是规范整数
	for _, path := range []string{
		"/api/admin/db/update/userdata/tiangan/01",
		"/api/admin/db/delete/userdata/tiangan/1.0",
	} {
		method := "PATCH"
		body := `{"name":"x"}`
		if strings.Contains(path, "/delete/") {
			method, body = "DELETE", ""
		}
		if code, _ := f.do(method, path, "super", body); code != http.StatusBadRequest {
			t.Errorf("%s %s: %d，期望 400", method, path, code)
		}
	}
}

// 普通管理员也能用的删除接口，id 同样必须规范化。
func TestOtherAdminDeleteRoutesRequireCanonicalID(t *testing.T) {
	f := newSuperFixture(t)
	for _, path := range []string{
		"/api/admin/user/01", "/api/admin/user/1.0",
		"/api/admin/record/user/01", "/api/admin/record/user/1e0",
		"/api/admin/record/guest/01", "/api/admin/record/guest/%201",
	} {
		if code, _ := f.do("DELETE", path, "manager", ""); code != http.StatusBadRequest {
			t.Errorf("DELETE %s: %d，期望 400", path, code)
		}
	}
}

// 纵深防御：规则库里一旦出现 user/admin 表（例如两库曾被配成同文件、或被人手工建表），
// SQL 控制台立即停用，哪怕请求的是规则库。
func TestSQLConsoleDisabledWhenRuleDBHasAccountTables(t *testing.T) {
	f := newSuperFixture(t)
	if code, _ := f.do("POST", "/api/admin/db/sql/mldata", "super", `{"sql":"SELECT 1"}`); code != http.StatusOK {
		t.Fatalf("干净的规则库应可用: %d", code)
	}
	if _, err := storage.TbDB.Exec(`CREATE TABLE admin (id INTEGER PRIMARY KEY, password_hash TEXT)`); err != nil {
		t.Fatal(err)
	}
	code, out := f.do("POST", "/api/admin/db/sql/mldata", "super", `{"sql":"SELECT hex(data) FROM sqlite_dbpage"}`)
	if code != http.StatusForbidden {
		t.Errorf("规则库含 admin 表时应 403，实际 %d", code)
	}
	if _, leaked := out["data"]; leaked {
		t.Error("响应里不应出现 data")
	}
}

func TestMaskSensitiveRow(t *testing.T) {
	row := map[string]any{"id": 1, "Password_Hash": "$2a$10$abc", "username": "u"}
	maskSensitiveRow(row)
	if row["Password_Hash"] != maskedValue || row["username"] != "u" || row["id"] != 1 {
		t.Errorf("脱敏结果不对: %v", row)
	}
}
