package engine

import (
	"tbgo/internal/pillars"
	"testing"
)

var shichenOrder = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}

func hourOf(i int) int { return i * 2 } // 0→子 … 22→亥

// yaoIsYang 返回第 yao 爻（1=初）是否为阳；lines 为 GuaInfo.Lines（上→初）。
func yaoIsYang(lines []int, yao int) bool { return lines[6-yao] == 1 }

// docx §四(1)：一阳爻之卦，子丑取阳爻，寅卯辰巳取阴爻，由下往上顺序。复（上坤下震）仅初爻为阳。
func TestYuanTangOneYangGua(t *testing.T) {
	gi := GuaInfo{Lines: sixLines("坤", "震")}
	want := []int{1, 1, 2, 3, 4, 5} // 子丑→初爻阳；寅卯辰巳→由下往上第1..4个阴爻=二三四五爻
	for i := 0; i < 6; i++ {
		got := GetYuanTang(gi, hourOf(i), "男", 6).Yao
		if got != want[i] {
			t.Errorf("复卦 %s时 元堂=%d爻，书例规则应为 %d爻", shichenOrder[i], got, want[i])
		}
	}
}

// docx §四(3)：二阳爻之卦，子丑寅卯同取阳爻，辰时起取阴爻。临（上坤下兑）仅初、二爻为阳。
func TestYuanTangTwoYangGuaTypeByHour(t *testing.T) {
	gi := GuaInfo{Lines: sixLines("坤", "兑")}
	for i := 0; i < 6; i++ {
		yao := GetYuanTang(gi, hourOf(i), "男", 6).Yao
		wantYang := i <= 3
		if yaoIsYang(gi.Lines, yao) != wantYang {
			t.Errorf("临卦 %s时 元堂=%d爻 阴阳不符（应取阳爻=%v）", shichenOrder[i], yao, wantYang)
		}
	}
}

// 三阳三阴（否）：阳时只取阳爻、阴时只取阴爻（docx §四(5)(6)），且结果随时辰变化；
// 书例（癸卯时，否卦）元堂为四爻。
func TestYuanTangBalancedGuaDependsOnHour(t *testing.T) {
	gi := GuaInfo{Lines: sixLines("乾", "坤")}
	seen := map[int]bool{}
	for i := 0; i < 12; i++ {
		yao := GetYuanTang(gi, hourOf(i), "男", 6).Yao
		seen[yao] = true
		if yaoIsYang(gi.Lines, yao) != (i <= 5) {
			t.Errorf("否卦 %s时 元堂=%d爻 阴阳不符", shichenOrder[i], yao)
		}
	}
	if len(seen) < 6 {
		t.Errorf("否卦 12 个时辰只落在 %d 个不同爻位，元堂应随时辰变化", len(seen))
	}
	if got := GetYuanTang(gi, 6, "男", 2).Yao; got != 4 {
		t.Errorf("书例 否卦卯时 元堂=%d爻，预期 4爻", got)
	}
}

// docx §四(2)：一阴爻之卦，午未同在阴爻一位，申时开始排阳爻，由下往上顺序。姤（上乾下巽）仅初爻为阴。
func TestYuanTangOneYinGuaYinHours(t *testing.T) {
	gi := GuaInfo{Lines: sixLines("乾", "巽")}
	want := map[string]int{"午": 1, "未": 1, "申": 2, "酉": 3, "戌": 4, "亥": 5} // 申酉戌亥→第1..4个阳爻=二三四五爻
	for i := 6; i < 12; i++ {
		got := GetYuanTang(gi, hourOf(i), "男", 6).Yao
		if got != want[shichenOrder[i]] {
			t.Errorf("姤卦 %s时 元堂=%d爻，书例规则应为 %d爻", shichenOrder[i], got, want[shichenOrder[i]])
		}
	}
}

