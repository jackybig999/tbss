package engine

import "sort"

// 六亲爻链（docx §七 爻纳地支、§八 安世应、§十二 考六亲）：
// 单柱起卦 → 纳甲排爻 → 八宫五行定六亲 → 取最近世（父母）或最近应（妻财、官鬼）的六亲爻
// → 爻支作为坤集“宫甲流度”表的键 → 初刻条文号。
// 本文件只做纯计算；接口层在 internal/api/calc.go 以新增字段 liuqinChuKe 返回，不改动既有表。

// najiaBranchesLower / najiaBranchesUpper 八卦纳支，各自按 初→上 排列（docx §九 表）。
// 下卦三爻取前三个（初、二、三），上卦三爻取后三个（四、五、上）。
var najiaBranchesLower = map[string][3]string{
	"乾": {"子", "寅", "辰"}, "兑": {"巳", "卯", "丑"}, "离": {"卯", "丑", "亥"}, "震": {"子", "寅", "辰"},
	"巽": {"丑", "亥", "酉"}, "坎": {"寅", "辰", "午"}, "艮": {"辰", "午", "申"}, "坤": {"未", "巳", "卯"},
}

var najiaBranchesUpper = map[string][3]string{
	"乾": {"午", "申", "戌"}, "兑": {"亥", "酉", "未"}, "离": {"酉", "未", "巳"}, "震": {"午", "申", "戌"},
	"巽": {"未", "巳", "卯"}, "坎": {"申", "戌", "子"}, "艮": {"戌", "子", "寅"}, "坤": {"丑", "亥", "酉"},
}

// palaceOrder 八宫顺序，与 docx §八 各组卦名的排列顺序一致。
var palaceOrder = []string{"乾", "坎", "艮", "震", "巽", "离", "坤", "兑"}

// palaceGroups docx §八 的八组卦（八纯、一世…归魂），每组按八宫顺序排列。
var palaceGroups = [][]string{
	{"乾", "坎", "艮", "震", "巽", "离", "坤", "兑"},
	{"姤", "节", "贲", "豫", "小畜", "旅", "复", "困"},
	{"遁", "屯", "大畜", "解", "家人", "鼎", "临", "萃"},
	{"否", "既济", "损", "恒", "益", "未济", "泰", "咸"},
	{"观", "革", "睽", "升", "无妄", "蒙", "大壮", "蹇"},
	{"剥", "丰", "履", "井", "噬嗑", "涣", "夬", "谦"},
	{"晋", "明夷", "中孚", "大过", "颐", "讼", "需", "小过"},
	{"大有", "师", "渐", "随", "蛊", "同人", "比", "归妹"},
}

var guaPalace = func() map[string]string {
	m := make(map[string]string, 64)
	for _, g := range palaceGroups {
		for i, name := range g {
			m[name] = palaceOrder[i]
		}
	}
	return m
}()

var palaceWuxing = map[string]string{
	"乾": "金", "兑": "金", "离": "火", "震": "木", "巽": "木", "坎": "水", "艮": "土", "坤": "土",
}

var zhiWuxing = map[string]string{
	"子": "水", "亥": "水", "寅": "木", "卯": "木", "巳": "火", "午": "火",
	"申": "金", "酉": "金", "辰": "土", "戌": "土", "丑": "土", "未": "土",
}

var wuxingSheng = map[string]string{"木": "火", "火": "土", "土": "金", "金": "水", "水": "木"} // 我生
var wuxingKe = map[string]string{"木": "土", "土": "水", "水": "火", "火": "金", "金": "木"}    // 我克

// qinOf 以宫五行为“我”，求爻支五行对应的六亲。
func qinOf(palaceWx, yaoWx string) string {
	switch {
	case yaoWx == palaceWx:
		return "兄弟"
	case wuxingSheng[yaoWx] == palaceWx:
		return "父母"
	case wuxingSheng[palaceWx] == yaoWx:
		return "子孙"
	case wuxingKe[palaceWx] == yaoWx:
		return "妻财"
	default:
		return "官鬼"
	}
}

// LiuqinYao 六爻中的一爻。Pos：1=初爻 … 6=上爻。
type LiuqinYao struct {
	Pos    int    `json:"pos"`
	Zhi    string `json:"zhi"`
	Qin    string `json:"qin"`
	IsShi  bool   `json:"isShi"`
	IsYing bool   `json:"isYing"`
}

