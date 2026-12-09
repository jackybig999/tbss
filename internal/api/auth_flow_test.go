package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"tbgo/internal/storage"
)

// 账号流程特征测试：用真实库结构（InitDatabases 建表）走完 注册→登录→资料→me→改密→续期，
// 以及管理员登录、重复注册、参数校验。重构数据访问层前后这组断言必须保持一致。
type fullFixture struct {
	t      *testing.T
	router http.Handler
}

func newFullFixture(t *testing.T) *fullFixture {
	t.Helper()
	dir := t.TempDir()
	src, err := os.ReadFile(filepath.Join("..", "..", "database", "mldata.db"))
	if err != nil {
		t.Fatalf("读取规则库: %v", err)
	}
	mldata := filepath.Join(dir, "mldata.db")
	if err := os.WriteFile(mldata, src, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ADMIN_INITIAL_PASSWORD", "Admin-Init-1")
	storage.CloseDatabases()
	if err := storage.SetJWTSecret(strings.Repeat("f", 32)); err != nil {
		t.Fatal(err)
	}
	if err := storage.InitDatabases(mldata, filepath.Join(dir, "userdata.db")); err != nil {
		t.Fatalf("InitDatabases: %v", err)
	}
	t.Cleanup(storage.CloseDatabases)
	return &fullFixture{t: t, router: SetupRouterWithOptions("", authFlowRouterOptions())}
}

func (f *fullFixture) call(method, path, token, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	b, _ := io.ReadAll(w.Body)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return w.Code, out
}

func keysOf(m map[string]any) string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return strings.Join(ks, ",")
}

func dataOf(out map[string]any) map[string]any {
	d, _ := out["data"].(map[string]any)
	return d
}

