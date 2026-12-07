package storage

import (
	"os"
	"path/filepath"
	"testing"
)

// 全新安装：没有预置的 userdata.db 也必须能初始化，并且关键表和索引都存在。
func TestInitDatabasesFreshUserdata(t *testing.T) {
	ml := filepath.Join("..", "..", "database", "mldata.db")
	if _, err := os.Stat(ml); err != nil {
		t.Skipf("缺少规则库 %s: %v", ml, err)
	}
	t.Setenv("ADMIN_INITIAL_PASSWORD", "fresh-install-test-pass")
	ud := filepath.Join(t.TempDir(), "userdata.db")
	if err := InitDatabases(ml, ud); err != nil {
		t.Fatalf("全新 userdata.db 初始化失败: %v", err)
	}
	t.Cleanup(CloseDatabases)
	for _, tbl := range []string{"user", "admin", "usercs", "othercs", "calibration_records"} {
		var n int
		if err := UserDB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", tbl).Scan(&n); err != nil || n != 1 {
			t.Errorf("缺少表 %s (n=%d err=%v)", tbl, n, err)
		}
	}
	var admins int
	if err := UserDB.QueryRow("SELECT COUNT(*) FROM admin WHERE username='superadmin'").Scan(&admins); err != nil || admins != 1 {
		t.Errorf("应创建 superadmin: n=%d err=%v", admins, err)
	}
	// 考刻记录的真实写入（与 internal/api/calc.go 的 INSERT 同列）必须成功。
	if _, err := UserDB.Exec(`INSERT INTO calibration_records (user_id, precise_time, adjust_value, confidence, created_at) VALUES (?, ?, ?, ?, ?)`,
		"u", "{}", 1.0, 80.0, "2026-01-01T00:00:00.000Z"); err != nil {
		t.Errorf("写入 calibration_records 失败: %v", err)
	}
	// 再初始化一次（模拟重启）不应报错也不应重复创建管理员。
	if err := InitDatabases(ml, ud); err != nil {
		t.Fatalf("重复初始化失败: %v", err)
	}
	if err := UserDB.QueryRow("SELECT COUNT(*) FROM admin WHERE username='superadmin'").Scan(&admins); err != nil {
		t.Fatal(err)
	}
	if admins != 1 {
		t.Errorf("重启后 superadmin 数量 = %d，应为 1", admins)
	}
}
