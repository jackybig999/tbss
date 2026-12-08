package engine

import (
	"github.com/6tail/lunar-go/calendar"
)

// ZhiYunItem 阳九阴六大运管年推演项
type ZhiYunItem struct {
	Start  int    `json:"start"`
	End    int    `json:"end"`
	Yao    int    `json:"yao"`
	Type   string `json:"type"`
	Years  int    `json:"years"`
	Period string `json:"period"`
}

// GetZhiYun 阳爻九年、阴爻六年起值运卦大运管年推演（先天卦走完转后天卦）。
// docx §十：否卦元堂九四，“从一岁到八岁”九四值运，九岁至十七岁九五，十八至廿六岁上九，廿七至卅二岁初六……
// 即第一运比整数少一年（8、9、9、6、6、6），之后各运边界相应前移一年；后天卦从 45 岁起。
func GetZhiYun(gua GuaInfo, yuanTang YuanTangInfo, xianLines, houLines []int) []ZhiYunItem {
	startAge := 1
	res := make([]ZhiYunItem, 0, 12)
	curYao := yuanTang.Yao

	// 先天卦 6 爻
	for i := 0; i < 6; i++ {
		lineVal := xianLines[6-curYao]
		dur := 6
		tStr := "阴爻"
		if lineVal == 1 {
			dur = 9
			tStr = "阳爻"
		}
		if i == 0 {
			dur-- // 书例：第一运 1–8 岁
		}
		endAge := startAge + dur - 1
		res = append(res, ZhiYunItem{
			Start:  startAge,
			End:    endAge,
			Yao:    curYao,
			Type:   tStr,
			Years:  dur,
			Period: "先天卦",
		})
		startAge = endAge + 1
		curYao = curYao%6 + 1
	}

	// 后天卦 6 爻
	for i := 0; i < 6; i++ {
		lineVal := houLines[6-curYao]
		dur := 6
		tStr := "阴爻"
		if lineVal == 1 {
			dur = 9
			tStr = "阳爻"
		}
		endAge := startAge + dur - 1
		res = append(res, ZhiYunItem{
			Start:  startAge,
			End:    endAge,
			Yao:    curYao,
			Type:   tStr,
			Years:  dur,
			Period: "后天卦",
		})
		startAge = endAge + 1
		curYao = curYao%6 + 1
	}

	return res
}

// -------------------------------------------------------------
// 张椿来大运系统：千=月干+运干，百=日干，十=时干，个=年干+运支生数
// -------------------------------------------------------------

var HeHuaMap = map[string]int{
	"甲": 4, "己": 4, "乙": 4, "庚": 4, "丙": 6, "辛": 6, "丁": 3, "壬": 3, "戊": 3, "癸": 3,
}

var ShengMap = map[string]int{
	"子": 1, "亥": 1, "寅": 3, "卯": 3, "巳": 2, "午": 2, "申": 4, "酉": 4, "辰": 5, "戌": 5, "丑": 5, "未": 5,
}

func Hehua(gan string) int {
	return HeHuaMap[gan]
}

func Sheng(zhi string) int {
	return ShengMap[zhi]
}

func NormalizeDayun(n int) int {
	x := n
	if x > 13000 {
		x -= 12000
	}
	if x < 1001 {
		x += 12000
	}
	return x
}

// ComposeNo 合成张椿来大运条文数
func ComposeNo(monthGan, dayGan, timeGan, yearGan, yunGan, yunZhi string) int {
	qian := Hehua(monthGan) + Hehua(yunGan)
	bai := Hehua(dayGan)
	shi := Hehua(timeGan)
	ge := Hehua(yearGan) + Sheng(yunZhi)
	return NormalizeDayun(qian*1000 + bai*100 + shi*10 + ge)
}

func SplitGz(gz string) (gan, zhi string) {
	runes := []rune(gz)
	if len(runes) >= 2 {
		return string(runes[0]), string(runes[1])
	}
	return "", ""
}

type DaYunRow struct {
	Index     int    `json:"index"`
	GanZhi    string `json:"ganZhi"`
	StartYear int    `json:"startYear"`
	EndYear   int    `json:"endYear"`
	StartAge  int    `json:"startAge"`
	EndAge    int    `json:"endAge"`
	TiaowenNo int    `json:"tiaowen_no"`
}

type SingleLiuNian struct {
	GanZhi    string `json:"ganZhi"`
	TiaowenNo int    `json:"tiaowen_no"`
	Age       int    `json:"age"`
	AgeCheck  string `json:"age_check,omitempty"` // 条文年龄标签核对，见 AgeTagCheck
}

