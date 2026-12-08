package engine

import (
	"strings"
	"testing"
)

func TestPlacesTableSane(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Places {
		if seen[p.ID] {
			t.Errorf("重复 ID %s", p.ID)
		}
		seen[p.ID] = true
		if p.Lon < -180 || p.Lon > 180 || p.Name == "" || p.Region == "" {
			t.Errorf("条目异常 %+v", p)
		}
		// 每个地点都能被时区库解析，并能完成一次换算
		if _, err := ComputeSolarTime(SolarTimeInput{2000, 6, 1, 12, 0, p.Lon, p.TZ}); err != nil {
			t.Errorf("%s 换算失败: %v", p.Name, err)
		}
	}
	// 中国大陆城市经度应落在国土范围内，且都用 Asia/Shanghai
	for _, p := range Places {
		if p.TZ == tzCN && (p.Lon < 73 || p.Lon > 135) {
			t.Errorf("%s 经度 %.2f 不在中国范围", p.Name, p.Lon)
		}
	}
	if !IsAllowedTimezone("Asia/Shanghai") || IsAllowedTimezone("../../etc/passwd") || IsAllowedTimezone("UTC") {
		t.Error("时区白名单判断不对")
	}
}

// 已知的闰月（以万年历公布为准）：2023 闰二月，2020 闰四月，2017 闰六月，2025 闰六月，2024 无闰月。
func TestLeapMonthHints(t *testing.T) {
	cases := []struct {
		y, m, d  int
		leap     int
		contains string
	}{
		{2023, 6, 1, 2, "闰2月"},
		{2020, 6, 1, 4, "闰4月"},
		{2017, 8, 1, 6, "闰6月"},
		{2025, 8, 1, 6, "闰6月"},
		{2024, 6, 1, 0, "无闰月"},
	}
	for _, c := range cases {
		h := GetCalendarHint(c.y, c.m, c.d)
		if h.YearLeap.Month != c.leap {
			t.Errorf("%d 年闰月 %d，期望 %d", c.y, h.YearLeap.Month, c.leap)
		}
		if !strings.Contains(h.Text, c.contains) {
			t.Errorf("%d 提示文字缺少 %q: %s", c.y, c.contains, h.Text)
		}
	}
	// 2023-03-22 起为闰二月第 1 天（2023 年闰二月：3 月 22 日 – 4 月 19 日）
	h := GetCalendarHint(2023, 4, 1)
	if !h.Date.IsLeapMonth || !strings.Contains(h.Text, "正是闰月") {
		t.Errorf("2023-04-01 应在闰二月内: %s", h.Text)
	}
	if h.YearLeap.Start != "2023-03-22" || h.YearLeap.End != "2023-04-19" {
		t.Errorf("2023 闰二月公历范围 %s ~ %s，期望 2023-03-22 ~ 2023-04-19", h.YearLeap.Start, h.YearLeap.End)
	}
	// 年初日期（春节前）属上一农历年：提示里要带出所属农历年的闰月情况
	h = GetCalendarHint(2021, 1, 15)
	if h.Date.LunarYear != 2020 || h.Date.YearLeap.Month != 4 || !strings.Contains(h.Text, "所属农历") {
		t.Errorf("2021-01-15 应属农历庚子年(2020，闰4月): %+v / %s", h.Date, h.Text)
	}
}
