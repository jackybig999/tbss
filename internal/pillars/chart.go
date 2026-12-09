package pillars

import (
	"fmt"

	"github.com/6tail/lunar-go/SolarUtil"
	"github.com/6tail/lunar-go/calendar"
)

// 本文件是“四柱模块”的入口：钟表出生时间 + 出生地 → 最终四柱及排盘所需的时间事实。
// 校验、出生地、真太阳时、23 时进位、节气（含立春）交接比对都只在这里完成；
// 铁板神数（engine）只吃 Chart，不再自己取年份、不碰时间换算。

// Input 是钟表出生时间与出生地。
//
// 出生地：PlaceID（出生地表里的 id）或 Longitude+Timezone 指定后，按真太阳时排盘；
// 都不给（或 PlaceID 为 "none"）则按所填钟表时间直接排盘。
type Input struct {
	Year, Month, Day, Hour, Minute int
	PlaceID                        string
	Longitude                      *float64
	Timezone                       string
}

// LunarDate 是真太阳时对应的农历日期（农历日的显示用），不是年柱。
type LunarDate struct {
	Year           int // 农历年（春节换年）
	Month          int // 负数为闰月
	Day            int
	MonthInChinese string // 如 四、闰四
	DayInChinese   string // 如 廿一
	YearInGanZhi   string // 农历年干支（春节换年）；年柱另见 Chart.SiZhu（立春换年）
}

// Chart 是 Compute 的结果。
type Chart struct {
	Solar      SolarTimeResult // 换算过程（仅用于展示与核对）
	Moment     BirthMoment     // 两套时间：真太阳时（日、时柱）与绝对时刻（年、月柱、大运）
	SiZhu      SiZhu           // 最终四柱
	LiChunYear int             // 立春干支年数：立春之前算前一年，立春之后才算本年（与年柱干支一致）
	WinterHalf bool            // 出生日在冬至（含当日）之后、夏至之前
	Lunar      LunarDate
}

// Compute 校验并换算：
//
//	日柱、时柱及后续排盘 —— 真太阳时（≥23 时算第二天子时）；
//	年柱、月柱、大运     —— 出生的绝对时刻（北京时间）与节气（含立春）交接时刻比对。
func Compute(in Input) (*Chart, error) {
	if err := ValidateClock(in.Year, in.Month, in.Day, in.Hour, in.Minute); err != nil {
		return nil, err
	}
	var res SolarTimeResult
	switch {
	case in.PlaceID != "" && in.PlaceID != "none":
		p, ok := FindPlace(in.PlaceID)
		if !ok {
			return nil, fmt.Errorf("未知的出生地 %q", in.PlaceID)
		}
		r, err := ComputeSolarTime(SolarTimeInput{Year: in.Year, Month: in.Month, Day: in.Day, Hour: in.Hour, Minute: in.Minute, Longitude: p.Lon, Timezone: p.TZ})
		if err != nil {
			return nil, err
		}
		r.PlaceName = p.Name
		res = r
	case in.Longitude != nil:
		tz := in.Timezone
		if tz == "" {
			tz = "Asia/Shanghai"
		}
		if !IsAllowedTimezone(tz) {
			return nil, fmt.Errorf("不支持的时区 %q", tz)
		}
		r, err := ComputeSolarTime(SolarTimeInput{Year: in.Year, Month: in.Month, Day: in.Day, Hour: in.Hour, Minute: in.Minute, Longitude: *in.Longitude, Timezone: tz})
		if err != nil {
			return nil, err
		}
		r.PlaceName = "手动输入经度"
		res = r
	default:
		res = NoCorrection(in.Year, in.Month, in.Day, in.Hour, in.Minute)
	}
	e := res.Effective
	if err := ValidateClock(e.Year, e.Month, e.Day, e.Hour, e.Minute); err != nil {
		return nil, fmt.Errorf("换算后的排盘时间无效: %w", err)
	}
	// 绝对时刻（北京时间）也要在 lunar-go 的年份范围内：东八区以东的地点在 1000-01-01 凌晨出生会落到 999 年
	i := res.Instant
	if err := ValidateClock(i.Year, i.Month, i.Day, i.Hour, i.Minute); err != nil {
		return nil, fmt.Errorf("绝对时刻（北京时间 %s）超出支持范围: %w", res.InstantText, err)
	}
	return chartFromSolar(res)
}

// ChartAt 由已确定的出生时刻（BirthMoment）求 Chart，不做出生地换算：
// 供古籍命例回测与旧的“钟表时间即两套时间”接口使用，Solar 字段为空值。
// 两套时间都先过 ValidateClock：年份超出 1000–3000 时 lunar-go 会持全局锁 panic 且不释放（§11.6）。
func ChartAt(m BirthMoment) (*Chart, error) {
	if err := ValidateClock(m.Year, m.Month, m.Day, m.Hour, m.Minute); err != nil {
		return nil, err
	}
	if err := ValidateClock(m.JieqiYear, m.JieqiMonth, m.JieqiDay, m.JieqiHour, m.JieqiMinute); err != nil {
		return nil, fmt.Errorf("绝对时刻无效: %w", err)
	}
	sz, lunarDay, lunarJie := GetSiZhuAt(m)
	return newChart(SolarTimeResult{}, m, sz, lunarDay, lunarJie)
}

func chartFromSolar(res SolarTimeResult) (*Chart, error) {
	m := res.Moment()
	sz, lunarDay, lunarJie := GetSiZhuAt(m)
	return newChart(res, m, sz, lunarDay, lunarJie)
}

