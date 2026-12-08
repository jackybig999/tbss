package api

import (
	"fmt"
	"testing"

	"tbgo/internal/storage"
)

// 后台数据接口特征测试：统计、用户列表、管理员列表/创建/改角色/删除。
// 把这些读写迁入 storage 前后，键集合、取值与持久化效果必须一致。
func TestAdminDataCharacterization(t *testing.T) {
	f := newFullFixture(t)
	for _, n := range []string{"u1", "u2", "u3"} {
		reg := fmt.Sprintf(`{"username":%q,"password":"pw-%s-123","real_name":"名%s","email":"%s@x.co","phone":"138","birth_date":"1990-05-15","gender":"女"}`, n, n, n, n)
		if code, out := f.call("POST", "/api/auth/user/register", "", reg); code != 200 {
			t.Fatalf("注册 %s: %d %v", n, code, out)
		}
	}
	code, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	if code != 200 {
		t.Fatalf("管理员登录: %d", code)
	}
	at := dataOf(out)["token"].(string)

	// ---- 统计：先造 2 条用户记录（其中今天 2 条）、1 条游客记录
	utok := func() string {
		_, o := f.call("POST", "/api/auth/user/login", "", `{"username":"u1","password":"pw-u1-123"}`)
		return dataOf(o)["token"].(string)
	}()
	for i := 0; i < 2; i++ {
		if code, out := f.call("POST", "/api/user/record", utok, `{"birth_date":"1990-05-15","gender":"男","sizhu":{}}`); code != 200 {
			t.Fatalf("保存记录: %d %v", code, out)
		}
	}
	if code, out := f.call("POST", "/api/calculate", "", `{"year":1990,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","age":30}`); code != 200 {
		t.Fatalf("游客排盘: %d %v", code, out)
	}
	waitCount(t, 1, `SELECT COUNT(*) FROM othercs`)

	code, out = f.call("GET", "/api/admin/stats", at, "")
	st := dataOf(out)
	if code != 200 || keysOf(st) != "admins,guest_records,tb_articles,tb_rules,today_guest,today_user,user_records,users,zw_data,zw_rules" {
		t.Fatalf("统计键集合: %d %s", code, keysOf(st))
	}
	want := map[string]float64{"users": 3, "admins": 1, "user_records": 2, "guest_records": 1, "today_user": 2, "today_guest": 1, "tb_rules": 40, "tb_articles": 12000}
	for k, v := range want {
		if st[k] != v {
			t.Errorf("统计 %s = %v，期望 %v", k, st[k], v)
		}
	}

	// ---- 用户列表：键集合、总数、分页、不含密码哈希
	code, out = f.call("GET", "/api/admin/users?limit=2&offset=0", at, "")
	ul, _ := out["data"].([]any)
	if code != 200 || out["count"] != float64(3) || len(ul) != 2 {
		t.Fatalf("用户列表: %d count=%v len=%d", code, out["count"], len(ul))
	}
	if k := keysOf(ul[0].(map[string]any)); k != "birth_date,created_at,email,gender,id,phone,real_name,username" {
		t.Errorf("用户列表键集合: %s", k)
	}
	_, out = f.call("GET", "/api/admin/users?limit=2&offset=2", at, "")
	if l, _ := out["data"].([]any); len(l) != 1 {
		t.Errorf("第二页应剩 1 条，实际 %d", len(l))
	}

	// ---- 管理员列表 / 创建
	code, out = f.call("GET", "/api/admin/admins", at, "")
	al, _ := out["data"].([]any)
	if code != 200 || out["count"] != float64(1) || len(al) != 1 {
		t.Fatalf("管理员列表: %d %v", code, out)
	}
	a0 := al[0].(map[string]any)
	if keysOf(a0) != "created_at,email,id,is_active,permissions,phone,role,username" || a0["role"] != "super" || a0["is_active"] != float64(1) {
		t.Errorf("管理员列表项: %v", a0)
	}
	if p, ok := a0["permissions"].([]any); !ok || p == nil {
		t.Errorf("permissions 必须是数组: %#v", a0["permissions"])
	}
	create := `{"username":"manager01","password":"secret-1","email":"m@x.co","phone":"139","role":"manager","permissions":["a","b"]}`
	code, out = f.call("POST", "/api/admin/admins", at, create)
	if code != 200 || keysOf(dataOf(out)) != "id" {
		t.Fatalf("创建管理员: %d %v", code, out)
	}
	newID := int64(dataOf(out)["id"].(float64))
	if code, _ := f.call("POST", "/api/admin/admins", at, create); code != 409 {
		t.Errorf("重复创建应 409，实际 %d", code)
	}
	// 缺省角色 level3
	if code, _ := f.call("POST", "/api/admin/admins", at, `{"username":"level3adm","password":"secret-1","email":"l3@x.co"}`); code != 200 {
		t.Fatalf("缺省角色创建: %d", code)
	}
	_, out = f.call("GET", "/api/admin/admins", at, "")
	byName := map[string]map[string]any{}
	for _, it := range out["data"].([]any) {
		m := it.(map[string]any)
		byName[m["username"].(string)] = m
	}
	if m := byName["manager01"]; m == nil || m["role"] != "manager" || fmt.Sprint(m["permissions"]) != "[a b]" || m["phone"] != "139" {
		t.Errorf("新建管理员读回: %v", m)
	}
	if m := byName["level3adm"]; m == nil || m["role"] != "level3" {
		t.Errorf("缺省角色读回: %v", m)
	} else if v, has := m["permissions"]; !has || v != nil {
		// 创建时未给 permissions 会存成 JSON null，列表如实返回 null（既有行为，固化）
		t.Errorf("未给权限的管理员 permissions 应为 null: %#v", v)
	}
	// 库里 permissions 非法 JSON → []；is_active 为 NULL 的行仍能列出（按停用显示），不拖垮整页
	if _, err := storage.UserDB.Exec(`INSERT INTO admin (username, password_hash, email, role, permissions, is_active) VALUES ('badperm','x','bp@x.co','level3','xx',NULL)`); err != nil {
		t.Fatal(err)
	}
	_, out = f.call("GET", "/api/admin/admins", at, "")
	var sawBad bool
	for _, it := range out["data"].([]any) {
		if m := it.(map[string]any); m["username"] == "badperm" {
			sawBad = true
			if p, ok := m["permissions"].([]any); !ok || len(p) != 0 || m["is_active"] != float64(0) {
				t.Errorf("非法 permissions 应为 []、NULL is_active 应为 0: %v", m)
			}
		}
	}
	if !sawBad || out["count"] != float64(4) {
		t.Errorf("badperm 应出现在列表中，count=%v", out["count"])
	}
	if _, err := storage.UserDB.Exec(`DELETE FROM admin WHERE username = 'badperm'`); err != nil {
		t.Fatal(err)
	}

	// 新管理员可登录
	if code, _ := f.call("POST", "/api/auth/admin/login", "", `{"username":"manager01","password":"secret-1"}`); code != 200 {
		t.Errorf("新管理员应能登录，实际 %d", code)
	}

	// ---- 改角色 / 删除：效果可读回
	path := fmt.Sprintf("/api/admin/admins/%d", newID)
	if code, out := f.call("PATCH", path+"/role", at, `{"role":"level1"}`); code != 200 || out["message"] != "角色已更新" {
		t.Fatalf("改角色: %d %v", code, out)
	}
	var role string
	if err := storage.UserDB.QueryRow(`SELECT role FROM admin WHERE id = ?`, newID).Scan(&role); err != nil || role != "level1" {
		t.Errorf("角色未落库: %q %v", role, err)
	}
	if code, out := f.call("DELETE", path, at, ""); code != 200 || out["message"] != "管理员已删除" {
		t.Fatalf("删除管理员: %d %v", code, out)
	}
	waitCount(t, 0, `SELECT COUNT(*) FROM admin WHERE id = ?`, newID)
	// 删除用户：连带其记录
	_, out = f.call("GET", "/api/admin/users", at, "")
	var u1ID float64
	for _, it := range out["data"].([]any) {
		if m := it.(map[string]any); m["username"] == "u1" {
			u1ID = m["id"].(float64)
		}
	}
	if code, out := f.call("DELETE", fmt.Sprintf("/api/admin/user/%d", int64(u1ID)), at, ""); code != 200 || out["message"] != "用户及其关联档案已删除" {
		t.Fatalf("删除用户: %d %v", code, out)
	}
	waitCount(t, 0, `SELECT COUNT(*) FROM user WHERE username = 'u1'`)
	waitCount(t, 0, `SELECT COUNT(*) FROM usercs WHERE username = 'u1'`)
}
