package engine

import "sort"

// P_NUM 附录P八卦加则基数（P.3）
// 乾9 兑2 离4 震5 巽6 坎3 艮1 坤8
var P_NUM = map[string]int{
	"乾": 9, "兑": 2, "离": 4, "震": 5, "巽": 6, "坎": 3, "艮": 1, "坤": 8,
}

var REM_TO_GUA = map[int]string{
	1: "艮", 2: "兑", 3: "坎", 4: "离", 5: "震", 6: "巽", 7: "艮", 8: "坤", 9: "乾",
}

var LINES_BOTTOM = map[string][]int{
	"乾": {1, 1, 1}, "兑": {1, 1, 0}, "离": {1, 0, 1}, "震": {1, 0, 0},
	"巽": {0, 1, 1}, "坎": {0, 1, 0}, "艮": {0, 0, 1}, "坤": {0, 0, 0},
}

func Rem8(sum int) int {
	r := sum % 8
	if r == 0 {
		return 8
	}
	return r
}

func GuaFromRem(r int) string {
	if g, ok := REM_TO_GUA[r]; ok {
		return g
	}
	return "坤"
}

func LinesOf(shang, xia string) []int {
	bottom := LINES_BOTTOM[xia]
	top := LINES_BOTTOM[shang]
	if bottom == nil {
		bottom = []int{0, 0, 0}
	}
	if top == nil {
		top = []int{0, 0, 0}
	}
	res := make([]int, 6)
	copy(res[0:3], bottom)
	copy(res[3:6], top)
	return res
}

func GuaFromLines3(three []int) string {
	if len(three) < 3 {
		return "坤"
	}
	code := three[0]*4 + three[1]*2 + three[2]
	switch code {
	case 0b111:
		return "乾"
	case 0b110:
		return "兑"
	case 0b101:
		return "离"
	case 0b100:
		return "震"
	case 0b011:
		return "巽"
	case 0b010:
		return "坎"
	case 0b001:
		return "艮"
	default:
		return "坤"
	}
}

// HuGua 2-4爻=下互，3-5爻=上互（爻序0=初爻）
func HuGua(shang, xia string) (shangHu, xiaHu string) {
	lines := LinesOf(shang, xia)
	xiaHu = GuaFromLines3([]int{lines[1], lines[2], lines[3]})
	shangHu = GuaFromLines3([]int{lines[2], lines[3], lines[4]})
	return shangHu, xiaHu
}

func NormalizeNo(n int) int {
	x := n
	if x > 13000 {
		x -= 12000
	}
	if x < 1000 {
		x += 12000
	}
	if x < 1001 {
		x = 1001
	}
	return x
}

type JiazeResult struct {
	OddSum      int    `json:"oddSum"`
	EvenSum     int    `json:"evenSum"`
	Shang       string `json:"shang"`
	Xia         string `json:"xia"`
	HuShang     string `json:"huShang"`
	HuXia       string `json:"huXia"`
	Base        int    `json:"base"`
	BenMing     int    `json:"benMing"`
	Number      int    `json:"number"`
	YuanTangYao int    `json:"yuanTangYao,omitempty"`
	ShiYingAdd  int    `json:"shiYingAdd,omitempty"`
	Method3No   int    `json:"method3No,omitempty"`
	Candidates  []int  `json:"candidates,omitempty"`
	Seq         []int  `json:"seq,omitempty"`
}

// JiazeFromOddEven 核心：奇偶和 → 四位合成数（+可选本命卦数）
// 上卦为千下为百，互上为十互下个
func JiazeFromOddEven(oddSum, evenSum, benMing int) JiazeResult {
	shang := GuaFromRem(Rem8(oddSum))
	xia := GuaFromRem(Rem8(evenSum))
	huShang, huXia := HuGua(shang, xia)
	base := P_NUM[shang]*1000 + P_NUM[xia]*100 + P_NUM[huShang]*10 + P_NUM[huXia]
	number := base + benMing
	return JiazeResult{
		OddSum:  oddSum,
		EvenSum: evenSum,
		Shang:   shang,
		Xia:     xia,
		HuShang: huShang,
		HuXia:   huXia,
		Base:    base,
		BenMing: benMing,
		Number:  number,
	}
}

func FlattenBaziNums(baziNums []BaZiNumItem) []int {
	var seq []int
	for _, it := range baziNums {
		seq = append(seq, it.GanNum)
		seq = append(seq, it.ZhiNums...)
	}
	return seq
}

func OddEvenSums(seq []int) (int, int) {
	odd, even := 0, 0
	for _, n := range seq {
		if n%2 != 0 {
			odd += n
		} else {
			even += n
		}
	}
	return odd, even
}

func JiazeFromBaziNums(baziNums []BaZiNumItem, benMing int) JiazeResult {
	seq := FlattenBaziNums(baziNums)
	odd, even := OddEvenSums(seq)
	res := JiazeFromOddEven(odd, even, benMing)
	res.Seq = seq
	return res
}

func JiazeFromGua(shang, xia string, benMing int) JiazeResult {
	huShang, huXia := HuGua(shang, xia)
	base := P_NUM[shang]*1000 + P_NUM[xia]*100 + P_NUM[huShang]*10 + P_NUM[huXia]
	number := base + benMing
	return JiazeResult{
		Shang:      shang,
		Xia:        xia,
		HuShang:    huShang,
		HuXia:      huXia,
		Base:       base,
		BenMing:    benMing,
		Number:     number,
		Candidates: TiaowenCandidates(base),
	}
}

