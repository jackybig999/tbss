package engine

import (
	"fmt"
	"regexp"
	"sort"

	"tbgo/internal/pillars"
	"tbgo/internal/storage"
)

// FullCalcResult 全量计算排盘推导结果（包含13大步骤所用全部中间变量与卦象）
type FullCalcResult struct {
	Input           map[string]interface{} `json:"input"`
	Lunar           map[string]interface{} `json:"lunar"`
	Sizhu           SiZhu                  `json:"sizhu"`
	BaziNums        []BaZiNumItem          `json:"baziNums"`
	TianShu         int                    `json:"tianShu"`
	DiShu           int                    `json:"diShu"`
	TianGua         string                 `json:"tianGua"`
	DiGua           string                 `json:"diGua"`
	NianYang        bool                   `json:"nianYang"`
	ShiChen         string                 `json:"shiChen"`
	GuaInfo         GuaInfo                `json:"guaInfo"`
	YuanTang        YuanTangInfo           `json:"yuanTang"`
	XianTianLines   []int                  `json:"xianTianLines"`
	HouTianLines    []int                  `json:"houTianLines"`
	HouTianName     string                 `json:"houTianName"`
	HouTianFullName string                 `json:"houTianFullName"`
	HuNei           string                 `json:"huNei"`
	HuWai           string                 `json:"huWai"`
	HuNeiLines      []int                  `json:"huNeiLines"`
	HuWaiLines      []int                  `json:"huWaiLines"`
	HuGuaHe         string                 `json:"huGuaHe"`
	ShiYing         [2]int                 `json:"shiYing"`
	ZhiYun          []ZhiYunItem           `json:"zhiYun"`
	PillarGua       PillarGuaSet           `json:"pillarGua"`
	NayinInfo       map[string]string      `json:"nayinInfo"`
	YaoHours        []string               `json:"yaoHours"`
	Jiaze           JiazeResult            `json:"jiaze"`
}

// CalculateFull 执行纯Go全步骤排盘演算（钟表时间即两套时间：古籍命例与旧接口的口径）。
func CalculateFull(year, month, day, hour, minute int, gender string) FullCalcResult {
	return CalculateFullAt(MomentFromClock(year, month, day, hour, minute), gender)
}

// CalculateFullAt 按 BirthMoment 排盘：先交给四柱模块求 Chart，再 CalculateFromChart。
func CalculateFullAt(bm BirthMoment, gender string) FullCalcResult {
	return CalculateFromChart(mustChartAt(bm), gender)
}

// mustChartAt 年柱按立春换年，立春年只会是绝对时刻所在公历年或前一年；对不上说明历法库或口径被破坏，
// 属于程序错误，直接 panic（HTTP 路径走 pillars.Compute，错误由 api 映射为 400，不经过这里）。
func mustChartAt(bm BirthMoment) *pillars.Chart {
	ch, err := pillars.ChartAt(bm)
	if err != nil {
		panic("engine: 四柱换算失败: " + err.Error())
	}
	return ch
}

