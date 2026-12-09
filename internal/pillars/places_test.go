package pillars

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

func TestChinaDSTNote(t *testing.T) {
	// 中国夏令时：1986-05-04 起至 09-14，1987–1991 为 4 月中旬至 9 月中旬
	in := [][3]int{{1986, 5, 4}, {1986, 9, 13}, {1988, 8, 7}, {1991, 4, 14}, {1991, 9, 14}}
	out := [][3]int{{1985, 7, 1}, {1986, 5, 3}, {1986, 9, 15}, {1988, 12, 1}, {1991, 4, 13}, {1991, 9, 16}, {1992, 7, 1}, {2000, 7, 1}}
	for _, c := range in {
		n := ChinaDSTNote(c[0], c[1], c[2])
		if n == "" {
			t.Errorf("%v 在夏令时期间，应有提示", c)
		}
	}
	if n := ChinaDSTNote(1988, 8, 7); !strings.Contains(n, "1988-08-07 16:50 请填 15:50") || !strings.Contains(n, "不考虑夏令时") {
		t.Errorf("提示缺案例或缺“不考虑夏令时”的说明: %s", n)
	}
	for _, c := range out {
		if n := ChinaDSTNote(c[0], c[1], c[2]); n != "" {
			t.Errorf("%v 不在夏令时期间，不应有提示: %s", c, n)
		}
	}
}
