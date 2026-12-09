package api

import (
	"testing"

	"tbgo/internal/storage"
)

// 管理端列表查询失败时必须返回 500 与 {success:false,error}，不得吞成 200+空列表（L0 §10）。
// 做法：删掉对应的表，让查询必然失败。
func TestAdminListQueryFailureReturns500(t *testing.T) {
	f := newFullFixture(t)
	code, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	if code != 200 {
		t.Fatalf("管理员登录: %d", code)
	}
	at := dataOf(out)["token"].(string)

	cases := []struct {
		name, path string
		db         string // tb 或 user
		table      string
	}{
		{"zw-articles", "/api/admin/zw-articles", "tb", "zw_data"},
		{"ml-rules", "/api/admin/ml-rules", "tb", "ly_rule"},
		{"calibrations", "/api/admin/calibrations", "user", "calibration_records"},
		{"records/user", "/api/admin/records/user", "user", "usercs"},
		{"records/guest", "/api/admin/records/guest", "user", "othercs"},
	}
	for _, tc := range cases {
		// 先确认正常时是 200，再删表。
		if code, _ := f.call("GET", tc.path, at, ""); code != 200 {
			t.Fatalf("%s 正常查询应为 200，得到 %d", tc.name, code)
		}
		db := storage.TbDB
		if tc.db == "user" {
			db = storage.UserDB
		}
		if _, err := db.Exec("DROP TABLE " + tc.table); err != nil {
			t.Fatalf("%s 删表: %v", tc.name, err)
		}
		code, out := f.call("GET", tc.path, at, "")
		if code != 500 || out["success"] != false {
			t.Errorf("%s 查询失败应为 500+success:false，得到 %d %v", tc.name, code, out)
		}
		if msg, _ := out["error"].(string); msg == "" {
			t.Errorf("%s 失败响应应带 error 文本: %v", tc.name, out)
		}
	}
}