// CalculateFromChart 按四柱模块给出的 Chart 排盘。四柱、农历、冬夏半年都取自 Chart，
// 元运与六亲起卦的“年”用 Chart.LiChunYear（立春干支年数），不用真太阳时的公历年。
// 日、时柱之后的排盘（元堂取爻、起卦）用 Chart.Moment 的真太阳时。
func CalculateFromChart(ch *pillars.Chart, gender string) FullCalcResult {
	bm := ch.Moment
	year, month, day, hour, minute := bm.Year, bm.Month, bm.Day, bm.Hour, bm.Minute // 真太阳时（仅用于回显与取爻）
	liChunYear := ch.LiChunYear
	sizhu, lunar := ch.SiZhu, ch.Lunar
	baziNums := GetBaZiNums(sizhu)
	guaInfo := GetQiGua(sizhu, baziNums, gender, liChunYear)
	guaInfo.WinterHalf = ch.WinterHalf // 冬至/夏至按出生日期比较（含冬至当日），不精确到时刻
	guaInfo.YangMonth = IsYangMonthZhi(sizhu.Yue.Zhi)
	yuanTang := GetYuanTang(guaInfo, hour, gender, month)
	yuanTang.KeepYao = BianKeepsYao(guaInfo, yuanTang.Yao)

	dongLines := BianGuaFor(guaInfo, yuanTang.Yao)
	houTianLines := GetTianXuanDiZhuan(dongLines)
	// houTianLines 与 GuaInfo.Lines 同为“上→初”排列：[0:3] 是天旋地转后的上卦，[3:6] 是下卦。
	houShang := GetGuaFromLines(houTianLines[0:3])
	houXia := GetGuaFromLines(houTianLines[3:6])
	houTianName := GetGuaName(houXia, houShang) // GetGuaName(下卦, 上卦)
	houTianFullName := GetGuaFullName(houShang, houXia)

	huNei, huWai := GetHuGua(guaInfo.Lines)
	huNeiLines := GetGuaLines(huNei)
	huWaiLines := GetGuaLines(huWai)
	huGuaHe := GetGuaName(huNei, huWai)

	shiYing := ShiYingMap[guaInfo.Name]
	zhiYun := GetZhiYun(guaInfo, yuanTang, guaInfo.Lines, houTianLines)

	pillarGua := PillarGuaSet{
		Fumu:    PillarQiGua(sizhu.Nian.Gan, sizhu.Nian.Zhi, sizhu.Nian.Gan, liChunYear, gender),
		Xiongdi: PillarQiGua(sizhu.Yue.Gan, sizhu.Yue.Zhi, sizhu.Nian.Gan, liChunYear, gender),
		Fuqi:    PillarQiGua(sizhu.Ri.Gan, sizhu.Ri.Zhi, sizhu.Nian.Gan, liChunYear, gender),
		Zinv:    PillarQiGua(sizhu.Shi.Gan, sizhu.Shi.Zhi, sizhu.Nian.Gan, liChunYear, gender),
	}

	lunarInfo := map[string]interface{}{
		"year":           lunar.Year,
		"month":          lunar.Month,
		"day":            lunar.Day,
		"monthInChinese": lunar.MonthInChinese,          // 前端“农历”行直接取用，如 四、闰四
		"dayInChinese":   lunar.DayInChinese,            // 如 廿一
		"yearInGanZhi":   lunar.YearInGanZhi,            // 农历年干支（春节换年）；年柱另见 sizhu（立春换年）
		"monthInGanZhi":  sizhu.Yue.Gan + sizhu.Yue.Zhi, // 与四柱一致（节令按绝对时刻）
		"dayInGanZhi":    sizhu.Ri.Gan + sizhu.Ri.Zhi,
		"timeInGanZhi":   sizhu.Shi.Gan + sizhu.Shi.Zhi,
	}

	nayinInfo := map[string]string{
		"nian": NAYIN_WUXING[sizhu.Nian.Gan+sizhu.Nian.Zhi],
		"yue":  NAYIN_WUXING[sizhu.Yue.Gan+sizhu.Yue.Zhi],
		"ri":   NAYIN_WUXING[sizhu.Ri.Gan+sizhu.Ri.Zhi],
		"shi":  NAYIN_WUXING[sizhu.Shi.Gan+sizhu.Shi.Zhi],
	}

	yaoHours := YaoHoursFor(guaInfo, hour, gender, month)

	benMing := P_NUM[guaInfo.Shang]
	if benMing == 0 {
		benMing = 9
	}
	jiaze := JiazeMethod3(guaInfo.Shang, guaInfo.Xia, yuanTang.Yao, shiYing[0], shiYing[1], benMing)

	return FullCalcResult{
		Input: map[string]interface{}{
			"year": year, "month": month, "day": day, "hour": hour, "minute": minute, "gender": gender,
		},
		Lunar:           lunarInfo,
		Sizhu:           sizhu,
		BaziNums:        baziNums,
		TianShu:         guaInfo.DanSum,
		DiShu:           guaInfo.ShuangSum,
		TianGua:         guaInfo.DanGua,
		DiGua:           guaInfo.ShuangGua,
		NianYang:        IsYangGan(sizhu.Nian.Gan),
		ShiChen:         GetShiChen(hour),
		GuaInfo:         guaInfo,
		YuanTang:        yuanTang,
		XianTianLines:   guaInfo.Lines,
		HouTianLines:    houTianLines,
		HouTianName:     houTianName,
		HouTianFullName: houTianFullName,
		HuNei:           huNei,
		HuWai:           huWai,
		HuNeiLines:      huNeiLines,
		HuWaiLines:      huWaiLines,
		HuGuaHe:         huGuaHe,
		ShiYing:         shiYing,
		ZhiYun:          zhiYun,
		PillarGua:       pillarGua,
		NayinInfo:       nayinInfo,
		YaoHours:        yaoHours,
		Jiaze:           jiaze,
	}
}

