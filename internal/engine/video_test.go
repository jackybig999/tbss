package engine

import "testing"

// 视频白板教学例：乙巳 辛巳 甲申 丙子。数字来自 VIDEO_CHAIN_REPLAY.md 的“四柱八条”：
// 加则 2381、4381、6382、8389；干支化数 3345、3945、3942、4226。
func TestVideoPillarRowsBoardExample(t *testing.T) {
	sz := SiZhu{
		Nian: Pillar{Gan: "乙", Zhi: "巳"}, Yue: Pillar{Gan: "辛", Zhi: "巳"},
		Ri: Pillar{Gan: "甲", Zhi: "申"}, Shi: Pillar{Gan: "丙", Zhi: "子"},
	}
	rows := VideoPillarRows(sz)
	if len(rows) != 4 {
		t.Fatalf("应有 4 柱，实际 %d", len(rows))
	}
	wantJ := []int{2381, 4381, 6382, 8389}
	wantS := []int{3345, 3945, 3942, 4226}
	for i, r := range rows {
		if r.JiazeNo != wantJ[i] || r.SumNo != wantS[i] {
			t.Errorf("%s柱 %s：加则 %d(应 %d)，干支化数 %d(应 %d)", r.Position, r.Pillar, r.JiazeNo, wantJ[i], r.SumNo, wantS[i])
		}
	}
}

// 加则公式把 64 卦映到 64 个互不相同的号。
func TestVideoJiaze64Distinct(t *testing.T) {
	seen := map[int]string{}
	for u := range videoLines {
		for l := range videoLines {
			n, ok := VideoJiaze(u, l)
			if !ok {
				t.Fatalf("%s%s 无法起号", u, l)
			}
			if p, dup := seen[n]; dup {
				t.Errorf("%s%s 与 %s 同号 %d", u, l, p, n)
			}
			seen[n] = u + l
		}
	}
	if len(seen) != 64 {
		t.Errorf("应有 64 个不同号，实际 %d", len(seen))
	}
	if _, ok := VideoJiaze("无", "坎"); ok {
		t.Error("无效卦名应被拒绝")
	}
}

// 视频 24:50–27:10：基数 9003 → 9+0−8=1 坎、0+3=3 震 → 1×1000+390−3=1387；
// 论命条号逐加 96，超 13000 减 12000，共 125 个。
func TestVideoBasis9003(t *testing.T) {
	r := VideoBasis(9003)
	if r.Status != VideoStatusOK || r.Upper != "坎" || r.Lower != "震" || r.Number != 1387 {
		t.Fatalf("9003 应得 坎/震/1387，实际 %+v", r)
	}
	if len(r.Sequence) != 125 {
		t.Fatalf("论命序列应为 125 个，实际 %d", len(r.Sequence))
	}
	if r.Sequence[0].No != 1387 || r.Sequence[1].No != 1483 || r.Sequence[2].No != 1579 {
		t.Errorf("序列开头应为 1387、1483、1579，实际 %v", r.Sequence[:3])
	}
	seen := map[int]bool{}
	for _, it := range r.Sequence {
		if it.No < 1001 || it.No > 13000 || seen[it.No] {
			t.Fatalf("序列号越界或重复：%d", it.No)
		}
		seen[it.No] = true
	}
	// 回到起点：末项再加 96（必要时减 12000）应等于首项。
	last := r.Sequence[len(r.Sequence)-1].No + 96
	if last > 13000 {
		last -= 12000
	}
	if last != 1387 {
		t.Errorf("末项加 96 应回到 1387，实际 %d", last)
	}
}

// 视频没有给规则的边界：和为 5 或 10、减 8 后仍无卦、基数越界，均如实返回“视频未给规则”。
func TestVideoBasisBoundariesUnresolved(t *testing.T) {
	for _, b := range []int{1400, 5500, 9999, 999, 10000, 0} {
		r := VideoBasis(b)
		if r.Status != VideoStatusUnresolved || r.Number != 0 || len(r.Sequence) != 0 {
			t.Errorf("基数 %d 应为未给规则且无号，实际 %+v", b, r)
		}
	}
}

// 柱缺失时不起默认卦。
func TestVideoMethodRejectsEmptyPillars(t *testing.T) {
	if VideoMethod(SiZhu{}, 0) != nil {
		t.Error("空四柱应返回 nil")
	}
}
