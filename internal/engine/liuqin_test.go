package engine

import "testing"

// 八宫分组必须覆盖全部 64 卦（与 Gua64 的卦名一致），每宫 8 卦，且世爻位置与 ShiYingMap 吻合。
func TestPalaceGroupsCoverAll64AndMatchShiYing(t *testing.T) {
	all := map[string]bool{}
	for _, v := range Gua64 {
		all[v] = true
	}
	if len(all) != 64 {
		t.Fatalf("Gua64 卦名数=%d", len(all))
	}
	count := map[string]int{}
	for name := range all {
		p, ok := guaPalace[name]
		if !ok {
			t.Errorf("卦 %s 未归入八宫", name)
			continue
		}
		count[p]++
	}
	for _, p := range palaceOrder {
		if count[p] != 8 {
			t.Errorf("%s宫有 %d 卦，应为 8", p, count[p])
		}
	}
	shiByGroup := []int{6, 1, 2, 3, 4, 5, 4, 3} // 八纯、一世…五世、游魂、归魂
	for gi, g := range palaceGroups {
		for _, name := range g {
			if ShiYingMap[name][0] != shiByGroup[gi] {
				t.Errorf("卦 %s 世爻=%d，按八宫分组应为 %d", name, ShiYingMap[name][0], shiByGroup[gi])
			}
		}
	}
	// 八纯卦上下卦必为本宫。
	for i, name := range palaceGroups[0] {
		if Gua64[name+name] != name && GetGuaName(name, name) != name {
			t.Errorf("八纯卦 %s 未对应 %s%s", name, name, name)
		}
		if guaPalace[name] != palaceOrder[i] {
			t.Errorf("八纯卦 %s 宫=%s", name, guaPalace[name])
		}
	}
}

// docx §十二 书例：甲子 → 水地比，坤宫（土）。
// 初乙未兄弟、二乙巳父母、三乙卯官鬼（世）、四戊申子孙、五戊戌兄弟、上戊子妻财（应）。
func TestBuildLiuqinGuaBookExampleBi(t *testing.T) {
	g, ok := BuildLiuqinGua("坎", "坤")
	if !ok || g.Name != "比" || g.Palace != "坤" {
		t.Fatalf("比卦排盘失败: %+v ok=%v", g, ok)
	}
	want := [6]struct {
		zhi, qin  string
		shi, ying bool
	}{
		{"未", "兄弟", false, false}, {"巳", "父母", false, false}, {"卯", "官鬼", true, false},
		{"申", "子孙", false, false}, {"戌", "兄弟", false, false}, {"子", "妻财", false, true},
	}
	for i, w := range want {
		y := g.Yaos[i]
		if y.Zhi != w.zhi || y.Qin != w.qin || y.IsShi != w.shi || y.IsYing != w.ying {
			t.Errorf("比卦第%d爻 = %+v，书例应为 %+v", i+1, y, w)
		}
	}
	if c := g.NearestQinYao("父母", true); len(c) != 1 || c[0].Zhi != "巳" {
		t.Errorf("最近世的父母爻 = %+v，书例为乙巳", c)
	}
	if c := g.NearestQinYao("妻财", false); len(c) != 1 || c[0].Zhi != "子" {
		t.Errorf("最近应的妻财爻 = %+v", c)
	}
}

// 并列最近 / 没有该六亲 时必须如实返回，不替调用方挑选。
func TestNearestQinYaoTieAndMissing(t *testing.T) {
	g, _ := BuildLiuqinGua("坎", "坤") // 比：世=3，兄弟在 1 与 5
	c := g.NearestQinYao("兄弟", true)
	// 世=3：初爻距 2，五爻距 2，并列。
	if len(c) != 2 || c[0].Pos != 1 || c[1].Pos != 5 {
		t.Errorf("比卦兄弟最近世应并列初爻与五爻，实际 %+v", c)
	}
	if c := g.NearestQinYao("不存在", true); len(c) != 0 {
		t.Errorf("不存在的六亲应返回空，实际 %+v", c)
	}
}

