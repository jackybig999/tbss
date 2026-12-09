package api

import (
	"strings"
	"testing"

	"tbgo/internal/storage"
)

// 审核后加固的回归测试：数字参数、改密码口径、NULL 列、错误文本不泄露内部细节。

func TestHuangJiRejectsNonIntegerParams(t *testing.T) {
	f := newFullFixture(t)
	ok := "/api/calculation/huangji?year=1990&month=5&day=15&hour=12&minute=30&gender=男&age=30"
	if code, out := f.call("GET", ok, "", ""); code != 200 {
		t.Fatalf("合法参数应 200: %d %v", code, out)
	}
	// 每个坏值都必须靠“整数校验”才会 400：其余参数合法，且报错文本点名出错的参数。
	for _, bad := range []struct{ name, val string }{{"hour", "abc"}, {"age", "abc"}, {"minute", "1.5"}, {"day", "15abc"}, {"month", "5x"}, {"year", "19x0"}} {
		url := strings.Replace(ok, bad.name+"=", "_x"+bad.name+"=", 1) + "&" + bad.name + "=" + bad.val
		code, out := f.call("GET", url, "", "")
		msg, _ := out["error"].(string)
		if code != 400 || out["success"] != false || !strings.Contains(msg, bad.name) || !strings.Contains(msg, "整数") {
			t.Errorf("%s=%s 应因“必须是整数”回 400 并点名参数，得到 %d %v", bad.name, bad.val, code, out)
		}
	}
	// 留空视为未填（与旧行为一致），不是错误
	if code, _ := f.call("GET", "/api/calculation/huangji?year=1990&month=5&day=15&hour=&minute=&gender=男", "", ""); code != 200 {
		t.Errorf("hour/minute 留空应按未填处理，得到 %d", code)
	}
}

