package engine

import "testing"

// 元运、六亲起卦、流年基年都按立春干支年数（Chart.LiChunYear），不按公历年：
// 1984-01-15 出生者年柱癸亥（1983 年，中元），1984-02-05 立春后才是甲子（1984 年，下元）。
func TestLiChunYearDrivesYuanYunAndLiuNian(t *testing.T) {
	cases := []struct {
		y, m, d, h, mi int
		nian           string
		liChun         int
		firstLiuNian   string // 1 岁（虚岁）流年干支 = 年柱
	}{
		{1984, 1, 15, 8, 0, "癸亥", 1983, "癸亥"},
		{1984, 2, 5, 8, 0, "甲子", 1984, "甲子"},
		{1999, 12, 31, 23, 30, "己卯", 1999, "己卯"}, // 旧接口 23 时不进位；跨年夜仍是 1999 立春年
		{2000, 1, 1, 0, 30, "己卯", 1999, "己卯"},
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
			// 流年基年：虚岁 1 岁 = 立春年（即年柱所在的年）
			r := DayunTiaowenAt(ch.SiZhu, ch, gender, 1)
			if r.Years[0].Year != c.liChun || r.Years[0].GanZhi != c.firstLiuNian {
				t.Errorf("%v %s: 1 岁流年 %d %s，期望 %d %s", c, gender, r.Years[0].Year, r.Years[0].GanZhi, c.liChun, c.firstLiuNian)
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

// 虚岁：大运与流年同一锚点。每一步大运里的每个岁数 a，其流年 LiChunYear+a−1 必须落在该步的起止年份内，
// 且 1 岁流年的干支就是年柱；立春前后、跨年夜、男女顺逆都要成立。
func TestDaYunAndLiuNianShareXuSuiAnchor(t *testing.T) {
	dates := [][3]int{{1984, 1, 15}, {1984, 2, 5}, {1999, 12, 31}, {2000, 1, 1}, {2000, 2, 3}, {2000, 2, 5}, {1990, 5, 15}, {1925, 1, 10}, {2024, 2, 4}}
	for _, d := range dates {
		ch := mustChartAt(MomentFromClock(d[0], d[1], d[2], 11, 30))
		for _, g := range []string{"男", "女"} {
			rows := ch.DaYun(g)
			if len(rows) == 0 {
				t.Fatalf("%v %s 无大运", d, g)
			}
			res := DayunTiaowenAt(ch.SiZhu, ch, g, 0)
			if res.Years[0].GanZhi != ch.SiZhu.Nian.Gan+ch.SiZhu.Nian.Zhi || res.Years[0].Year != ch.LiChunYear {
				t.Errorf("%v %s: 1 岁流年应是年柱 %s/%d，得到 %s/%d", d, g, ch.SiZhu.Nian.Gan+ch.SiZhu.Nian.Zhi, ch.LiChunYear, res.Years[0].GanZhi, res.Years[0].Year)
			}
			for _, r := range rows {
				for a := r.StartAge; a <= r.EndAge && a <= 80; a++ {
					y := res.Years[a-1].Year
					if y < r.StartYear || y > r.EndYear {
						t.Errorf("%v %s: 大运 %s(%d–%d 岁, %d–%d 年) 里的 %d 岁流年是 %d 年，越界", d, g, r.GanZhi, r.StartAge, r.EndAge, r.StartYear, r.EndYear, a, y)
						break
					}
				}
			}
		}
	}
}
