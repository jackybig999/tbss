package pillars

import "github.com/6tail/lunar-go/calendar"

// DaYunRow 大运一步。TiaowenNo 由 engine 取数时填写，本包不涉及条文。
type DaYunRow struct {
	Index     int    `json:"index"`
	GanZhi    string `json:"ganZhi"`
	StartYear int    `json:"startYear"`
	EndYear   int    `json:"endYear"`
	StartAge  int    `json:"startAge"`
	EndAge    int    `json:"endAge"`
	TiaowenNo int    `json:"tiaowen_no"`
}

// ListDaYunAt 大运的顺逆（年干阴阳）、起运的节令与岁数、各步干支都取决于出生的绝对时刻与节气交接时刻，
// 所以只用 BirthMoment 的 Jieqi*（北京时间的绝对时刻），不用真太阳时——否则出生地与北京时间落在节气两侧时，
// 大运会按错误的年柱、月柱推排。
func ListDaYunAt(bm BirthMoment, gender string) []DaYunRow {
	solar := calendar.NewSolar(bm.JieqiYear, bm.JieqiMonth, bm.JieqiDay, bm.JieqiHour, bm.JieqiMinute, bm.JieqiSecond)
	lunar := solar.GetLunar()
	eightChar := lunar.GetEightChar()
	genderInt := 1
	if gender == "女" {
		genderInt = 0
	}
	yun := eightChar.GetYun(genderInt)
	if yun == nil {
		return nil
	}
	dys := yun.GetDaYun()
	var res []DaYunRow
	for i, d := range dys {
		gz := d.GetGanZhi()
		if len([]rune(gz)) == 2 {
			res = append(res, DaYunRow{
				Index:     i,
				GanZhi:    gz,
				StartYear: d.GetStartYear(),
				EndYear:   d.GetEndYear(),
				StartAge:  d.GetStartAge(),
				EndAge:    d.GetEndAge(),
			})
		}
	}
	return res
}
