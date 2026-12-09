package pillars

import "testing"

func gz(p Pillar) string { return p.Gan + p.Zhi }

// 年、月柱按节气交接的时刻（精确到秒）判定，而不是“节气当天 0 点起就换”：
// 2023 年立春是北京时间 02-04 10:42:21，同一天 10:00 仍属壬寅年丑月，11:00 已是癸卯年寅月。
func TestGetSiZhuAtJieqiExactToTheSecond(t *testing.T) {
	before, _, _ := GetSiZhuAt(MomentFromClock(2023, 2, 4, 10, 0))
	after, _, _ := GetSiZhuAt(MomentFromClock(2023, 2, 4, 11, 0))
	if gz(before.Nian) != "壬寅" || before.Yue.Zhi != "丑" {
		t.Errorf("立春前 42 分钟应为壬寅年丑月: %+v %+v", before.Nian, before.Yue)
	}
	if gz(after.Nian) != "癸卯" || after.Yue.Zhi != "寅" {
		t.Errorf("立春后应为癸卯年寅月: %+v %+v", after.Nian, after.Yue)
	}
}

// 日、时柱用真太阳时（Year…Minute），年、月柱用绝对时刻（Jieqi*）：两套时间互不串用。
func TestGetSiZhuAtTwoClocks(t *testing.T) {
	m := MomentFromClock(2023, 2, 4, 11, 0) // 立春之后
	m.Hour, m.Minute = 9, 0                 // 但真太阳时落在立春之前
	sz, _, _ := GetSiZhuAt(m)
	if gz(sz.Nian) != "癸卯" {
		t.Errorf("年柱应由绝对时刻（立春后）决定，得到 %s", gz(sz.Nian))
	}
	if sz.Shi.Zhi != "巳" {
		t.Errorf("时柱应由真太阳时 09:00 决定为巳时，得到 %s", gz(sz.Shi))
	}
}
