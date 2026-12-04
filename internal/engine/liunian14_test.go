package engine

import (
	"testing"
)

func TestGetTables14ReturnsIntegrityError(t *testing.T) {
	_, err := GetTables14(t.TempDir())
	if err == nil {
		t.Fatal("不存在十四表文件时应返回完整性校验错误")
	}
}