// 页面后天卦（CalculateFull）必须与卦变数使用的后天卦（ChartBianShu）一致，
// 且简称 HouTianName 与全称 HouTianFullName 指同一卦。
func TestCalculateFullHouTianConsistent(t *testing.T) {
	cases := [][5]int{{1993, 2, 10, 6, 0}, {1988, 7, 11, 1, 30}, {1990, 5, 22, 14, 30}, {1985, 3, 22, 9, 30}, {1968, 12, 30, 5, 30}, {2001, 9, 9, 19, 0}}
	for _, c := range cases {
		for _, g := range []string{"男", "女"} {
			r := CalculateFull(c[0], c[1], c[2], c[3], c[4], g)
			_, hou := ChartBianShu(&r.GuaInfo, c[3], c[1], g)
			if len(r.HouTianLines) != 6 {
				t.Fatalf("%v 后天卦爻数=%d", c, len(r.HouTianLines))
			}
			up, lo := GetGuaFromLines(r.HouTianLines[0:3]), GetGuaFromLines(r.HouTianLines[3:6])
			if up != hou.Shang || lo != hou.Xia {
				t.Errorf("%v %s ChartBianShu 后天=上%s下%s，爻线=上%s下%s", c, g, hou.Shang, hou.Xia, up, lo)
			}
			if want := GetGuaFullName(up, lo); r.HouTianFullName != want {
				t.Errorf("%v %s HouTianFullName=%s，按爻线应为 %s", c, g, r.HouTianFullName, want)
			}
			if want := GetGuaName(lo, up); r.HouTianName != want {
				t.Errorf("%v %s HouTianName=%s，按爻线应为 %s", c, g, r.HouTianName, want)
			}
		}
	}
}

// docx §四 元堂规则表（纯乾、纯坤除外）。i=时辰序号(子=0)，k=阳爻数。
// 返回应取阳爻还是阴爻，以及是由下往上数的第几个该类爻。
func yuanTangSpec(k, i int) (yang bool, ord int) {
	if i <= 5 { // 阳时
		switch k {
		case 1: // 一阳：子丑取阳，寅卯辰巳取阴
			if i <= 1 {
				return true, 1
			}
			return false, i - 1
		case 2: // 二阳：子丑寅卯取阳，辰巳取阴
			if i <= 3 {
				return true, i%2 + 1
			}
			return false, i - 3
		case 3: // 三阳：只取阳
			return true, i%3 + 1
		case 4: // 四阳：先阳后阴
			if i <= 3 {
				return true, i + 1
			}
			return false, i - 3
		default: // 五阳：与四阳相同
			if i <= 4 {
				return true, i + 1
			}
			return false, 1
		}
	}
	j := i - 6 // 阴时
	switch k {
	case 1: // 五阴：与四阴相同，先阴后阳
		if j <= 4 {
			return false, j + 1
		}
		return true, 1
	case 2: // 四阴：先阴后阳
		if j <= 3 {
			return false, j + 1
		}
		return true, j - 3
	case 3: // 三阴：只取阴
		return false, j%3 + 1
	case 4: // 二阴：午未申酉取阴，戌亥取阳
		if j <= 3 {
			return false, j%2 + 1
		}
		return true, j - 3
	default: // 一阴：午未同取阴，申酉戌亥取阳
		if j <= 1 {
			return false, 1
		}
		return true, j - 1
	}
}

// 64 卦 × 12 时辰，逐一对照 docx 规则表。
func TestYuanTangAllGuaAllHoursAgainstDocx(t *testing.T) {
	checked := 0
	for _, up := range allTrigrams {
		for _, lo := range allTrigrams {
			bottom := LinesOf(up, lo) // 初→上
			k := 0
			for _, v := range bottom {
				k += v
			}
			if k == 0 || k == 6 {
				continue // 纯乾纯坤另有性别、冬夏至规则
			}
			gi := GuaInfo{Lines: sixLines(up, lo)}
			for i := 0; i < 12; i++ {
				wantYang, ord := yuanTangSpec(k, i)
				want := 0
				n := 0
				for pos := 1; pos <= 6; pos++ {
					if (bottom[pos-1] == 1) == wantYang {
						n++
						if n == ord {
							want = pos
							break
						}
					}
				}
				if want == 0 {
					t.Fatalf("规则表自身出错：%s上%s下 k=%d 时辰%d 找不到第%d个爻", up, lo, k, i, ord)
				}
				got := GetYuanTang(gi, hourOf(i), "男", 6).Yao
				if got != want {
					t.Errorf("%s上%s下(阳爻%d个) %s时 元堂=%d爻，docx 规则应为 %d爻", up, lo, k, shichenOrder[i], got, want)
				}
				checked++
			}
		}
	}
	if checked != 62*12 {
		t.Errorf("共核对 %d 组，应为 %d", checked, 62*12)
	}
}

func pureGuaInfo(name string, winter bool) GuaInfo {
	return GuaInfo{Lines: sixLines(name, name), WinterHalf: winter}
}

