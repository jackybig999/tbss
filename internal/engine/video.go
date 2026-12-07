package engine

// 视频法（泽方公开视频 o3mkGBcPkrI 的演算）：独立流派，不与坤集、十四表、皇极混用。
//
// 资料出处：公开仓库 yuerspring/tiebanshenshu 的 docs/VIDEO_CHAIN_REPLAY.md、
// docs/VIDEO_INSERT_TABLES.md（按视频白板与叠加表整理）。本文件只按这些文档的公式独立重写，
// 且只实现文档标明“视频明写数字”的部分：
//   - 四柱八条：每柱 天干配卦为上卦、地支配卦为下卦，得“八卦加则号”与“干支化数号”；
//   - 基数化卦加则：已选定的四位基数 → 前两位和作上卦、后两位和作下卦 → 加则 → 推命基数；
//   - 论命条号：基数逐加 96，超 13000 减 12000，回到起点为止（共 125 个）。
//
// 未实现：前卦/后卦（文档自称后卦为推导）、流年分支（文档承认与叠加表顺序冲突）、合化条件。
//
// 验证状态（如实）：公式输出与视频白板数字逐项一致（见 video_test.go）；
// 视频白板展示的条文 4381“黄莺出谷，载迁乔木”与本库逐字相符；
// 但这些号是否对应真实命运，没有可独立核对的事实，年龄标签检验对它们也不适用（1387 起的 96 步链
// 年龄标签与序号相关系数 -0.03，不是时间线）。因此一律标注“未验证”。

const (
	videoSource = "泽方公开视频（YouTube o3mkGBcPkrI）经 yuerspring/tiebanshenshu 文档整理"
	// VideoStatusOK 与 VideoStatusUnresolved 是 VideoBasisResult.Status 的取值。
	VideoStatusOK         = "已演算"
	VideoStatusUnresolved = "视频未给规则"
)

var videoStemGua = map[string]string{
	"甲": "乾", "乙": "坤", "丙": "艮", "丁": "兑", "戊": "坎",
	"己": "离", "庚": "震", "辛": "巽", "壬": "乾", "癸": "坤",
}

var videoBranchGua = map[string]string{
	"子": "坎", "丑": "坤", "寅": "震", "卯": "乾", "辰": "兑", "巳": "离",
	"午": "离", "未": "艮", "申": "艮", "酉": "乾", "戌": "巽", "亥": "坎",
}

// 后天数：坎1 坤2 震3 巽4 乾6 兑7 艮8 离9（5 居中，无卦）。
var videoHouTian = map[string]int{
	"坎": 1, "坤": 2, "震": 3, "巽": 4, "乾": 6, "兑": 7, "艮": 8, "离": 9,
}

var videoHouTianRev = func() map[int]string {
	m := make(map[int]string, len(videoHouTian))
	for g, n := range videoHouTian {
		m[n] = g
	}
	return m
}()

// 爻画自下而上，1 为阳。
var videoLines = map[string][3]int{
	"乾": {1, 1, 1}, "坤": {0, 0, 0}, "震": {1, 0, 0}, "巽": {0, 1, 1},
	"坎": {0, 1, 0}, "离": {1, 0, 1}, "艮": {0, 0, 1}, "兑": {1, 1, 0},
}

// 视频 23:20 “上下卦合计表”：(作上卦时, 作下卦时)。
var videoTrigramSum = map[string][2]int{
	"坤": {33, 42}, "艮": {42, 42}, "坎": {26, 26}, "巽": {39, 39},
	"震": {45, 45}, "离": {45, 45}, "兑": {26, 26}, "乾": {39, 48},
}

// VideoJiaze 视频 19:40–22:30 的八卦加则：六爻自上而下，阳爻、阴爻各自按 30、60、90… 递配，
// 号 = 上卦后天数×1000 + 六爻配数之和 − 下卦后天数。
func VideoJiaze(upper, lower string) (int, bool) {
	up, ok1 := videoLines[upper]
	lo, ok2 := videoLines[lower]
	if !ok1 || !ok2 {
		return 0, false
	}
	six := [6]int{lo[0], lo[1], lo[2], up[0], up[1], up[2]}
	var count [2]int
	sum := 0
	for i := 5; i >= 0; i-- {
		count[six[i]]++
		sum += 30 * count[six[i]]
	}
	return videoHouTian[upper]*1000 + sum - videoHouTian[lower], true
}

// VideoPillarRow 四柱八条中的一柱。
type VideoPillarRow struct {
	Position   string           `json:"position"`
	Pillar     string           `json:"pillar"`
	Upper      string           `json:"upper"`
	Lower      string           `json:"lower"`
	JiazeNo    int              `json:"jiaze_no"`
	SumNo      int              `json:"sum_no"`
	JiazeTexts *ArticleLiteView `json:"jiaze_article,omitempty"`
	SumTexts   *ArticleLiteView `json:"sum_article,omitempty"`
}

