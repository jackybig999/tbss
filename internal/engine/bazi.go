package engine

import (
	"strings"

	"github.com/6tail/lunar-go/calendar"
)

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

// BaZiNumItem 八字单柱洛书配数
type BaZiNumItem struct {
	Gan     string `json:"gan"`
	Zhi     string `json:"zhi"`
	GanNum  int    `json:"ganNum"`
	ZhiNums []int  `json:"zhiNums"`
	All     []int  `json:"all"`
}

var (
	// TianGanNumMap 天干配数
	TianGanNumMap = map[string]int{
		"甲": 6, "乙": 2, "丙": 8, "丁": 7, "戊": 1,
		"己": 9, "庚": 3, "辛": 4, "壬": 6, "癸": 2,
	}

	// DiZhiNumMap 地支配数
	DiZhiNumMap = map[string][]int{
		"子": {1, 6}, "丑": {5, 10}, "寅": {3, 8}, "卯": {3, 8},
		"辰": {5, 10}, "巳": {2, 7}, "午": {2, 7}, "未": {5, 10},
		"申": {4, 9}, "酉": {4, 9}, "戌": {5, 10}, "亥": {1, 6},
	}

	// YangGanList 阳天干
	YangGanList = []string{"甲", "丙", "戊", "庚", "壬"}

	// NaYinWuXing 六十甲子纳音五行表
	NaYinWuXing = map[string]string{
		"甲子": "海中金", "乙丑": "海中金", "丙寅": "炉中火", "丁卯": "炉中火", "戊辰": "大林木", "己巳": "大林木",
		"庚午": "路旁土", "辛未": "路旁土", "壬申": "剑锋金", "癸酉": "剑锋金", "甲戌": "山头火", "乙亥": "山头火",
		"丙子": "涧下水", "丁丑": "涧下水", "戊寅": "城头土", "己卯": "城头土", "庚辰": "白蜡金", "辛巳": "白蜡金",
		"壬午": "杨柳木", "癸未": "杨柳木", "甲申": "井泉水", "乙酉": "井泉水", "丙戌": "屋上土", "丁亥": "屋上土",
		"戊子": "霹雳火", "己丑": "霹雳火", "庚寅": "松柏木", "辛卯": "松柏木", "壬辰": "长流水", "癸巳": "长流水",
		"甲午": "沙中金", "乙未": "沙中金", "丙申": "山下火", "丁酉": "山下火", "戊戌": "平地木", "己亥": "平地木",
		"庚子": "壁上土", "辛丑": "壁上土", "壬寅": "金箔金", "癸卯": "金箔金", "甲辰": "覆灯火", "乙巳": "覆灯火",
		"丙午": "天河水", "丁未": "天河水", "戊申": "大驿土", "己酉": "大驿土", "庚戌": "钗钏金", "辛亥": "钗钏金",
		"壬子": "桑柘木", "癸丑": "桑柘木", "甲寅": "大溪水", "乙卯": "大溪水", "丙辰": "沙中土", "丁巳": "沙中土",
		"戊午": "天上火", "己未": "天上火", "庚申": "石榴木", "辛酉": "石榴木", "壬戌": "大海水", "癸亥": "大海水",
	}
)

// IsYangGan 判断是否阳年天干
func IsYangGan(gan string) bool {
	for _, yg := range YangGanList {
		if yg == gan {
			return true
		}
	}
	return false
}

// BirthMoment 是排盘用的出生时刻，分两套时间（各有各的用途，不能混用）：
//   - Year…Minute：真太阳时（已按“≥23 时算第二天子时”进位），用于日柱、时柱、农历日期，以及起卦、元堂等后续排盘；
//   - Jieqi*：出生的绝对时刻，以北京时间表示（节气表的时间基准），用于年柱（立春）、月柱（节令）的交接判定。
type BirthMoment struct {
	Year, Month, Day, Hour, Minute                                       int
	JieqiYear, JieqiMonth, JieqiDay, JieqiHour, JieqiMinute, JieqiSecond int
}

// MomentFromClock 两套时间相同（不做任何换算）：旧接口与古籍命例的口径。
func MomentFromClock(year, month, day, hour, minute int) BirthMoment {
	return BirthMoment{
		Year: year, Month: month, Day: day, Hour: hour, Minute: minute,
		JieqiYear: year, JieqiMonth: month, JieqiDay: day, JieqiHour: hour, JieqiMinute: minute,
	}
}