// ArticleLiteView 条文简易展示视图
type ArticleLiteView struct {
	TiaowenNo    int      `json:"tiaowen_no"`
	Category     string   `json:"category"`
	OriginalText string   `json:"original_text"`
	AgeInfo      string   `json:"age_info,omitempty"`
	Baihua       string   `json:"baihua,omitempty"`
	FortuneLevel string   `json:"fortune_level,omitempty"`
	Aspects      []string `json:"aspects,omitempty"`
	HjRole       string   `json:"hj_role,omitempty"`
	KuwenMatch   *bool    `json:"kuwen_match,omitempty"`
}

// ArticleLite 获取格式化的轻量条文对象
func ArticleLite(no int) *ArticleLiteView {
	art, ok := storage.GetArticleFromCache(no)
	if !ok || art == nil {
		return nil
	}
	return &ArticleLiteView{
		TiaowenNo:    art.TiaowenNo,
		Category:     art.Category,
		OriginalText: art.OriginalText,
		AgeInfo:      art.AgeInfo,
		Baihua:       art.Baihua,
		FortuneLevel: art.FortuneLevel,
		Aspects:      art.Aspects,
	}
}

var kuwenParentRegex = regexp.MustCompile(`父|母|双亲|萱|椿`)
var kuwenChildRegex = regexp.MustCompile(`子|女|妻|夫|儿`)

func KuwenMatch(text, role string) bool {
	if role == "父母" {
		return kuwenParentRegex.MatchString(text)
	}
	if role == "妻儿" {
		return kuwenChildRegex.MatchString(text)
	}
	return true
}

func GetMingPanTiaowenNos(guaInfo *GuaInfo, sizhu SiZhu, gender string, facts KaokeFacts, benMing int) []int {
	chu := ChuKeFromSizhu(sizhu, gender)
	var picked []*KunjiHit
	hasFact := facts.FatherZodiac != "" || facts.MotherZodiac != "" || facts.SpouseZodiac != "" ||
		facts.ChildZodiac != "" || SiblingCount(facts) != nil
	if !hasFact {
		picked = []*KunjiHit{chu.Father, chu.Mother}
	} else {
		if facts.FatherZodiac != "" {
			picked = append(picked, KunjiLookup("乾宫甲流度", facts.FatherZodiac, true))
		}
		if facts.MotherZodiac != "" {
			picked = append(picked, KunjiLookup("坤宫甲流度", facts.MotherZodiac, true))
		}
		if facts.SpouseZodiac != "" {
			t := "木宫甲流度"
			if gender == "女" {
				t = "金宫甲流度"
			}
			picked = append(picked, KunjiLookup(t, facts.SpouseZodiac, true))
		}
		if facts.ChildZodiac != "" {
			t := "纳艮卦(乙表)"
			if facts.ChildSex == "女" {
				t = "纳艮卦(丙表)"
			}
			picked = append(picked, KunjiLookup(t, facts.ChildZodiac, true))
		}
		if n := SiblingCount(facts); n != nil {
			picked = append(picked, KunjiLookup("纳比卦(甲表)", fmt.Sprintf("%d", *n), true))
		}
	}

	seen := make(map[int]bool)
	var nos []int
	for _, x := range picked {
		if x != nil && x.Number >= 1001 && x.Number <= 13000 && !seen[x.Number] {
			seen[x.Number] = true
			nos = append(nos, x.Number)
		}
	}
	sort.Ints(nos)
	return nos
}

