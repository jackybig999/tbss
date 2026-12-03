package engine

import (
	"strings"
)

var (
	// GuaSymbols 八卦爻画符号
	GuaSymbols = map[string][]int{
		"乾": {1, 1, 1}, "兑": {1, 1, 0}, "离": {1, 0, 1}, "震": {0, 0, 1},
		"巽": {1, 0, 0}, "坎": {0, 1, 0}, "艮": {0, 1, 1}, "坤": {0, 0, 0},
	}

	// SymbolToGua 爻画转卦名
	SymbolToGua = map[string]string{
		"111": "乾", "110": "兑", "101": "离", "001": "震",
		"100": "巽", "010": "坎", "011": "艮", "000": "坤",
	}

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
}

// YuanTangInfo 元堂动爻信息
type YuanTangInfo struct {
	Yao       int  `json:"yao"`
	IsYangShi bool `json:"isYangShi"`
	YangCount int  `json:"yangCount"`
	YinCount  int  `json:"yinCount"`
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

	for _, item := range baziNums {
		for _, n := range item.All {
			if n%2 == 1 {
				danSum += n
			} else {
				shuangSum += n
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
		Name:      GetGuaName(xia, shang),
		FullName:  GetGuaFullName(shang, xia),
		Shang:     shang,
		Xia:       xia,
		Lines:     lines,
		DanSum:    danSum,
		ShuangSum: shuangSum,
		DanYu:     danYu,
		ShuangYu:  shuangYu,
		DanGua:    danGua,
		ShuangGua: shuangGua,
		DanNormal: danNormal,
	}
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
	scIndex := strings.Index("子丑寅卯辰巳午未申酉戌亥", GetShiChen(hour))

	findYang := func(ord int) int {
		c := 0
		for pos := 1; pos <= 6; pos++ {
			if lines[6-pos] == 1 {
				c++
				if c == ord {
					return pos
				}
			}
		}
		return 1
	}

	findYin := func(ord int) int {
		c := 0
		for pos := 1; pos <= 6; pos++ {
			if lines[6-pos] == 0 {
				c++
				if c == ord {
					return pos
				}
			}
		}
		return 1
	}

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
			if scIndex == 6 || scIndex == 7 {
				yao = findYin(1)
			} else {
				ord := (scIndex-8+12)%5 + 1
				yao = findYang(ord)
			}
		}
	case 5:
		if isYangShi {
			if scIndex <= 1 {
				yao = findYang(1)
			} else {
				ord := (scIndex-2)%5 + 1
				yao = findYang(ord)
			}
		} else {
			if scIndex == 6 || scIndex == 7 {
				yao = findYin(1)
			} else {
				ord := (scIndex-8+12)%5 + 1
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
	case 6:
		if isYangShi {
			yao = scIndex%3 + 1
		} else {
			yao = (scIndex-6)%3 + 4
		}
	case 0:
		if isYangShi {
			yao = scIndex%3 + 1
		} else {
			yao = (scIndex-6)%3 + 4
		}
	default:
		yao = 1
	}

	if yao < 1 || yao > 6 {
		yao = 1
	}

	return YuanTangInfo{
		Yao:       yao,
		IsYangShi: isYangShi,
		YangCount: yangCount,
		YinCount:  yinCount,
	}
}

// PillarQiGua 单柱起卦
func PillarQiGua(gan, zhi string, year int, gender string) *PillarGuaItem {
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
		isYangNian := IsYangGan(gan)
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
		Fumu:    PillarQiGua(sizhu.Nian.Gan, sizhu.Nian.Zhi, year, gender),
		Xiongdi: PillarQiGua(sizhu.Yue.Gan, sizhu.Yue.Zhi, year, gender),
		Fuqi:    PillarQiGua(sizhu.Ri.Gan, sizhu.Ri.Zhi, year, gender),
		Zinv:    PillarQiGua(sizhu.Shi.Gan, sizhu.Shi.Zhi, year, gender),
	}
}
