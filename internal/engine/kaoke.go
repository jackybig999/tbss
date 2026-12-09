package engine

import (
	"fmt"
	"sort"
	"strings"
	"tbgo/internal/pillars"
	"tbgo/internal/storage"
)

// 张椿来八刻/十五分考刻闭环 + 演算法式（太玄/河洛/日柱/大运） + 派系/历法标注

var KE_TABLE = map[string][][3]string{
	"子": {{"父母寿", "多", "乾中"}, {"母丧", "少", "乾上"}, {"父母丧", "四五", "乾初"}, {"父丧母寿", "多", "坤初"}, {"父母丧", "无", "坤中"}, {"父母寿", "无", "兑离巽"}, {"父丧母寿", "二三", "坤上"}, {"父丧", "无", "艮坎震"}},
	"丑": {{"母丧父寿", "四五", "乾中"}, {"父母寿", "二三", "乾上"}, {"父丧", "二三", "乾初"}, {"母丧", "四五", "坤初"}, {"母丧", "少", "坤中"}, {"父母丧", "无", "兑离巽"}, {"父母寿", "少", "坤上"}, {"父丧母寿", "少", "艮坎震"}},
	"寅": {{"母丧父寿", "四五", "乾中"}, {"父母寿", "多", "乾上"}, {"父母丧", "二三", "乾初"}, {"母丧父寿", "二三", "坤初"}, {"父丧", "多", "坤中"}, {"母丧", "少", "兑离巽"}, {"父母丧", "四五", "坤上"}, {"父母寿", "少", "艮坎震"}},
	"卯": {{"母丧父寿", "多", "乾中"}, {"父丧母寿", "二三", "乾初"}, {"父母寿", "四五", "乾初"}, {"父母丧", "无", "坤初"}, {"父丧", "多", "坤中"}, {"母丧", "少", "兑离巽"}, {"父母寿", "二三", "坤上"}, {"父母丧", "二三", "艮坎震"}},
	"辰": {{"母丧父寿", "三四", "乾中"}, {"父母寿", "无", "乾上"}, {"父母丧", "四五", "乾初"}, {"父丧母寿", "四五", "坤初"}, {"父母寿", "二三", "坤中"}, {"父母丧", "少", "兑离巽"}, {"父丧", "无", "坤上"}, {"父丧", "无", "艮坎震"}},
	"巳": {{"父母寿", "四五", "乾中"}, {"母丧", "四五", "乾上"}, {"父丧母寿", "二三", "乾初"}, {"父母丧", "二三", "坤初"}, {"父丧母寿", "无", "坤中"}, {"父母寿", "少", "兑离巽"}, {"母丧", "二三", "坤上"}, {"父母丧", "少", "艮坎震"}},
	"午": {{"父母丧", "四五", "乾中"}, {"父丧", "四五", "乾上"}, {"父母寿", "多", "乾初"}, {"母丧", "无", "坤初"}, {"父母寿", "二三", "坤中"}, {"母丧父寿", "多", "兑离巽"}, {"父母丧", "二三", "坤上"}, {"父丧母寿", "二三", "艮坎震"}},
	"未": {{"父丧母寿", "多", "乾中"}, {"父母丧", "无", "乾上"}, {"母丧", "二三", "乾初"}, {"父母寿", "无", "坤初"}, {"父丧母寿", "二三", "坤中"}, {"母丧", "多", "兑离巽"}, {"父母丧", "二三", "坤上"}, {"父母丧", "二三", "艮坎震"}},
	"申": {{"父丧母寿", "四五", "乾中"}, {"母丧", "四五", "乾上"}, {"父母寿", "四五", "乾初"}, {"父母丧", "四五", "坤初"}, {"母丧父寿", "无", "坤中"}, {"父母丧", "少", "兑离巽"}, {"父丧", "无", "坤上"}, {"父母寿", "二三", "艮坎震"}},
	"酉": {{"父母丧", "二三", "乾中"}, {"母丧", "二三", "乾上"}, {"父母寿", "无", "乾初"}, {"父丧母寿", "二三", "坤初"}, {"父丧", "无", "坤中"}, {"母丧父寿", "少", "兑离巽"}, {"父母丧", "少", "坤上"}, {"父母寿", "多", "艮坎震"}},
	"戌": {{"父母丧", "二三", "乾中"}, {"父丧", "四五", "乾上"}, {"父母寿", "四五", "乾初"}, {"母丧父寿", "四五", "坤初"}, {"父母丧", "二三", "坤中"}, {"父丧母寿", "少", "兑离巽"}, {"父母寿", "四五", "坤上"}, {"母丧", "二三", "艮坎震"}},
	"亥": {{"父母丧", "无", "乾中"}, {"父丧母寿", "二三", "乾上"}, {"母丧", "无", "乾初"}, {"父母寿", "无", "坤初"}, {"母丧父寿", "多", "坤中"}, {"父丧", "四五", "兑离巽"}, {"父母丧", "二三", "坤上"}, {"父母寿", "二三", "艮坎震"}},
}