func TestAuthFlowCharacterization(t *testing.T) {
	f := newFullFixture(t)

	// ---- 注册：参数校验与重复
	for name, body := range map[string]string{
		"空用户名": `{"username":"","password":"abcdef"}`,
		"短密码":  `{"username":"u1","password":"abc"}`,
	} {
		if code, _ := f.call("POST", "/api/auth/user/register", "", body); code != 400 {
			t.Errorf("%s 应 400，实际 %d", name, code)
		}
	}
	reg := `{"username":"alice","password":"alice-pw-1","real_name":"爱丽丝","birth_date":"1990-05-15","gender":"女","email":"alice@x.co","phone":"13800000001"}`
	code, out := f.call("POST", "/api/auth/user/register", "", reg)
	if code != 200 || keysOf(dataOf(out)) != "role,token,type,username" {
		t.Fatalf("注册: %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/auth/user/register", "", reg); code != 409 {
		t.Errorf("重复用户名应 409，实际 %d", code)
	}
	if code, out := f.call("POST", "/api/auth/user/register", "", `{"username":"alice2","password":"alice-pw-1","email":"alice@x.co"}`); code != 409 || !strings.Contains(out["error"].(string), "邮箱") {
		t.Errorf("重复邮箱应 409: %d %v", code, out)
	}

	// ---- 登录
	if code, _ := f.call("POST", "/api/auth/user/login", "", `{"username":"alice","password":"wrong"}`); code != 401 {
		t.Errorf("错误密码应 401，实际 %d", code)
	}
	code, out = f.call("POST", "/api/auth/user/login", "", `{"username":"alice","password":"alice-pw-1"}`)
	if code != 200 || keysOf(dataOf(out)) != "birth_date,email,gender,phone,real_name,role,token,type,username" {
		t.Fatalf("登录: %d %v", code, out)
	}
	tok := dataOf(out)["token"].(string)
	if d := dataOf(out); d["real_name"] != "爱丽丝" || d["gender"] != "女" || d["phone"] != "13800000001" {
		t.Errorf("登录返回的资料不对: %v", d)
	}

	// ---- 资料 / me
	code, out = f.call("GET", "/api/auth/user/profile", tok, "")
	if code != 200 || keysOf(dataOf(out)) != "birth_date,email,gender,phone,real_name,role,type,userId,username" || dataOf(out)["email"] != "alice@x.co" {
		t.Errorf("profile: %d %v", code, out)
	}
	code, out = f.call("GET", "/api/auth/me", tok, "")
	if code != 200 || keysOf(dataOf(out)) != "birth_date,created_at,email,gender,id,phone,real_name,role,type,username" {
		t.Errorf("me(user): %d %v", code, out)
	}
	if code, _ := f.call("GET", "/api/auth/me", "", ""); code != 401 {
		t.Errorf("me 无令牌应 401，实际 %d", code)
	}
	if code, _ := f.call("GET", "/api/auth/me", "garbage", ""); code != 403 {
		t.Errorf("me 坏令牌应 403，实际 %d", code)
	}

	// ---- 续期
	if code, out := f.call("POST", "/api/auth/refresh", tok, ""); code != 200 || dataOf(out)["token"] == nil {
		t.Errorf("refresh(user): %d %v", code, out)
	}

	// ---- 改密：旧密码错 401、太短 400、成功后新旧密码行为
	if code, out := f.call("POST", "/api/auth/change-password", tok, `{"old_password":"nope","new_password":"newpass-2"}`); code != 401 || out["error"] != "旧密码错误" {
		t.Errorf("旧密码错: %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/auth/change-password", tok, `{"old_password":"alice-pw-1","new_password":"abc"}`); code != 400 {
		t.Errorf("新密码太短应 400，实际 %d", code)
	}
	if code, _ := f.call("POST", "/api/auth/change-password", tok, `{"old_password":"alice-pw-1","new_password":"newpass-2"}`); code != 200 {
		t.Fatalf("改密失败: %d", code)
	}
	if code, _ := f.call("POST", "/api/auth/user/login", "", `{"username":"alice","password":"alice-pw-1"}`); code != 401 {
		t.Errorf("改密后旧密码应失效")
	}
	if code, _ := f.call("POST", "/api/auth/user/login", "", `{"username":"alice","password":"newpass-2"}`); code != 200 {
		t.Errorf("改密后新密码应可登录")
	}

	// ---- 管理员
	if code, _ := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"bad"}`); code != 401 {
		t.Errorf("管理员错误密码应 401，实际 %d", code)
	}
	code, out = f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	if code != 200 || keysOf(dataOf(out)) != "email,permissions,phone,role,token,type,username" || dataOf(out)["role"] != "super" {
		t.Fatalf("管理员登录: %d %v", code, out)
	}
	atok := dataOf(out)["token"].(string)
	code, out = f.call("GET", "/api/auth/me", atok, "")
	if code != 200 || keysOf(dataOf(out)) != "created_at,email,id,permissions,phone,role,type,username" {
		t.Errorf("me(admin): %d %v", code, out)
	}
	if code, out := f.call("POST", "/api/auth/refresh", atok, ""); code != 200 || dataOf(out)["token"] == nil {
		t.Errorf("refresh(admin): %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/auth/change-password", atok, `{"old_password":"Admin-Init-1","new_password":"Admin-New-2"}`); code != 200 {
		t.Errorf("管理员改密失败: %d", code)
	}
	if code, _ := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-New-2"}`); code != 200 {
		t.Errorf("管理员改密后新密码应可登录")
	}
	// 用户令牌访问不了超管接口
	if code, _ := f.call("GET", "/api/admin/admins", tok, ""); code != 403 {
		t.Errorf("用户令牌访问管理接口应 403，实际 %d", code)
	}
}

// authFlowRouterOptions 特征测试在同一 IP 上连续登录/改密很多次，放宽登录类限流；限流本身由 auth_ratelimit_test.go 覆盖。
func authFlowRouterOptions() RouterOptions {
	opts := DefaultRouterOptions()
	opts.AuthRateLimit = 1000
	return opts
}
