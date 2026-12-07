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
