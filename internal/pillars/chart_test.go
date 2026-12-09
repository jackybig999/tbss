package pillars

import (
	"testing"
	"time"

	"github.com/6tail/lunar-go/calendar"
)

func mustChart(t *testing.T, y, mo, d, h, mi int) *Chart {
	t.Helper()
	c, err := Compute(Input{Year: y, Month: mo, Day: d, Hour: h, Minute: mi})
	if err != nil {
		t.Fatalf("Compute(%d-%02d-%02d %02d:%02d): %v", y, mo, d, h, mi, err)
	}
	return c
}

// 立春前后各一分钟：年柱与立春年同时翻过去。立春时刻取自 lunar-go 的节气表，不手写。
func TestLiChunYearAroundLiChunToTheMinute(t *testing.T) {
	for _, year := range []int{1984, 2000, 2024, 2026} {
		lc := calendar.NewSolar(year, 6, 1, 0, 0, 0).GetLunar().GetJieQiTable()["立春"]
		if lc == nil {
			t.Fatalf("%d 年取不到立春", year)
		}
		at := time.Date(lc.GetYear(), time.Month(lc.GetMonth()), lc.GetDay(), lc.GetHour(), lc.GetMinute(), 0, 0, time.UTC)
		if lc.GetSecond() == 0 {
			at = at.Add(-time.Minute) // 恰在整分：取前一分钟才算“之前”
		}
		before, after := at, at.Add(time.Minute)
		b := mustChart(t, before.Year(), int(before.Month()), before.Day(), before.Hour(), before.Minute())
		a := mustChart(t, after.Year(), int(after.Month()), after.Day(), after.Hour(), after.Minute())
		if b.LiChunYear != year-1 || a.LiChunYear != year {
			t.Errorf("%d 年立春 %s：前一分钟 LiChunYear=%d（应 %d），后一分钟 %d（应 %d）", year, lc.ToYmdHms(), b.LiChunYear, year-1, a.LiChunYear, year)
		}
		// 年柱干支与立春年自洽
		if idx, _ := jiaziIndex(a.SiZhu.Nian); idx != mod60(year-4) {
			t.Errorf("%d 年立春后年柱 %s 与立春年不符", year, gz(a.SiZhu.Nian))
		}
		if idx, _ := jiaziIndex(b.SiZhu.Nian); idx != mod60(year-5) {
			t.Errorf("%d 年立春前年柱 %s 与前一年不符", year, gz(b.SiZhu.Nian))
		}
	}
}

// 公历年初（立春之前）出生的人，立春年是前一年；公历年末在立春之后，立春年是本年。
func TestLiChunYearAcrossCalendarYear(t *testing.T) {
	cases := []struct {
		y, mo, d, h, mi int
		nian            string
		want            int
	}{
		{1984, 1, 15, 12, 0, "癸亥", 1983}, // 元运旧口径按公历年误作 1984，应属 1983 年
		{1984, 2, 5, 12, 0, "甲子", 1984},
		{1999, 12, 31, 23, 30, "己卯", 1999}, // 跨年夜
		{2000, 1, 1, 0, 30, "己卯", 1999},    // 元旦凌晨仍属 1999 立春年
		{2000, 2, 5, 12, 0, "庚辰", 2000},
		{2023, 12, 31, 12, 0, "癸卯", 2023},
	}
	for _, c := range cases {
		ch := mustChart(t, c.y, c.mo, c.d, c.h, c.mi)
		if gz(ch.SiZhu.Nian) != c.nian || ch.LiChunYear != c.want {
			t.Errorf("%d-%02d-%02d %02d:%02d 年柱=%s LiChunYear=%d，期望 %s / %d", c.y, c.mo, c.d, c.h, c.mi, gz(ch.SiZhu.Nian), ch.LiChunYear, c.nian, c.want)
		}
	}
}

// 出生地使“北京时间的绝对时刻”与钟表读数不在同一年：立春年以绝对时刻为准。
// 东京（UTC+9）2024-02-04 17:30 钟表读数 = 北京时间 16:30，已过立春（16:26）；同地 17:20 = 北京 16:20，未到。
func TestLiChunYearUsesAbsoluteInstant(t *testing.T) {
	lon := 139.69
	pre, err := Compute(Input{Year: 2024, Month: 2, Day: 4, Hour: 17, Minute: 20, Longitude: &lon, Timezone: "Asia/Tokyo"})
	if err != nil {
		t.Skip("Asia/Tokyo 不在白名单：" + err.Error())
	}
	post, _ := Compute(Input{Year: 2024, Month: 2, Day: 4, Hour: 17, Minute: 30, Longitude: &lon, Timezone: "Asia/Tokyo"})
	if pre.LiChunYear != 2023 || post.LiChunYear != 2024 {
		t.Errorf("东京 17:20/17:30 的立春年应为 2023/2024，得到 %d/%d", pre.LiChunYear, post.LiChunYear)
	}
}

func TestLiChunYearOfRejectsInconsistent(t *testing.T) {
	if y, ok := LiChunYearOf(2024, Pillar{"甲", "辰"}); !ok || y != 2024 {
		t.Errorf("甲辰=2024 应得 2024，得到 %d %v", y, ok)
	}
	if y, ok := LiChunYearOf(2024, Pillar{"癸", "卯"}); !ok || y != 2023 {
		t.Errorf("癸卯=2023 应得 2023，得到 %d %v", y, ok)
	}
	for _, p := range []Pillar{{"乙", "巳"}, {"甲", "丑"}, {"", ""}, {"甲", "子"}} {
		if y, ok := LiChunYearOf(2024, p); ok {
			t.Errorf("%v 与 2024 对不上，却得到 %d", p, y)
		}
	}
}

func TestChartWinterHalfAndLunar(t *testing.T) {
	c := mustChart(t, 2023, 12, 22, 12, 0) // 冬至当日
	if !c.WinterHalf {
		t.Error("冬至当日应算冬半年")
	}
	c = mustChart(t, 2023, 6, 21, 12, 0) // 夏至当日
	if c.WinterHalf {
		t.Error("夏至当日应算夏半年")
	}
	if c.Lunar.Year != 2023 || c.Lunar.MonthInChinese == "" || c.Lunar.DayInChinese == "" {
		t.Errorf("农历信息不全: %+v", c.Lunar)
	}
}

func TestComputeRejectsBadInput(t *testing.T) {
	bad := []Input{
		{Year: 999, Month: 1, Day: 1}, {Year: 2024, Month: 2, Day: 30}, {Year: 2024, Month: 1, Day: 1, Hour: 24},
		{Year: 2024, Month: 1, Day: 1, PlaceID: "nowhere"},
	}
	for _, in := range bad {
		if _, err := Compute(in); err == nil {
			t.Errorf("%+v 应被拒绝", in)
		}
	}
}

// ChartAt 不校验会让 lunar-go 在年份过大时持锁 panic；两套时间任一超范围都必须返回错误。
func TestChartAtRejectsOutOfRange(t *testing.T) {
	good := MomentFromClock(2000, 1, 1, 0, 0)
	if _, err := ChartAt(good); err != nil {
		t.Fatal(err)
	}
	bad := good
	bad.Year = 3001
	if _, err := ChartAt(bad); err == nil {
		t.Error("真太阳时年份 3001 应被拒绝")
	}
	bad = good
	bad.JieqiYear = 999
	if _, err := ChartAt(bad); err == nil {
		t.Error("绝对时刻年份 999 应被拒绝")
	}
}
