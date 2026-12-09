package pillars

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

// 独立的第二条公式（Spencer 1971 傅里叶式，精度约 ±30 秒）：与 NOAA 式交叉检验，两者原理不同。
func spencerEoTSec(utc time.Time) float64 {
	doy := float64(utc.YearDay())
	g := 2 * math.Pi / 365 * (doy - 1 + (float64(utc.Hour())-12)/24)
	return 229.18 * (0.000075 + 0.001868*math.Cos(g) - 0.032077*math.Sin(g) - 0.014615*math.Cos(2*g) - 0.040849*math.Sin(2*g)) * 60
}

func TestEquationOfTimeCrossCheck(t *testing.T) {
	worst := 0.0
	for y := 1950; y <= 2060; y += 5 {
		for d := 0; d < 365; d += 7 {
			u := time.Date(y, 1, 1, 12, 0, 0, 0, time.UTC).AddDate(0, 0, d)
			a, b := EquationOfTimeSec(u), spencerEoTSec(u)
			if diff := math.Abs(a - b); diff > worst {
				worst = diff
			}
		}
	}
	t.Logf("NOAA 式与 Spencer 式最大差 %.1f 秒", worst)
	if worst > 60 {
		t.Fatalf("两条独立公式相差 %.1f 秒，超过 60 秒", worst)
	}
}

// 全年已知特征点（USNO/NOAA 常见公布值，约数到秒，容差 10 秒）：
// 11 月初约 +16 分 25 秒（极大），2 月中约 −14 分 15 秒（极小），4 月中旬/6 月中旬/9 月初/12 月底接近 0。
func TestEquationOfTimeKnownPoints(t *testing.T) {
	cases := []struct {
		date string
		min  float64
	}{
		{"2023-11-03", 16 + 25.0/60},
		{"2023-02-11", -(14 + 14.0/60)},
		{"2023-05-14", 3 + 40.0/60},
		{"2023-07-26", -(6 + 30.0/60)},
		{"2023-04-16", 0.0},
		{"2023-06-13", 0.0},
		{"2023-09-01", 0.0},
		{"2023-12-25", 0.0},
	}
	for _, c := range cases {
		d, _ := time.Parse("2006-01-02", c.date)
		got := EquationOfTimeSec(d.Add(12*time.Hour)) / 60
		tol := 10.0 / 60 // 特征日的公布值约到秒，实测偏差 ≤3 秒
		if c.min == 0 {
			tol = 1.0 // 过零点日期只是约数，容 1 分钟
		}
		if math.Abs(got-c.min) > tol {
			t.Errorf("%s 均时差 %.3f 分，期望约 %.3f 分", c.date, got, c.min)
		}
	}
}

func TestComputeSolarTimeBeijingNoon(t *testing.T) {
	// 北京 116.41°E，2026-05-15 12:30 北京时间：经度修正 = (116.41−120)×4 = −14.36 分，均时差约 +3.7 分
	r, err := ComputeSolarTime(SolarTimeInput{2026, 5, 15, 12, 30, 116.41, "Asia/Shanghai"})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.LonCorrectionSec/60+14.36) > 0.01 {
		t.Errorf("经度修正 %.2f 分", r.LonCorrectionSec/60)
	}
	if r.DSTMin != 0 || r.UTCOffsetMin != 480 {
		t.Errorf("偏移 %d 夏令时 %d", r.UTCOffsetMin, r.DSTMin)
	}
	t.Logf("真太阳时 %s 总差 %.1f 分", r.SolarTime, r.TotalSec/60)
}

