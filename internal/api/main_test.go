package api

import (
	"os"
	"testing"

	"tbgo/internal/engine"
)

// 十四表 CSV 目录默认相对工作目录；测试的工作目录是包目录，必须指向仓库里真实的那份，
// 否则 liu_nian_14 只会得到“文件缺失”的错误信息，快照与断言都看不到正常结构。
func TestMain(m *testing.M) {
	engine.SetTables14Dir("../../database/liunian_14biao")
	os.Exit(m.Run())
}
