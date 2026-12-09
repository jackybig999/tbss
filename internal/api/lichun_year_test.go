package api

import (
	"fmt"
	"strings"
	"testing"
)

// 接口层：元运、六亲起卦、流年基年都按立春干支年数，岁数按虚岁（1 岁流年 = 立春年 = 年柱所在的年）。立春前出生（含公历 1 月、跨年夜）的 1 岁流年是前一年，
// 且引擎的 pillarGua 与亲缘块 qinqi.pillarGua 用的是同一个元运。
func TestCalculateUsesLiChunYear(t *testing.T) {
	f := newFullFixture(t)
	cases := []struct {
		y, mo, d, h, mi int
		firstYear       float64 // 1 岁（虚岁）流年的公历年
	}{
		{1984, 1, 15, 8, 0, 1983}, // 立春年 1983，虚岁 1 岁即出生年
		{1984, 2, 5, 8, 0, 1984},  // 立春年 1984
		{1999, 12, 31, 23, 30, 1999},
		{2000, 1, 1, 0, 30, 1999},
		{1864, 1, 1, 8, 0, 1863}, // 立春年 1863 属下元之前的上一元，父母宫起卦随之不同
	}
	for _, c := range cases {
		for _, gender := range []string{"男", "女"} {
			body := fmt.Sprintf(`{"year":%d,"month":%d,"day":%d,"hour":%d,"minute":%d,"gender":"%s","age":0}`, c.y, c.mo, c.d, c.h, c.mi, gender)
			code, res := f.call("POST", "/api/calculate", "", body)
			if code != 200 {
				t.Fatalf("%s: %d", body, code)
			}
			data := res["data"].(map[string]any)
			years := data["liu_nian"].(map[string]any)["years"].([]any)
			if got := years[0].(map[string]any)["year"].(float64); got != c.firstYear {
				t.Errorf("%s: 1 岁流年 %v，期望 %v", body, got, c.firstYear)
			}
			pg := data["pillarGua"].(map[string]any)
			qq := data["qinqi"].(map[string]any)["pillarGua"].(map[string]any)
			for _, k := range []string{"fumu", "xiongdi", "fuqi", "zinv"} {
				a, _ := pg[k].(map[string]any)
				b, _ := qq[k].(map[string]any)
				if a == nil || b == nil {
					continue
				}
				if fmt.Sprint(a["fullName"]) != fmt.Sprint(b["gua"]) {
					t.Errorf("%s %s: pillarGua.%s=%v 与 qinqi.pillarGua.%s=%v 的元运不一致", strings.TrimSpace(body), gender, k, a["fullName"], k, b["gua"])
				}
			}
			// 亲卦出刻（父母看年柱卦，妻/夫看日柱卦）也用同一个元运
			for _, it := range data["liuqinChuKe"].([]any) {
				m := it.(map[string]any)
				want := pg["fumu"]
				if m["item"] == "妻" || m["item"] == "夫" {
					want = pg["fuqi"]
				}
				if w, _ := want.(map[string]any); w != nil && fmt.Sprint(m["gua"]) != fmt.Sprint(w["fullName"]) {
					t.Errorf("%s %s: liuqinChuKe[%v].gua=%v 与 pillarGua 的 %v 不一致", strings.TrimSpace(body), gender, m["item"], m["gua"], w["fullName"])
				}
			}
		}
	}
}
