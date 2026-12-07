package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"tbgo/internal/api"
	"tbgo/internal/engine"
)

func mv(idx, k int) engine.Secret18Move { return engine.Secret18Move{Idx: idx, K: k} }

func hasAge(ages []int, a int) bool {
	for _, x := range ages {
		if x == a {
			return true
		}
	}
	return false
}

// 十九法秘解第十八法书例：基数由年柱、月柱推出（书 p024–p026）。
func TestSecret18Base(t *testing.T) {
	cases := []struct {
		name        string
		year, month engine.Pillar
		want        int
	}{
		{"书例一 民国45年 丙申 庚寅", engine.Pillar{Gan: "丙", Zhi: "申"}, engine.Pillar{Gan: "庚", Zhi: "寅"}, 3784},
		{"书例二 民国74年 乙丑 己卯", engine.Pillar{Gan: "乙", Zhi: "丑"}, engine.Pillar{Gan: "己", Zhi: "卯"}, 3788},
		// 构造柱：年柱得坤下、月柱得巽上 → 风地观，对书第五法“互卦取数 1578”。
		{"构造 乙丑 丁寅 → 风地观", engine.Pillar{Gan: "乙", Zhi: "丑"}, engine.Pillar{Gan: "丁", Zhi: "寅"}, 1578},
	}
	for _, c := range cases {
		r, err := engine.Secret18Base(c.year, c.month, true)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if r.Base != c.want {
			t.Errorf("%s: 基数 %d，书为 %d（%+v）", c.name, r.Base, c.want, r)
		}
	}
	// 书例一的中间量：年数 14 余 6 坎（下），月数 15 余 7 艮（上），互卦 坤/震。
	r, _ := engine.Secret18Base(engine.Pillar{Gan: "丙", Zhi: "申"}, engine.Pillar{Gan: "庚", Zhi: "寅"}, true)
	if r.YearSum != 14 || r.MonthSum != 15 || r.Lower != "坎" || r.Upper != "艮" || r.UpperHu != "坤" || r.LowerHu != "震" || r.Thousands != 3 {
		t.Errorf("书例一中间量不符：%+v", r)
	}
}

func TestSecret18BaseRefusals(t *testing.T) {
	y := engine.Pillar{Gan: "丙", Zhi: "申"}
	m := engine.Pillar{Gan: "庚", Zhi: "寅"}
	if _, err := engine.Secret18Base(y, m, false); err == nil {
		t.Error("女命书中未给千位规则，应报错而不是套用男命")
	}
	if _, err := engine.Secret18Base(engine.Pillar{}, m, true); err == nil {
		t.Error("空年柱应报错（§11.6）")
	}
	// 庚亥 8+4=12 余 4 震为上卦，4+6=10 → 书称“遇十须不用”，未给替代，必须报错。
	if _, err := engine.Secret18Base(y, engine.Pillar{Gan: "庚", Zhi: "亥"}, true); err == nil {
		t.Error("上卦先天数加六得 10 时应报错")
	}
}

type secret18Hit struct {
	no   int
	text string // 库文应含的片段；空则不查
	age  int    // 库内岁标签应含该岁；0 则不查
}

func checkSecret18Walk(t *testing.T, base, set int, moves []engine.Secret18Move, want []secret18Hit) {
	t.Helper()
	got, err := engine.Secret18Walk(base, set, moves)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("步数 %d，应为 %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].No != w.no {
			t.Errorf("第 %d 步得 %d，书为 %d", i+1, got[i].No, w.no)
			continue
		}
		a := got[i].Article
		if a == nil {
			t.Errorf("第 %d 步 %d 库里没有条文", i+1, w.no)
			continue
		}
		if w.text != "" && !strings.Contains(a.OriginalText, w.text) {
			t.Errorf("第 %d 步 %d 库文 %q 应含 %q", i+1, w.no, a.OriginalText, w.text)
		}
		if w.age != 0 && !hasAge(engine.ArticleAges(w.no), w.age) {
			t.Errorf("第 %d 步 %d 岁标签 %q 应含 %d 岁", i+1, w.no, a.AgeInfo, w.age)
		}
	}
}

// 书例一（基数 3784，第一套，+1327 连用两次、跳过“不常用”的 5017）。
func TestSecret18BookExample1(t *testing.T) {
	initTestEnv(t)
	moves := []engine.Secret18Move{mv(0, 1), mv(0, 1), mv(1, 3), mv(3, 4), mv(4, 7), mv(5, 2), mv(6, 4)}
	checkSecret18Walk(t, 3784, 1, moves, []secret18Hit{
		{5111, "遇虎之年", 0}, {6438, "一子虎年", 0}, {1809, "丹桂一枝开", 35},
		{2341, "兄弟二人", 0}, {1662, "生子之年", 42}, {1708, "兄弟二人", 0}, {1544, "中馈人亡", 50},
	})
}