// GetYuanFlowTiaowenNos 原流程号：八卦加则，加先天基本数、后天基本数。
// 这些号不进入命盘断语，也不进入大运、十四表。
func GetYuanFlowTiaowenNos(guaInfo *GuaInfo, hour, month int, gender string, benMing int) []int {
	nos, _ := yuanFlowParts(guaInfo, hour, month, gender, benMing)
	return nos
}

func yuanFlowParts(guaInfo *GuaInfo, hour, month int, gender string, benMing int) ([]int, map[int]string) {
	if guaInfo == nil || guaInfo.Shang == "" || guaInfo.Xia == "" {
		return nil, nil
	}
	bm := benMing
	if bm == 0 {
		bm = P_NUM[guaInfo.Shang]
		if bm == 0 {
			bm = 9
		}
	}
	yuanTang := GetYuanTang(*guaInfo, hour, gender, month)
	shiYing := ShiYingMap[guaInfo.Name]
	jz3 := JiazeMethod3(guaInfo.Shang, guaInfo.Xia, yuanTang.Yao, shiYing[0], shiYing[1], bm)
	seen := map[int]bool{}
	roles := map[int]string{}
	var nos []int
	add := func(n int, role string) {
		if n < 1001 || n > 13000 {
			return
		}
		if seen[n] {
			if role == "先天基本数" || role == "后天基本数" {
				roles[n] = role
			}
			return
		}
		seen[n] = true
		roles[n] = role
		nos = append(nos, n)
	}
	add(jz3.Method3No, "八卦加则·动爻")
	add(jz3.Number, "八卦加则")
	limit := 3
	if len(jz3.Candidates) < limit {
		limit = len(jz3.Candidates)
	}
	for i := 0; i < limit; i++ {
		add(jz3.Candidates[i], "八卦加则·候选")
	}
	xian, hou := ChartBianShu(guaInfo, hour, month, gender)
	add(xian.No, xian.Kind)
	add(hou.No, hou.Kind)
	sort.Ints(nos)
	return nos, roles
}

type MingPanView struct {
	System      string             `json:"system"`
	TiaowenNos  []int              `json:"tiaowen_nos"`
	TiaowenList []*ArticleLiteView `json:"tiaowen_list"`
}

type LiuNianView struct {
	System      string             `json:"system"`
	TiaowenNos  []int              `json:"tiaowen_nos"`
	TiaowenList []*ArticleLiteView `json:"tiaowen_list"`
	ZhiYun      []ZhiYunItem       `json:"zhiYun"`
	Dayun       []DaYunRow         `json:"dayun"`
	Years       []FullYearItem     `json:"years"`
	Current     *DaYunRow          `json:"current,omitempty"`
	LiuNian     *SingleLiuNian     `json:"liuNian,omitempty"`
	Note        string             `json:"note"`
}

type HuangJiView struct {
	System      string             `json:"system"`
	TiaowenNos  []int              `json:"tiaowen_nos"`
	TiaowenList []*ArticleLiteView `json:"tiaowen_list"`
	Note        string             `json:"note"`
}

