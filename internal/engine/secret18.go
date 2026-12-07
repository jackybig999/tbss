package engine

import "fmt"

// 十九法秘解（陈鼎龙）第十八法“二套加减秘数”。
//
// 书中流程：
//  1. 考六亲取年柱、月柱：干支“先天范围数”之和除 8 取余（0 作 8），年柱得下卦、月柱得上卦；
//  2. 男命：千位=上卦先天数+6 去 10（遇 10 不用），百位=上卦先天数，
//     十位=上互卦先天数，个位=下互卦先天数 → 四位基数；
//  3. 基数依次加减一组“秘数”，每个秘数乘一个倍数 k，得条文号，
//     k 由“查条文与实际不符再加”挑选——书里不给公式，只能靠事实核对。
//
// 验证状态（如实）：书中两个算例（基数 3784、3788）共 18 个号，17 个与库文及书注相符，
// 唯 5508 书注“35岁纳妾”而库为“19岁、20岁”；基数推导对书例 3784、3788、1578 通过。
// 倍数没有公式，因此本文件只提供“步进/候选枚举”，不替用户选；命运是否对应无法独立核对。
// 女命的千位规则书中未给，如实返回错误。

// Secret18SetNames 两套秘数。第一套中 5017 书称“不常用”。
var secret18Sets = [2][]int{
	{1327, -1543, 5017, 133, -97, 23, -41, 571, 1147, -2237},
	{1327, -1543, 5017, 133, -97, 23, -41, -463, 1713, 1147, -2237},
}

// Secret18Set 返回第 set（1 或 2）套秘数的副本。
func Secret18Set(set int) ([]int, error) {
	if set != 1 && set != 2 {
		return nil, fmt.Errorf("秘数套号须为 1 或 2，收到 %d", set)
	}
	return append([]int(nil), secret18Sets[set-1]...), nil
}

// 先天范围数（书 p017 第十法提示）：甲己子午九，乙庚丑未八，丙辛寅申七，丁壬卯酉六，戊癸辰戌五，巳亥四。
var secret18Stem = map[string]int{
	"甲": 9, "己": 9, "乙": 8, "庚": 8, "丙": 7, "辛": 7, "丁": 6, "壬": 6, "戊": 5, "癸": 5,
}

var secret18Branch = map[string]int{
	"子": 9, "午": 9, "丑": 8, "未": 8, "寅": 7, "申": 7, "卯": 6, "酉": 6, "辰": 5, "戌": 5, "巳": 4, "亥": 4,
}

// 先天数：乾1 兑2 离3 震4 巽5 坎6 艮7 坤8。
var secret18Xiantian = map[string]int{
	"乾": 1, "兑": 2, "离": 3, "震": 4, "巽": 5, "坎": 6, "艮": 7, "坤": 8,
}

func secret18GuaByNum(n int) string {
	for g, v := range secret18Xiantian {
		if v == n {
			return g
		}
	}
	return ""
}

func secret18GuaByLines(l [3]int) string {
	for g, v := range videoLines {
		if v == l {
			return g
		}
	}
	return ""
}

// Secret18BaseResult 基数推导的中间量，便于页面展示与核对。
type Secret18BaseResult struct {
	Base      int    `json:"base"`
	YearSum   int    `json:"year_sum"`
	MonthSum  int    `json:"month_sum"`
	Lower     string `json:"lower"`
	Upper     string `json:"upper"`
	UpperHu   string `json:"upper_hu"`
	LowerHu   string `json:"lower_hu"`
	Thousands int    `json:"thousands"`
}

func secret18PillarNum(p Pillar) (int, error) {
	g, ok1 := secret18Stem[p.Gan]
	z, ok2 := secret18Branch[p.Zhi]
	if !ok1 || !ok2 {
		return 0, fmt.Errorf("柱 %q%q 不在干支表内", p.Gan, p.Zhi)
	}
	return g + z, nil
}

// secret18Remainder 除 8 取余，余 0 作 8。
func secret18Remainder(n int) int {
	r := n % 8
	if r == 0 {
		return 8
	}
	return r
}