// VideoSeqItem 论命序列中的一条。
type VideoSeqItem struct {
	No   int    `json:"no"`
	Text string `json:"text,omitempty"`
}

// VideoBasisResult 已选基数的化卦加则与论命序列。
type VideoBasisResult struct {
	Basis    int            `json:"basis"`
	Status   string         `json:"status"`
	Note     string         `json:"note,omitempty"`
	PairSums [2]int         `json:"pair_sums"`
	Upper    string         `json:"upper,omitempty"`
	Lower    string         `json:"lower,omitempty"`
	Number   int            `json:"number,omitempty"`
	Sequence []VideoSeqItem `json:"sequence,omitempty"`
}

// VideoMethodResult 视频法整体结果。
type VideoMethodResult struct {
	System  string            `json:"system"`
	Source  string            `json:"source"`
	Verdict string            `json:"verdict"`
	Pillars []VideoPillarRow  `json:"pillars"`
	Basis   *VideoBasisResult `json:"basis,omitempty"`
}

// VideoPillarRows 四柱八条。柱缺失（天干或地支不在表内）时返回 nil，不起默认卦（§11.6）。
func VideoPillarRows(sz SiZhu) []VideoPillarRow {
	pillars := []struct {
		pos string
		p   Pillar
	}{{"年", sz.Nian}, {"月", sz.Yue}, {"日", sz.Ri}, {"时", sz.Shi}}
	rows := make([]VideoPillarRow, 0, 4)
	for _, it := range pillars {
		upper, ok1 := videoStemGua[it.p.Gan]
		lower, ok2 := videoBranchGua[it.p.Zhi]
		if !ok1 || !ok2 {
			return nil
		}
		jz, _ := VideoJiaze(upper, lower)
		sumNo := videoTrigramSum[upper][0]*100 + videoTrigramSum[lower][1]
		rows = append(rows, VideoPillarRow{
			Position: it.pos, Pillar: it.p.Gan + it.p.Zhi, Upper: upper, Lower: lower,
			JiazeNo: jz, SumNo: sumNo,
			JiazeTexts: ArticleLite(jz), SumTexts: ArticleLite(sumNo),
		})
	}
	return rows
}

// VideoBasis 视频 24:50–27:10：已选定的四位基数 → 化卦加则 → 论命序列。
// 前两位之和作上卦、后两位之和作下卦（大于 8 则减 8）；和为 5 或 10、或减后仍不是有卦的数，
// 视频没有给出可靠规则，如实返回“视频未给规则”，不替它选。
func VideoBasis(basis int) *VideoBasisResult {
	res := &VideoBasisResult{Basis: basis}
	if basis < 1001 || basis > 9999 {
		res.Status = VideoStatusUnresolved
		res.Note = "基数须为 1001–9999 的四位数"
		return res
	}
	d := [4]int{basis / 1000, basis / 100 % 10, basis / 10 % 10, basis % 10}
	res.PairSums = [2]int{d[0] + d[1], d[2] + d[3]}
	var gua [2]string
	for i, s := range res.PairSums {
		v := s
		if v > 8 {
			v -= 8
		}
		g, ok := videoHouTianRev[v]
		if s == 5 || s == 10 || !ok {
			res.Status = VideoStatusUnresolved
			res.Note = "两位之和落在 5 或 10 等边界，视频没有给出可靠规则"
			return res
		}
		gua[i] = g
	}
	res.Upper, res.Lower = gua[0], gua[1]
	num, _ := VideoJiaze(res.Upper, res.Lower)
	res.Number = num
	res.Status = VideoStatusOK
	if num >= 1001 && num <= 13000 {
		res.Sequence = videoSequence(num)
	}
	return res
}

// videoSequence 论命条号：逐加 96，超过 13000 减 12000，回到起点为止。
func videoSequence(start int) []VideoSeqItem {
	seen := map[int]bool{}
	var out []VideoSeqItem
	n := start
	for !seen[n] {
		seen[n] = true
		item := VideoSeqItem{No: n}
		if a := ArticleLite(n); a != nil {
			item.Text = a.OriginalText
		}
		out = append(out, item)
		n += 96
		if n > 13000 {
			n -= 12000
		}
	}
	return out
}

// VideoMethod 汇总。basis<=0 表示未选基数，只给四柱八条。
func VideoMethod(sz SiZhu, basis int) *VideoMethodResult {
	rows := VideoPillarRows(sz)
	if rows == nil {
		return nil
	}
	r := &VideoMethodResult{
		System:  "视频法（泽方）· 独立流派",
		Source:  videoSource,
		Verdict: "未验证：公式与视频白板数字一致，但没有可独立核对的命运事实",
		Pillars: rows,
	}
	if basis > 0 {
		r.Basis = VideoBasis(basis)
	}
	return r
}
