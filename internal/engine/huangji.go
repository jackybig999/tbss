package engine

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 口诀：甲己子午九，乙庚丑未八，丙辛寅申七，丁壬卯酉六，戊癸辰戌五，巳亥单四数
var TaiXuanMap = map[string]int{
	"甲": 9, "己": 9, "子": 9, "午": 9,
	"乙": 8, "庚": 8, "丑": 8, "未": 8,
	"丙": 7, "辛": 7, "寅": 7, "申": 7,
	"丁": 6, "壬": 6, "卯": 6, "酉": 6,
	"戊": 5, "癸": 5, "辰": 5, "戌": 5,
	"巳": 4, "亥": 4,
}

func TaiXuan(char string) int {
	return TaiXuanMap[char]
}

func PillarSumTx(p Pillar) int {
	return TaiXuan(p.Gan) + TaiXuan(p.Zhi)
}

type YuanHuiYunShi struct {
	Yuan int `json:"yuan"`
	Hui  int `json:"hui"`
	Yun  int `json:"yun"`
	Shi  int `json:"shi"`
}

func CalcYuanHuiYunShi(sizhu SiZhu) YuanHuiYunShi {
	return YuanHuiYunShi{
		Yuan: PillarSumTx(sizhu.Nian),
		Hui:  PillarSumTx(sizhu.Yue),
		Yun:  PillarSumTx(sizhu.Ri),
		Shi:  PillarSumTx(sizhu.Shi),
	}
}

func ReverseIntDigits(n int) int {
	s := strconv.Itoa(n)
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	res, _ := strconv.Atoi(string(runes))
	return res
}

func ComposeTx(yuan, hui, yun, shi int) (yuanHui, yunShiRev, yunRev, shiRev int) {
	yhStr := fmt.Sprintf("%d%d", yuan, hui)
	yuanHui, _ = strconv.Atoi(yhStr)

	yunRev = ReverseIntDigits(yun)
	shiRev = ReverseIntDigits(shi)
	ysStr := fmt.Sprintf("%d%d", yunRev, shiRev)
	yunShiRev, _ = strconv.Atoi(ysStr)
	return yuanHui, yunShiRev, yunRev, shiRev
}

func NormalizeHuangJi(no int) int {
	n := no
	if n > 13000 {
		n -= 12000
	}
	if n < 1000 {
		n += 12000
	}
	return n
}

func KaoParentTx(yuanHui, nianGanTx, step int) int {
	add := nianGanTx * 1000
	base := yuanHui + add + 30*step
	return NormalizeHuangJi(base)
}

func KaoChildTx(yunShiRev int) int {
	return NormalizeHuangJi(yunShiRev)
}

func LiuNianTx(base, age int) int {
	return NormalizeHuangJi(base + 30*age)
}

type HuangJiDetail struct {
	Yuan       int               `json:"yuan"`
	Hui        int               `json:"hui"`
	Yun        int               `json:"yun"`
	Shi        int               `json:"shi"`
	Calc       map[string]string `json:"calc"`
	YuanHui    int               `json:"yuanHui"`
	YunShiRev  int               `json:"yunShiRev"`
	YunRev     int               `json:"yunRev"`
	ShiRev     int               `json:"shiRev"`
	KaoFuMu0   int               `json:"kao_fu_mu_0"`
	KaoFuMu1   int               `json:"kao_fu_mu_1"`
	KaoFuMuHui int               `json:"kao_fu_mu_hui"`
	NianGanTx  int               `json:"nianGanTx"`
	YueGanTx   int               `json:"yueGanTx"`
	KaoQiZi    int               `json:"kao_qi_zi"`
	LiuNianNo  *int              `json:"liu_nian_no,omitempty"`
}

type HuangJiResult struct {
	Success    bool          `json:"success"`
	System     string        `json:"system"`
	Version    string        `json:"version"`
	TiaowenNos []int         `json:"tiaowenNos"`
	Detail     HuangJiDetail `json:"detail"`
}

