package engine

import "testing"

// 年、月柱按节气交接的时刻（精确到秒）判定，而不是“节气当天 0 点起就换”：
// 2023 年立春是北京时间 02-04 10:42:21，同一天 10:00 仍属壬寅年丑月，11:00 已是癸卯年寅月。
func TestJieqiBoundaryIsExactToTheSecond(t *testing.T) {
	before := CalculateFull(2023, 2, 4, 10, 0, "男")
	after := CalculateFull(2023, 2, 4, 11, 0, "男")
	if before.Sizhu.Nian.Gan+before.Sizhu.Nian.Zhi != "壬寅" || before.Sizhu.Yue.Zhi != "丑" {
		t.Errorf("立春前 42 分钟应为壬寅年丑月: %+v %+v", before.Sizhu.Nian, before.Sizhu.Yue)
	}
	if after.Sizhu.Nian.Gan+after.Sizhu.Nian.Zhi != "癸卯" || after.Sizhu.Yue.Zhi != "寅" {
		t.Errorf("立春后应为癸卯年寅月: %+v %+v", after.Sizhu.Nian, after.Sizhu.Yue)
	}
	// 节令（立冬 2023-11-08 00:35:35）当天的前后同理
	pre := CalculateFull(2023, 11, 7, 23, 0, "男") // 23 时（旧接口不进位），仍在立冬之前
	post := CalculateFull(2023, 11, 8, 1, 0, "男")
	if pre.Sizhu.Yue.Zhi != "戌" || post.Sizhu.Yue.Zhi != "亥" {
		t.Errorf("立冬前后月支应为 戌/亥，实际 %s/%s", pre.Sizhu.Yue.Zhi, post.Sizhu.Yue.Zhi)
	}
}