// 系统不考虑夏令时：1988-07-01（中国夏令时期间）与 1988-12-01 的真太阳时−钟表时间只差经度与均时差，
// 夏令时项恒为 0；只在 Notes 里提示“若所填是夏令时钟表读数，请减 1 小时重填”。
func TestChinaDST1988IsIgnored(t *testing.T) {
	r, err := ComputeSolarTime(SolarTimeInput{1988, 7, 1, 12, 0, 120, "Asia/Shanghai"})
	if err != nil {
		t.Fatal(err)
	}
	if r.DSTMin != 0 || r.DSTCorrectionSec != 0 || r.UTCOffsetMin != 480 || r.StdMeridian != 120 {
		t.Fatalf("1988-07-01 应按标准时间 UTC+8 换算、夏令时项为 0: %+v", r)
	}
	if !hasNote(r, "请减 1 小时重填") {
		t.Errorf("夏令时期间应有提示: %v", r.Notes)
	}
	// 与同一年冬季同口径：东经 120° 时，经度修正为 0，合计只剩均时差
	if math.Abs(r.TotalSec-r.EquationOfTimeSec) > 1e-6 {
		t.Errorf("东经 120° 按标准时间，合计应等于均时差: %+v", r)
	}
	r2, _ := ComputeSolarTime(SolarTimeInput{1988, 12, 1, 12, 0, 120, "Asia/Shanghai"})
	if r2.DSTMin != 0 || r2.UTCOffsetMin != 480 || hasNote(r2, "夏令时") {
		t.Errorf("1988-12 应按标准时间且无夏令时提示: %+v", r2)
	}
	// 夏令时切换日的任何钟表时刻（含不存在、重复的）都按标准时间读，不报“不存在/出现两次”
	for _, c := range []SolarTimeInput{{1986, 9, 14, 1, 30, 120, "Asia/Shanghai"}, {1986, 5, 4, 2, 30, 120, "Asia/Shanghai"}} {
		r, err := ComputeSolarTime(c)
		if err != nil || hasNote(r, "出现了两次") || hasNote(r, "并不存在") || r.UTCOffsetMin != 480 {
			t.Errorf("%+v 应直接按标准时间: %+v %v", c, r, err)
		}
	}
}

func TestRollOverAt23(t *testing.T) {
	// 构造：东经 120 的地方，均时差在 11 月为 +16 分，钟表 22:50 → 真太阳时约 23:06 → 算第二天子时
	r, err := ComputeSolarTime(SolarTimeInput{2023, 11, 3, 22, 50, 120, "Asia/Shanghai"})
	if err != nil {
		t.Fatal(err)
	}
	if !r.RolledToNextDay || r.SolarHour != 23 {
		t.Fatalf("应进位: 真太阳时 %s rolled=%v", r.SolarTime, r.RolledToNextDay)
	}
	if r.Effective.Day != 4 || r.Effective.Hour != 0 || r.Effective.Month != 11 {
		t.Errorf("实际排盘应为 11-04 0 时: %+v", r.Effective)
	}
	// 跨月、跨年
	r, _ = ComputeSolarTime(SolarTimeInput{2023, 12, 31, 23, 10, 125, "Asia/Shanghai"})
	if r.Effective.Year != 2024 || r.Effective.Month != 1 || r.Effective.Day != 1 {
		t.Errorf("跨年进位错误: %+v (真太阳时 %s)", r.Effective, r.SolarTime)
	}
	// 反向：纽约（西经 74.01）钟表 00:05，真太阳时落到前一天 23 点之后 → 算“当天子时”，日期不变
	r, _ = ComputeSolarTime(SolarTimeInput{2023, 2, 11, 0, 5, -74.01, "America/New_York"})
	if r.SolarTime[:10] != "2023-02-10" || r.SolarHour != 23 {
		t.Fatalf("纽约 00:05 真太阳时应在前一天 23 点后: %s", r.SolarTime)
	}
	if !r.RolledToNextDay || r.Effective.Day != 11 || r.Effective.Month != 2 || r.Effective.Hour != 0 {
		t.Errorf("应算 02-11 的子时（日期不变）: %+v", r.Effective)
	}
	// 不进位的普通情形
	r, _ = ComputeSolarTime(SolarTimeInput{2023, 6, 1, 12, 0, 120, "Asia/Shanghai"})
	if r.RolledToNextDay || r.Effective.Hour != r.SolarHour {
		t.Errorf("不应进位: %+v", r)
	}
}

func TestInputValidation(t *testing.T) {
	if _, err := ComputeSolarTime(SolarTimeInput{2023, 2, 30, 12, 0, 120, "Asia/Shanghai"}); err == nil {
		t.Error("2 月 30 日应拒绝")
	}
	if _, err := ComputeSolarTime(SolarTimeInput{2023, 2, 10, 12, 0, 200, "Asia/Shanghai"}); err == nil {
		t.Error("经度 200 应拒绝")
	}
	if _, err := ComputeSolarTime(SolarTimeInput{2023, 2, 10, 12, 0, 120, "../../etc/passwd"}); err == nil {
		t.Error("非法时区应拒绝")
	}
}