// 书例二（基数 3788，第二套）。5508 书注“35岁纳妾”，库为 19–20 岁，如实只核号不核注。
func TestSecret18BookExample2(t *testing.T) {
	initTestEnv(t)
	moves := []engine.Secret18Move{mv(0, 6), mv(1, 6), mv(2, 1), mv(3, 4), mv(4, 20), mv(5, 40), mv(6, 64), mv(7, 5), mv(8, 2), mv(9, 2), mv(10, 1)}
	checkSecret18Walk(t, 3788, 2, moves, []secret18Hit{
		{11750, "母赴瑶池", 7}, {2492, "兄弟三人", 0}, {7509, "妻配猴命", 0}, {8041, "四子", 0},
		{6101, "月老", 19}, {7021, "生子之年", 21}, {4397, "数该生子", 24}, {2082, "生子之年", 31},
		{5508, "", 0}, {7802, "刑伤", 37}, {5565, "生子之年", 39},
	})
	if a := engine.ArticleAges(5508); !hasAge(a, 19) {
		t.Errorf("5508 库岁标签应为 19–20 岁（与书注 35 岁不同），实际 %v", a)
	}
	if !hasAge(engine.ArticleAges(6101), 19) {
		t.Error("6101 应为 19 岁")
	}
}

func TestSecret18CandidatesAndWalkGuards(t *testing.T) {
	initTestEnv(t)
	cands, err := engine.Secret18Candidates(3788, 1327, 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(cands) != 6 || cands[5].K != 6 || cands[5].No != 11750 {
		t.Fatalf("3788+1327×6 应为 11750，实际 %+v", cands[len(cands)-1])
	}
	// 环绕：超 13000 减 12000，不足 1001 加 12000。
	c2, _ := engine.Secret18Candidates(12900, 1327, 1)
	if c2[0].No != 2227 {
		t.Errorf("12900+1327 应环绕为 2227，实际 %d", c2[0].No)
	}
	c3, _ := engine.Secret18Candidates(1010, -1543, 1)
	if c3[0].No != 11467 {
		t.Errorf("1010-1543 应环绕为 11467，实际 %d", c3[0].No)
	}
	bad := []struct {
		name string
		fn   func() error
	}{
		{"起点过小", func() error { _, e := engine.Secret18Candidates(999, 1327, 3); return e }},
		{"秘数为零", func() error { _, e := engine.Secret18Candidates(3788, 0, 3); return e }},
		{"maxK 过大", func() error { _, e := engine.Secret18Candidates(3788, 1327, 201); return e }},
		{"套号非法", func() error { _, e := engine.Secret18Walk(3788, 3, nil); return e }},
		{"序号越界", func() error { _, e := engine.Secret18Walk(3788, 1, []engine.Secret18Move{mv(10, 1)}); return e }},
		{"倍数为零", func() error { _, e := engine.Secret18Walk(3788, 1, []engine.Secret18Move{mv(0, 0)}); return e }},
	}
	for _, b := range bad {
		if b.fn() == nil {
			t.Errorf("%s 应报错", b.name)
		}
	}
}

func TestSecret18Endpoints(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	get := func(url string) (int, map[string]any) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", url, nil)
		r.ServeHTTP(w, req)
		var m map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	code, m := get("/api/secret18/base?year=" + "丙申" + "&month=" + "庚寅" + "&gender=male")
	if code != 200 || int(m["data"].(map[string]any)["base"].(float64)) != 3784 {
		t.Errorf("base code=%d body=%v", code, m)
	}
	code, m = get("/api/secret18/candidates?from=3788&set=2&idx=0&maxK=6")
	cs := m["data"].(map[string]any)["candidates"].([]any)
	if code != 200 || len(cs) != 6 || int(cs[5].(map[string]any)["no"].(float64)) != 11750 {
		t.Errorf("candidates code=%d body=%v", code, m)
	}
	for _, u := range []string{
		"/api/secret18/base?year=丙申&month=庚寅&gender=female", // 女命书中未给
		"/api/secret18/base?year=丙&month=庚寅&gender=male",
		"/api/secret18/base?year=丙申&month=庚寅",
		"/api/secret18/candidates?from=3788&set=3&idx=0",
		"/api/secret18/candidates?from=3788&set=1&idx=10",
		"/api/secret18/candidates?from=99&set=1&idx=0",
		"/api/secret18/candidates?from=3788&set=1&idx=0&maxK=999",
		"/api/secret18/candidates?from=x&set=1&idx=0",
	} {
		if code, _ := get(u); code != 400 {
			t.Errorf("%s 应返回 400，实际 %d", u, code)
		}
	}
}
