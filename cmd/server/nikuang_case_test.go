package main

import (
	"strings"
	"testing"

	"tbgo/internal/engine"
	"tbgo/internal/pillars"
)

// 倪匡命书（董慕节批，倪匡亲述并逐条评注，论坛转录）：父属鸡母属鼠，兄属犬、兄属羊、姐属马、妹属狗、弟属马、弟属鼠，
// 妻小三岁。来源与可信度见 mingli.md §5.1。
// 本测试只证明：这些事实对应的号能从坤集表查到，且库文措辞与命书一致；
// 它不证明“由八字推出这些号”——那一步仍需考刻，见 internal/engine/liuqin_cases_test.go 的偏移统计。
func TestNiKuangCaseFactsMapToTables(t *testing.T) {
	initTestEnv(t)
	sz, _ := pillars.GetSiZhu(1935, 5, 30, 12, 37)
	got := sz.Nian.Gan + sz.Nian.Zhi + sz.Yue.Gan + sz.Yue.Zhi + sz.Ri.Gan + sz.Ri.Zhi + sz.Shi.Gan + sz.Shi.Zhi
	if got != "乙亥辛巳丙午甲午" {
		t.Errorf("倪匡四柱应为 乙亥辛巳丙午甲午（mingli.md 更正后），实际 %s", got)
	}
	cases := []struct {
		table, key string
		want       int
		text       string
	}{
		{"乾宫甲流度", "酉", 9453, "父命鸡年"},
		{"坤宫甲流度", "子", 9605, "母命鼠年"},
		{"兄弟甲流度·兄", "戌", 10440, "兄属狗"}, // 命书写“犬”，库写“狗”
		{"兄弟甲流度·兄", "未", 10410, "兄属羊"},
		{"兄弟甲流度·姊", "午", 11224, "姊属马"}, // 命书写“姐”
		{"兄弟甲流度·妹", "戌", 11384, "妹属狗"},
		{"兄弟甲流度·弟", "午", 11074, "弟属马"},
		{"兄弟甲流度·弟", "子", 11014, "弟属鼠"},
		{"年龄差·妻小N年", "3年", 9042, "妻小三年"},
	}
	for _, c := range cases {
		hit := engine.KunjiLookup(c.table, c.key, true)
		if hit == nil || hit.Number != c.want {
			t.Errorf("%s %s 应为 %d，实际 %+v", c.table, c.key, c.want, hit)
			continue
		}
		if a := engine.ArticleLite(c.want); a == nil || !strings.Contains(a.OriginalText, c.text) {
			t.Errorf("%d 库文 %v 应含 %q", c.want, a, c.text)
		}
	}
}
