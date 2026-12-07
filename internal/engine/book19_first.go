package engine

// 十九法秘解（陈鼎龙）第一、二法：由先天卦、后天卦直接得到的“号头”。
//
// 书例（阳男 戊申 甲寅 壬申 庚子，1968-03-03 00:30，书页 3–6）：
//   - 号头：奇数和 26、偶数和 34 → 2634；
//   - 先天卦水风井：八卦加则 1356，阳男“先天卦所得数加 96”→ 1452；纳甲干支数 26/39 → 2639；
//   - 后天卦山水蒙：八卦加则 8389，“后天卦所得数减 96”→ 8293；纳甲干支数 42/26 → 4226。
// 加减 96 的规则（补充页，书页 28）：阳男阴女先天卦加 96、后天卦减 96；阴男阳女相反。
//
// 验证状态（如实）：七个号对书例逐项一致（见 cmd/server/book19_test.go）；
// 阴男阳女的反向规则只来自书页文字，书里没有阴男例可对拍；
// 这些号对应的命运没有可独立核对的事实，一律“未验证”。纳甲数的 ±96 书里写作两个方向且数字有印刷疑点，不输出。

// Book19Number 一个号头。
type Book19Number struct {
	Label   string           `json:"label"`
	No      int              `json:"no"`
	Article *ArticleLiteView `json:"article,omitempty"`
}

// Book19FirstResult 第一、二法结果。
type Book19FirstResult struct {
	System  string         `json:"system"`
	Verdict string         `json:"verdict"`
	Numbers []Book19Number `json:"numbers"`
}

// houTianTrigrams 由后天卦六爻（自上而下，1 为阳，与 HouTianLines 同序）拆出上、下卦名。
func houTianTrigrams(linesTopDown []int) (upper, lower string, ok bool) {
	if len(linesTopDown) != 6 {
		return "", "", false
	}
	tri := func(a, b, c int) string { // 入参自上而下 → videoLines 自下而上
		return secret18GuaByLines([3]int{c, b, a})
	}
	upper = tri(linesTopDown[0], linesTopDown[1], linesTopDown[2])
	lower = tri(linesTopDown[3], linesTopDown[4], linesTopDown[5])
	return upper, lower, upper != "" && lower != ""
}

// Book19FirstNumbers 计算第一、二法的号。nianYang 为年干阳，male 为男命。
// 任何一步取不到（卦名不在表内、号超出 1001–13000）就整体返回 nil，不给残缺的号。
func Book19FirstNumbers(gua GuaInfo, houTianLines []int, nianYang, male bool) *Book19FirstResult {
	hu, hl, ok := houTianTrigrams(houTianLines)
	if !ok {
		return nil
	}
	xj, ok1 := VideoJiaze(gua.Shang, gua.Xia)
	hj, ok2 := VideoJiaze(hu, hl)
	if !ok1 || !ok2 {
		return nil
	}
	xs, ok3 := videoTrigramSum[gua.Shang]
	xx, ok4 := videoTrigramSum[gua.Xia]
	hs, ok5 := videoTrigramSum[hu]
	hx, ok6 := videoTrigramSum[hl]
	if !ok3 || !ok4 || !ok5 || !ok6 {
		return nil
	}
	// 阳男、阴女：先天 +96、后天 −96；阴男、阳女相反。
	delta := 96
	if nianYang != male {
		delta = -96
	}
	items := []Book19Number{}
	add := func(label string, no int) bool {
		if no < 1001 || no > 13000 {
			return false
		}
		items = append(items, Book19Number{Label: label, No: no, Article: ArticleLite(no)})
		return true
	}
	if gua.DanSum >= 10 && gua.DanSum <= 99 && gua.ShuangSum >= 10 && gua.ShuangSum <= 99 {
		if !add("号头（天数和、地数和）", gua.DanSum*100+gua.ShuangSum) {
			return nil
		}
	}
	signLabel := func(d int) string {
		if d > 0 {
			return "加96"
		}
		return "减96"
	}
	steps := []struct {
		label string
		no    int
	}{
		{"先天卦 " + gua.FullName + " 八卦加则", xj},
		{"先天卦加则 " + signLabel(delta), xj + delta},
		{"先天卦纳甲干支数", xs[0]*100 + xx[1]},
		{"后天卦 " + hu + hl + " 八卦加则", hj},
		{"后天卦加则 " + signLabel(-delta), hj - delta},
		{"后天卦纳甲干支数", hs[0]*100 + hx[1]},
	}
	for _, st := range steps {
		if !add(st.label, st.no) {
			return nil
		}
	}
	return &Book19FirstResult{
		System:  "十九法秘解·第一、二法（独立流派）",
		Verdict: "未验证：书例七个号逐项一致，但没有可独立核对的命运事实；阴男阳女的反向加减96只来自书页文字",
		Numbers: items,
	}
}
