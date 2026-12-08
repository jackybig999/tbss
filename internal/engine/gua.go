package engine

import (
	"fmt"
	"strings"

	"github.com/6tail/lunar-go/calendar"
)

var (
	// GuaSymbols 八卦爻画，顺序为上爻→初爻（与 GuaInfo.Lines 的 6 爻排列一致）。
	// 唯一来源是 jiaze.go 的 LINES_BOTTOM（初爻→上爻），此处只做翻转，避免两张表不一致。
	GuaSymbols = guaSymbolsTopDown()

	// SymbolToGua 爻画（上→初）转卦名，由 GuaSymbols 反推。
	SymbolToGua = symbolToGuaFrom(GuaSymbols)

	// LuoShuGua 洛书数配八卦
	LuoShuGua = map[int]string{
		1: "坎", 2: "坤", 3: "震", 4: "巽", 6: "乾", 7: "兑", 8: "艮", 9: "离",
	}

	// GuaAttr 八卦象意
	GuaAttr = map[string]string{
		"乾": "天", "兑": "泽", "离": "火", "震": "雷",
		"巽": "风", "坎": "水", "艮": "山", "坤": "地",
	}

	// Gua64 六十四卦（今本卦序）下卦+上卦 ➔ 卦名简称
	Gua64 = map[string]string{
		"乾乾": "乾", "乾兑": "夬", "乾离": "大有", "乾震": "大壮", "乾巽": "小畜", "乾坎": "需", "乾艮": "大畜", "乾坤": "泰",
		"兑乾": "履", "兑兑": "兑", "兑离": "睽", "兑震": "归妹", "兑巽": "中孚", "兑坎": "节", "兑艮": "损", "兑坤": "临",
		"离乾": "同人", "离兑": "革", "离离": "离", "离震": "丰", "离巽": "家人", "离坎": "既济", "离艮": "贲", "离坤": "明夷",
		"震乾": "无妄", "震兑": "随", "震离": "噬嗑", "震震": "震", "震巽": "益", "震坎": "屯", "震艮": "颐", "震坤": "复",
		"巽乾": "姤", "巽兑": "大过", "巽离": "鼎", "巽震": "恒", "巽巽": "巽", "巽坎": "井", "巽艮": "蛊", "巽坤": "升",
		"坎乾": "讼", "坎兑": "困", "坎离": "未济", "坎震": "解", "坎巽": "涣", "坎坎": "坎", "坎艮": "蒙", "坎坤": "师",
		"艮乾": "遁", "艮兑": "咸", "艮离": "旅", "艮震": "小过", "艮巽": "渐", "艮坎": "蹇", "艮艮": "艮", "艮坤": "谦",
		"坤乾": "否", "坤兑": "萃", "坤离": "晋", "坤震": "豫", "坤巽": "观", "坤坎": "比", "坤艮": "剥", "坤坤": "坤",
	}

	// ShiYingMap 六十四卦世应爻位表
	ShiYingMap = map[string][2]int{
		"乾": {6, 3}, "坎": {6, 3}, "艮": {6, 3}, "震": {6, 3}, "巽": {6, 3}, "离": {6, 3}, "坤": {6, 3}, "兑": {6, 3},
		"姤": {1, 4}, "节": {1, 4}, "贲": {1, 4}, "豫": {1, 4}, "小畜": {1, 4}, "旅": {1, 4}, "复": {1, 4}, "困": {1, 4},
		"遁": {2, 5}, "屯": {2, 5}, "大畜": {2, 5}, "解": {2, 5}, "家人": {2, 5}, "鼎": {2, 5}, "临": {2, 5}, "萃": {2, 5},
		"否": {3, 6}, "既济": {3, 6}, "损": {3, 6}, "恒": {3, 6}, "益": {3, 6}, "未济": {3, 6}, "泰": {3, 6}, "咸": {3, 6},
		"观": {4, 1}, "革": {4, 1}, "睽": {4, 1}, "升": {4, 1}, "无妄": {4, 1}, "蒙": {4, 1}, "大壮": {4, 1}, "蹇": {4, 1},
		"剥": {5, 2}, "丰": {5, 2}, "履": {5, 2}, "井": {5, 2}, "噬嗑": {5, 2}, "涣": {5, 2}, "夬": {5, 2}, "谦": {5, 2},
		"晋": {4, 1}, "明夷": {4, 1}, "中孚": {4, 1}, "大过": {4, 1}, "颐": {4, 1}, "讼": {4, 1}, "需": {4, 1}, "小过": {4, 1},
		"大有": {3, 6}, "师": {3, 6}, "渐": {3, 6}, "随": {3, 6}, "蛊": {3, 6}, "同人": {3, 6}, "比": {3, 6}, "归妹": {3, 6},
	}
)

