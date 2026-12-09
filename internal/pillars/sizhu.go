package pillars

import "github.com/6tail/lunar-go/calendar"

// Pillar 单柱干支
type Pillar struct {
	Gan string `json:"gan"`
	Zhi string `json:"zhi"`
}

// SiZhu 四柱八字结构
type SiZhu struct {
	Nian Pillar `json:"nian"`
	Yue  Pillar `json:"yue"`
	Ri   Pillar `json:"ri"`
	Shi  Pillar `json:"shi"`
}

func splitPillar(gz string) Pillar {
	runes := []rune(gz)
	if len(runes) >= 2 {
		return Pillar{Gan: string(runes[0]), Zhi: string(runes[1])}
	}
	return Pillar{}
}

// GetSiZhuAt 年、月柱按节气交接的绝对时刻（Jieqi*）判定，日、时柱按真太阳时（Year…Minute）。
// 返回的两个 Lunar：前者对应真太阳时（农历日期显示），后者对应绝对时刻（节气表、冬夏至判断）。
func GetSiZhuAt(m BirthMoment) (SiZhu, *calendar.Lunar, *calendar.Lunar) {
	lunarDay := calendar.NewSolar(m.Year, m.Month, m.Day, m.Hour, m.Minute, 0).GetLunar()
	lunarJie := calendar.NewSolar(m.JieqiYear, m.JieqiMonth, m.JieqiDay, m.JieqiHour, m.JieqiMinute, m.JieqiSecond).GetLunar()
	return SiZhu{
		// lunar-go 的 GetYearInGanZhiByLiChun / GetMonthInGanZhi 只比较“日期”（节气当天 0 点起就换），
		// Exact 版本才比较到秒。按节气交接的时刻判定必须用 Exact。
		Nian: splitPillar(lunarJie.GetYearInGanZhiExact()),
		Yue:  splitPillar(lunarJie.GetMonthInGanZhiExact()),
		Ri:   splitPillar(lunarDay.GetDayInGanZhi()),
		Shi:  splitPillar(lunarDay.GetTimeInGanZhi()),
	}, lunarDay, lunarJie
}

// GetSiZhu 根据公历起四柱干支与农历（按日期比较节气，旧口径；排盘主流程已改用 GetSiZhuAt）。
//
// Deprecated: 非 Exact 口径，年/月柱在节气当天只比日期；新代码一律用 GetSiZhuAt。仅保留给古籍命例与对照测试。
func GetSiZhu(year, month, day, hour, minute int) (SiZhu, *calendar.Lunar) {
	lunar := calendar.NewSolar(year, month, day, hour, minute, 0).GetLunar()
	return SiZhu{
		Nian: splitPillar(lunar.GetYearInGanZhiByLiChun()),
		Yue:  splitPillar(lunar.GetMonthInGanZhi()),
		Ri:   splitPillar(lunar.GetDayInGanZhi()),
		Shi:  splitPillar(lunar.GetTimeInGanZhi()),
	}, lunar
}

// IsWinterHalf 出生日是否在冬至（含当日）之后、夏至之前。与 lunar-go 的 GetTimeNineStar 同一判断：
// 当年农历年内的“冬至”≤当日<“夏至”，或当日≥下一个冬至（DONG_ZHI）。
func IsWinterHalf(lunar *calendar.Lunar) bool {
	if lunar == nil {
		return false
	}
	table := lunar.GetJieQiTable()
	ymd := lunar.GetSolar().ToYmd()
	dz, xz, dz2 := table["冬至"], table["夏至"], table["DONG_ZHI"]
	if dz == nil || xz == nil || dz2 == nil {
		return false
	}
	return (ymd >= dz.ToYmd() && ymd < xz.ToYmd()) || ymd >= dz2.ToYmd()
}
