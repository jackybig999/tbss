package main

import (
	"strings"
	"testing"

	"tbgo/internal/engine"
)

// 十九法秘解第三法的兄弟姊妹表：48 个号的库内条文必须与生肖一一对应（书页 6–8，库文逐条核对）。
func TestKunjiExtraSiblingTables(t *testing.T) {
	initTestEnv(t)
	animals := []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}
	want := map[string]struct {
		prefix string
		start  int
	}{
		"兄弟甲流度·兄": {"兄属", 10340}, "兄弟甲流度·弟": {"弟属", 11014},
		"兄弟甲流度·姊": {"姊属", 11164}, "兄弟甲流度·妹": {"妹属", 11284},
	}
	for name, w := range want {
		tb := engine.GetKunjiTable(name)
		if tb == nil || len(tb.Rows) != 12 {
			t.Fatalf("坤集应含表 %s（12 行），实际 %+v", name, tb)
		}
		for i, row := range tb.Rows {
			if row.Number != w.start+10*i {
				t.Errorf("%s %s 号 %d，应为 %d", name, row.Key, row.Number, w.start+10*i)
			}
			a := engine.ArticleLite(row.Number)
			if a == nil || !strings.Contains(a.OriginalText, w.prefix+animals[i]) {
				t.Errorf("%s %s(%d) 库文 %v，应含 %s%s", name, row.Key, row.Number, a, w.prefix, animals[i])
			}
		}
	}
	hit := engine.KunjiLookup("兄弟甲流度·妹", "猪", true)
	if hit == nil || hit.Number != 11394 {
		t.Errorf("妹属猪应查到 11394，实际 %+v", hit)
	}
	// 原有表不受影响。
	if hit := engine.KunjiLookup("乾宫甲流度", "子", true); hit == nil || hit.Number != 9003 {
		t.Errorf("乾宫甲流度 子 应为 9003，实际 %+v", hit)
	}
}