type TiaowenAssembly struct {
	MingPan      MingPanView        `json:"ming_pan"`
	YuanFlow     MingPanView        `json:"yuan_flow"`
	LiuNian      LiuNianView        `json:"liu_nian"`
	LiuNian14    LiuNian14Result    `json:"liu_nian_14"`
	HuangJi      HuangJiView        `json:"huangji"`
	Qinqi        map[string]any     `json:"qinqi"`
	Kaoke8Ke     Kaoke8Result       `json:"kaoke_8ke"`
	ZhangChunlai ZhangChunlaiResult `json:"zhangchunlai"`
	SchoolFlag   SchoolFlagResult   `json:"school_flag"`
}

type AssemblyExtra struct {
	Gender      string
	Facts       KaokeFacts
	Age         int
	BenMing     int
	ZhiYun      []ZhiYunItem
	InputYear   int
	InputMonth  int
	InputDay    int
	InputHour   int
	InputMinute int
	LunarMonth  int
	LunarDay    int
	IsLeap      bool
	QueryTime   string
	Qinqi       map[string]any
	// Chart 是四柱模块给出的出生时刻与立春年（大运、流年基年用）。为空时按 Input* 当作钟表时间，两套时间相同。
	Chart *pillars.Chart
}

func (e AssemblyExtra) chart() *pillars.Chart {
	if e.Chart != nil {
		return e.Chart
	}
	return mustChartAt(MomentFromClock(e.InputYear, e.InputMonth, e.InputDay, e.InputHour, e.InputMinute))
}

