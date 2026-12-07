package main

import (
	"testing"

	"tbgo/internal/engine"
)

// 《铁版神数十九法秘解》第一法书例（书页 2–3）：阳男 戊申 甲寅 壬申 庚子。
//
//	奇数和 26−25=1 坎、偶数和 34−30=4 巽 → 先天卦水风井；后天卦山水蒙；
//	“爻从三十起”：先天 1×1000+360−4=1356（±96 → 1452），后天 8×1000+390−1=8389（±96 → 8293）。
//
// 1968-03-03 00:30（甲寅月，壬申日，早子时庚子）即该四柱。
// 这同时核对了应用的核心起卦（单双余数、五寄宫）、变卦天旋地转与视频法加则公式，三者都与书例一致。
func TestBook19FirstLawExample(t *testing.T) {
	initTestEnv(t)
	c := engine.CalculateFull(1968, 3, 3, 0, 30, "男")
	s := c.Sizhu
	if got := s.Nian.Gan + s.Nian.Zhi + s.Yue.Gan + s.Yue.Zhi + s.Ri.Gan + s.Ri.Zhi + s.Shi.Gan + s.Shi.Zhi; got != "戊申甲寅壬申庚子" {
		t.Fatalf("四柱 = %s，应为 戊申甲寅壬申庚子", got)
	}
	g := c.GuaInfo
	if g.Shang != "坎" || g.Xia != "巽" || g.Name != "井" {
		t.Errorf("先天卦 = %s上%s下(%s)，书例为水风井", g.Shang, g.Xia, g.Name)
	}
	_, hou := engine.ChartBianShu(&g, 0, 3, "男")
	if hou.Shang != "艮" || hou.Xia != "坎" {
		t.Errorf("后天卦 = %s上%s下，书例为山水蒙（艮上坎下）", hou.Shang, hou.Xia)
	}
	if n, _ := engine.VideoJiaze("坎", "巽"); n != 1356 {
		t.Errorf("先天加则 = %d，书例为 1356", n)
	}
	if n, _ := engine.VideoJiaze("艮", "坎"); n != 8389 {
		t.Errorf("后天加则 = %d，书例为 8389", n)
	}
}

// 十九法秘解 p015–p017（第六至九法）的八卦加则书例：号 = 上卦后天数×1000 + 六爻配数和 − 下卦后天数。
func TestBook19JiazeExamples(t *testing.T) {
	cases := []struct {
		name         string
		upper, lower string
		want         int
	}{
		{"年卦 兑上乾下 7480-6", "兑", "乾", 7474},
		{"月卦 乾上兑下 6480-7", "乾", "兑", 6473},
		{"日卦 震上巽下 3360-4", "震", "巽", 3356},
		{"时卦 兑上坤下 7390-2", "兑", "坤", 7388},
		{"第九法 天雷无妄 6390-3", "乾", "震", 6387},
	}
	for _, c := range cases {
		got, ok := engine.VideoJiaze(c.upper, c.lower)
		if !ok || got != c.want {
			t.Errorf("%s：得 %d(%v)，书为 %d", c.name, got, ok, c.want)
		}
	}
}

// 第十法例（年丁酉 月甲辰 日庚戌 时丁丑）与第十一法例（日主己酉）的纳甲干支化数号：
// 上卦干支数和×100 + 下卦干支数和（10 不用），即 VideoPillarRows 的 SumNo。书页 17–19。
func TestBook19NajiaSumExamples(t *testing.T) {
	p := func(g, z string) engine.Pillar { return engine.Pillar{Gan: g, Zhi: z} }
	rows := engine.VideoPillarRows(engine.SiZhu{Nian: p("丁", "酉"), Yue: p("甲", "辰"), Ri: p("庚", "戌"), Shi: p("丁", "丑")})
	want := []int{2648, 3926, 4539, 2642}
	if len(rows) != 4 {
		t.Fatalf("应得 4 柱，实际 %d", len(rows))
	}
	for i, w := range want {
		if rows[i].SumNo != w {
			t.Errorf("%s柱 %s：干支化数号 %d，书为 %d", rows[i].Position, rows[i].Pillar, rows[i].SumNo, w)
		}
	}
	r11 := engine.VideoPillarRows(engine.SiZhu{Nian: p("己", "酉"), Yue: p("己", "酉"), Ri: p("己", "酉"), Shi: p("己", "酉")})
	if len(r11) != 4 || r11[2].SumNo != 4548 {
		t.Errorf("第十一法 己酉 应为 4548，实际 %+v", r11)
	}
}

// 第一、二法书例（阳男 1968-03-03 00:30）七个号：2634、1356、1452、2639、8389、8293、4226。
func TestBook19FirstNumbersExample(t *testing.T) {
	initTestEnv(t)
	r := engine.CalculateFull(1968, 3, 3, 0, 30, "男")
	res := engine.Book19FirstNumbers(r.GuaInfo, r.HouTianLines, r.NianYang, true)
	if res == nil {
		t.Fatal("书例应得结果")
	}
	want := []int{2634, 1356, 1452, 2639, 8389, 8293, 4226}
	if len(res.Numbers) != len(want) {
		t.Fatalf("应得 %d 个号，实际 %d：%+v", len(want), len(res.Numbers), res.Numbers)
	}
	for i, w := range want {
		if res.Numbers[i].No != w {
			t.Errorf("第 %d 项 %s：得 %d，书为 %d", i+1, res.Numbers[i].Label, res.Numbers[i].No, w)
		}
		if res.Numbers[i].Article == nil {
			t.Errorf("%d 库里没有条文", res.Numbers[i].No)
		}
	}
	// 反向规则（阴男阳女）：加减号对调，其余不变。书里无此例，只验证对称。
	rev := engine.Book19FirstNumbers(r.GuaInfo, r.HouTianLines, r.NianYang, false)
	if rev == nil || rev.Numbers[2].No != 1356-96 || rev.Numbers[5].No != 8389+96 || rev.Numbers[1].No != 1356 {
		t.Errorf("反向规则应为 1260/8485，实际 %+v", rev)
	}
	if engine.Book19FirstNumbers(r.GuaInfo, []int{1, 0}, r.NianYang, true) != nil {
		t.Error("后天卦六爻缺失时应返回 nil（§11.6）")
	}
}
