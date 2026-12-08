package storage

import (
	"os"
	"path/filepath"
	"testing"
)

// 规则库与用户库不能是同一个文件：同文件时用户库的 user/admin 表（含口令哈希）会建进
// 进 git 的规则库文件里，而管理端 SQL 控制台只对规则库开放。
func TestEnsureDistinctDatabases(t *testing.T) {
	dir := t.TempDir()
	ml := filepath.Join(dir, "mldata.db")
	us := filepath.Join(dir, "userdata.db")
	if err := os.WriteFile(ml, []byte("ml"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := ensureDistinctDatabases(ml, us); err != nil {
		t.Errorf("不同文件（用户库尚不存在）应通过: %v", err)
	}
	if err := os.WriteFile(us, []byte("us"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ensureDistinctDatabases(ml, us); err != nil {
		t.Errorf("两个都存在的不同文件应通过: %v", err)
	}

	if err := ensureDistinctDatabases(ml, ml); err == nil {
		t.Error("同一路径应拒绝")
	}
	if err := ensureDistinctDatabases(ml, filepath.Join(dir, ".", "sub", "..", "mldata.db")); err == nil {
		t.Error("写法不同的同一路径应拒绝")
	}
	// 用户库尚不存在、但指向规则库所在位置的不同写法
	if err := ensureDistinctDatabases(filepath.Join(dir, "x", "..", "mldata.db"), ml); err == nil {
		t.Error("含 .. 的同一路径应拒绝")
	}

	link := filepath.Join(dir, "link.db")
	if err := os.Symlink(ml, link); err == nil {
		if err := ensureDistinctDatabases(ml, link); err == nil {
			t.Error("软链指向规则库应拒绝")
		}
	}
	hard := filepath.Join(dir, "hard.db")
	if err := os.Link(ml, hard); err == nil {
		if err := ensureDistinctDatabases(ml, hard); err == nil {
			t.Error("硬链指向规则库应拒绝")
		}
	}
}

func TestInitDatabasesRejectsSameFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "same.db")
	if err := InitDatabases(path, path); err == nil {
		t.Fatal("两库同文件时 InitDatabases 应返回错误")
	}
}