// LiuqinGua 单柱六亲卦：卦名、所属宫、六爻（初→上）。
type LiuqinGua struct {
	Name   string       `json:"name"`
	Palace string       `json:"palace"`
	Yaos   [6]LiuqinYao `json:"yaos"`
}

// BuildLiuqinGua 由上下卦排出纳甲、世应与六亲。上下卦须是八卦名；名称不合法时返回 false。
func BuildLiuqinGua(shang, xia string) (LiuqinGua, bool) {
	lower, ok1 := najiaBranchesLower[xia]
	upper, ok2 := najiaBranchesUpper[shang]
	if !ok1 || !ok2 {
		return LiuqinGua{}, false
	}
	name := GetGuaName(xia, shang)
	palace, ok := guaPalace[name]
	if !ok {
		return LiuqinGua{}, false
	}
	shiYing, ok := ShiYingMap[name]
	if !ok {
		return LiuqinGua{}, false
	}
	g := LiuqinGua{Name: name, Palace: palace}
	for i := 0; i < 6; i++ {
		zhi := ""
		if i < 3 {
			zhi = lower[i]
		} else {
			zhi = upper[i-3]
		}
		g.Yaos[i] = LiuqinYao{
			Pos:    i + 1,
			Zhi:    zhi,
			Qin:    qinOf(palaceWuxing[palace], zhiWuxing[zhi]),
			IsShi:  shiYing[0] == i+1,
			IsYing: shiYing[1] == i+1,
		}
	}
	return g, true
}

// NearestQinYao 在卦中找某一六亲离基准爻（世或应）最近的爻。距离按爻位差的绝对值计算。
// 并列最近时全部返回（按爻位由低到高），由调用方决定如何处理；没有该六亲时返回空。
func (g LiuqinGua) NearestQinYao(qin string, fromShi bool) []LiuqinYao {
	ref := 0
	for _, y := range g.Yaos {
		if (fromShi && y.IsShi) || (!fromShi && y.IsYing) {
			ref = y.Pos
		}
	}
	best := 99
	var res []LiuqinYao
	for _, y := range g.Yaos {
		if y.Qin != qin {
			continue
		}
		d := y.Pos - ref
		if d < 0 {
			d = -d
		}
		if d < best {
			best, res = d, []LiuqinYao{y}
		} else if d == best {
			res = append(res, y)
		}
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Pos < res[j].Pos })
	return res
}

// LiuqinChuKeItem 一项六亲的初刻推导记录，字段按“可审计”要求列出每一步。
type LiuqinChuKeItem struct {
	Item       string      `json:"item"`   // 父 / 母 / 妻 / 夫
	Pillar     string      `json:"pillar"` // 取用的柱干支
	Gua        string      `json:"gua"`
	Palace     string      `json:"palace"`
	Qin        string      `json:"qin"`  // 取的六亲
	From       string      `json:"from"` // 世 / 应
	Candidates []LiuqinYao `json:"candidates"`
	Chosen     *LiuqinYao  `json:"chosen,omitempty"`
	Table      string      `json:"table"`
	Hit        *KunjiHit   `json:"hit,omitempty"`
	Text       string      `json:"text,omitempty"` // 初刻条文原文
	// Fact 用户填写的该亲属生肖（地支）；Steps 为从初刻顺推到该生肖的格数（0=初刻即中）。
	// 只对乾宫、坤宫甲流度计算：这两张表按十二生肖排列、相邻两项差 50，“初刻不中后推五十分”即顺推一格，
	// 十二格一周必能对上，所以单个亲属的“命中”不能证明初刻正确，Steps 只是记录，不是置信度。
	// 木宫、金宫甲流度的推进量不规则（docx 另有 10/20/30 分的写法），不计格数，只记录事实。
	Fact  string `json:"fact,omitempty"`
	Steps *int   `json:"steps,omitempty"`
	Note  string `json:"note,omitempty"`
}