func AssembleTiaowen(sizhu SiZhu, guaInfo *GuaInfo, extra AssemblyExtra) TiaowenAssembly {
	gender := extra.Gender
	if gender != "女" {
		gender = "男"
	}
	facts := extra.Facts
	hasFacts := facts.FatherZodiac != "" || facts.MotherZodiac != "" || facts.Siblings != nil ||
		len(facts.Brothers) > 0 || facts.ChildZodiac != "" || facts.SpouseZodiac != "" || facts.BrothersN != nil

	mingNos := GetMingPanTiaowenNos(guaInfo, sizhu, gender, facts, extra.BenMing)
	var mingList []*ArticleLiteView
	for _, n := range mingNos {
		if art := ArticleLite(n); art != nil {
			mingList = append(mingList, art)
		}
	}
	mingSystem := "铁板神数（大公开·坤集初刻）"
	if hasFacts {
		mingSystem = "铁板神数（大公开·坤集考刻）"
	}
	yuanNos, yuanRoles := yuanFlowParts(guaInfo, extra.InputHour, extra.InputMonth, gender, extra.BenMing)
	var yuanList []*ArticleLiteView
	for _, n := range yuanNos {
		art := ArticleLite(n)
		if art == nil {
			continue
		}
		art.HjRole = yuanRoles[n]
		yuanList = append(yuanList, art)
	}

	hj := CalculateHuangJi(sizhu, extra.Age)
	var hjList []*ArticleLiteView
	type roleSpec struct {
		no    int
		role  string
		label string
	}
	roles := []roleSpec{
		{no: hj.Detail.KaoFuMu0, role: "父母", label: fmt.Sprintf("考父母(元会+年干太玄%d×1000)", hj.Detail.NianGanTx)},
		{no: hj.Detail.KaoFuMu1, role: "父母", label: "考父母+30"},
		{no: hj.Detail.KaoFuMuHui, role: "父母", label: "考父母+月干太玄×100"},
		{no: hj.Detail.KaoQiZi, role: "妻儿", label: "考妻儿(运世逆)"},
	}
	if hj.Detail.LiuNianNo != nil {
		roles = append(roles, roleSpec{
			no:    *hj.Detail.LiuNianNo,
			role:  "流年",
			label: fmt.Sprintf("皇极流年±30×岁=%d", extra.Age),
		})
	}
	for _, r := range roles {
		if r.no <= 0 {
			continue
		}
		art := ArticleLite(r.no)
		if art == nil {
			continue
		}
		var isMatch *bool
		if r.role != "流年" {
			m := KuwenMatch(art.OriginalText, r.role)
			isMatch = &m
		}
		art.HjRole = r.label
		art.KuwenMatch = isMatch
		hjList = append(hjList, art)
	}

	// 大运与1-80岁流年
	ch := extra.chart() // Chart 为空时按钟表时间现算，只算一次
	dayun := DayunTiaowenAt(sizhu, ch, gender, extra.Age)
	seenLiu := make(map[int]bool)
	var liuNos []int
	if dayun.Current != nil && dayun.Current.TiaowenNo > 0 {
		seenLiu[dayun.Current.TiaowenNo] = true
		liuNos = append(liuNos, dayun.Current.TiaowenNo)
	}
	if dayun.LiuNian != nil && dayun.LiuNian.TiaowenNo > 0 && !seenLiu[dayun.LiuNian.TiaowenNo] {
		seenLiu[dayun.LiuNian.TiaowenNo] = true
		liuNos = append(liuNos, dayun.LiuNian.TiaowenNo)
	}
	var liuList []*ArticleLiteView
	for _, n := range liuNos {
		art := ArticleLite(n)
		if art == nil {
			continue
		}
		isLiu := dayun.LiuNian != nil && dayun.LiuNian.TiaowenNo == n
		if isLiu {
			art.HjRole = fmt.Sprintf("张椿来流年 %s（年龄核对：%s）", dayun.LiuNian.GanZhi, dayun.LiuNian.AgeCheck)
		} else if dayun.Current != nil {
			art.HjRole = fmt.Sprintf("张椿来大运 %s", dayun.Current.GanZhi)
		}
		liuList = append(liuList, art)
	}

	// 补齐 1-80 岁条文原文字
	for i := range dayun.Years {
		if art := ArticleLite(dayun.Years[i].TiaowenNo); art != nil {
			dayun.Years[i].OriginalText = art.OriginalText
			dayun.Years[i].Category = art.Category
		}
	}

	// 十四表
	ln14 := ComputeLiuNian14(sizhu, gender, extra.InputYear, extra.InputMonth, extra.InputDay, extra.InputHour, extra.InputMinute,
		extra.LunarMonth, extra.LunarDay, extra.IsLeap, extra.QueryTime, facts, extra.Age)

	// 张椿来8刻考刻
	kaoke8 := ComputeKaoke8(sizhu, gender, facts)

	// 张椿来演算法式起数
	zhang := ComputeZhangQishuAt(sizhu, gender, ch.Moment)

	// 派系标注
	gName := ""
	if guaInfo != nil {
		gName = guaInfo.Name
	}
	school := SchoolFlag(sizhu, gName, extra.InputYear, extra.InputMonth, extra.InputDay)

	return TiaowenAssembly{
		MingPan: MingPanView{
			System:      mingSystem,
			TiaowenNos:  mingNos,
			TiaowenList: mingList,
		},
		YuanFlow: MingPanView{
			System:      "原流程·八卦加则与由卦变数·不作断语",
			TiaowenNos:  yuanNos,
			TiaowenList: yuanList,
		},
		LiuNian: LiuNianView{
			System:      "铁板神数（张椿来·大运与1-80岁流年取数）",
			TiaowenNos:  liuNos,
			TiaowenList: liuList,
			ZhiYun:      extra.ZhiYun,
			Dayun:       dayun.Rows,
			Years:       dayun.Years,
			Current:     dayun.Current,
			LiuNian:     dayun.LiuNian,
			Note:        dayun.Note,
		},
		LiuNian14: ln14,
		HuangJi: HuangJiView{
			System:      "皇极易数（独立·§10）",
			TiaowenNos:  hj.TiaowenNos,
			TiaowenList: hjList,
			Note:        "考父母=元会+年干太玄×1000（大公开乙年+8000、张椿来庚年9516本库命中）。kuwen_match=false 表示该号库文不是父母/妻儿。",
		},
		Qinqi:        extra.Qinqi,
		Kaoke8Ke:     kaoke8,
		ZhangChunlai: zhang,
		SchoolFlag:   school,
	}
}

