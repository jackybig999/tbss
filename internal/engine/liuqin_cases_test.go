package engine

import "testing"

// 六亲命例库：公开资料里带“八字 + 父母生肖”的例子。
//
// 重要：这些例子只能做“记录与交叉核对”，不能证明爻链算对。原因：
//  1. 同一年柱起出的卦完全相同（如丁巳年的曹展硕例与批命例，一个父虎母狗、一个父母兔），
//     初刻（爻支）不可能同时等于不同人的事实，必须靠“初刻不中再推进”，而推进量由刻分决定；
//  2. 十二生肖一圈必能对上，单个亲属的命中没有统计意义。
//
// 偏移 = 事实生肖相对爻支顺推几位。统计：23 个事实中偏移为 0 或 6（初刻/对宫）的 4 个，随机期望约 3.8。
// 因此本测试只断言“能起卦、能排出六亲爻”，偏移只记日志。
type liuqinCase struct {
	name, gan, zhi, gender string
	year                   int
	father, mother         string
	source                 string
}

var liuqinCaseLibrary = []liuqinCase{
	{"灵遁者戊辰", "戊", "辰", "男", 1988, "辰", "酉", "项目既有命例（来源待核）"},
	{"天机阁乙丑", "乙", "丑", "男", 1985, "寅", "卯", "项目既有命例（来源待核）"},
	{"曹展硕丁巳", "丁", "巳", "男", 1917, "寅", "戌", "项目既有命例（来源待核，与壬寅例事实雷同，可疑）"},
	{"曹展硕壬寅", "壬", "寅", "男", 1902, "寅", "戌", "项目既有命例（来源待核，与丁巳例事实雷同，可疑）"},
	{"倪海厦乙巳", "乙", "巳", "男", 1965, "巳", "", "项目既有命例（仅父）"},
	{"批命己酉", "己", "酉", "男", 1969, "戌", "亥", "pdfcoffee《铁版神数批命实例详解》第二章（皇极玄机派，OCR）"},
	{"批命癸丑", "癸", "丑", "男", 1973, "申", "亥", "同上"},
	{"批命癸巳女", "癸", "巳", "女", 1953, "未", "未", "同上（原文“父母属羊”）"},
	{"批命庚戌女", "庚", "戌", "女", 1970, "丑", "丑", "同上（原文“父母属牛”）"},
	{"批命丁巳", "丁", "巳", "男", 1977, "卯", "卯", "同上（原文“父母属兔”）"},
	{"批命戊午", "戊", "午", "男", 1978, "巳", "巳", "同上（原文“父母属蛇”，日期与干支有出入）"},
	{"新浪甲子", "甲", "子", "男", 1984, "寅", "巳", "新浪博客“铁板宗师”心易派命例（甲子 丁卯 丙辰 癸巳）"},
}

func TestLiuqinCaseLibraryStructure(t *testing.T) {
	idx := func(z string) int {
		for i, v := range ZodiacList {
			if v == z {
				return i
			}
		}
		return -1
	}
	for _, c := range liuqinCaseLibrary {
		pg := PillarQiGua(c.gan, c.zhi, c.gan, c.year, c.gender)
		if pg == nil || pg.FullName == "" {
			t.Errorf("%s 起卦失败", c.name)
			continue
		}
		g, ok := BuildLiuqinGua(pg.Shang, pg.Xia)
		if !ok || len(g.Yaos) != 6 {
			t.Errorf("%s %s 无法排出六亲爻", c.name, pg.FullName)
			continue
		}
		near := g.NearestQinYao("父母", true)
		if len(near) != 1 {
			t.Logf("%s %s 最近世的父母爻 %d 个，不查表", c.name, pg.FullName, len(near))
			continue
		}
		z := near[0].Zhi
		for _, f := range []struct{ who, z string }{{"父", c.father}, {"母", c.mother}} {
			if f.z == "" {
				continue
			}
			t.Logf("%s %s 取%s：%s=%s 偏移 %d（%s）", c.name, pg.FullName, z, f.who, f.z, (idx(f.z)-idx(z)+12)%12, c.source)
		}
	}
}
