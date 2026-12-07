package engine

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
// 月柱起卦后“取哪一爻、用哪张表”的规则还没有读完全书，故只补表，不接爻链。

type kunjiExtraSpec struct {
	id        int
	name, use string
	start     int
}

var kunjiExtraSpecs = []kunjiExtraSpec{
	{27, "兄弟甲流度·兄", "查兄生肖", 10340},
	{28, "兄弟甲流度·弟", "查弟生肖", 11014},
	{29, "兄弟甲流度·姊", "查姊生肖", 11164},
	{30, "兄弟甲流度·妹", "查妹生肖", 11284},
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
		rows := make([][]interface{}, 0, len(ZodiacList))
		for i, z := range ZodiacList {
			rows = append(rows, []interface{}{z, "", sp.start + 10*i, kunjiExtraNote})
		}
		kd.Tables = append(kd.Tables, KunjiTableRaw{Id: sp.id, Name: sp.name, Use: sp.use, Rows: rows})
	}
}