// 年份超出 1678–2262 时 UnixNano 会溢出；改用儒略日后全年份范围内均时差必须仍在合理量级。
func TestEquationOfTimeOutsideUnixNanoRange(t *testing.T) {
	for _, y := range []int{1000, 1500, 1600, 1800, 2262, 2300, 2600, 3000} {
		r, err := ComputeSolarTime(SolarTimeInput{y, 11, 3, 12, 0, 120, "Asia/Shanghai"})
		if err != nil {
			t.Fatalf("%d: %v", y, err)
		}
		min := r.EquationOfTimeSec / 60
		if min < 12 || min > 20 {
			t.Errorf("%d-11-03 均时差 %.1f 分，应在 +16 分左右", y, min)
		}
		u := time.Date(y, 11, 3, 4, 0, 0, 0, time.UTC) // 仅用于与 Spencer 式比较
		if d := math.Abs(r.EquationOfTimeSec - spencerEoTSec(u)); d > 150 {
			t.Errorf("%d 年两条公式相差 %.0f 秒", y, d)
		}
	}
}

// 儒略日往返：日期 ↔ 秒数必须互逆，含 1500 年儒略历闰日、1582 年改历、月末与世纪边界。
func TestCivilRoundTrip(t *testing.T) {
	cases := [][6]int{
		{1000, 1, 1, 0, 0, 0}, {1500, 2, 29, 23, 59, 59}, {1582, 10, 4, 23, 59, 59}, {1582, 10, 15, 0, 0, 0},
		{1900, 2, 28, 12, 30, 15}, {2000, 2, 29, 0, 0, 1}, {2023, 12, 31, 23, 59, 59}, {3000, 12, 31, 23, 0, 0}, {2024, 2, 29, 6, 6, 6},
	}
	for _, c := range cases {
		sec := civilToUnixSec(c[0], c[1], c[2], c[3], c[4], c[5])
		y, m, d, h, mi, s := jdSecToCivil(sec)
		if [6]int{y, m, d, h, mi, s} != c {
			t.Errorf("往返不一致: %v -> %v", c, [6]int{y, m, d, h, mi, s})
		}
	}
}

// 进位按 lunar-go 的历法：1500 年是儒略历（2 月有 29 日），1582-10-04 的下一天是 10-15。
func TestRollOverUsesCalendarOfLunarGo(t *testing.T) {
	r := NoCorrection(1500, 2, 28, 23, 30)
	if r.Effective.Month != 2 || r.Effective.Day != 29 {
		t.Errorf("1500-02-28 23 时进位应为 02-29: %+v", r.Effective)
	}
	r = NoCorrection(1582, 10, 4, 23, 30)
	if r.Effective.Month != 10 || r.Effective.Day != 15 {
		t.Errorf("1582-10-04 23 时进位应为 10-15: %+v", r.Effective)
	}
	// 选了出生地时也一致，并且 1500-02-29 这个日期要被接受（与不选出生地一致）
	rs, err := ComputeSolarTime(SolarTimeInput{1500, 2, 29, 12, 0, 116.41, "Asia/Shanghai"})
	if err != nil {
		t.Fatalf("1500-02-29 应被接受: %v", err)
	}
	if rs.Effective.Year != 1500 {
		t.Errorf("%+v", rs.Effective)
	}
	rs, _ = ComputeSolarTime(SolarTimeInput{1999, 12, 31, 22, 55, 125, "Asia/Shanghai"})
	if rs.Effective.Year != 2000 || rs.Effective.Month != 1 || rs.Effective.Day != 1 {
		t.Errorf("跨年进位: %+v 真太阳时 %s", rs.Effective, rs.SolarTime)
	}
}

func hasNote(r SolarTimeResult, sub string) bool {
	for _, n := range r.Notes {
		if strings.Contains(n, sub) {
			return true
		}
	}
	return false
}

// 海外地点同一口径：悉尼 1 月、伦敦 7 月虽在夏令时，也按标准时间（UTC+10、UTC+0）换算并给提示。
func TestSouthernAndEuropeDSTIsIgnored(t *testing.T) {
	r, err := ComputeSolarTime(SolarTimeInput{2023, 1, 15, 12, 0, 151.21, "Australia/Sydney"})
	if err != nil || r.UTCOffsetMin != 600 || r.DSTMin != 0 || r.StdMeridian != 150 || !hasNote(r, "夏令时") {
		t.Errorf("悉尼 1 月: %+v %v", r, err)
	}
	r, _ = ComputeSolarTime(SolarTimeInput{2023, 7, 15, 12, 0, 151.21, "Australia/Sydney"})
	if r.UTCOffsetMin != 600 || r.DSTMin != 0 || hasNote(r, "夏令时") {
		t.Errorf("悉尼 7 月: %+v", r)
	}
	r, _ = ComputeSolarTime(SolarTimeInput{2023, 7, 1, 12, 0, -0.13, "Europe/London"})
	if r.UTCOffsetMin != 0 || r.DSTMin != 0 || r.StdMeridian != 0 || !hasNote(r, "夏令时") {
		t.Errorf("伦敦 7 月: %+v", r)
	}
}