// Secret18Base 由年柱、月柱推第十八法基数。仅男命：书只给了男命的千位规则。
func Secret18Base(year, month Pillar, male bool) (*Secret18BaseResult, error) {
	if !male {
		return nil, fmt.Errorf("第十八法只给了男命的千位规则（“男命以上卦加六”），女命书中未给")
	}
	ys, err := secret18PillarNum(year)
	if err != nil {
		return nil, err
	}
	ms, err := secret18PillarNum(month)
	if err != nil {
		return nil, err
	}
	lower := secret18GuaByNum(secret18Remainder(ys))
	upper := secret18GuaByNum(secret18Remainder(ms))
	up, lo := videoLines[upper], videoLines[lower]
	six := [6]int{lo[0], lo[1], lo[2], up[0], up[1], up[2]} // 自下而上
	lowerHu := secret18GuaByLines([3]int{six[1], six[2], six[3]})
	upperHu := secret18GuaByLines([3]int{six[2], six[3], six[4]})
	t := secret18Xiantian[upper] + 6
	if t == 10 {
		return nil, fmt.Errorf("上卦先天数加六得 10，书称“遇十须不用”，未给替代规则")
	}
	if t > 10 {
		t -= 10
	}
	base := t*1000 + secret18Xiantian[upper]*100 + secret18Xiantian[upperHu]*10 + secret18Xiantian[lowerHu]
	return &Secret18BaseResult{
		Base: base, YearSum: ys, MonthSum: ms, Lower: lower, Upper: upper,
		UpperHu: upperHu, LowerHu: lowerHu, Thousands: t,
	}, nil
}

// secret18Wrap 条文号落到 1001–13000：超 13000 减 12000，不足 1001 加 12000。
func secret18Wrap(n int) int {
	for n > 13000 {
		n -= 12000
	}
	for n < 1001 {
		n += 12000
	}
	return n
}

// Secret18Cand 一个候选：from + stride×k 之后的条文。
type Secret18Cand struct {
	K       int              `json:"k"`
	No      int              `json:"no"`
	Article *ArticleLiteView `json:"article,omitempty"`
}

// Secret18Candidates 枚举 from + stride×k（k=1..maxK）的候选条文。倍数须由事实挑选，这里不替选。
func Secret18Candidates(from, stride, maxK int) ([]Secret18Cand, error) {
	if from < 1001 || from > 13000 {
		return nil, fmt.Errorf("起点须为 1001–13000，收到 %d", from)
	}
	if stride == 0 || maxK < 1 || maxK > 200 {
		return nil, fmt.Errorf("秘数不能为 0，maxK 须在 1–200")
	}
	out := make([]Secret18Cand, 0, maxK)
	for k := 1; k <= maxK; k++ {
		no := secret18Wrap(from + stride*k)
		out = append(out, Secret18Cand{K: k, No: no, Article: ArticleLite(no)})
	}
	return out, nil
}

// Secret18Move 走一步：用该套第 Idx 个秘数（从 0 起），乘倍数 K。
// 书例一在 +1327 上连用两次并跳过“不常用”的 5017，所以序号由调用方给，不强制顺序。
type Secret18Move struct {
	Idx int `json:"idx"`
	K   int `json:"k"`
}

// Secret18Walk 按给定步骤沿一套秘数走，返回每步所得条文。用于复现书例与页面逐步累加。
func Secret18Walk(base, set int, moves []Secret18Move) ([]Secret18Cand, error) {
	strides, err := Secret18Set(set)
	if err != nil {
		return nil, err
	}
	if base < 1001 || base > 13000 {
		return nil, fmt.Errorf("基数须为 1001–13000，收到 %d", base)
	}
	if len(moves) > 64 {
		return nil, fmt.Errorf("步数 %d 超过上限 64", len(moves))
	}
	out := make([]Secret18Cand, 0, len(moves))
	n := base
	for i, m := range moves {
		if m.Idx < 0 || m.Idx >= len(strides) {
			return nil, fmt.Errorf("第 %d 步秘数序号 %d 超出 0–%d", i+1, m.Idx, len(strides)-1)
		}
		if m.K < 1 || m.K > 200 {
			return nil, fmt.Errorf("第 %d 步倍数须在 1–200，收到 %d", i+1, m.K)
		}
		n = secret18Wrap(n + strides[m.Idx]*m.K)
		out = append(out, Secret18Cand{K: m.K, No: n, Article: ArticleLite(n)})
	}
	return out, nil
}