// GetSiZhuAt 年、月柱按节气交接的绝对时刻（Jieqi*）判定，日、时柱按真太阳时（Year…Minute）。
// 返回的两个 Lunar：前者对应真太阳时（农历日期显示），后者对应绝对时刻（节气表、冬夏至判断）。
func GetSiZhuAt(m BirthMoment) (SiZhu, *calendar.Lunar, *calendar.Lunar) {
	lunarDay := calendar.NewSolar(m.Year, m.Month, m.Day, m.Hour, m.Minute, 0).GetLunar()
	lunarJie := calendar.NewSolar(m.JieqiYear, m.JieqiMonth, m.JieqiDay, m.JieqiHour, m.JieqiMinute, m.JieqiSecond).GetLunar()
	split := func(gz string) Pillar {
		runes := []rune(gz)
		if len(runes) >= 2 {
			return Pillar{Gan: string(runes[0]), Zhi: string(runes[1])}
		}
		return Pillar{}
	}
	return SiZhu{
		// lunar-go 的 GetYearInGanZhiByLiChun / GetMonthInGanZhi 只比较“日期”（节气当天 0 点起就换），
		// Exact 版本才比较到秒。按节气交接的时刻判定必须用 Exact。
		Nian: split(lunarJie.GetYearInGanZhiExact()),
		Yue:  split(lunarJie.GetMonthInGanZhiExact()),
		Ri:   split(lunarDay.GetDayInGanZhi()),
		Shi:  split(lunarDay.GetTimeInGanZhi()),
	}, lunarDay, lunarJie
}

// GetSiZhu 根据公历起四柱干支与农历（按日期比较节气，旧口径；排盘主流程已改用 GetSiZhuAt）。
//
// Deprecated: 非 Exact 口径，年/月柱在节气当天只比日期；新代码一律用 GetSiZhuAt。仅保留给古籍命例与对照测试。
func GetSiZhu(year, month, day, hour, minute int) (SiZhu, *calendar.Lunar) {
	solar := calendar.NewSolar(year, month, day, hour, minute, 0)
	lunar := solar.GetLunar()

	nianGZ := lunar.GetYearInGanZhiByLiChun()
	yueGZ := lunar.GetMonthInGanZhi()
	riGZ := lunar.GetDayInGanZhi()
	shiGZ := lunar.GetTimeInGanZhi()

	split := func(gz string) Pillar {
		runes := []rune(gz)
		if len(runes) >= 2 {
			return Pillar{Gan: string(runes[0]), Zhi: string(runes[1])}
		}
		return Pillar{}
	}

	return SiZhu{
		Nian: split(nianGZ),
		Yue:  split(yueGZ),
		Ri:   split(riGZ),
		Shi:  split(shiGZ),
	}, lunar
}

// GetBaZiNums 提取四柱八字洛书干支配数
func GetBaZiNums(sizhu SiZhu) []BaZiNumItem {
	items := make([]BaZiNumItem, 0, 4)
	pillars := []Pillar{sizhu.Nian, sizhu.Yue, sizhu.Ri, sizhu.Shi}

	for _, p := range pillars {
		gNum := TianGanNumMap[p.Gan]
		zNums := DiZhiNumMap[p.Zhi]
		all := make([]int, 0, 1+len(zNums))
		all = append(all, gNum)
		all = append(all, zNums...)

		items = append(items, BaZiNumItem{
			Gan:     p.Gan,
			Zhi:     p.Zhi,
			GanNum:  gNum,
			ZhiNums: zNums,
			All:     all,
		})
	}
	return items
}

// GetShiChen 计算时辰地支
func GetShiChen(hour int) string {
	if hour >= 23 || hour < 1 {
		return "子"
	}
	if hour < 3 {
		return "丑"
	}
	if hour < 5 {
		return "寅"
	}
	if hour < 7 {
		return "卯"
	}
	if hour < 9 {
		return "辰"
	}
	if hour < 11 {
		return "巳"
	}
	if hour < 13 {
		return "午"
	}
	if hour < 15 {
		return "未"
	}
	if hour < 17 {
		return "申"
	}
	if hour < 19 {
		return "酉"
	}
	if hour < 21 {
		return "戌"
	}
	return "亥"
}

// IsYangShiChen 判断是否为阳时（子丑寅卯辰巳为阳时）
func IsYangShiChen(hour int) bool {
	zhi := GetShiChen(hour)
	return strings.Contains("子丑寅卯辰巳", zhi)
}

// GetNaYinMap 获取四柱纳音信息
func GetNaYinMap(sz SiZhu) map[string]string {
	return map[string]string{
		"nian": NaYinWuXing[sz.Nian.Gan+sz.Nian.Zhi],
		"yue":  NaYinWuXing[sz.Yue.Gan+sz.Yue.Zhi],
		"ri":   NaYinWuXing[sz.Ri.Gan+sz.Ri.Zhi],
		"shi":  NaYinWuXing[sz.Shi.Gan+sz.Shi.Zhi],
	}
}
