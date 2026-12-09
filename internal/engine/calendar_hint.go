package engine

import (
	"fmt"

	"github.com/6tail/lunar-go/calendar"

	"tbgo/internal/pillars"
)

// LeapInfo 某农历年的闰月信息。Month 为 0 表示该年无闰月。
type LeapInfo struct {
	LunarYear int    `json:"lunarYear"`
	GanZhi    string `json:"ganZhi"`
	Month     int    `json:"month"`
	Text      string `json:"text"`  // 如“闰4月”，无闰月时为空
	Start     string `json:"start"` // 闰月首日（公历 yyyy-mm-dd）
	End       string `json:"end"`   // 闰月末日（公历 yyyy-mm-dd）
}

// CalendarHint 输入出生日期时的历法提示：该公历年对应的农历年有无闰月，以及所选日期自己的农历。
type CalendarHint struct {
	SolarYear int      `json:"solarYear"`
	YearLeap  LeapInfo `json:"yearLeap"` // 与公历年同号的农历年（春节到次年春节）
	Date      struct {
		LunarYear   int      `json:"lunarYear"`
		GanZhi      string   `json:"ganZhi"`
		MonthText   string   `json:"monthText"` // 如“闰四月”“二月”
		DayText     string   `json:"dayText"`
		IsLeapMonth bool     `json:"isLeapMonth"`
		YearLeap    LeapInfo `json:"yearLeap"` // 所选日期所属农历年的闰月
	} `json:"date"`
	Text string `json:"text"` // 一整句说明（兼容旧调用方；界面用下面两个短字段）
	// Lunar 所选日期的农历，如“庚午年四月廿一”“庚午年闰五月初三”。
	Lunar string `json:"lunar"`
	// Leaps 与所选日期相关的有闰月的农历年（公历年同号的农历年、所选日期所属的农历年，去重），如“庚午年闰5月：06-23 ~ 07-21”；都没有闰月时为空。
	Leaps []string `json:"leaps"`
	// DSTNote 所选日期在中国大陆 1986–1991 夏令时期间时的提示与案例（只是提示，不影响换算），否则不出现。
	DSTNote string `json:"dstNote,omitempty"`
}

func leapInfoOfLunarYear(ly int) LeapInfo {
	y := calendar.NewLunarYear(ly)
	info := LeapInfo{LunarYear: ly, GanZhi: y.GetGanZhi()}
	n := y.GetLeapMonth()
	if n == 0 {
		return info
	}
	info.Month = n
	info.Text = fmt.Sprintf("闰%d月", n)
	m := y.GetMonth(-n)
	if m != nil {
		first := calendar.NewSolarFromJulianDay(m.GetFirstJulianDay())
		last := calendar.NewSolarFromJulianDay(m.GetFirstJulianDay() + float64(m.GetDayCount()-1))
		info.Start, info.End = first.ToYmd(), last.ToYmd()
	}
	return info
}

func (l LeapInfo) brief() string {
	return fmt.Sprintf("%s年%s：%s ~ %s", l.GanZhi, l.Text, shortMD(l.Start), shortMD(l.End))
}

// shortMD 把 yyyy-mm-dd 缩成 mm-dd；格式不符时原样返回。
func shortMD(ymd string) string {
	if len(ymd) == 10 {
		return ymd[5:]
	}
	return ymd
}

func (l LeapInfo) describe() string {
	if l.Month == 0 {
		return fmt.Sprintf("%s年无闰月", l.GanZhi)
	}
	return fmt.Sprintf("%s年有%s（公历 %s 至 %s）", l.GanZhi, l.Text, l.Start, l.End)
}

// GetCalendarHint 年份须已通过 1000–3000 校验（lunar-go 年份过大会持锁 panic，见 pillars.ValidateClock）。
func GetCalendarHint(year, month, day int) CalendarHint {
	var h CalendarHint
	h.SolarYear = year
	h.YearLeap = leapInfoOfLunarYear(year)

	lunar := calendar.NewSolar(year, month, day, 12, 0, 0).GetLunar()
	h.Date.LunarYear = lunar.GetYear()
	h.Date.GanZhi = lunar.GetYearInGanZhi()
	h.Date.MonthText = lunar.GetMonthInChinese() + "月"
	h.Date.DayText = lunar.GetDayInChinese()
	h.Date.IsLeapMonth = lunar.GetMonth() < 0
	h.Date.YearLeap = leapInfoOfLunarYear(lunar.GetYear())

	h.DSTNote = pillars.ChinaDSTNote(year, month, day)
	h.Lunar = fmt.Sprintf("%s年%s%s", h.Date.GanZhi, h.Date.MonthText, h.Date.DayText)
	h.Leaps = []string{}
	for _, l := range []LeapInfo{h.YearLeap, h.Date.YearLeap} {
		if l.Month == 0 {
			continue
		}
		b := l.brief()
		if len(h.Leaps) == 0 || h.Leaps[len(h.Leaps)-1] != b {
			h.Leaps = append(h.Leaps, b)
		}
	}
	h.Text = fmt.Sprintf("公历 %d 年：%s。所选日期为农历%s年%s%s", year, h.YearLeap.describe(), h.Date.GanZhi, h.Date.MonthText, h.Date.DayText)
	if h.Date.IsLeapMonth {
		h.Text += "（正是闰月）"
	}
	if h.Date.LunarYear != year {
		h.Text += fmt.Sprintf("；该日期所属农历%s年：%s", h.Date.GanZhi, h.Date.YearLeap.describe())
	}
	return h
}