func TestChangePasswordTrimsWhitespaceLikeLogin(t *testing.T) {
	f := newFullFixture(t)
	code, out := f.call("POST", "/api/auth/user/register", "",
		`{"username":"erin","password":"pw-erin-123","email":"e@x.co","birth_date":"1990-05-15","gender":"女"}`)
	if code != 200 {
		t.Fatalf("注册: %d %v", code, out)
	}
	tok := dataOf(out)["token"].(string)
	if code, out := f.call("POST", "/api/auth/change-password", tok, `{"old_password":"pw-erin-123","new_password":"  newpass-9  "}`); code != 200 {
		t.Fatalf("改密: %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/auth/user/login", "", `{"username":"erin","password":"newpass-9"}`); code != 200 {
		t.Errorf("首尾带空格的新密码改完后，按去空格的密码应能登录，得到 %d", code)
	}
}

func TestAdminCalibrationsToleratesNullColumns(t *testing.T) {
	f := newFullFixture(t)
	_, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	at := dataOf(out)["token"].(string)
	if _, err := storage.UserDB.Exec(`INSERT INTO calibration_records (user_id, precise_time, created_at) VALUES ('nulls', '{}', '2026-01-01T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	code, out := f.call("GET", "/api/admin/calibrations", at, "")
	rows, _ := out["data"].([]any)
	if code != 200 || len(rows) != 1 {
		t.Fatalf("adjust_value/confidence 为 NULL 的行不应让整页失败: %d %v", code, out)
	}
}

func TestInternalErrorTextDoesNotLeakDatabaseDetails(t *testing.T) {
	f := newFullFixture(t)
	_, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	at := dataOf(out)["token"].(string)
	for path, table := range map[string]string{
		"/api/admin/zw-articles": "zw_data", "/api/admin/tb-rules": "tb_rule", "/api/admin/calibrations": "calibration_records",
		"/api/admin/users": "user",
	} {
		db := storage.TbDB
		if table == "calibration_records" || table == "user" {
			db = storage.UserDB
		}
		if _, err := db.Exec("DROP TABLE " + table); err != nil {
			t.Fatalf("删表 %s: %v", table, err)
		}
		code, out := f.call("GET", path, at, "")
		msg, _ := out["error"].(string)
		if code != 500 || msg == "" {
			t.Errorf("%s 应 500 且带文案，得到 %d %v", path, code, out)
		}
		for _, leak := range []string{table, "no such table", "SQL", "sqlite"} {
			if strings.Contains(msg, leak) {
				t.Errorf("%s 的错误文本泄露了内部细节 %q: %s", path, leak, msg)
			}
		}
	}
}

// 用户端接口只认用户令牌：管理员令牌来自另一张表，不能冒充同名或同 id 的用户。
func TestUserRoutesRejectAdminToken(t *testing.T) {
	f := newFullFixture(t)
	_, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	adminTok := dataOf(out)["token"].(string)
	code, out := f.call("POST", "/api/auth/user/register", "",
		`{"username":"frank","password":"pw-frank-123","email":"f@x.co","birth_date":"1990-05-15","gender":"男"}`)
	if code != 200 {
		t.Fatalf("注册: %d %v", code, out)
	}
	userTok := dataOf(out)["token"].(string)

	routes := []struct{ method, path, body string }{
		{"GET", "/api/auth/user/profile", ""},
		{"GET", "/api/user/records", ""},
		{"GET", "/api/user/records/1", ""},
		{"POST", "/api/user/record", `{"birth_date":"1990-05-15","birth_time":"12:00","gender":"男","sizhu":{"nian":"庚午"},"gua_name":"夬","yuan_tang":6,"huang_ji":1711,"result_json":{},"tiaowen_refs":[1711]}`},
	}
	for _, r := range routes {
		if code, out := f.call(r.method, r.path, adminTok, r.body); code != 403 {
			t.Errorf("%s %s 用管理员令牌应 403，得到 %d %v", r.method, r.path, code, out)
		}
		if code, _ := f.call(r.method, r.path, userTok, r.body); code == 401 || code == 403 {
			t.Errorf("%s %s 用用户令牌不应被鉴权拒绝，得到 %d", r.method, r.path, code)
		}
	}
}

// 改过密码后，旧令牌不能再续期；没有密码指纹的令牌也不能续期；重新登录的新令牌可以。
func TestRefreshRejectsTokenAfterPasswordChange(t *testing.T) {
	f := newFullFixture(t)
	code, out := f.call("POST", "/api/auth/user/register", "",
		`{"username":"gina","password":"pw-gina-123","email":"g@x.co","birth_date":"1990-05-15","gender":"女"}`)
	if code != 200 {
		t.Fatalf("注册: %d %v", code, out)
	}
	oldTok := dataOf(out)["token"].(string)
	if code, _ := f.call("POST", "/api/auth/refresh", oldTok, ""); code != 200 {
		t.Fatalf("改密码前续期应 200: %d", code)
	}
	if code, out := f.call("POST", "/api/auth/change-password", oldTok, `{"old_password":"pw-gina-123","new_password":"pw-gina-456"}`); code != 200 {
		t.Fatalf("改密: %d %v", code, out)
	}
	if code, out := f.call("POST", "/api/auth/refresh", oldTok, ""); code != 401 {
		t.Errorf("改密码后旧令牌续期应 401，得到 %d %v", code, out)
	}
	code, out = f.call("POST", "/api/auth/user/login", "", `{"username":"gina","password":"pw-gina-456"}`)
	if code != 200 {
		t.Fatalf("新密码登录: %d", code)
	}
	if code, _ := f.call("POST", "/api/auth/refresh", dataOf(out)["token"].(string), ""); code != 200 {
		t.Errorf("新密码登录得到的令牌应能续期，得到 %d", code)
	}

	// 没有密码指纹的令牌（旧版本签发，或测试里随手签的）不能续期
	var id int64
	if err := storage.UserDB.QueryRow(`SELECT id FROM user WHERE username='gina'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	bare, _ := storage.GenerateToken(id, "gina", "user", "user", "", "")
	if code, _ := f.call("POST", "/api/auth/refresh", bare, ""); code != 401 {
		t.Errorf("无密码指纹的令牌续期应 401，得到 %d", code)
	}

	// 管理员同理：改管理员密码后旧令牌不能续期
	_, out = f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	admTok := dataOf(out)["token"].(string)
	if code, _ := f.call("POST", "/api/auth/refresh", admTok, ""); code != 200 {
		t.Fatalf("管理员续期应 200: %d", code)
	}
	if code, out := f.call("POST", "/api/auth/change-password", admTok, `{"old_password":"Admin-Init-1","new_password":"Admin-New-2"}`); code != 200 {
		t.Fatalf("管理员改密: %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/auth/refresh", admTok, ""); code != 401 {
		t.Errorf("管理员改密后旧令牌续期应 401，得到 %d", code)
	}
}

// 删除接口与创建管理员的失败文本同样不得带库的原文；创建管理员的密码首尾空白按登录口径去掉。
func TestAdminWriteErrorsDoNotLeakAndCreateAdminTrims(t *testing.T) {
	f := newFullFixture(t)
	_, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	at := dataOf(out)["token"].(string)

	body := `{"username":"manager-one","password":"  Mgr-pass-1  ","email":"m1@x.co","role":"manager"}`
	if code, out := f.call("POST", "/api/admin/admins", at, body); code != 200 {
		t.Fatalf("创建管理员: %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/auth/admin/login", "", `{"username":"manager-one","password":"Mgr-pass-1"}`); code != 200 {
		t.Errorf("密码首尾带空格创建的管理员，按去空格的密码应能登录，得到 %d", code)
	}
	code, out := f.call("POST", "/api/admin/admins", at, body) // 重复创建
	msg, _ := out["error"].(string)
	if code != 409 || msg == "" || strings.Contains(msg, "UNIQUE") || strings.Contains(msg, "constraint") || strings.Contains(msg, "admin.") {
		t.Errorf("重复创建应 409 且不带库的原文，得到 %d %q", code, msg)
	}

	if _, err := storage.UserDB.Exec("DROP TABLE usercs"); err != nil {
		t.Fatal(err)
	}
	code, out = f.call("DELETE", "/api/admin/record/user/1", at, "")
	msg, _ = out["error"].(string)
	if code != 500 || msg == "" || strings.Contains(msg, "usercs") || strings.Contains(msg, "no such table") {
		t.Errorf("删除失败应 500 且不带库的原文，得到 %d %q", code, msg)
	}
}