func guaSymbolsTopDown() map[string][]int {
	res := make(map[string][]int, len(LINES_BOTTOM))
	for name, bottom := range LINES_BOTTOM {
		top := make([]int, len(bottom))
		for i, v := range bottom {
			top[len(bottom)-1-i] = v
		}
		res[name] = top
	}
	return res
}

func symbolToGuaFrom(symbols map[string][]int) map[string]string {
	res := make(map[string]string, len(symbols))
	for name, lines := range symbols {
		var sb strings.Builder
		for _, x := range lines {
			if x == 1 {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
		res[sb.String()] = name
	}
	return res
}

// GuaInfo 卦象基本信息
type GuaInfo struct {
	Name      string `json:"name"`
	FullName  string `json:"fullName"`
	Shang     string `json:"shang"`
	Xia       string `json:"xia"`
	Lines     []int  `json:"lines"`
	DanSum    int    `json:"danSum"`
	ShuangSum int    `json:"shuangSum"`
	DanYu     int    `json:"danYu"`
	ShuangYu  int    `json:"shuangYu"`
	DanGua    string `json:"danGua"`
	ShuangGua string `json:"shuangGua"`
	DanNormal bool   `json:"danNormal"`
	// DanNums / ShuangNums 是参与相加的各个单数 / 双数（按四柱顺序），DanRule / ShuangRule 是引擎实际采用的
	// “减数、去十取余、余 0 取十位、余 5 寄宫”过程说明，后台步骤三原样显示，前端不自己推演。
	DanNums    []int  `json:"danNums"`
	ShuangNums []int  `json:"shuangNums"`
	DanRule    string `json:"danRule"`
	ShuangRule string `json:"shuangRule"`
	// WinterHalf 出生日在冬至（含）之后、夏至之前。纯乾、纯坤的元堂取法依赖它（docx §四）。
	WinterHalf bool `json:"winterHalf"`
	// YangMonth 出生月令（节气月）为阳月：寅辰午申戌子。坎、屯、蹇三卦的变卦依赖它（docx §五）。
	YangMonth bool `json:"yangMonth"`
}

// YuanTangInfo 元堂动爻信息
type YuanTangInfo struct {
	Yao       int  `json:"yao"`
	IsYangShi bool `json:"isYangShi"`
	YangCount int  `json:"yangCount"`
	YinCount  int  `json:"yinCount"`
	// KeepYao 为真时动爻不翻转（坎屯蹇遇月令不易爻，docx §五），前端据此显示，不自行判断。
	KeepYao bool `json:"keepYao"`
	// Rule 是引擎实际采用的取爻说明（取第几个阳爻/阴爻，或纯乾纯坤的循环取法），后台步骤四原样显示，
	// 前端不自己描述规则，免得与引擎取法不一致。
	Rule string `json:"rule"`
}

// PillarGuaItem 单柱起卦结果
type PillarGuaItem struct {
	Pillar   string `json:"pillar"`
	Name     string `json:"name"`
	FullName string `json:"fullName"`
	Shang    string `json:"shang"`
	Xia      string `json:"xia"`
}

// PillarGuaSet 四亲四柱配卦集合
type PillarGuaSet struct {
	Fumu    *PillarGuaItem `json:"fumu,omitempty"`
	Xiongdi *PillarGuaItem `json:"xiongdi,omitempty"`
	Fuqi    *PillarGuaItem `json:"fuqi,omitempty"`
	Zinv    *PillarGuaItem `json:"zinv,omitempty"`
}

// GetGuaLines 获取八卦爻画
func GetGuaLines(name string) []int {
	if l, ok := GuaSymbols[name]; ok {
		res := make([]int, len(l))
		copy(res, l)
		return res
	}
	return []int{0, 0, 0}
}

// GetGuaFromLines 三爻数组转八卦名
func GetGuaFromLines(lines []int) string {
	var sb strings.Builder
	for _, x := range lines {
		if x == 1 {
			sb.WriteString("1")
		} else {
			sb.WriteString("0")
		}
	}
	if g, ok := SymbolToGua[sb.String()]; ok {
		return g
	}
	return "坤"
}

// GetGuaName 下卦与上卦合成六十四卦简称
func GetGuaName(lower, upper string) string {
	key := lower + upper
	if name, ok := Gua64[key]; ok {
		return name
	}
	return key
}

// GetGuaFullName 上卦与下卦合成六十四卦全称
func GetGuaFullName(upper, lower string) string {
	short := GetGuaName(lower, upper)
	if upper == lower {
		return short + "为" + GuaAttr[upper]
	}
	return GuaAttr[upper] + GuaAttr[lower] + short
}

// Get64GuaName 别名接口
func Get64GuaName(upper, lower string) string {
	return GetGuaFullName(upper, lower)
}

// GetHuGua 内外互卦推导（二三四爻为内互，三四五爻为外互）
func GetHuGua(lines []int) (string, string) {
	nei := []int{lines[2], lines[3], lines[4]}
	wai := []int{lines[1], lines[2], lines[3]}
	return GetGuaFromLines(nei), GetGuaFromLines(wai)
}

// IsYangMonthZhi 月令地支是否为阳月（节气月单数月：寅辰午申戌子）。
func IsYangMonthZhi(zhi string) bool {
	return len([]rune(zhi)) == 1 && strings.Contains("寅辰午申戌子", zhi)
}

// BianGuaFor 按卦的月令规则变爻：docx §五，坎、屯、蹇三卦的上六爻“阳月只变其卦不易其爻，阴月爻易卦变”，
// 九五爻“阴月只变其卦不易其爻，阳月爻易卦变”。不易爻时仍返回原爻（调用方照常做天旋地转）。其他卦等同 GetBianGua。
func BianGuaFor(gua GuaInfo, dongYao int) []int {
	if BianKeepsYao(gua, dongYao) {
		res := make([]int, len(gua.Lines))
		copy(res, gua.Lines)
		return res
	}
	return GetBianGua(gua.Lines, dongYao)
}

// BianKeepsYao 坎、屯、蹇遇月令“不易爻”的情形：动爻不翻转，只做天旋地转。
func BianKeepsYao(gua GuaInfo, dongYao int) bool {
	return isKanTunJian(gua) && ((dongYao == 6 && gua.YangMonth) || (dongYao == 5 && !gua.YangMonth))
}

// isKanTunJian 由爻线判断是否为上卦坎、下卦坎/震/艮（坎为水、水雷屯、水山蹇），不依赖 Name 是否已填。
func isKanTunJian(gua GuaInfo) bool {
	if len(gua.Lines) != 6 {
		return false
	}
	shang := GetGuaFromLines(gua.Lines[0:3])
	xia := GetGuaFromLines(gua.Lines[3:6])
	return shang == "坎" && (xia == "坎" || xia == "震" || xia == "艮")
}

// GetBianGua 元堂动爻变爻翻转
func GetBianGua(lines []int, dongYao int) []int {
	newLines := make([]int, len(lines))
	copy(newLines, lines)
	idx := 6 - dongYao
	if idx >= 0 && idx < len(newLines) {
		if newLines[idx] == 1 {
			newLines[idx] = 0
		} else {
			newLines[idx] = 1
		}
	}
	return newLines
}

// GetTianXuanDiZhuan 天旋地转后天卦翻转（初变四、二变五、三变上）
func GetTianXuanDiZhuan(lines []int) []int {
	res := make([]int, 6)
	copy(res[0:3], lines[3:6])
	copy(res[3:6], lines[0:3])
	return res
}

// GetYuanYun 根据年份判定三元
func GetYuanYun(year int) string {
	if year >= 1864 && year <= 1923 {
		return "上元"
	}
	if year >= 1924 && year <= 1983 {
		return "中元"
	}
	return "下元"
}

// GetGuaFromNum 洛书数转卦
func GetGuaFromNum(n int) string {
	if n == 5 {
		return ""
	}
	if g, ok := LuoShuGua[n]; ok {
		return g
	}
	mod := ((n - 1) % 9) + 1
	return LuoShuGua[mod]
}

// GetQiGua 天数地数去十取余以数起卦法式
func GetQiGua(sizhu SiZhu, baziNums []BaZiNumItem, gender string, year int) GuaInfo {
	danSum := 0
	shuangSum := 0
	danNums := []int{}
	shuangNums := []int{}

	for _, item := range baziNums {
		for _, n := range item.All {
			if n%2 == 1 {
				danSum += n
				danNums = append(danNums, n)
			} else {
				shuangSum += n
				shuangNums = append(shuangNums, n)
			}
		}
	}

	isYangNian := IsYangGan(sizhu.Nian.Gan)
	isMale := (gender == "男")
	danNormal := (isMale && isYangNian) || (!isMale && !isYangNian)

	danYu := danSum
	if danSum > 25 {
		danYu = danSum - 25
	}
	for danYu >= 10 {
		danYu -= 10
	}
	if danYu == 0 {
		base := danSum
		if danSum > 25 {
			base = danSum - 25
		}
		danYu = base / 10
	}

	shuangYu := shuangSum
	if shuangSum > 30 {
		shuangYu = shuangSum - 30
	}
	for shuangYu >= 10 {
		shuangYu -= 10
	}
	if shuangYu == 0 {
		base := shuangSum
		if shuangSum > 30 {
			base = shuangSum - 30
		}
		shuangYu = base / 10
	}

	yuanYun := GetYuanYun(year)
	getWuShuGua := func(yun string, male, yangNian, isDan bool) string {
		if yun == "上元" {
			if male {
				return "艮"
			}
			return "坤"
		}
		if yun == "下元" {
			if male {
				return "离"
			}
			return "兑"
		}
		if male {
			if yangNian {
				return "艮"
			}
			return "坤"
		}
		if yangNian {
			return "坤"
		}
		return "艮"
	}

	var danGua, shuangGua string
	if danYu == 5 {
		danGua = getWuShuGua(yuanYun, isMale, isYangNian, true)
	} else {
		danGua = GetGuaFromNum(danYu)
	}

	if shuangYu == 5 {
		shuangGua = getWuShuGua(yuanYun, isMale, isYangNian, false)
	} else {
		shuangGua = GetGuaFromNum(shuangYu)
	}

	danRule := yuRule(danSum, 25, danYu, danGua)
	shuangRule := yuRule(shuangSum, 30, shuangYu, shuangGua)
	if danYu == 5 {
		danRule += fmt.Sprintf("；余 5 寄宫：按%s、%s命、%s取【%s】", yuanYun, gender, map[bool]string{true: "阳年", false: "阴年"}[isYangNian], danGua)
	}
	if shuangYu == 5 {
		shuangRule += fmt.Sprintf("；余 5 寄宫：按%s、%s命、%s取【%s】", yuanYun, gender, map[bool]string{true: "阳年", false: "阴年"}[isYangNian], shuangGua)
	}

	var shang, xia string
	if danNormal {
		shang = danGua
		xia = shuangGua
	} else {
		shang = shuangGua
		xia = danGua
	}

	upperLines := GetGuaLines(shang)
	lowerLines := GetGuaLines(xia)
	lines := append(upperLines, lowerLines...)

	return GuaInfo{
		DanNums:    danNums,
		ShuangNums: shuangNums,
		DanRule:    danRule,
		ShuangRule: shuangRule,
		Name:       GetGuaName(xia, shang),
		FullName:   GetGuaFullName(shang, xia),
		Shang:      shang,
		Xia:        xia,
		Lines:      lines,
		DanSum:     danSum,
		ShuangSum:  shuangSum,
		DanYu:      danYu,
		ShuangYu:   shuangYu,
		DanGua:     danGua,
		ShuangGua:  shuangGua,
		DanNormal:  danNormal,
	}
}

// pureYuanTang 纯乾（isQian）、纯坤的元堂，docx §四“纯爻男女不相同”。返回爻位（1=初爻）。
// 两种取法：
//   - 自下而上：阳时取下卦三爻、阴时取上卦三爻，按时辰在三爻内循环（子丑寅=初二三，午未申=四五六）；
//   - 自上而下：阳时取上卦三爻、阴时取下卦三爻，阳时 子丑寅=上五四，阴时 午未申=三二初。
//
// 采用自下而上的：乾——男命，及女命夏至后冬至前；坤——女命，及男命冬至后夏至前。
// 采用自上而下的：乾——女命冬至后夏至前；坤——男命夏至后冬至前。
// docx 对“女命阴时、夏至后冬至前、纯乾”写作“比照男例”，与另一份提取稿（“由上而往下”）不一致，这里按 docx 原文。
func pureYuanTang(isQian, isYangShi bool, scIndex int, female, winterHalf bool) int {
	topDown := pureTopDown(isQian, female, winterHalf)
	if isYangShi {
		if topDown {
			return 6 - scIndex%3
		}
		return scIndex%3 + 1
	}
	j := (scIndex - 6) % 3
	if topDown {
		return 3 - j
	}
	return 4 + j
}

// yuRule 描述“和 → 余数”的计算过程，与 GetQiGua 的取余逻辑一一对应：
// 和超过 limit（单数 25、双数 30）先减 limit；再去十取余；余 0 时取十位数。gua 为最终所起之卦。
func yuRule(sum, limit, yu int, gua string) string {
	base := sum
	var s string
	if sum > limit {
		base = sum - limit
		s = fmt.Sprintf("和 %d > %d，减 %d 得 %d", sum, limit, limit, base)
	} else {
		s = fmt.Sprintf("和 %d ≤ %d", sum, limit)
	}
	if base%10 == 0 {
		s += fmt.Sprintf("，去十后余 0，取十位数 %d", yu)
	} else {
		s += fmt.Sprintf("，去十取余得 %d", yu)
	}
	return s + fmt.Sprintf(" → 起【%s】", gua)
}

// pureTopDown 纯乾/纯坤是否采用“自上而下”的取法（见 pureYuanTang 注释）。
func pureTopDown(isQian, female, winterHalf bool) bool {
	if isQian {
		return female && winterHalf
	}
	return !female && !winterHalf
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

// GetYuanTang 卦起元堂动爻定位
func GetYuanTang(gua GuaInfo, hour int, gender string, month int) YuanTangInfo {
	isYangShi := IsYangShiChen(hour)
	yangCount := 0
	yinCount := 0
	for _, x := range gua.Lines {
		if x == 1 {
			yangCount++
		} else {
			yinCount++
		}
	}

	lines := gua.Lines
	// 时辰序号 0..11（子=0）。strings.Index 返回的是字节偏移，汉字占 3 字节，须除以 3。
	scIndex := strings.Index("子丑寅卯辰巳午未申酉戌亥", GetShiChen(hour)) / len("子")

	pick := "" // 本次取爻的说明，随 findYang / findYin / 纯乾坤分支写入
	find := func(kind string, want int, ord int) int {
		c := 0
		for pos := 1; pos <= 6; pos++ {
			if lines[6-pos] == want {
				c++
				if c == ord {
					pick = fmt.Sprintf("自初爻向上数，取第 %d 个%s爻 → 第 %d 爻", ord, kind, pos)
					return pos
				}
			}
		}
		pick = fmt.Sprintf("卦中没有第 %d 个%s爻，按初爻处理 → 第 1 爻", ord, kind)
		return 1
	}
	findYang := func(ord int) int { return find("阳", 1, ord) }
	findYin := func(ord int) int { return find("阴", 0, ord) }

	var yao int
	switch yangCount {
	case 1:
		if isYangShi {
			if scIndex <= 1 {
				yao = findYang(1)
			} else {
				ord := (scIndex-2)%5 + 1
				yao = findYin(ord)
			}
		} else {
			// docx §四：阴时遇五阴爻，与四阴爻相同，先取阴后取阳：午未申酉戌取第1..5个阴爻，亥取阳爻。
			if scIndex <= 10 {
				yao = findYin(scIndex - 6 + 1)
			} else {
				yao = findYang(1)
			}
		}
	case 5:
		if isYangShi {
			// docx §四：阳时遇五阳爻，与四阳爻相同，先取阳后取阴：子丑寅卯辰取第1..5个阳爻，巳取阴爻。
			if scIndex <= 4 {
				yao = findYang(scIndex + 1)
			} else {
				yao = findYin(1)
			}
		} else {
			if scIndex == 6 || scIndex == 7 {
				yao = findYin(1)
			} else {
				// docx §四(2)：午未同取阴爻，申时起排阳爻，由下往上：申酉戌亥 → 第1..4个阳爻。
				ord := scIndex - 8 + 1
				yao = findYang(ord)
			}
		}
	case 2:
		if isYangShi {
			if scIndex <= 3 {
				yao = findYang(scIndex%2 + 1)
			} else {
				ord := (scIndex-4)%4 + 1
				yao = findYin(ord)
			}
		} else {
			if scIndex >= 6 && scIndex <= 9 {
				yao = findYin((scIndex-6)%4 + 1)
			} else {
				ord := (scIndex-10+12)%2 + 1
				yao = findYang(ord)
			}
		}
	case 4:
		if isYangShi {
			if scIndex <= 3 {
				yao = findYang(scIndex%4 + 1)
			} else {
				ord := (scIndex-4)%2 + 1
				yao = findYin(ord)
			}
		} else {
			if scIndex >= 6 && scIndex <= 9 {
				yao = findYin((scIndex-6)%2 + 1)
			} else {
				ord := (scIndex-10+12)%4 + 1
				yao = findYang(ord)
			}
		}
	case 3:
		if isYangShi {
			yao = findYang(scIndex%3 + 1)
		} else {
			yao = findYin((scIndex-6)%3 + 1)
		}
	case 6, 0:
		isQian := yangCount == 6
		yao = pureYuanTang(isQian, isYangShi, scIndex, gender == "女", gua.WinterHalf)
		name, dir := "坤", "自下而上"
		if isQian {
			name = "乾"
		}
		if pureTopDown(isQian, gender == "女", gua.WinterHalf) {
			dir = "自上而下"
		}
		half := "夏至后冬至前"
		if gua.WinterHalf {
			half = "冬至后夏至前"
		}
		pick = fmt.Sprintf("纯%s卦，%s命、%s：%s，按时辰在三爻内循环取爻 → 第 %d 爻", name, gender, half, dir, yao)
	default:
		yao = 1
	}

	if yao < 1 || yao > 6 {
		yao = 1
		pick = "取爻结果越界，按初爻处理 → 第 1 爻"
	}

	shiType := "阴时"
	if isYangShi {
		shiType = "阳时"
	}
	return YuanTangInfo{
		Yao:       yao,
		IsYangShi: isYangShi,
		YangCount: yangCount,
		YinCount:  yinCount,
		Rule:      fmt.Sprintf("%s时（%s），卦中阳爻 %d 个、阴爻 %d 个：%s", GetShiChen(hour), shiType, yangCount, yinCount, pick),
	}
}

// shiChenRepHours 十二时辰各取一个代表钟点（与 GetShiChen 的分段对应），顺序为子丑寅卯辰巳午未申酉戌亥。
var shiChenRepHours = [12]int{0, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19, 21}

// YaoHoursFor 卦图每爻旁的“时辰配位”：本命时辰所属阴阳（阳时子–巳 / 阴时午–亥）中，
// 哪些时辰会把元堂落在该爻上。直接用 GetYuanTang 反推，保证与元堂定位同源——
// 例如一阴卦、午时：午未同落在唯一的阴爻上，其余各爻为空串。
// 返回长度 6，下标 0 为上爻、5 为初爻（与 GuaInfo.Lines 同序）。
func YaoHoursFor(gua GuaInfo, hour int, gender string, month int) []string {
	res := make([]string, 6)
	yang := IsYangShiChen(hour)
	start := 0
	if !yang {
		start = 6
	}
	for i := start; i < start+6; i++ {
		rep := shiChenRepHours[i]
		yao := GetYuanTang(gua, rep, gender, month).Yao // 1=初爻
		res[6-yao] += string([]rune("子丑寅卯辰巳午未申酉戌亥")[i])
	}
	return res
}

// PillarQiGua 单柱起卦：单数为上卦、双数为下卦，不分男女（docx §十二）。
// 余数为 5 时按“五数寄宫”歌诀（docx §三）：元运看 year，阴阳年看出生年的天干 nianGan（不是本柱干）；
// 歌诀按“出生年”分阴阳，单柱起卦沿用同一口径。
func PillarQiGua(gan, zhi, nianGan string, year int, gender string) *PillarGuaItem {
	ganNum := TianGanNumMap[gan]
	zhiNums := DiZhiNumMap[zhi]
	all := []int{ganNum}
	all = append(all, zhiNums...)

	odd := 0
	even := 0
	for _, n := range all {
		if n%2 == 1 {
			odd += n
		} else {
			even += n
		}
	}

	dropTen := func(sum int) int {
		x := sum
		if x <= 0 {
			return 2
		}
		for x >= 10 {
			x -= 10
		}
		if x == 0 {
			tens := sum / 10
			x = tens % 10
			if x == 0 {
				x = 1
			}
		}
		return x
	}

	ru := dropTen(odd)
	rd := dropTen(even)

	guaOf := func(n int) string {
		if n != 5 {
			return GetGuaFromNum(n)
		}
		yuanYun := "中元"
		if year > 0 {
			yuanYun = GetYuanYun(year)
		}
		isMale := (gender == "男")
		isYangNian := IsYangGan(nianGan)
		if yuanYun == "上元" {
			if isMale {
				return "艮"
			}
			return "坤"
		}
		if yuanYun == "下元" {
			if isMale {
				return "离"
			}
			return "兑"
		}
		if isMale {
			if isYangNian {
				return "艮"
			}
			return "坤"
		}
		if isYangNian {
			return "坤"
		}
		return "艮"
	}

	shang := guaOf(ru)
	xia := guaOf(rd)

	return &PillarGuaItem{
		Pillar:   gan + zhi,
		Shang:    shang,
		Xia:      xia,
		Name:     GetGuaName(xia, shang),
		FullName: GetGuaFullName(shang, xia),
	}
}

// QinGuaFromSizhu 四柱四亲配卦
func QinGuaFromSizhu(sizhu SiZhu, year int, gender string) PillarGuaSet {
	return PillarGuaSet{
		Fumu:    PillarQiGua(sizhu.Nian.Gan, sizhu.Nian.Zhi, sizhu.Nian.Gan, year, gender),
		Xiongdi: PillarQiGua(sizhu.Yue.Gan, sizhu.Yue.Zhi, sizhu.Nian.Gan, year, gender),
		Fuqi:    PillarQiGua(sizhu.Ri.Gan, sizhu.Ri.Zhi, sizhu.Nian.Gan, year, gender),
		Zinv:    PillarQiGua(sizhu.Shi.Gan, sizhu.Shi.Zhi, sizhu.Nian.Gan, year, gender),
	}
}