type CalibrateResult struct {
	Success         bool            `json:"success"`
	System          string          `json:"system"`
	Note            string          `json:"note"`
	SiZhu           SiZhu           `json:"sizhu"`
	Qinqi           VerifyQinResult `json:"qinqi"`
	KeLock          LockKeResult    `json:"keLock"`
	ChuKe           ChuKeResult     `json:"chuKe"`
	ExpectedNos     []int           `json:"expectedNos"`
	KeHits          string          `json:"keHits"`
	KeLockHits      string          `json:"keLockHits"`
	AdjustValue     any             `json:"adjustValue"`
	Confidence      int             `json:"confidence"`
	ConfidenceLevel string          `json:"confidenceLevel"`
	Message         string          `json:"message,omitempty"`
}

func CalibrateHuangJiAdjust(sizhu SiZhu, gender string, facts KaokeFacts) CalibrateResult {
	chu := ChuKeFromSizhu(sizhu, gender)
	var expected []*KunjiHit
	if facts.FatherZodiac != "" {
		if h := KunjiLookup("乾宫甲流度", NormalizeZodiac(facts.FatherZodiac), false); h != nil {
			expected = append(expected, h)
		}
	}
	if facts.MotherZodiac != "" {
		if h := KunjiLookup("坤宫甲流度", NormalizeZodiac(facts.MotherZodiac), false); h != nil {
			expected = append(expected, h)
		}
	}
	nXiong := SiblingCount(facts)
	if nXiong != nil {
		if h := KunjiLookup("纳比卦(甲表)", fmt.Sprintf("%d", *nXiong), false); h != nil {
			expected = append(expected, h)
		}
	}
	if facts.ChildZodiac != "" {
		if h := KunjiLookup("纳艮卦", NormalizeZodiac(facts.ChildZodiac), false); h != nil {
			expected = append(expected, h)
		}
	}
	if facts.SpouseZodiac != "" {
		if h := KunjiLookup("木宫甲流度", NormalizeZodiac(facts.SpouseZodiac), false); h != nil {
			expected = append(expected, h)
		}
	}

	qinqi := VerifyQinFacts(sizhu, gender, facts)
	keLock := LockKeByKunji(sizhu, gender, facts)

	if len(expected) == 0 {
		return CalibrateResult{
			Success:         true,
			System:          "铁板坤集",
			SiZhu:           sizhu,
			ChuKe:           chu,
			AdjustValue:     0,
			Confidence:      0,
			ConfidenceLevel: "无六亲事实，未考刻",
			Message:         "请提供 fatherZodiac/motherZodiac/siblings 等事实后再考刻",
		}
	}

	ratio := float64(0)
	if qinqi.Total > 0 {
		ratio = float64(qinqi.Verified) / float64(qinqi.Total)
	}
	confidence := int(ratio*100 + 0.5)
	level := "低可信"
	if confidence >= 80 {
		level = "高可信"
	} else if confidence >= 50 {
		level = "中可信"
	}

	var adjMethod any = 0
	for _, l := range keLock.Locks {
		if l.Item == "父" {
			adjMethod = l.Method
			break
		}
	}

	var expNos []int
	for _, e := range expected {
		expNos = append(expNos, e.Number)
	}

	return CalibrateResult{
		Success:         true,
		System:          "铁板坤集（直查六亲）+ 年支初刻/对宫/+5/10·30·50·80/1327",
		Note:            "刻分是卦气偏移，不是时钟分钟。铁板条文走坤集，不与皇极号对分。",
		SiZhu:           sizhu,
		Qinqi:           qinqi,
		KeLock:          keLock,
		ChuKe:           chu,
		ExpectedNos:     expNos,
		KeHits:          fmt.Sprintf("%d/%d", qinqi.Verified, qinqi.Total),
		KeLockHits:      keLock.KeHits,
		AdjustValue:     adjMethod,
		Confidence:      confidence,
		ConfidenceLevel: level,
	}
}