// CalculateHuangJi 皇极易数元会运世独立推算
func CalculateHuangJi(sizhu SiZhu, age int) HuangJiResult {
	yhys := CalcYuanHuiYunShi(sizhu)
	yuanHui, yunShiRev, yunRev, shiRev := ComposeTx(yhys.Yuan, yhys.Hui, yhys.Yun, yhys.Shi)

	nianGanTx := TaiXuan(sizhu.Nian.Gan)
	yueGanTx := TaiXuan(sizhu.Yue.Gan)
	parent0 := KaoParentTx(yuanHui, nianGanTx, 0)
	parent1 := KaoParentTx(yuanHui, nianGanTx, 1)
	parentHui := NormalizeHuangJi(parent0 + yueGanTx*100)
	child0 := KaoChildTx(yunShiRev)

	nosMap := make(map[int]bool)
	nosMap[parent0] = true
	nosMap[parent1] = true
	nosMap[parentHui] = true
	nosMap[child0] = true

	var liuNianNo *int
	if age > 0 {
		ln := LiuNianTx(parent0, age)
		liuNianNo = &ln
		nosMap[ln] = true
	}

	nos := make([]int, 0, len(nosMap))
	for n := range nosMap {
		if n > 0 {
			nos = append(nos, n)
		}
	}
	sort.Ints(nos)

	detail := HuangJiDetail{
		Yuan: yhys.Yuan,
		Hui:  yhys.Hui,
		Yun:  yhys.Yun,
		Shi:  yhys.Shi,
		Calc: map[string]string{
			"yuan": fmt.Sprintf("%d + %d = %d", TaiXuan(sizhu.Nian.Gan), TaiXuan(sizhu.Nian.Zhi), yhys.Yuan),
			"hui":  fmt.Sprintf("%d + %d = %d", TaiXuan(sizhu.Yue.Gan), TaiXuan(sizhu.Yue.Zhi), yhys.Hui),
			"yun":  fmt.Sprintf("%d + %d = %d", TaiXuan(sizhu.Ri.Gan), TaiXuan(sizhu.Ri.Zhi), yhys.Yun),
			"shi":  fmt.Sprintf("%d + %d = %d", TaiXuan(sizhu.Shi.Gan), TaiXuan(sizhu.Shi.Zhi), yhys.Shi),
		},
		YuanHui:    yuanHui,
		YunShiRev:  yunShiRev,
		YunRev:     yunRev,
		ShiRev:     shiRev,
		KaoFuMu0:   parent0,
		KaoFuMu1:   parent1,
		KaoFuMuHui: parentHui,
		NianGanTx:  nianGanTx,
		YueGanTx:   yueGanTx,
		KaoQiZi:    child0,
		LiuNianNo:  liuNianNo,
	}

	return HuangJiResult{
		Success:    true,
		System:     "皇极易数（独立体系）",
		Version:    "v3.6-§10",
		TiaowenNos: nos,
		Detail:     detail,
	}
}

// HuangJiKaoKeItem 皇极易数考母的刻分校正结果。
// docx §十三：初刻 9615（母命丙子），不中向前推进 30 分 → 9645（母命壬子），“直至正确为止”，
// 以校正后的数字为基数继续推演。已用书例核对：9615、9645 的库文与书一致。
// 未核实的部分：书例“9615 + 会数 900 = 10515，此命生人五旬之外必扬眉”——本库 10515 的库文并不是这句，
// 所以“校正之后再加会数、运数、流年”的链条无法验证，这里不输出。
type HuangJiKaoKeItem struct {
	Item   string `json:"item"`   // 母
	Fact   string `json:"fact"`   // 用户所填（规范化后的生肖地支或干支）
	Found  bool   `json:"found"`  // 是否在 60 步内找到
	Step   int    `json:"step"`   // 初刻后推进的步数（每步 30 分）
	Number int    `json:"number"` // 校正后的条文号
	Text   string `json:"text,omitempty"`
	Note   string `json:"note,omitempty"`
}

var kaoParentRe = regexp.MustCompile(`([父母])命(?:([甲乙丙丁戊己庚辛壬癸])([子丑寅卯辰巳午未申酉戌亥])|([鼠牛虎兔龙蛇马羊猴鸡狗犬猪])年)`)

// parseKaoParentText 取出库文里“母命 XX 生”的干支或生肖；返回 (父/母, 干支或空, 地支)。
func parseKaoParentText(text string) (who, gan, zhi string) {
	m := kaoParentRe.FindStringSubmatch(text)
	if m == nil {
		return "", "", ""
	}
	if m[2] != "" {
		return m[1], m[2], m[3]
	}
	if m[4] == "犬" {
		return m[1], "", "戌"
	}
	return m[1], "", animalToZhi[m[4]]
}

// HuangJiKaoKeMother 按皇极初刻 9615 式的号码，每步 +30 向后找母命条文，直到与所填生肖（或干支）对上。
// 只处理母亲：书例只给了母命；父亲在皇极体系里怎么取，书里没有写，不替书补。
func HuangJiKaoKeMother(sizhu SiZhu, fact string) *HuangJiKaoKeItem {
	raw := strings.TrimSpace(fact)
	if raw == "" {
		return nil
	}
	wantGan, wantZhi := "", ""
	if r := []rune(raw); len(r) == 2 && strings.ContainsRune("甲乙丙丁戊己庚辛壬癸", r[0]) {
		wantGan, wantZhi = string(r[0]), string(r[1])
	} else {
		wantZhi = NormalizeZodiac(raw)
	}
	item := &HuangJiKaoKeItem{Item: "母", Fact: raw}
	valid := false
	for _, z := range ZodiacList {
		if z == wantZhi {
			valid = true
		}
	}
	if !valid {
		item.Note = "所填生肖无法识别"
		item.Fact = ""
		return item
	}
	yhys := CalcYuanHuiYunShi(sizhu)
	yuanHui, _, _, _ := ComposeTx(yhys.Yuan, yhys.Hui, yhys.Yun, yhys.Shi)
	nianGanTx := TaiXuan(sizhu.Nian.Gan)
	for step := 0; step < 60; step++ {
		n := KaoParentTx(yuanHui, nianGanTx, step)
		art := ArticleLite(n)
		if art == nil {
			continue
		}
		who, gan, zhi := parseKaoParentText(art.OriginalText)
		if who != "母" || zhi != wantZhi || (wantGan != "" && gan != wantGan) {
			continue
		}
		item.Found, item.Step, item.Number, item.Text = true, step, n, art.OriginalText
		return item
	}
	item.Note = "60 步内没有对上所填的母命条文"
	return item
}