// JiazeMethod3 八卦加则方法三：爻从三十起（元堂动爻与世应微调）
// 古诀：“爻从三十起，乾卦六为头，变知六八止，应世两同俦”
func JiazeMethod3(shang, xia string, yuanTangYao int, shiYao, yingYao int, benMing int) JiazeResult {
	huShang, huXia := HuGua(shang, xia)
	base := P_NUM[shang]*1000 + P_NUM[xia]*100 + P_NUM[huShang]*10 + P_NUM[huXia]

	// 爻从三十起：元堂动爻每上升一爻递加30
	step := yuanTangYao * 30

	// 应世两同俦：动爻逢世爻加60，逢应爻加90
	shiYingAdd := 0
	if yuanTangYao > 0 {
		if yuanTangYao == shiYao {
			shiYingAdd = 60
		} else if yuanTangYao == yingYao {
			shiYingAdd = 90
		}
	}

	method3No := NormalizeNo(base + step + shiYingAdd + benMing)
	number := NormalizeNo(base + benMing)

	// 候选条文池以动爻微调后的基数为中心展开
	cands := TiaowenCandidates(base + step + shiYingAdd)

	return JiazeResult{
		Shang:       shang,
		Xia:         xia,
		HuShang:     huShang,
		HuXia:       huXia,
		Base:        base,
		BenMing:     benMing,
		Number:      number,
		YuanTangYao: yuanTangYao,
		ShiYingAdd:  shiYingAdd,
		Method3No:   method3No,
		Candidates:  cands,
	}
}

// TiaowenCandidates 考刻候选：±10/±30 + 秘数1327×n
func TiaowenCandidates(base int) []int {
	seen := make(map[int]bool)
	deltas := []int{0, 10, -10, 30, -30, 1327, 2654, 3981}
	var res []int
	for _, d := range deltas {
		no := NormalizeNo(base + d)
		if no >= 1001 && no <= 13000 && !seen[no] {
			seen[no] = true
			res = append(res, no)
		}
	}
	sort.Ints(res)
	return res
}

// SelfCheckP4 验证附录P例：奇数和45、偶数和32、本命7 → 5838
func SelfCheckP4() bool {
	r := JiazeFromOddEven(45, 32, 7)
	return r.Shang == "震" && r.Xia == "坤" && r.HuShang == "坎" && r.HuXia == "艮" && r.Base == 5831 && r.Number == 5838
}

// NormalizeGuaBase 卦四位数收进 1001–13000。
// 与库内 xian_tian_ji_shu / hou_tian_ji_shu 相同：(N-1001+12000)%12000+1001。
func NormalizeGuaBase(n int) int {
	return (n-1001+12000)%12000 + 1001
}

// FourGuaNo 上卦千、下卦百、互上十、互下个。
func FourGuaNo(table map[string]int, shang, xia, huShang, huXia string) int {
	if shang == "" || xia == "" || huShang == "" || huXia == "" {
		return 0
	}
	if _, ok := table[shang]; !ok {
		return 0
	}
	if _, ok := table[xia]; !ok {
		return 0
	}
	if _, ok := table[huShang]; !ok {
		return 0
	}
	if _, ok := table[huXia]; !ok {
		return 0
	}
	n := table[shang]*1000 + table[xia]*100 + table[huShang]*10 + table[huXia]
	return NormalizeGuaBase(n)
}

// BianShuNo 由卦变数的一条号。只进入原流程，不进命盘断语。
type BianShuNo struct {
	Kind    string `json:"kind"`
	No      int    `json:"no"`
	Shang   string `json:"shang"`
	Xia     string `json:"xia"`
	HuShang string `json:"huShang"`
	HuXia   string `json:"huXia"`
}

// ChartBianShu 用已排好的先天卦爻算先天基本数、后天基本数。
// 爻序与页面一致：lines[0] 为上爻。后天上卦取变爻并天旋地转后的上三爻，不用错名的 houShang 变量。
func ChartBianShu(gua *GuaInfo, hour, month int, gender string) (xian, hou BianShuNo) {
	if gua == nil || len(gua.Lines) < 6 || gua.Shang == "" || gua.Xia == "" {
		return
	}
	huXia, huShang := GetHuGua(gua.Lines)
	xian = BianShuNo{
		Kind:    "先天基本数",
		Shang:   gua.Shang,
		Xia:     gua.Xia,
		HuShang: huShang,
		HuXia:   huXia,
		No:      FourGuaNo(XIAN_NUM, gua.Shang, gua.Xia, huShang, huXia),
	}
	yuanTang := GetYuanTang(*gua, hour, gender, month)
	houLines := GetTianXuanDiZhuan(GetBianGua(gua.Lines, yuanTang.Yao))
	if len(houLines) < 6 {
		return xian, hou
	}
	houUp := GetGuaFromLines(houLines[0:3])
	houLow := GetGuaFromLines(houLines[3:6])
	houHuXia, houHuShang := GetHuGua(houLines)
	hou = BianShuNo{
		Kind:    "后天基本数",
		Shang:   houUp,
		Xia:     houLow,
		HuShang: houHuShang,
		HuXia:   houHuXia,
		No:      FourGuaNo(HOU_NUM, houUp, houLow, houHuShang, houHuXia),
	}
	return xian, hou
}