// 早于标准时制度的年份：钟表读数按出生地地方平时，只加均时差，不做经度修正。
func TestLocalMeanTimeBeforeStandardTime(t *testing.T) {
	r, err := ComputeSolarTime(SolarTimeInput{1850, 6, 1, 12, 0, 116.41, "Asia/Shanghai"})
	if err != nil {
		t.Fatal(err)
	}
	if r.LonCorrectionSec != 0 || math.Abs(r.TotalSec-r.EquationOfTimeSec) > 1e-9 || !hasNote(r, "地方平时") {
		t.Errorf("LMT 年份应只加均时差: %+v", r)
	}
}

// 合计必须等于“真太阳时 − 钟表时间”，分解项（经度、夏令时、均时差）之和与它自洽。
func TestTotalMatchesSolarMinusClock(t *testing.T) {
	cases := []SolarTimeInput{
		{2023, 11, 3, 22, 50, 116.41, "Asia/Shanghai"}, {1988, 7, 11, 1, 30, 121.47, "Asia/Shanghai"},
		{2023, 2, 11, 0, 5, -74.01, "America/New_York"}, {2023, 1, 15, 12, 0, 151.21, "Australia/Sydney"},
		{1917, 6, 29, 1, 30, 113.26, "Asia/Shanghai"}, {1500, 3, 1, 8, 0, 114.31, "Asia/Shanghai"},
	}
	for _, c := range cases {
		r, err := ComputeSolarTime(c)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(r.TotalSec-(r.LonCorrectionSec+r.DSTCorrectionSec+r.EquationOfTimeSec)) > 1e-6 {
			t.Errorf("%+v 分解项之和 != 合计", c)
		}
		clock := civilToUnixSec(c.Year, c.Month, c.Day, c.Hour, c.Minute, 0)
		var y, mo, d, h, mi, s int
		fmt.Sscanf(r.SolarTime, "%d-%d-%d %d:%d:%d", &y, &mo, &d, &h, &mi, &s)
		solar := civilToUnixSec(y, mo, d, h, mi, s)
		if math.Abs((solar-clock)-r.TotalSec) > 1.0 {
			t.Errorf("%+v 真太阳时−钟表 = %.1f 秒，合计 %.1f 秒", c, solar-clock, r.TotalSec)
		}
	}
}

// 夏令时不一定是整 1 小时：标准时偏移取“之前最近一段非夏令时”的偏移，绝对时刻（决定年月柱）才对。
func TestStandardOffsetForNonHourDST(t *testing.T) {
	cases := []struct {
		in      SolarTimeInput
		offMin  int    // 期望标准时偏移（分钟）
		instant string // 期望绝对时刻（北京时间）
	}{
		{SolarTimeInput{1943, 7, 1, 12, 0, -0.13, "Europe/London"}, 0, "1943-07-01 20:00:00"},      // 双重夏令时 +2，标准时 UTC+0
		{SolarTimeInput{1941, 10, 1, 12, 0, 114.17, "Asia/Hong_Kong"}, 480, "1941-10-01 12:00:00"}, // 夏令时 +30 分，标准时 UTC+8
		{SolarTimeInput{1988, 7, 1, 12, 0, 116.41, "Asia/Shanghai"}, 480, "1988-07-01 12:00:00"},   // 整 1 小时的常规情形
		{SolarTimeInput{2023, 7, 1, 12, 0, -0.13, "Europe/London"}, 0, "2023-07-01 20:00:00"},
	}
	for _, c := range cases {
		r, err := ComputeSolarTime(c.in)
		if err != nil {
			t.Fatalf("%+v: %v", c.in, err)
		}
		if r.UTCOffsetMin != c.offMin || r.InstantText != c.instant {
			t.Errorf("%+v: 标准时偏移 %d 分、绝对时刻 %s，期望 %d 分、%s", c.in, r.UTCOffsetMin, r.InstantText, c.offMin, c.instant)
		}
	}
}