var FEN_TABLE = map[string][][3]string{
	"子": {{"偷妻", "五子", "夫强"}, {"克妻", "少子", "克夫"}, {"和妻", "四子", "佳夫"}, {"丧妻", "多子", "丧夫"}, {"有妾", "无子", "再嫁"}, {"贤妻", "一子", "健夫"}, {"无妻", "无子", "无夫"}, {"丧妾", "多子", "夫丧"}, {"克妻", "少子", "有夫"}, {"佳妻", "二子", "和夫"}, {"续妻", "少子", "再嫁"}, {"强妻", "三子", "夫兴"}, {"有妾", "多子", "再嫁"}, {"续妻", "多子", "再嫁"}, {"有妻", "无子", "又丧夫"}},
	"丑": {{"和妻", "四子", "佳夫"}, {"克妻", "少子", "夫丧"}, {"有妾", "多子", "再嫁"}, {"贤妻", "二子", "和夫"}, {"丧妻", "多子", "夫丧"}, {"有妻", "无子", "有夫"}, {"佳妻", "一子", "健夫"}, {"续妻", "少子", "再嫁"}, {"丧妻", "多子", "又丧夫"}, {"强妻", "三子", "夫兴"}, {"无妻", "无子", "无夫"}, {"续妻", "多子", "再嫁"}, {"偷妻", "五子", "夫强"}, {"续妻", "无子", "再嫁"}, {"无妻", "少子", "又丧夫"}},
	"寅": {{"偷妻", "二子", "和夫"}, {"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"佳妻", "一子", "偷夫"}, {"丧妻", "多子", "丧夫"}, {"续妻", "多子", "再嫁"}, {"强妻", "三子", "夫兴"}, {"续妻", "少子", "再嫁"}, {"偷妻", "五子", "夫强"}, {"健妻", "五子", "强夫"}, {"无妻", "无子", "无夫"}, {"丧妾", "多子", "又丧夫"}, {"和妻", "四子", "佳夫"}, {"有妾", "无子", "再嫁"}, {"克妻", "少子", "又丧夫"}},
	"卯": {{"佳妻", "一子", "偷夫"}, {"续妻", "少子", "再嫁"}, {"丧妾", "多子", "又丧夫"}, {"强妻", "三子", "夫兴"}, {"无妻", "无子", "无夫"}, {"贤妻", "二子", "有夫"}, {"偷妻", "五子", "夫强"}, {"克妻", "少子", "又丧夫"}, {"偷妻", "五子", "夫强"}, {"和妻", "四子", "佳夫"}, {"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"有妻", "无子", "和夫"}, {"丧妻", "多子", "克夫"}, {"续妻", "多子", "再嫁"}},
	"辰": {{"强妻", "三子", "夫兴"}, {"有妻", "无子", "再嫁"}, {"丧妾", "多子", "又丧夫"}, {"偷妻", "五子", "强夫"}, {"无妻", "无子", "无夫"}, {"克妻", "无子", "又丧夫"}, {"和妻", "四子", "佳夫"}, {"克妻", "少子", "克夫"}, {"有妻", "多子", "再嫁"}, {"贤妻", "二子", "和夫"}, {"续妻", "多子", "再嫁"}, {"有妻", "无子", "有夫"}, {"佳妻", "一子", "偷夫"}, {"续妻", "少子", "再嫁"}, {"丧妻", "多子", "丧夫"}},
	"巳": {{"和妻", "四子", "佳夫"}, {"有妾", "无子", "再嫁"}, {"克妻", "少子", "克夫"}, {"健妻", "五子", "夫强"}, {"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"贤妻", "二子", "和夫"}, {"丧妻", "多子", "克夫"}, {"有妻", "多子", "有夫"}, {"佳妻", "一子", "偷夫"}, {"续妻", "少子", "再嫁"}, {"丧妻", "多子", "又克夫"}, {"强妻", "三子", "夫兴"}, {"无妻", "无子", "无夫"}, {"续妻", "多子", "再嫁"}},
	"午": {{"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"和妻", "五子", "夫强"}, {"丧妻", "多子", "克夫"}, {"有妻", "无子", "有夫"}, {"偷妻", "三子", "夫兴"}, {"续妻", "少子", "再嫁"}, {"丧妻", "多子", "又丧夫"}, {"佳妻", "五子", "和夫"}, {"无妻", "无子", "无夫"}, {"续妻", "多子", "再嫁"}, {"强妻", "一子", "夫兴"}, {"有妻", "无子", "再嫁"}, {"克妻", "少子", "又丧夫"}, {"健妻", "四子", "佳夫"}},
	"未": {{"丧妻", "多子", "夫丧"}, {"有妻", "无子", "有夫"}, {"偷妻", "三子", "夫兴"}, {"续妻", "少子", "再嫁"}, {"丧妻", "多子", "又丧夫"}, {"佳妻", "二子", "和夫"}, {"无妻", "无子", "无夫"}, {"续妻", "多子", "再嫁"}, {"强妻", "一子", "偷夫"}, {"有妻", "无子", "再嫁"}, {"克妻", "少子", "又丧夫"}, {"偷妻", "四子", "佳夫"}, {"克妻", "少子", "克夫"}, {"有妻", "多子", "再嫁"}, {"和妻", "五子", "强夫"}},
	"申": {{"续妻", "少子", "再嫁"}, {"丧妻", "多子", "又丧夫"}, {"佳妻", "二子", "和夫"}, {"无妻", "无子", "无夫"}, {"续妻", "多女", "再嫁"}, {"强妻", "一子", "偷夫"}, {"有妾", "无子", "再嫁"}, {"克妻", "少子", "夫丧"}, {"偷妻", "四子", "佳夫"}, {"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"和妻", "五子", "夫强"}, {"丧妻", "多子", "克夫"}, {"有妻", "无子", "有夫"}, {"贤妻", "三子", "夫兴"}},
	"酉": {{"无妻", "无子", "无夫"}, {"丧妻", "多子", "又丧夫"}, {"佳妻", "一子", "偷夫"}, {"有妾", "无子", "再嫁"}, {"克妻", "少子", "又丧夫"}, {"偷妻", "四子", "佳夫"}, {"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"和妻", "五子", "强夫"}, {"偷妻", "三子", "夫兴"}, {"丧妻", "多子", "克夫"}, {"有妻", "无子", "有夫"}, {"续妻", "少子", "再嫁"}, {"佳妻", "二子", "和夫"}, {"续妻", "多女", "再嫁"}},
	"戌": {{"有妻", "无子", "再嫁"}, {"克妻", "少子", "又丧夫"}, {"偷妻", "四子", "佳夫"}, {"克妻", "少子", "克夫"}, {"有妾", "多子", "再嫁"}, {"和妻", "五子", "夫强"}, {"丧妻", "多子", "夫丧"}, {"有妻", "无子", "有夫"}, {"贤妻", "三子", "夫兴"}, {"续妻", "少子", "再嫁"}, {"丧妻", "多子", "又丧夫"}, {"佳妻", "二女", "和夫"}, {"无妻", "无子", "无夫"}, {"续妻", "多子", "再嫁"}, {"强妻", "一子", "夫兴"}},
	"亥": {{"有妾", "多子", "再嫁"}, {"强妻", "无子", "和妻"}, {"丧妻", "少子", "夫丧"}, {"有妻", "少子", "有夫"}, {"贤妻", "三子", "夫兴"}, {"丧妻", "多子", "夫丧"}, {"丧妻", "多子", "夫丧"}, {"有妻", "二子", "有夫"}, {"续妻", "少子", "夫兴"}, {"丧妻", "少子", "夫丧"}, {"强妻", "一子", "又丧夫"}, {"佳妻", "无子", "和夫"}, {"无妻", "多子", "无夫"}, {"偷妻", "四子", "再嫁"}, {"无妻", "无子", "无夫"}},
}

var MULT_8KE = []int{0, 2, 4, 6, 8, 10, 12, 14}

const SECRET_1327 = 1327

func NormN8Ke(v int) int {
	lo := 1001
	span := 12000
	return lo + ((v-lo)%span+span)%span
}

func JifenBase(year, month, day, hour string) int {
	yG, mG, dG, hG := "", "", "", ""
	if len([]rune(year)) >= 1 {
		yG = string([]rune(year)[0])
	}
	if len([]rune(month)) >= 1 {
		mG = string([]rune(month)[0])
	}
	if len([]rune(day)) >= 1 {
		dG = string([]rune(day)[0])
	}
	if len([]rune(hour)) >= 1 {
		hG = string([]rune(hour)[0])
	}
	return HeHuaMap[mG]*1000 + HeHuaMap[dG]*100 + HeHuaMap[hG]*10 + HeHuaMap[yG]
}

type KeArticle struct {
	Ke int `json:"ke"`
	N  int `json:"n"`
}

func BaKeArticles(base int) []KeArticle {
	res := make([]KeArticle, len(MULT_8KE))
	for i, m := range MULT_8KE {
		res[i] = KeArticle{
			Ke: i + 1,
			N:  NormN8Ke(base + SECRET_1327*m),
		}
	}
	return res
}

func Boolish(s string) *bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return nil
	}
	for _, v := range []string{"1", "true", "yes", "是", "有", "已丧", "丧", "故"} {
		if s == v {
			t := true
			return &t
		}
	}
	for _, v := range []string{"0", "false", "no", "否", "无", "健在", "寿"} {
		if s == v {
			f := false
			return &f
		}
	}
	return nil
}

func ParentsState(fu, mu *bool) string {
	if fu != nil && mu != nil {
		if *fu && *mu {
			return "父母丧"
		}
		if *fu && !*mu {
			return "父丧母寿"
		}
		if !*fu && *mu {
			return "母丧父寿"
		}
		if !*fu && !*mu {
			return "父母寿"
		}
	}
	if fu != nil && *fu {
		return "父丧"
	}
	if mu != nil && *mu {
		return "母丧"
	}
	return ""
}

func BrothersState(n *int) string {
	if n == nil {
		return ""
	}
	val := *n
	if val == 0 {
		return "无"
	}
	if val >= 1 && val <= 2 {
		return "少"
	}
	if val == 3 {
		return "二三"
	}
	if val == 4 || val == 5 {
		return "四五"
	}
	return "多"
}

type KeRowScore struct {
	Ke     int      `json:"ke"`
	Par    string   `json:"par"`
	Bro    string   `json:"bro"`
	Yao    string   `json:"yao"`
	Score  int      `json:"score"`
	Detail []string `json:"detail"`
	N      int      `json:"n"`
}

type FenRowScore struct {
	Fen    int      `json:"fen"`
	Qi     string   `json:"qi"`
	Zi     string   `json:"zi"`
	Fu     string   `json:"fu"`
	Score  int      `json:"score"`
	Detail []string `json:"detail"`
}

type QuestionItem struct {
	Dim     string   `json:"dim"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

type Kaoke8Result struct {
	System     string         `json:"system"`
	Note       string         `json:"note"`
	Ok         bool           `json:"ok"`
	Error      string         `json:"error,omitempty"`
	Base       int            `json:"base"`
	HourZhi    string         `json:"hour_zhi"`
	KeArticles []KeRowScore   `json:"ke_articles"`
	LockedKe   []KeRowScore   `json:"locked_ke"`
	KeTie      bool           `json:"ke_tie"`
	FenRows    []FenRowScore  `json:"fen_rows"`
	LockedFen  []FenRowScore  `json:"locked_fen"`
	FenTie     bool           `json:"fen_tie"`
	Questions  []QuestionItem `json:"questions"`
	Done       bool           `json:"done"`
	Summary    string         `json:"summary"`
}

func MatchKe(zhi string, fu, mu *bool, brothersN *int) []KeRowScore {
	rows := KE_TABLE[zhi]
	wantP := ParentsState(fu, mu)
	wantB := BrothersState(brothersN)
	var list []KeRowScore
	for i, row := range rows {
		par, bro, yao := row[0], row[1], row[2]
		score := 0
		var detail []string
		if wantP != "" {
			if par == wantP {
				score += 2
				detail = append(detail, fmt.Sprintf("父母态命中(%s)", par))
			} else if (par == "父母丧" && (wantP == "父丧" || wantP == "母丧")) || (wantP == "父丧" && par == "父丧母寿") {
				score += 1
				detail = append(detail, fmt.Sprintf("父母态部分(%s/%s)", par, wantP))
			}
		}
		if wantB != "" {
			if bro == wantB {
				score += 1
				detail = append(detail, fmt.Sprintf("手足命中(%s)", bro))
			}
		}
		list = append(list, KeRowScore{
			Ke:     i + 1,
			Par:    par,
			Bro:    bro,
			Yao:    yao,
			Score:  score,
			Detail: detail,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Score != list[j].Score {
			return list[i].Score > list[j].Score
		}
		return list[i].Ke < list[j].Ke
	})
	return list
}

func MatchFen(zhi string, wifeAlive *bool, sonsN, daughtersN *int, gender string) []FenRowScore {
	rows := FEN_TABLE[zhi]
	scored := gender != "女"
	var list []FenRowScore
	for i, row := range rows {
		qi, zi, fu := row[0], row[1], row[2]
		score := 0
		var detail []string
		if wifeAlive != nil && scored {
			if *wifeAlive {
				if strings.Contains("偷妻强妻贤妻佳妻和妻健妻有妻", qi) {
					score += 1
					detail = append(detail, fmt.Sprintf("妻健(%s)", qi))
				}
			} else if qi == "无妻" || qi == "丧妻" || qi == "丧妾" {
				score += 1
				detail = append(detail, fmt.Sprintf("无/丧偶(%s)", qi))
			}
		}
		if sonsN != nil || daughtersN != nil {
			sons := 0
			if sonsN != nil {
				sons = *sonsN
			}
			daughters := 0
			if daughtersN != nil {
				daughters = *daughtersN
			}
			cmap := map[int]string{1: "一子", 2: "二子", 3: "三子", 4: "四子", 5: "五子"}
			if sons > 0 {
				if zi == cmap[sons] || (sons >= 6 && zi == "多子") {
					score += 1
					detail = append(detail, fmt.Sprintf("子数命中(%s)", zi))
				}
			} else if daughters == 0 {
				if zi == "无子" {
					score += 1
					detail = append(detail, "无子女")
				}
			} else {
				if zi == "无子" {
					score += 1
					detail = append(detail, "有女无子")
				}
				if daughters == 2 && zi == "二女" {
					score += 1
					detail = append(detail, "女数命中")
				}
				if daughters >= 3 && zi == "多女" {
					score += 1
					detail = append(detail, "女数命中")
				}
			}
		}
		list = append(list, FenRowScore{
			Fen:    i + 1,
			Qi:     qi,
			Zi:     zi,
			Fu:     fu,
			Score:  score,
			Detail: detail,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Score != list[j].Score {
			return list[i].Score > list[j].Score
		}
		return list[i].Fen < list[j].Fen
	})
	return list
}

func ComputeKaoke8(sizhu SiZhu, gender string, facts KaokeFacts) Kaoke8Result {
	pillars := []string{
		sizhu.Nian.Gan + sizhu.Nian.Zhi,
		sizhu.Yue.Gan + sizhu.Yue.Zhi,
		sizhu.Ri.Gan + sizhu.Ri.Zhi,
		sizhu.Shi.Gan + sizhu.Shi.Zhi,
	}
	if len(pillars[0]) < 2 || len(pillars[3]) < 2 {
		return Kaoke8Result{Ok: false, Error: "四柱不全", System: "张椿来八刻考刻（独立·不改坤集）"}
	}
	base := JifenBase(pillars[0], pillars[1], pillars[2], pillars[3])
	hourZhi := string([]rune(pillars[3])[1])

	fu := Boolish(facts.FuSang)
	mu := Boolish(facts.MuSang)
	wife := Boolish(facts.WifeAlive)
	broN := SiblingCount(facts)
	sonsN := facts.SonsN
	daughtersN := facts.DaughtersN

	arts := BaKeArticles(base)
	matchedKe := MatchKe(hourZhi, fu, mu, broN)
	keRows := make([]KeRowScore, len(matchedKe))
	for i, c := range matchedKe {
		c.N = arts[c.Ke-1].N
		keRows[i] = c
	}

	top := 0
	if len(keRows) > 0 {
		top = keRows[0].Score
	}
	hasKeFact := fu != nil || mu != nil || broN != nil
	var lockedKe []KeRowScore
	if hasKeFact && top > 0 {
		for _, k := range keRows {
			if k.Score == top {
				lockedKe = append(lockedKe, k)
			}
		}
	}

	fenRows := MatchFen(hourZhi, wife, sonsN, daughtersN, gender)
	ftop := 0
	if len(fenRows) > 0 {
		ftop = fenRows[0].Score
	}
	hasFenFact := wife != nil || sonsN != nil || daughtersN != nil
	var lockedFen []FenRowScore
	if hasFenFact && ftop > 0 {
		for _, x := range fenRows {
			if x.Score == ftop {
				lockedFen = append(lockedFen, x)
			}
		}
	}

	keTie := len(lockedKe) > 1
	fenTie := len(lockedFen) > 1

	summary := "事实不足，未锁刻"
	if len(lockedKe) > 0 {
		prefix := "锁刻："
		if keTie {
			prefix = "多刻并列："
		}
		var parts []string
		for _, k := range lockedKe {
			parts = append(parts, fmt.Sprintf("%d刻(%s·手足%s·%d)", k.Ke, k.Par, k.Bro, k.N))
		}
		summary = prefix + strings.Join(parts, "、")
	}

	return Kaoke8Result{
		System:     "张椿来八刻/十五分考刻（独立·不改坤集12.3）",
		Note:       "有事实才锁刻。1327 供数仅对照，格局以八刻表为准。坤集考刻仍走 kunji-service。",
		Ok:         true,
		Base:       base,
		HourZhi:    hourZhi,
		KeArticles: keRows,
		LockedKe:   lockedKe,
		KeTie:      keTie,
		FenRows:    fenRows,
		LockedFen:  lockedFen,
		FenTie:     fenTie,
		Done:       !keTie && !fenTie && len(lockedKe) == 1,
		Summary:    summary,
	}
}

// ----------------- 张椿来演算法式起数 (太玄/河洛/日柱) -----------------

var XIAN_NUM = map[string]int{"乾": 1, "兑": 2, "离": 3, "震": 4, "巽": 5, "坎": 6, "艮": 7, "坤": 8}
var XIAN_GUA = map[int]string{1: "乾", 2: "兑", 3: "离", 4: "震", 5: "巽", 6: "坎", 7: "艮", 8: "坤"}
var HOU_NUM = map[string]int{"坎": 1, "坤": 2, "震": 3, "巽": 4, "乾": 6, "兑": 7, "艮": 8, "离": 9}
var HOU_GUA = map[int]string{1: "坎", 2: "坤", 3: "震", 4: "巽", 6: "乾", 7: "兑", 8: "艮", 9: "离"}

var GAN_HELUO = map[string]int{"甲": 6, "壬": 6, "乙": 2, "癸": 2, "丙": 8, "丁": 7, "戊": 1, "己": 9, "庚": 3, "辛": 4}
var ZHI_HELUO = map[string][]int{
	"亥": {1, 6}, "子": {1, 6}, "寅": {3, 8}, "卯": {3, 8}, "巳": {2, 7}, "午": {2, 7},
	"申": {4, 9}, "酉": {4, 9}, "辰": {5, 10}, "戌": {5, 10}, "丑": {5, 10}, "未": {5, 10},
}
var DIZHI_PEIGUA = map[string]string{"子": "坎", "亥": "坎", "丑": "坤", "寅": "震", "卯": "乾", "酉": "乾", "辰": "兑", "巳": "离", "午": "离", "未": "艮", "申": "艮", "戌": "巽"}
var GAN_PEIGUA = map[string]string{"甲": "乾", "壬": "乾", "乙": "坤", "癸": "坤", "丙": "艮", "丁": "兑", "戊": "坎", "己": "离", "庚": "震", "辛": "巽"}

func DropTenPlus6(a int) int {
	r := (a + 6) % 10
	if r == 0 {
		return 1
	}
	return r
}

type JiazeZCL struct {
	No   int    `json:"no"`
	Hu   string `json:"hu"`
	Up   string `json:"up"`
	Low  string `json:"low"`
	Name string `json:"name"`
}

func JiazeZCLCalc(up, low string, numMap map[string]int) JiazeZCL {
	huShang, huXia := HuGua(up, low)
	qian := DropTenPlus6(numMap[up])
	bai := numMap[up]
	shi := numMap[huShang]
	ge := numMap[huXia]
	name := Get64GuaName(up, low)
	huName := Get64GuaName(huShang, huXia)
	return JiazeZCL{
		No:   qian*1000 + bai*100 + shi*10 + ge,
		Hu:   huName,
		Up:   up,
		Low:  low,
		Name: name,
	}
}

type TaixuanZCLResult struct {
	Sums    []int  `json:"sums"`
	XianGua string `json:"xian_gua"`
	HouGua  string `json:"hou_gua"`
	XianNo  int    `json:"xian_no"`
	HouNo   int    `json:"hou_no"`
	XianHu  string `json:"xian_hu"`
	HouHu   string `json:"hou_hu"`
}

func TaixuanZCL(pillars []string, gender string) TaixuanZCLResult {
	sums := make([]int, len(pillars))
	for i, p := range pillars {
		g, z := SplitGz(p)
		sums[i] = TaiXuan(g) + TaiXuan(z)
	}
	xianUpRem := sums[0] % 8
	if xianUpRem == 0 {
		xianUpRem = 8
	}
	xianLowRem := sums[1] % 8
	if xianLowRem == 0 {
		xianLowRem = 8
	}
	xianUp := XIAN_GUA[xianUpRem]
	xianLow := XIAN_GUA[xianLowRem]

	houUpRem := sums[2] % 10
	if houUpRem == 0 || houUpRem == 5 {
		if gender == "女" {
			houUpRem = 2
		} else {
			houUpRem = 8
		}
	}
	houLowRem := sums[3] % 10
	if houLowRem == 0 || houLowRem == 5 {
		if gender == "女" {
			houLowRem = 2
		} else {
			houLowRem = 8
		}
	}
	houUp := HOU_GUA[houUpRem]
	houLow := HOU_GUA[houLowRem]

	xian := JiazeZCLCalc(xianUp, xianLow, XIAN_NUM)
	hou := JiazeZCLCalc(houUp, houLow, HOU_NUM)

	return TaixuanZCLResult{
		Sums:    sums,
		XianGua: xian.Name,
		HouGua:  hou.Name,
		XianNo:  xian.No,
		HouNo:   hou.No,
		XianHu:  xian.Hu,
		HouHu:   hou.Hu,
	}
}

type HeluoZCLResult struct {
	Tian      int    `json:"tian"`
	Di        int    `json:"di"`
	TianYu    int    `json:"tianYu"`
	DiYu      int    `json:"diYu"`
	TianGua   string `json:"tianGua"`
	DiGua     string `json:"diGua"`
	TianAbove bool   `json:"tianAbove"`
	XianGua   string `json:"xian_gua"`
	HouGua    string `json:"hou_gua"`
	XianNo    int    `json:"xian_no"`
	HouNo     int    `json:"hou_no"`
}

func HeQuYu(n, base int) int {
	x := n
	if x > base {
		x -= base
	}
	r := x % 10
	if r == 0 {
		r = x / 10
	}
	return r
}

func HeluoZCL(pillars []string, gender string) HeluoZCLResult {
	var all []int
	for _, p := range pillars {
		g, z := SplitGz(p)
		all = append(all, GAN_HELUO[g])
		all = append(all, ZHI_HELUO[z]...)
	}
	tian, di := 0, 0
	for _, n := range all {
		if n%2 != 0 {
			tian += n
		} else {
			di += n
		}
	}
	tianYu := HeQuYu(tian, 25)
	diYu := HeQuYu(di, 30)
	tianGua := HOU_GUA[tianYu]
	diGua := HOU_GUA[diYu]

	yGan, _ := SplitGz(pillars[0])
	isYang := strings.Contains("甲丙戊庚壬", yGan)
	isMale := gender != "女"
	tianAbove := (isYang && isMale) || (!isYang && !isMale)

	var xianName, houName string
	var xianNo, houNo int
	if tianGua != "" && diGua != "" {
		up, low := tianGua, diGua
		if !tianAbove {
			up, low = diGua, tianGua
		}
		xian := JiazeZCLCalc(up, low, HOU_NUM)
		hou := JiazeZCLCalc(low, up, HOU_NUM)
		xianName = xian.Name
		houName = hou.Name
		xianNo = xian.No
		houNo = hou.No
	}

	return HeluoZCLResult{
		Tian:      tian,
		Di:        di,
		TianYu:    tianYu,
		DiYu:      diYu,
		TianGua:   tianGua,
		DiGua:     diGua,
		TianAbove: tianAbove,
		XianGua:   xianName,
		HouGua:    houName,
		XianNo:    xianNo,
		HouNo:     houNo,
	}
}

var NAJIA_MAP = map[string]map[string][]string{
	"乾": {"内": {"甲子", "甲寅", "甲辰"}, "外": {"壬午", "壬申", "壬戌"}},
	"坤": {"内": {"乙未", "乙巳", "乙卯"}, "外": {"癸丑", "癸亥", "癸酉"}},
	"震": {"内": {"庚子", "庚寅", "庚辰"}, "外": {"庚午", "庚申", "庚戌"}},
	"巽": {"内": {"辛丑", "辛亥", "辛酉"}, "外": {"辛未", "辛巳", "辛卯"}},
	"坎": {"内": {"戊寅", "戊辰", "戊午"}, "外": {"戊申", "戊戌", "戊子"}},
	"离": {"内": {"己卯", "己丑", "己亥"}, "外": {"己酉", "己未", "己巳"}},
	"艮": {"内": {"丙辰", "丙午", "丙申"}, "外": {"丙戌", "丙子", "丙寅"}},
	"兑": {"内": {"丁巳", "丁卯", "丁丑"}, "外": {"丁亥", "丁酉", "丁未"}},
}

func NajiaSum(gua string, inner bool) int {
	dir := "外"
	if inner {
		dir = "内"
	}
	list := NAJIA_MAP[gua][dir]
	s := 0
	for _, gz := range list {
		g, z := SplitGz(gz)
		v := TaiXuan(g) + TaiXuan(z)
		if v%10 == 0 {
			continue
		}
		s += v
	}
	return s
}

type RizhuZCLResult struct {
	Gua    string `json:"gua"`
	Up     string `json:"up"`
	Low    string `json:"low"`
	UpSum  int    `json:"upSum"`
	LowSum int    `json:"lowSum"`
	No     int    `json:"no"`
}

func RizhuZCL(pillars []string) RizhuZCLResult {
	rG, rZ := SplitGz(pillars[2])
	up := DIZHI_PEIGUA[rZ]
	low := GAN_PEIGUA[rG]
	upSum := NajiaSum(up, false)
	lowSum := NajiaSum(low, true)
	no := upSum*100 + lowSum
	return RizhuZCLResult{
		Gua:    Get64GuaName(up, low),
		Up:     up,
		Low:    low,
		UpSum:  upSum,
		LowSum: lowSum,
		No:     no,
	}
}

type ZhangChunlaiResult struct {
	System      string           `json:"system"`
	Note        string           `json:"note"`
	Pillars     []string         `json:"pillars"`
	Taixuan     TaixuanZCLResult `json:"taixuan"`
	Heluo       HeluoZCLResult   `json:"heluo"`
	Rizhu       RizhuZCLResult   `json:"rizhu"`
	HuangjiBook map[string]any   `json:"huangji_book"`
	Dayun       []map[string]any `json:"dayun"`
	TiaowenNos  []int            `json:"tiaowen_nos"`
	TiaowenList []map[string]any `json:"tiaowen_list,omitempty"`
}

func ComputeZhangQishu(sizhu SiZhu, gender string, year, month, day, hour, minute int) ZhangChunlaiResult {
	return ComputeZhangQishuAt(sizhu, gender, mustChartAt(MomentFromClock(year, month, day, hour, minute)))
}

// ComputeZhangQishuAt 同 ComputeZhangQishu，但大运按出生的绝对时刻推排，岁数按虚岁（见 pillars.Chart.DaYun）。
func ComputeZhangQishuAt(sizhu SiZhu, gender string, ch *pillars.Chart) ZhangChunlaiResult {
	year := ch.Moment.Year
	gzList := []string{
		sizhu.Nian.Gan + sizhu.Nian.Zhi,
		sizhu.Yue.Gan + sizhu.Yue.Zhi,
		sizhu.Ri.Gan + sizhu.Ri.Zhi,
		sizhu.Shi.Gan + sizhu.Shi.Zhi,
	}
	tx := TaixuanZCL(gzList, gender)
	hl := HeluoZCL(gzList, gender)
	rz := RizhuZCL(gzList)

	nG, nZ := SplitGz(gzList[0])
	yG, yZ := SplitGz(gzList[1])
	yuan := TaiXuan(nG) + TaiXuan(nZ)
	hui := TaiXuan(yG) + TaiXuan(yZ)
	yuanHui := yuan*100 + hui
	parent0 := yuanHui + TaiXuan(nG)*1000

	var dyList []map[string]any
	if year > 0 {
		dyRows := ch.DaYun(gender)
		for _, dy := range dyRows {
			g, z := SplitGz(dy.GanZhi)
			no := ComposeNo(sizhu.Yue.Gan, sizhu.Ri.Gan, sizhu.Shi.Gan, sizhu.Nian.Gan, g, z)
			dyList = append(dyList, map[string]any{
				"ganZhi":     dy.GanZhi,
				"startAge":   dy.StartAge,
				"endAge":     dy.EndAge,
				"tiaowen_no": no,
			})
		}
	}

	var nos []int
	for _, n := range []int{tx.XianNo, tx.HouNo, hl.XianNo, rz.No} {
		if n > 0 {
			nos = append(nos, n)
		}
	}

	var twList []map[string]any
	for _, n := range nos {
		art, _ := storage.GetArticleFromCache(n)
		item := map[string]any{
			"tiaowen_no": n,
			"hj_role":    "张椿来起数",
		}
		if art != nil {
			item["original_text"] = art.OriginalText
			item["category"] = art.Category
		}
		twList = append(twList, item)
	}

	return ZhangChunlaiResult{
		System:  "张椿来演算法式（独立·太玄/河洛/日柱/大运）",
		Note:    "与大公开洛书起卦、坤集、十四表分栏。书例：太玄3788、河洛1497前缀、日柱3926、大运8648。",
		Pillars: gzList,
		Taixuan: tx,
		Heluo:   hl,
		Rizhu:   rz,
		HuangjiBook: map[string]any{
			"yuanHui": yuanHui,
			"parent0": parent0,
			"note":    "此处仅张椿来书口径展示；系统皇极栏仍走 huangji-engine",
		},
		Dayun:       dyList,
		TiaowenNos:  nos,
		TiaowenList: twList,
	}
}

// ----------------- 派系与历法标注 -----------------

type SchoolFlagItem struct {
	Kind            string `json:"kind"`
	Case            string `json:"case"`
	ExpectSchool    string `json:"expect_school,omitempty"`
	ActualDagongkai string `json:"actual_dagongkai,omitempty"`
	SourceWant      string `json:"source_want,omitempty"`
	Actual          string `json:"actual,omitempty"`
	Note            string `json:"note"`
}

type SchoolFlagResult struct {
	System string           `json:"system"`
	Flags  []SchoolFlagItem `json:"flags"`
	Note   string           `json:"note"`
}

func SchoolFlag(sizhu SiZhu, guaName string, year, month, day int) SchoolFlagResult {
	var flags []SchoolFlagItem
	nian := sizhu.Nian.Gan + sizhu.Nian.Zhi

	if nian == "丁巳" && sizhu.Yue.Gan+sizhu.Yue.Zhi == "丙午" && sizhu.Ri.Gan+sizhu.Ri.Zhi == "壬寅" && sizhu.Shi.Gan+sizhu.Shi.Zhi == "辛丑" {
		flags = append(flags, SchoolFlagItem{
			Kind:            "派系",
			Case:            "曹展硕丁巳丙午壬寅辛丑",
			ExpectSchool:    "天山遁",
			ActualDagongkai: guaName,
			Note:            "曹遁用太玄化卦；本系统主路径锁大公开洛书去十。不对主路径改公式。",
		})
	}
	if year == 1968 && month == 12 && day == 30 {
		flags = append(flags, SchoolFlagItem{
			Kind:       "历法",
			Case:       "1968-12-30卯",
			SourceWant: "己酉年（部分来源未过立春切年）",
			Actual:     nian,
			Note:       "立春后为己酉/戊申以节气为准。来源写己酉而节气引擎不同则标历法，不改洛书。",
		})
	}
	if nian == "己酉" && year == 1968 {
		flags = append(flags, SchoolFlagItem{
			Kind: "历法",
			Case: "1968己酉来源盘",
			Note: "与节气年柱可能不一致，回测记历法不是公式错。",
		})
	}
	note := "本盘无已知派系/历法冲突标注"
	if len(flags) > 0 {
		var parts []string
		for _, f := range flags {
			parts = append(parts, fmt.Sprintf("%s·%s", f.Kind, f.Case))
		}
		note = strings.Join(parts, "；")
	}
	return SchoolFlagResult{
		System: "派系/历法标注（独立）",
		Flags:  flags,
		Note:   note,
	}
}
