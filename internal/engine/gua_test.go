package engine

import "testing"

var allTrigrams = []string{"乾", "兑", "离", "震", "巽", "坎", "艮", "坤"}

func sixLines(shang, xia string) []int {
	return append(GetGuaLines(shang), GetGuaLines(xia)...)
}

// 八卦爻画必须与 LINES_BOTTOM（初→上，附录P 自检使用的同一张表）互为翻转，并且能互相还原。
func TestGuaSymbolsMatchLinesBottom(t *testing.T) {
	standard := map[string][3]int{ // 初→上，标准八卦
		"乾": {1, 1, 1}, "兑": {1, 1, 0}, "离": {1, 0, 1}, "震": {1, 0, 0},
		"巽": {0, 1, 1}, "坎": {0, 1, 0}, "艮": {0, 0, 1}, "坤": {0, 0, 0},
	}
	for name, bottom := range standard {
		top := GetGuaLines(name) // 上→初
		for i := 0; i < 3; i++ {
			if top[2-i] != bottom[i] {
				t.Errorf("%s 第%d爻 = %d，标准为 %d", name, i+1, top[2-i], bottom[i])
			}
		}
		if got := GetGuaFromLines(top); got != name {
			t.Errorf("GetGuaFromLines(GetGuaLines(%s)) = %s", name, got)
		}
	}
}

// docx §六 书例：上乾下坤（否），二至五爻互卦，上互巽、下互艮，合互风山渐。
func TestGetHuGuaBookExample(t *testing.T) {
	nei, wai := GetHuGua(sixLines("乾", "坤"))
	if nei != "艮" || wai != "巽" {
		t.Fatalf("否卦互卦：内互=%s 外互=%s，书例为 内互艮 外互巽", nei, wai)
	}
	if got := Get64GuaName(wai, nei); got != "风山渐" && got != "渐" {
		t.Errorf("合互 = %s，书例为 风山渐", got)
	}
}

// docx §五 书例二：天风姤，元堂上爻（六爻）动，阳变阴，乾变兑，天旋地转后为风泽中孚。
func TestBianGuaTianXuanBookExample2(t *testing.T) {
	lines := sixLines("乾", "巽")
	hou := GetTianXuanDiZhuan(GetBianGua(lines, 6))
	shang, xia := GetGuaFromLines(hou[0:3]), GetGuaFromLines(hou[3:6])
	if shang != "巽" || xia != "兑" {
		t.Fatalf("姤卦上爻动后天卦 = 上%s下%s，书例为 上巽下兑（风泽中孚）", shang, xia)
	}
}

// 与独立的“初→上”实现逐卦对照：64 卦 × 6 爻，后天卦与互卦都必须一致。
func TestBianAndHuGuaAgainstBottomUpReference(t *testing.T) {
	for _, up := range allTrigrams {
		for _, lo := range allTrigrams {
			// 互卦
			nei, wai := GetHuGua(sixLines(up, lo))
			shangHu, xiaHu := HuGua(up, lo)
			if nei != xiaHu || wai != shangHu {
				t.Errorf("%s上%s下 互卦：GetHuGua=%s/%s HuGua=%s/%s", up, lo, nei, wai, xiaHu, shangHu)
			}
			// 变卦 + 天旋地转
			for yao := 1; yao <= 6; yao++ {
				ref := LinesOf(up, lo)
				ref[yao-1] ^= 1
				wantShang := GuaFromLines3(ref[0:3]) // 原下卦转为上卦
				wantXia := GuaFromLines3(ref[3:6])   // 原上卦（含动爻）转为下卦
				hou := GetTianXuanDiZhuan(GetBianGua(sixLines(up, lo), yao))
				gotShang, gotXia := GetGuaFromLines(hou[0:3]), GetGuaFromLines(hou[3:6])
				if gotShang != wantShang || gotXia != wantXia {
					t.Errorf("%s上%s下 %d爻动：后天 上%s下%s，参照 上%s下%s", up, lo, yao, gotShang, gotXia, wantShang, wantXia)
				}
			}
		}
	}
}