func newChart(res SolarTimeResult, m BirthMoment, sz SiZhu, lunarDay, lunarJie *calendar.Lunar) (*Chart, error) {
	y, ok := LiChunYearOf(lunarJie.GetSolar().GetYear(), sz.Nian)
	if !ok {
		return nil, fmt.Errorf("年柱 %s 与绝对时刻所在公历年 %d 对不上", sz.Nian.Gan+sz.Nian.Zhi, lunarJie.GetSolar().GetYear())
	}
	return &Chart{
		Solar:      res,
		Moment:     m,
		SiZhu:      sz,
		LiChunYear: y,
		WinterHalf: IsWinterHalf(lunarJie),
		Lunar: LunarDate{
			Year:           lunarDay.GetYear(),
			Month:          lunarDay.GetMonth(),
			Day:            lunarDay.GetDay(),
			MonthInChinese: lunarDay.GetMonthInChinese(),
			DayInChinese:   lunarDay.GetDayInChinese(),
			YearInGanZhi:   lunarDay.GetYearInGanZhi(),
		},
	}, nil
}

// DaYun 大运各步（顺逆、起运岁数、各步干支都按绝对时刻与节令推排；第 0 步“童限”无干支，lunar-go 返回空串，不在结果里）。
//
// 岁数一律**虚岁**（2026-12-09 使用者决定：胎气一入，人就算岁，出生所在的年即 1 岁），
// 且与流年同一锚点：岁 a ↔ 年 LiChunYear + a − 1（立春年，与年柱干支一致）。
// lunar-go 以出生的公历年为锚点，立春前出生（公历年 = 立春年 + 1）时它的岁数少 1，这里按立春年改齐：
// 大运行的起止年份（起运发生的公历年）不变，岁数加上两个锚点之差。
func (c *Chart) DaYun(gender string) []DaYunRow {
	rows := ListDaYunAt(c.Moment, gender)
	delta := c.Moment.JieqiYear - c.LiChunYear // lunar-go 的锚点是绝对时刻所在公历年（只会是 0 或 1）
	if delta == 0 {
		return rows
	}
	for i := range rows {
		rows[i].StartAge += delta
		rows[i].EndAge += delta
	}
	return rows
}

// LiChunYearOf 由“绝对时刻所在的公历年”与按立春换年的年柱，求立春干支年数：
// 年柱干支等于该公历年的干支，则立春已过，年数就是该公历年；等于前一年的干支，则立春未到，年数是前一年。
// 公历年的干支是 (年-4) 对 60 取余的甲子序号。两者都对不上时 ok=false（不应发生，由调用方报错）。
func LiChunYearOf(solarYear int, nian Pillar) (year int, ok bool) {
	idx, found := jiaziIndex(nian)
	if !found {
		return 0, false
	}
	if mod60(solarYear-4) == idx {
		return solarYear, true
	}
	if mod60(solarYear-5) == idx {
		return solarYear - 1, true
	}
	return 0, false
}

func mod60(n int) int { return ((n % 60) + 60) % 60 }

const (
	tianGanOrder = "甲乙丙丁戊己庚辛壬癸"
	diZhiOrder   = "子丑寅卯辰巳午未申酉戌亥"
)

// jiaziIndex 干支在六十甲子中的序号（甲子=0）；干支阴阳不配则 ok=false。
func jiaziIndex(p Pillar) (int, bool) {
	g, z := -1, -1
	for i, r := range []rune(tianGanOrder) {
		if string(r) == p.Gan {
			g = i
		}
	}
	for i, r := range []rune(diZhiOrder) {
		if string(r) == p.Zhi {
			z = i
		}
	}
	if g < 0 || z < 0 || (g%2) != (z%2) {
		return 0, false
	}
	for i := 0; i < 60; i++ {
		if i%10 == g && i%12 == z {
			return i, true
		}
	}
	return 0, false
}

// ValidateClock 校验公历出生时间：年份 1000–3000、日期真实存在（如拒绝 2 月 31 日）、时 0–23、分 0–59。
// 年份上限同时是对 lunar-go 的保护：它在年份过大时会持全局锁 panic 且不释放，之后所有排盘永久阻塞（L0 §11.6）。
func ValidateClock(year, month, day, hour, minute int) error {
	if year < 1000 || year > 3000 {
		return fmt.Errorf("年份无效(1000-3000)")
	}
	if month < 1 || month > 12 {
		return fmt.Errorf("月份无效(1-12)")
	}
	if day < 1 || day > 31 {
		return fmt.Errorf("日期无效(1-31)")
	}
	if !solarDateExists(year, month, day) {
		return fmt.Errorf("日期不存在(%d-%02d-%02d)", year, month, day)
	}
	if hour < 0 || hour >= 24 {
		return fmt.Errorf("时辰无效(0-23)")
	}
	if minute < 0 || minute > 59 {
		return fmt.Errorf("分钟无效(0-59)")
	}
	return nil
}

// solarDateExists 与第三方历法库 lunar-go 的 NewSolar 判定保持一致：
// 1582 年 10 月 5–14 日不存在（格里历改历），各月天数及闰年规则直接取自库本身，
// 这样通过校验的日期一定不会让库 panic（也不会误拒库认可的儒略历闰日，如 1500-02-29）。
func solarDateExists(year, month, day int) bool {
	if year == 1582 && month == 10 {
		return day >= 1 && !(day > 4 && day < 15) && day <= 31
	}
	return day >= 1 && day <= SolarUtil.GetDaysOfMonth(year, month)
}

// IsJiaZi 判断 gz 是否是六十甲子里的一个干支（两个字，阴阳相配，如“甲子”“乙丑”）。
func IsJiaZi(gz string) bool {
	r := []rune(gz)
	if len(r) != 2 {
		return false
	}
	_, ok := jiaziIndex(Pillar{Gan: string(r[0]), Zhi: string(r[1])})
	return ok
}
