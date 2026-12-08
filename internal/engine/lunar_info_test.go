package engine

import "testing"

// 前端“农历”行读取 lunar.monthInChinese / dayInChinese；字段缺失会显示 “undefined月undefined”。
func TestCalculateFullLunarChineseFields(t *testing.T) {
	cases := []struct {
		y, m, d, h int
		month, day string
	}{
		{1990, 5, 15, 12, "四", "廿一"}, // 庚午年四月廿一
		{1935, 5, 30, 12, "四", "廿八"}, // 倪匡：乙亥年四月廿八（mingli.md §5.1）
		{1941, 3, 16, 12, "二", "十九"}, // 黄霑：辛巳年二月十九
	}
	for _, c := range cases {
		got := CalculateFull(c.y, c.m, c.d, c.h, 0, "男").Lunar
		if got["monthInChinese"] != c.month || got["dayInChinese"] != c.day {
			t.Errorf("%d-%02d-%02d: 农历 %v月%v，期望 %s月%s", c.y, c.m, c.d, got["monthInChinese"], got["dayInChinese"], c.month, c.day)
		}
	}
}