type FullYearItem struct {
	Age          int    `json:"age"`
	Year         int    `json:"year"`
	GanZhi       string `json:"ganZhi"`
	TiaowenNo    int    `json:"tiaowen_no"`
	AgeCheck     string `json:"age_check,omitempty"` // 条文年龄标签核对，见 AgeTagCheck
	OriginalText string `json:"original_text,omitempty"`
	Category     string `json:"category,omitempty"`
}

type DayunResult struct {
	System  string         `json:"system"`
	Note    string         `json:"note"`
	Rows    []DaYunRow     `json:"rows"`
	Current *DaYunRow      `json:"current,omitempty"`
	LiuNian *SingleLiuNian `json:"liuNian,omitempty"`
	Years   []FullYearItem `json:"years"`
}

// ListDaYun 计算八字大运排盘（两套时间相同：钟表时间即北京时间，古籍命例与旧接口的口径）。
func ListDaYun(year, month, day, hour, minute int, gender string) []DaYunRow {
	return ListDaYunAt(MomentFromClock(year, month, day, hour, minute), gender)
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

// DayunTiaowen 计算张椿来大运流年取数全表
func DayunTiaowen(sizhu SiZhu, year, month, day, hour, minute int, gender string, age int) DayunResult {
	return DayunTiaowenAt(sizhu, MomentFromClock(year, month, day, hour, minute), gender, age)
}

// DayunTiaowenAt 同 DayunTiaowen，但大运按出生的绝对时刻推排（见 ListDaYunAt）。
func DayunTiaowenAt(sizhu SiZhu, bm BirthMoment, gender string, age int) DayunResult {
	year := bm.Year
	if gender != "女" {
		gender = "男"
	}
	list := ListDaYunAt(bm, gender)
	rows := make([]DaYunRow, len(list))
	for i, dy := range list {
		g, z := SplitGz(dy.GanZhi)
		no := ComposeNo(sizhu.Yue.Gan, sizhu.Ri.Gan, sizhu.Shi.Gan, sizhu.Nian.Gan, g, z)
		dy.TiaowenNo = no
		rows[i] = dy
	}

	var current *DaYunRow
	for i := range rows {
		if age >= rows[i].StartAge && age <= rows[i].EndAge {
			current = &rows[i]
			break
		}
	}
	if current == nil {
		for i := range rows {
			if age >= rows[i].StartAge {
				current = &rows[i]
				break
			}
		}
	}
	if current == nil && len(rows) > 0 {
		current = &rows[0]
	}

	var singleLiu *SingleLiuNian
	if age > 0 {
		solarNow := calendar.NewSolar(year+age, 6, 1, 0, 0, 0)
		gz := solarNow.GetLunar().GetYearInGanZhi()
		g, z := SplitGz(gz)
		no := ComposeNo(sizhu.Yue.Gan, sizhu.Ri.Gan, sizhu.Shi.Gan, sizhu.Nian.Gan, g, z)
		singleLiu = &SingleLiuNian{
			GanZhi:    gz,
			TiaowenNo: no,
			Age:       age,
			AgeCheck:  AgeTagCheck(no, age),
		}
	}

	var years []FullYearItem
	maxYears := 80
	for a := 1; a <= maxYears; a++ {
		sNow := calendar.NewSolar(year+a, 6, 1, 0, 0, 0)
		yGz := sNow.GetLunar().GetYearInGanZhi()
		gPart, zPart := SplitGz(yGz)
		no := ComposeNo(sizhu.Yue.Gan, sizhu.Ri.Gan, sizhu.Shi.Gan, sizhu.Nian.Gan, gPart, zPart)
		years = append(years, FullYearItem{
			Age:       a,
			Year:      year + a,
			GanZhi:    yGz,
			TiaowenNo: no,
			AgeCheck:  AgeTagCheck(no, a),
		})
	}

	return DayunResult{
		System:  "铁板神数（张椿来·大运与1-80岁流年取数）",
		Note:    "大运与流年同四位结构（千=月干+运干，百=日干，十=时干，个=年干+运支生数）。硬证：庚寅甲申丙午甲午乙酉8648（仅大运一例）。1-80岁流年按同式外推，未获书证；以条文年龄标签核对，随机生辰实测吻合率仅约2%（与随机相当），故流年部分只作参考，页面逐条标注年龄核对结果。",
		Rows:    rows,
		Current: current,
		LiuNian: singleLiu,
		Years:   years,
	}
}