// AttachFacts：Steps 是从初刻顺推到所填生肖的格数（每格 50，十二格一周）。
func TestAttachFactsSteps(t *testing.T) {
	items := []LiuqinChuKeItem{
		{Item: "父", Table: "乾宫甲流度", Chosen: &LiuqinYao{Zhi: "巳"}},
		{Item: "母", Table: "坤宫甲流度", Chosen: &LiuqinYao{Zhi: "巳"}},
		{Item: "妻", Table: "木宫甲流度", Chosen: &LiuqinYao{Zhi: "子"}},
		{Item: "夫"}, // 未选出爻：只记录事实（同用 SpouseZodiac），不算格数
	}
	AttachFacts(items, KaokeFacts{FatherZodiac: "蛇", MotherZodiac: "虎", SpouseZodiac: "猪"})
	want := []struct {
		fact  string
		steps int // -1 表示应为 nil
	}{{"巳", 0}, {"寅", 9}, {"亥", -1}, {"亥", -1}} // 妻用木宫表：只记事实，不计格数
	for i, w := range want {
		it := items[i]
		if it.Fact != w.fact {
			t.Errorf("%s Fact=%q，应为 %q", it.Item, it.Fact, w.fact)
		}
		if w.steps < 0 {
			if it.Steps != nil {
				t.Errorf("%s Steps 应为 nil", it.Item)
			}
			continue
		}
		if it.Steps == nil || *it.Steps != w.steps {
			t.Errorf("%s Steps=%v，应为 %d", it.Item, it.Steps, w.steps)
		}
	}
}

// 无法识别的生肖不回显、不计算格数，只在 Note 提示。
func TestAttachFactsIgnoresUnknownZodiac(t *testing.T) {
	items := []LiuqinChuKeItem{{Item: "父", Table: "乾宫甲流度", Chosen: &LiuqinYao{Zhi: "巳"}}}
	AttachFacts(items, KaokeFacts{FatherZodiac: "<script>alert(1)</script>"})
	if items[0].Fact != "" || items[0].Steps != nil || items[0].Note == "" {
		t.Errorf("未识别生肖应被忽略并提示: %+v", items[0])
	}
}

// 年柱或日柱缺失时拒绝起卦，不静默起出默认卦（§11.6）。
func TestLiuqinChuKeRejectsEmptyPillars(t *testing.T) {
	if got := LiuqinChuKe(SiZhu{}, 1988, "男"); got != nil {
		t.Errorf("空四柱应返回 nil，实际 %+v", got)
	}
	sz := SiZhu{Nian: Pillar{Gan: "甲", Zhi: "子"}}
	if got := LiuqinChuKe(sz, 1984, "男"); got != nil {
		t.Errorf("日柱缺失应返回 nil，实际 %+v", got)
	}
}

// 网络示例（百禧婚姻网“铁板神数的计算公式”，女命 戊申 甲寅 壬申 庚子）：
// 年柱起得水风井，父母爻有上六戊子与六二辛亥，取最近世（五爻）的上六戊子，查乾宫甲流度“子”得 9003；
// 该文章母亲另取六二辛亥(10155)，与 docx“父母均取最近世的父母爻”不同，
// 此处只核对两者共同认可的部分，母亲的取法不作断言。来源可靠性有限，仅作交叉验证。
func TestLiuqinWebExampleFemale1968(t *testing.T) {
	pg := PillarQiGua("戊", "申", "戊", 1968, "女")
	if pg.FullName != "水风井" {
		t.Fatalf("年柱戊申应起水风井，实际 %s", pg.FullName)
	}
	g, _ := BuildLiuqinGua(pg.Shang, pg.Xia)
	near := g.NearestQinYao("父母", true)
	if len(near) != 1 || near[0].Pos != 6 || near[0].Zhi != "子" {
		t.Errorf("井卦最近世的父母爻应为上六子，实际 %+v", near)
	}
	// 日柱壬申，以 docx 为准：§十二“此起卦是不分男女，均以阳（单数）为上卦、阴数（双数）为下卦”；
	// §三“和刚好是 10 的整数，直接把 0 去掉，以十位数当个位数起卦”。
	// 壬6 申4、9：单数 9 →离在上；双数 6+4=10 →去零得 1 →坎在下，合火水未济。
	// 该网络文章写水火既济，与书不符，按书为准（文章有误或属他派），不是待裁决项。
	rg := PillarQiGua("壬", "申", "戊", 1968, "女")
	if rg.FullName != "火水未济" {
		t.Errorf("日柱壬申按 docx 应得火水未济，实际 %s", rg.FullName)
	}

}
