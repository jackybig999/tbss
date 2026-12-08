package engine

import (
	"strings"
	"testing"
)

// 时辰配位必须与元堂定位同源：当前时辰一定出现在元堂爻的标签里，且只出现一次；
// 标签里只有与当前时辰同阴阳的时辰，六个时辰全部分配完。
func TestYaoHoursConsistentWithYuanTang(t *testing.T) {
	cases := []struct {
		y, m, d, h int
		gender     string
	}{
		{1990, 5, 15, 12, "男"}, // 夬（五阳一阴）午时
		{1984, 3, 15, 10, "男"}, // 需
		{1990, 5, 15, 12, "女"},
		{1976, 11, 3, 1, "女"},
		{2001, 8, 20, 22, "男"},
		{1965, 2, 9, 7, "女"},
	}
	order := []rune("子丑寅卯辰巳午未申酉戌亥")
	for _, c := range cases {
		r := CalculateFull(c.y, c.m, c.d, c.h, 30, c.gender)
		if len(r.YaoHours) != 6 {
			t.Fatalf("%+v: yaoHours 长度 %d", c, len(r.YaoHours))
		}
		sc := GetShiChen(c.h)
		yang := IsYangShiChen(c.h)
		total := 0
		for _, lab := range r.YaoHours {
			for _, ch := range lab {
				total++
				idx := strings.IndexRune(string(order), ch) / len("子")
				if (idx < 6) != yang {
					t.Errorf("%+v: 标签含异阴阳时辰 %c: %v", c, ch, r.YaoHours)
				}
			}
		}
		if total != 6 {
			t.Errorf("%+v: 应分配 6 个时辰，实际 %d: %v", c, total, r.YaoHours)
		}
		label := r.YaoHours[6-r.YuanTang.Yao]
		if strings.Count(label, sc) != 1 {
			t.Errorf("%+v: 元堂爻 %d 的标签 %q 不含当前时辰 %s（全部 %v）", c, r.YuanTang.Yao, label, sc, r.YaoHours)
		}
	}
}

func TestYaoHoursOneYinGuaNoon(t *testing.T) {
	r := CalculateFull(1990, 5, 15, 12, 30, "男") // 泽天夬，午时：午未同落上爻
	if r.GuaInfo.Name != "夬" || r.YuanTang.Yao != 6 {
		t.Fatalf("前提变了: %s 元堂%d", r.GuaInfo.Name, r.YuanTang.Yao)
	}
	if r.YaoHours[0] != "午未" {
		t.Errorf("上爻应为 午未，实际 %v", r.YaoHours)
	}
}