// LiuqinChuKe 按 docx §十二：年柱起卦考父母，日柱起卦考妻（男命）或夫（女命）。
// 兄弟（月柱）、子女（时柱）在 docx 中走“纳比卦”“纳艮卦”表，不由六亲爻定位，这里不处理。
// 并列最近或没有对应六亲时不查表，并在 Note 说明；规则未定处不替用户选择。
func LiuqinChuKe(sizhu SiZhu, year int, gender string) []LiuqinChuKeItem {
	// 信任边界：年柱、日柱缺失时 PillarQiGua 会静默起出默认卦，这里一次拒绝（§11.6）。
	for _, p := range []Pillar{sizhu.Nian, sizhu.Ri} {
		if p.Gan == "" || p.Zhi == "" {
			return nil
		}
	}
	if gender != "女" {
		gender = "男"
	}
	type spec struct{ item, table, qin, from string }
	nianSpecs := []spec{
		{"父", "乾宫甲流度", "父母", "世"},
		{"母", "坤宫甲流度", "父母", "世"},
	}
	riSpec := spec{"妻", "木宫甲流度", "妻财", "应"}
	if gender == "女" {
		riSpec = spec{"夫", "金宫甲流度", "官鬼", "应"}
	}

	var out []LiuqinChuKeItem
	run := func(p Pillar, specs []spec) {
		pg := PillarQiGua(p.Gan, p.Zhi, sizhu.Nian.Gan, year, gender)
		for _, sp := range specs {
			it := LiuqinChuKeItem{Item: sp.item, Pillar: p.Gan + p.Zhi, Qin: sp.qin, From: sp.from, Table: sp.table}
			if pg == nil {
				it.Note = "单柱起卦失败"
				out = append(out, it)
				continue
			}
			it.Gua = pg.FullName
			g, ok := BuildLiuqinGua(pg.Shang, pg.Xia)
			if !ok {
				it.Note = "无法排出纳甲六亲"
				out = append(out, it)
				continue
			}
			it.Palace = g.Palace
			it.Candidates = g.NearestQinYao(sp.qin, sp.from == "世")
			switch len(it.Candidates) {
			case 0:
				it.Note = "卦中无" + sp.qin + "爻（伏神），docx 未给规则，不查表"
			case 1:
				c := it.Candidates[0]
				it.Chosen = &c
				it.Hit = KunjiLookup(sp.table, c.Zhi, true)
				if it.Hit == nil {
					it.Note = "坤集表无此项或数据未加载"
				} else if art := ArticleLite(it.Hit.Number); art != nil {
					it.Text = art.OriginalText
				}
			default:
				it.Note = "最近" + sp.from + "的" + sp.qin + "爻并列，docx 未给规则，不查表"
			}
			out = append(out, it)
		}
	}
	run(sizhu.Nian, nianSpecs)
	run(sizhu.Ri, []spec{riSpec})
	return out
}

// AttachFacts 把用户填写的亲属生肖挂到对应条目上，计算由初刻顺推几格。只处理 父、母、妻/夫 三项。
func AttachFacts(items []LiuqinChuKeItem, facts KaokeFacts) {
	factOf := func(item string) string {
		switch item {
		case "父":
			return facts.FatherZodiac
		case "母":
			return facts.MotherZodiac
		case "妻", "夫":
			return facts.SpouseZodiac
		}
		return ""
	}
	idx := func(z string) int {
		for i, v := range ZodiacList {
			if v == z {
				return i
			}
		}
		return -1
	}
	for i := range items {
		raw := factOf(items[i].Item)
		if raw == "" {
			continue
		}
		z := NormalizeZodiac(raw)
		if idx(z) < 0 {
			// 不回显无法识别的输入，只提示忽略。
			items[i].Note = joinNote(items[i].Note, "所填生肖无法识别，已忽略")
			continue
		}
		items[i].Fact = z
		if items[i].Chosen == nil {
			continue
		}
		if t := items[i].Table; t != "乾宫甲流度" && t != "坤宫甲流度" {
			items[i].Note = joinNote(items[i].Note, t+"推进量不规则，不计格数，只记录所填生肖")
			continue
		}
		n := (idx(z) - idx(items[i].Chosen.Zhi) + 12) % 12
		items[i].Steps = &n
	}
}

func joinNote(a, b string) string {
	if a == "" {
		return b
	}
	return a + "；" + b
}