// docx §四“纯爻男女不相同”的示意图，逐时辰（子丑寅卯辰巳 午未申酉戌亥）的元堂爻位（1=初爻）。
func TestYuanTangPureQianKunByGenderAndSeason(t *testing.T) {
	maleLike := [12]int{1, 2, 3, 1, 2, 3, 4, 5, 6, 4, 5, 6} // 阳时下卦自下而上；阴时上卦自下而上
	topDown := [12]int{6, 5, 4, 6, 5, 4, 3, 2, 1, 3, 2, 1}  // 阳时上卦自上而下；阴时下卦自上而下
	cases := []struct {
		gua, gender string
		winter      bool // 冬至后夏至前
		want        [12]int
	}{
		{"乾", "男", false, maleLike}, // 男命：不分冬夏
		{"乾", "男", true, maleLike},
		{"乾", "女", false, maleLike}, // 女命夏至后冬至前：比照男例
		{"乾", "女", true, topDown},   // 女命冬至后夏至前：阳时取上卦、阴时取下卦，自上而下
		{"坤", "女", false, maleLike}, // 女命：阳时下卦自下而上，阴时上卦自下而上
		{"坤", "女", true, maleLike},
		{"坤", "男", true, maleLike}, // 男命冬至后夏至前：比照女命
		{"坤", "男", false, topDown}, // 男命夏至后冬至前：阳时上卦、阴时下卦，自上而下
	}
	for _, c := range cases {
		gi := pureGuaInfo(c.gua, c.winter)
		for i := 0; i < 12; i++ {
			if got := GetYuanTang(gi, hourOf(i), c.gender, 6).Yao; got != c.want[i] {
				t.Errorf("纯%s %s冬至后夏至前=%v %s时 元堂=%d爻，docx 应为 %d爻", c.gua, c.gender, c.winter, shichenOrder[i], got, c.want[i])
			}
		}
	}
}

// 冬至后夏至前的判断：按当日与冬至、夏至的先后，不用月份近似。
func TestIsWinterHalfByDate(t *testing.T) {
	cases := []struct {
		y, m, d int
		want    bool
	}{
		{2024, 12, 21, true},  // 2024 冬至为 12-21
		{2024, 12, 20, false}, // 冬至前一天
		{2024, 1, 15, true},
		{2024, 6, 20, true}, // 2024 夏至为 06-21
		{2024, 6, 21, false},
		{2024, 9, 1, false},
	}
	for _, c := range cases {
		_, lunar := pillars.GetSiZhu(c.y, c.m, c.d, 12, 0)
		if got := pillars.IsWinterHalf(lunar); got != c.want {
			t.Errorf("%d-%02d-%02d IsWinterHalf=%v，应为 %v", c.y, c.m, c.d, got, c.want)
		}
	}
}

// docx §五 书例一：天地否，元堂四爻（上卦初爻），乾变巽，天旋地转后为上坤下巽的地风升。
func TestBianGuaBookExample1(t *testing.T) {
	gi := GuaInfo{Lines: sixLines("乾", "坤")}
	hou := GetTianXuanDiZhuan(BianGuaFor(gi, 4))
	if s, x := GetGuaFromLines(hou[0:3]), GetGuaFromLines(hou[3:6]); s != "坤" || x != "巽" {
		t.Fatalf("否卦四爻动后天卦 = 上%s下%s，书例为 上坤下巽（地风升）", s, x)
	}
}

// docx §五：坎、屯、蹇三卦，上六爻“阳月只变其卦不易其爻，阴月爻易卦变”；九五爻相反。
func TestBianGuaKanTunJianMonthRule(t *testing.T) {
	for _, lo := range []string{"坎", "震", "艮"} { // 坎、屯、蹇
		for _, yangMonth := range []bool{true, false} {
			gi := GuaInfo{Lines: sixLines("坎", lo), YangMonth: yangMonth}
			base := sixLines("坎", lo)
			// 上六（pos 6，阴）：阳月不易爻，阴月易爻
			got6 := BianGuaFor(gi, 6)
			if flipped := got6[0] != base[0]; flipped == yangMonth {
				t.Errorf("%s下坎上 上六爻 阳月=%v 是否易爻=%v，应为 %v", lo, yangMonth, flipped, !yangMonth)
			}
			// 九五（pos 5，阳）：阴月不易爻，阳月易爻
			got5 := BianGuaFor(gi, 5)
			if flipped := got5[1] != base[1]; flipped != yangMonth {
				t.Errorf("%s下坎上 九五爻 阳月=%v 是否易爻=%v，应为 %v", lo, yangMonth, flipped, yangMonth)
			}
			// 其他爻不受月令影响
			for yao := 1; yao <= 4; yao++ {
				if g := BianGuaFor(gi, yao); g[6-yao] == base[6-yao] {
					t.Errorf("%s下坎上 %d爻动 应易爻", lo, yao)
				}
			}
		}
	}
	// 非坎屯蹇卦不受影响：否卦上九动，阳月阴月都易爻。
	for _, yangMonth := range []bool{true, false} {
		gi := GuaInfo{Lines: sixLines("乾", "坤"), YangMonth: yangMonth}
		if g := BianGuaFor(gi, 6); g[0] != 0 {
			t.Errorf("否卦上九动 阳月=%v 应易爻为阴", yangMonth)
		}
	}
	// 不易爻时仍然天旋地转：屯（坎上震下）上六动、阳月 → 上震下坎（雷水解）。
	gi := GuaInfo{Lines: sixLines("坎", "震"), YangMonth: true}
	hou := GetTianXuanDiZhuan(BianGuaFor(gi, 6))
	if s, x := GetGuaFromLines(hou[0:3]), GetGuaFromLines(hou[3:6]); s != "震" || x != "坎" {
		t.Errorf("屯卦上六动阳月 后天卦 = 上%s下%s，应为 上震下坎", s, x)
	}
}

