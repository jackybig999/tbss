package engine

import "testing"

// 元运、六亲起卦、流年基年都按立春干支年数（Chart.LiChunYear），不按公历年：
// 1984-01-15 出生者年柱癸亥（1983 年，中元），1984-02-05 立春后才是甲子（1984 年，下元）。
func TestLiChunYearDrivesYuanYunAndLiuNian(t *testing.T) {
	cases := []struct {
		y, m, d, h, mi int
		nian           string
		liChun         int
		firstLiuNian   string // 1 岁流年干支
	}{
		{1984, 1, 15, 8, 0, "癸亥", 1983, "甲子"},
		{1984, 2, 5, 8, 0, "甲子", 1984, "乙丑"},
		{1999, 12, 31, 23, 30, "己卯", 1999, "庚辰"}, // 旧接口 23 时不进位；跨年夜仍是 1999 立春年
		{2000, 1, 1, 0, 30, "己卯", 1999, "庚辰"},
	}
	for _, c := range cases {
		bm := MomentFromClock(c.y, c.m, c.d, c.h, c.mi)
		ch := mustChartAt(bm)
		if ch.SiZhu.Nian.Gan+ch.SiZhu.Nian.Zhi != c.nian || ch.LiChunYear != c.liChun {
			t.Fatalf("%v: 年柱=%v LiChunYear=%d", c, ch.SiZhu.Nian, ch.LiChunYear)
		}
		for _, gender := range []string{"男", "女"} {
			// 六亲起卦用立春年定元运
			got := CalculateFromChart(ch, gender).PillarGua
			want := QinGuaFromSizhu(ch.SiZhu, c.liChun, gender)
			if got.Xiongdi.FullName != want.Xiongdi.FullName || got.Zinv.FullName != want.Zinv.FullName ||
				got.Fumu.FullName != want.Fumu.FullName || got.Fuqi.FullName != want.Fuqi.FullName {
				t.Errorf("%v %s: 六亲起卦没有用立春年 %d 定元运", c, gender, c.liChun)
			}
			// 流年基年：1 岁 = 立春年 + 1
			r := DayunTiaowenAt(ch.SiZhu, ch, gender, 1)
			if r.Years[0].Year != c.liChun+1 || r.Years[0].GanZhi != c.firstLiuNian {
				t.Errorf("%v %s: 1 岁流年 %d %s，期望 %d %s", c, gender, r.Years[0].Year, r.Years[0].GanZhi, c.liChun+1, c.firstLiuNian)
			}
		}
	}
	// 元运分界本身（1864/1924/1984 三个立春年）按立春年判
	for year, want := range map[int]string{1863: "下元", 1864: "上元", 1923: "上元", 1924: "中元", 1983: "中元", 1984: "下元"} {
		if got := GetYuanYun(year); got != want {
			t.Errorf("GetYuanYun(%d)=%s，期望 %s", year, got, want)
		}
	}
}

// 1984-01-15（立春年 1983，中元）与 1984-02-05（立春年 1984，下元）的余 5 寄宫结果不同，
// 证明立春前出生者不会再被误判为下一元。
func TestPillarQiGuaYuanYunSwitchesAtLiChun(t *testing.T) {
	pre := mustChartAt(MomentFromClock(1984, 1, 15, 8, 0))
	a := QinGuaFromSizhu(pre.SiZhu, pre.LiChunYear, "男")
	b := QinGuaFromSizhu(pre.SiZhu, 1984, "男") // 若误用公历年
	if a.Xiongdi.FullName == b.Xiongdi.FullName && a.Zinv.FullName == b.Zinv.FullName {
		t.Skip("该命例的兄弟/子女宫不涉及余 5 寄宫，元运差异看不出来")
	}
	got := CalculateFromChart(pre, "男").PillarGua
	if got.Xiongdi.FullName != a.Xiongdi.FullName {
		t.Errorf("1984-01-15 兄弟宫 %s，应按中元得 %s（误用公历年会得 %s）", got.Xiongdi.FullName, a.Xiongdi.FullName, b.Xiongdi.FullName)
	}
}
