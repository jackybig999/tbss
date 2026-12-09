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
	"tbgo/internal/pillars"
)

// 倪海厦《天纪20》（https://www.nihaixiahope.com/kanyu/1487.html，课堂文字稿）的算例：
// 甲子 丁卯 庚申 庚辰（男）。文稿给出的中间数与引擎一致：
//
//	皇极：元 9+9=18、会 6+6=12（顺排 1812，加年干太玄 9×1000 → 10812）；运 8+7=15、世 8+5=13（逆排 5131）。
//	铁板：年柱起卦为水地比，父母卦放入乾宫甲流度；文稿以乙巳为例得 9253，巳之对宫为亥，亥宫 9553。
//
// 本测试只证明“引擎的算术与该来源一致”。条文文字与父母、子女事实无对应（10812 库文为“姊妹四人”，5131 为“官至总督”），
// 所以不能据此说明命运号正确。文稿另说“子女号 5131 加 80 得 5211”，引擎目前没有这一候选，未实现，见 mingli.md §6.3。
func TestNiHaiXiaTianJi20Example(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)

	sz, _ := pillars.GetSiZhu(1984, 3, 27, 8, 0)
	got := sz.Nian.Gan + sz.Nian.Zhi + sz.Yue.Gan + sz.Yue.Zhi + sz.Ri.Gan + sz.Ri.Zhi + sz.Shi.Gan + sz.Shi.Zhi
	if got != "甲子丁卯庚申庚辰" {
		t.Fatalf("1984-03-27 08:00 应为 甲子丁卯庚申庚辰，实际 %s", got)
	}

	r := api.SetupRouter(filepath.Join("public"))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/calculate", strings.NewReader(`{"year":1984,"month":3,"day":27,"hour":8,"minute":0,"gender":"男","age":40}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || m["success"] != true {
		t.Fatalf("calculate 失败 code=%d body=%s", w.Code, w.Body.String())
	}
	data := m["data"].(map[string]any)

	calc := data["huangJiCalc"].(map[string]any)
	for k, want := range map[string]string{"yuan": "9 + 9 = 18", "hui": "6 + 6 = 12", "yun": "8 + 7 = 15", "shi": "8 + 5 = 13"} {
		if calc[k] != want {
			t.Errorf("皇极 %s 应为 %q，实际 %v", k, want, calc[k])
		}
	}
	nos := map[int]bool{}
	for _, v := range data["tiaowen"].(map[string]any)["huangji"].(map[string]any)["tiaowen_nos"].([]any) {
		nos[int(v.(float64))] = true
	}
	for _, want := range []int{10812, 5131} {
		if !nos[want] {
			t.Errorf("皇极候选应含 %d（倪海厦文稿），实际 %v", want, nos)
		}
	}

	lq := data["liuqinChuKe"].([]any)
	father := lq[0].(map[string]any)
	if father["gua"] != "水地比" {
		t.Errorf("年柱甲子起卦应为 水地比，实际 %v", father["gua"])
	}
	if hit := father["hit"].(map[string]any); hit["tableName"] != "乾宫甲流度" || int(hit["number"].(float64)) != 9253 {
		t.Errorf("父应查 乾宫甲流度 巳=9253，实际 %v", hit)
	}

	if engine.OppositeZhi("巳") != "亥" {
		t.Errorf("巳之对宫应为亥")
	}
	if hit := engine.KunjiLookup("乾宫甲流度", "亥", true); hit == nil || hit.Number != 9553 {
		t.Errorf("乾宫甲流度 亥 应为 9553，实际 %+v", hit)
	}
}
