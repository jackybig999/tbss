package main

import (
	"strings"
	"testing"

	"tbgo/internal/engine"
)

// 十九法秘解第三法的兄弟姊妹表：48 个号的库内条文必须与生肖一一对应（书页 6–8，库文逐条核对）。
func TestKunjiExtraSiblingTables(t *testing.T) {
	initTestEnv(t)
	animals := []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}
	want := map[string]struct {
		prefix string
		start  int
	}{
		"兄弟甲流度·兄": {"兄属", 10340}, "兄弟甲流度·弟": {"弟属", 11014},
		"兄弟甲流度·姊": {"姊属", 11164}, "兄弟甲流度·妹": {"妹属", 11284},
	}
	for name, w := range want {
		tb := engine.GetKunjiTable(name)
		if tb == nil || len(tb.Rows) != 12 {
			t.Fatalf("坤集应含表 %s（12 行），实际 %+v", name, tb)
		}
		for i, row := range tb.Rows {
			if row.Number != w.start+10*i {
				t.Errorf("%s %s 号 %d，应为 %d", name, row.Key, row.Number, w.start+10*i)
			}
			a := engine.ArticleLite(row.Number)
			if a == nil || !strings.Contains(a.OriginalText, w.prefix+animals[i]) {
				t.Errorf("%s %s(%d) 库文 %v，应含 %s%s", name, row.Key, row.Number, a, w.prefix, animals[i])
			}
		}
	}
	hit := engine.KunjiLookup("兄弟甲流度·妹", "猪", true)
	if hit == nil || hit.Number != 11394 {
		t.Errorf("妹属猪应查到 11394，实际 %+v", hit)
	}
	// 原有表不受影响。
	if hit := engine.KunjiLookup("乾宫甲流度", "子", true); hit == nil || hit.Number != 9003 {
		t.Errorf("乾宫甲流度 子 应为 9003，实际 %+v", hit)
	}
}

func extraTable(t *testing.T, name string, rows int) *engine.KunjiTableView {
	t.Helper()
	tb := engine.GetKunjiTable(name)
	if tb == nil || len(tb.Rows) != rows {
		t.Fatalf("坤集应含表 %s（%d 行），实际 %+v", name, rows, tb)
	}
	return tb
}

// 十九法秘解第四部分第二章“乙X刻（六亲篇）”：20 个号，库文 16 条含书页所载关键词，
// 另 4 条（3938/2016/3408 用字略异，2461 不同）在备注里如实标明。
func TestKunjiYiGongTable(t *testing.T) {
	initTestEnv(t)
	tb := extraTable(t, "乙宫密数(六亲篇)", 20)
	want := map[int]string{
		1545: "兄弟二人", 2524: "一胎二子", 8555: "母赴瑶池", 5339: "招妻", 6041: "三子", 6773: "兄弟七人",
		7366: "春梅", 7659: "兄弟三人", 1053: "一子", 1599: "父死于水", 5839: "生子", 2457: "兄弟三人",
		3289: "满胸", 4409: "七子", 5346: "七子", 6474: "兄弟四人",
	}
	flagged := map[int]bool{3938: true, 2016: true, 3408: true, 2461: true}
	for _, r := range tb.Rows {
		if kw, ok := want[r.Number]; ok {
			a := engine.ArticleLite(r.Number)
			if a == nil || !strings.Contains(a.OriginalText, kw) {
				t.Errorf("%s %d 库文 %v 应含 %q", r.Key, r.Number, a, kw)
			}
			delete(want, r.Number)
		} else if flagged[r.Number] {
			if !strings.Contains(r.Note, "库文") {
				t.Errorf("%d 应在备注里标明与书页的差异，实际 %q", r.Number, r.Note)
			}
			delete(flagged, r.Number)
		} else {
			t.Errorf("意外的号 %d", r.Number)
		}
	}
	if len(want) != 0 || len(flagged) != 0 {
		t.Errorf("缺少号：%v %v", want, flagged)
	}
}

// 第十三、十四章 60 干支表：库文含表位干支的条数固定，不符的行必须在备注里标明。
func TestKunjiZhongTables(t *testing.T) {
	initTestEnv(t)
	cases := []struct {
		name      string
		start     int
		wantMiss  int
		missFirst int
	}{
		{"重木甲流度(60甲子)", 9818, 1, 10098},
		{"重金甲流度(60甲子)", 11126, 11, 11226},
	}
	for _, c := range cases {
		tb := extraTable(t, c.name, 60)
		miss := 0
		for i, r := range tb.Rows {
			if r.Number != c.start+10*i {
				t.Fatalf("%s 第 %d 行号 %d，应为 %d", c.name, i, r.Number, c.start+10*i)
			}
			a := engine.ArticleLite(r.Number)
			if a == nil {
				t.Fatalf("%s %d 库里无条文", c.name, r.Number)
			}
			if !strings.Contains(a.OriginalText, r.Key) {
				miss++
				if miss == 1 && r.Number != c.missFirst {
					t.Errorf("%s 第一处不符应为 %d，实际 %d", c.name, c.missFirst, r.Number)
				}
				if !strings.Contains(r.Note, "库文写") {
					t.Errorf("%s %s(%d) 库文与表位不符却没有备注：%q", c.name, r.Key, r.Number, r.Note)
				}
			} else if strings.Contains(r.Note, "库文写") {
				t.Errorf("%s %s(%d) 库文已含干支，不应标不符", c.name, r.Key, r.Number)
			}
		}
		if miss != c.wantMiss {
			t.Errorf("%s 库文不含表位干支的有 %d 条，应为 %d", c.name, miss, c.wantMiss)
		}
	}
	if tb := engine.GetKunjiTable("重木甲流度(60甲子)"); tb.Rows[0].Key != "甲子" || tb.Rows[5].Key != "乙丑" || tb.Rows[59].Key != "癸亥" {
		t.Errorf("60 干支次序不对：%v %v %v", tb.Rows[0].Key, tb.Rows[5].Key, tb.Rows[59].Key)
	}
}

// 第十五章再匹卦：12 条，每条两岁，库岁标签 11/12 吻合（11342 书 33–34、库 35–36）。
func TestKunjiZaiPiTable(t *testing.T) {
	initTestEnv(t)
	tb := extraTable(t, "再匹卦(再婚之岁)", 12)
	hit := 0
	for i, r := range tb.Rows {
		age := 21 + 2*i
		if r.Number != 11282+10*i {
			t.Errorf("第 %d 行号 %d", i, r.Number)
		}
		for _, v := range engine.ArticleAges(r.Number) {
			if v == age || v == age+1 {
				hit++
				break
			}
		}
	}
	if hit != 11 {
		t.Errorf("岁标签吻合 %d/12，应为 11", hit)
	}
}