// 月令阴阳：寅辰午申戌子为阳月（单数月），卯巳未酉亥丑为阴月（docx §十 以节候月计，单月为阳月）。
func TestIsYangMonthZhi(t *testing.T) {
	for z, want := range map[string]bool{"寅": true, "卯": false, "辰": true, "巳": false, "午": true, "未": false,
		"申": true, "酉": false, "戌": true, "亥": false, "子": true, "丑": false} {
		if got := IsYangMonthZhi(z); got != want {
			t.Errorf("IsYangMonthZhi(%s)=%v，应为 %v", z, got, want)
		}
	}
}

// BianKeepsYao 与 BianGuaFor 必须一致：不易爻 ⇔ 变卦线与原卦线相同。
func TestBianKeepsYaoConsistentWithBianGuaFor(t *testing.T) {
	for _, up := range allTrigrams {
		for _, lo := range allTrigrams {
			for _, ym := range []bool{true, false} {
				gi := GuaInfo{Lines: sixLines(up, lo), YangMonth: ym}
				for yao := 1; yao <= 6; yao++ {
					same := true
					got := BianGuaFor(gi, yao)
					for i := range got {
						if got[i] != gi.Lines[i] {
							same = false
						}
					}
					if same != BianKeepsYao(gi, yao) {
						t.Errorf("%s上%s下 阳月=%v %d爻：不易爻=%v，BianKeepsYao=%v", up, lo, ym, yao, same, BianKeepsYao(gi, yao))
					}
				}
			}
		}
	}
}

// docx §十 书例：否卦元堂九四 → 1–8、9–17、18–26、27–32、33–38、39–44 岁，45 岁起行后天卦。
func TestZhiYunBookExample(t *testing.T) {
	lines := sixLines("乾", "坤")
	hou := GetTianXuanDiZhuan(GetBianGua(lines, 4))
	got := GetZhiYun(GuaInfo{Lines: lines}, YuanTangInfo{Yao: 4}, lines, hou)
	want := [][3]int{{1, 8, 4}, {9, 17, 5}, {18, 26, 6}, {27, 32, 1}, {33, 38, 2}, {39, 44, 3}}
	for i, w := range want {
		if got[i].Start != w[0] || got[i].End != w[1] || got[i].Yao != w[2] || got[i].Period != "先天卦" {
			t.Errorf("第%d运 = %d-%d岁 第%d爻 %s，书例为 %d-%d岁 第%d爻", i+1, got[i].Start, got[i].End, got[i].Yao, got[i].Period, w[0], w[1], w[2])
		}
	}
	if got[6].Start != 45 || got[6].Period != "后天卦" {
		t.Errorf("后天卦应从 45 岁起: %+v", got[6])
	}
}

// docx §三 五数寄宫：中元按“出生年”的阴阳（nianGan）分，与本柱天干无关。
func TestPillarQiGuaFiveUsesBirthYearYinYang(t *testing.T) {
	// 乙丑：天干2、丑5+10，单数和为5 → 上卦遇 5。中元（1985 属下元，这里取 1960）男命：
	// 阳年（甲）→ 艮，阴年（乙）→ 坤。
	yang := PillarQiGua("乙", "丑", "甲", 1960, "男")
	yin := PillarQiGua("乙", "丑", "乙", 1960, "男")
	if yang.Shang != "艮" || yin.Shang != "坤" {
		t.Errorf("中元男命：阳年应为艮、阴年应为坤，实际 阳年=%s 阴年=%s", yang.Shang, yin.Shang)
	}
}
