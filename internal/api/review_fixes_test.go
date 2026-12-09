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
	for _, bad := range []string{"hour=abc", "age=abc", "minute=1.5", "year=19x0"} {
		url := strings.Replace(ok, bad[:strings.Index(bad, "=")]+"=", "_ignored=", 1) + "&" + bad
		code, out := f.call("GET", url, "", "")
		if code != 400 || out["success"] != false {
			t.Errorf("%s 应 400，得到 %d %v", bad, code, out)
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
	} {
		db := storage.TbDB
		if table == "calibration_records" {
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
