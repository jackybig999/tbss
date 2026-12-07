package engine

import "fmt"

// 坤集补充表：兄、弟、姊、妹四张“加十前进”的流度表。
//
// 出处：《铁版神数十九法秘解》（陈鼎龙）第三法，书页 6–8（月柱考兄弟姊妹）。
// 书页只给数序（无密码），每个地支加 10：
//
//	兄 10340 起（子…亥）、弟 11014 起、姊 11164 起、妹 11284 起。
//
// 核对：四张表共 48 个号，库内条文逐条为“兄属鼠，先天注定”“弟属鼠，一定之数”“姊属鼠，数由前定”
// “妹属鼠，数由前定”等，生肖与地支一一对应（见 cmd/server/kunji_extra_test.go）。
// 库内原 26 张表不含这些号；这里在加载后追加，不改数据库文件。
//
// 未收录：书里同页的子（12123 起）、女（12243 起）已在库表 15、23 中；
// 月柱起卦后“取哪一爻、用哪张表”的规则书里没有给，故只补表，不接爻链。
//
// 后四张（id 31–34）出自同书第三部分第十三至十五章与第四部分第二章，通读全书后补入：
//   - 31 乙宫密数（六亲篇）：乙寅/乙巳/乙申/乙亥四刻各 5 个号，库文 19/20 与书页所载一致（2461 库文与书不同）；
//   - 32 重木甲流度（丧妻再娶妻命甲子…癸亥，60 条，9818 起每条 +10）：库文 59/60 含对应干支（10098 库文写丁巳，书表位为辛巳）；
//   - 33 重金甲流度（丧夫再嫁夫命，60 条，11126 起每条 +10）：库文 49/60 含对应干支，其余 11 条库文干支与表位不同
//     （如 11226 表位甲寅、库文“主嫁甲辰之夫”），属库文与书表不一致，逐行在备注里标明，未裁决；
//   - 34 再匹卦（男女再婚之岁，11282 起每条 +10，每条两岁）：库岁标签 11/12 吻合（11342 书为 33–34 岁，库标 35–36 岁）。
// 60 条表的干支次序：每个地支依次配同阴阳的五个天干（子：甲丙戊庚壬，丑：乙丁己辛癸…）。

// 号码各位按“甲1 丙2 戊3 庚4 壬5 乙6 丁7 己8 辛9 癸0”还原成四干，与库内表的“密码”列同一习惯。
var kunjiDigitGan = [10]string{"癸", "甲", "丙", "戊", "庚", "壬", "乙", "丁", "己", "辛"}

func kunjiPassword(n int) string {
	out := ""
	for _, ch := range fmt.Sprint(n) {
		out += kunjiDigitGan[ch-'0']
	}
	return out
}

type kunjiExtraSpec struct {
	id        int
	name, use string
	rows      func() [][]interface{}
}

func zodiacRows(start int) func() [][]interface{} {
	return func() [][]interface{} {
		rows := make([][]interface{}, 0, len(ZodiacList))
		for i, z := range ZodiacList {
			rows = append(rows, []interface{}{z, "", start + 10*i, kunjiExtraNote})
		}
		return rows
	}
}

// ganzhi60 六十干支，按“地支为序、每支配同阴阳五干”排列，与书第十三、十四章一致。
func ganzhi60() []string {
	const stems, branches = "甲乙丙丁戊己庚辛壬癸", "子丑寅卯辰巳午未申酉戌亥"
	sr, br := []rune(stems), []rune(branches)
	out := make([]string, 0, 60)
	for b := range br {
		for s := range sr {
			if s%2 == b%2 {
				out = append(out, string(sr[s])+string(br[b]))
			}
		}
	}
	return out
}

func ganzhiRows(start int, notes map[int]string, base string) func() [][]interface{} {
	return func() [][]interface{} {
		gz := ganzhi60()
		rows := make([][]interface{}, 0, len(gz))
		for i, k := range gz {
			n := start + 10*i
			note := base
			if x, ok := notes[n]; ok {
				note = base + "；" + x
			}
			rows = append(rows, []interface{}{k, kunjiPassword(n), n, note})
		}
		return rows
	}
}

// 乙宫密数（六亲篇）：书页 55–56，每刻 5 个号。
var yiGongRows = []struct {
	key  string
	nums []int
}{
	{"寅刻", []int{1545, 2524, 3938, 2016, 8555}},
	{"巳刻", []int{5339, 6041, 6773, 7366, 7659}},
	{"申刻", []int{3408, 1053, 2461, 1599, 5839}},
	{"亥刻", []int{2457, 3289, 4409, 5346, 6474}},
}

var yiGongNotes = map[int]string{
	3938: "库文“一子土年生，二子金年生”，用字与书页略异",
	2016: "库文“添新纵喜，生甲可悲”，用字与书页略异",
	3408: "库文“前妻生二子，后妻亦然”，用字与书页略异",
	2461: "库文“一天风雨任黄昏”，与书页所载“此刻生人母死于产或中风之症”不同",
}

func yiGongTable() [][]interface{} {
	var rows [][]interface{}
	for _, g := range yiGongRows {
		for _, n := range g.nums {
			note := "十九法秘解第四部分第二章·书页55–56；库文逐条核对"
			if x, ok := yiGongNotes[n]; ok {
				note += "；" + x
			}
			rows = append(rows, []interface{}{g.key, kunjiPassword(n), n, note})
		}
	}
	return rows
}

// 重金甲流度中库文干支与表位不同的 11 条：号 → 库文所写干支。
var zhongJinMismatch = map[int]string{
	11226: "甲辰", 11256: "庚辰", 11266: "壬辰", 11346: "壬辰", 11456: "庚申", 11466: "戊午",
	11486: "乙未", 11546: "戊戌", 11556: "庚戌", 11596: "己丑", 11696: "乙亥",
}

func zhongJinNotes() map[int]string {
	m := make(map[int]string, len(zhongJinMismatch))
	for n, gz := range zhongJinMismatch {
		m[n] = "库文写" + gz + "，与表位干支不同（库文或书表有误，未裁决）"
	}
	return m
}

func zaiPiRows() [][]interface{} {
	rows := make([][]interface{}, 0, 12)
	for i := 0; i < 12; i++ {
		age := 21 + 2*i
		n := 11282 + 10*i
		note := "十九法秘解第十五章·书页43；库岁标签核对"
		if n == 11342 {
			note += "；书为33–34岁，库标35–36岁"
		}
		rows = append(rows, []interface{}{fmt.Sprintf("%d–%d岁", age, age+1), kunjiPassword(n), n, note})
	}
	return rows
}

var kunjiExtraSpecs = []kunjiExtraSpec{
	{27, "兄弟甲流度·兄", "查兄生肖", zodiacRows(10340)},
	{28, "兄弟甲流度·弟", "查弟生肖", zodiacRows(11014)},
	{29, "兄弟甲流度·姊", "查姊生肖", zodiacRows(11164)},
	{30, "兄弟甲流度·妹", "查妹生肖", zodiacRows(11284)},
	{31, "乙宫密数(六亲篇)", "按刻考六亲（乙寅/乙巳/乙申/乙亥刻）", yiGongTable},
	{32, "重木甲流度(60甲子)", "查丧妻再娶之妻生年干支", ganzhiRows(9818, map[int]string{10098: "库文写丁巳，书表位为辛巳"}, "十九法秘解第十四章·书页43–44；库文核对干支")},
	{33, "重金甲流度(60甲子)", "查丧夫再嫁之夫生年干支", ganzhiRows(11126, zhongJinNotes(), "十九法秘解第十三章·书页42–43；库文核对干支")},
	{34, "再匹卦(再婚之岁)", "查男女再婚之岁（每条两岁）", zaiPiRows},
}

const kunjiExtraNote = "十九法秘解第三法·书页6–8；库文逐条核对生肖"

// withKunjiExtras 在已有表后追加补充表；同 id 已存在时不重复追加。
func withKunjiExtras(kd *KunjiData) {
	have := map[int]bool{}
	for _, t := range kd.Tables {
		have[t.Id] = true
	}
	for _, sp := range kunjiExtraSpecs {
		if have[sp.id] {
			continue
		}
		kd.Tables = append(kd.Tables, KunjiTableRaw{Id: sp.id, Name: sp.name, Use: sp.use, Rows: sp.rows()})
	}
}
