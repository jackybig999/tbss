package api

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// 排盘响应键路径快照：把 /api/calculate 响应里每个键的路径与 JSON 类型固化下来（数组元素合并为 []，
// 同一路径出现多种类型时全部列出）。响应由 gin.H 改为有类型结构体时，任何键的增删、改名、类型变化
// （含 null 与对象互换）都会让它失败。
// 有意修改契约时：UPDATE_GOLDEN=1 go test ./internal/api -run TestCalculateResponseShape ，并在提交里说明原因。
var calcShapeInputs = []struct{ name, body string }{
	{"完整事实(男,出生地)", `{"year":1990,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","age":35,"benMing":0,
		"placeId":"beijing","fatherZodiac":"龙","motherZodiac":"鸡","siblings":3,"brothers":[1,2],
		"childZodiac":"马","childSex":"男","spouseZodiac":"蛇","lunarMonth":4,"lunarDay":21,"isLeap":false,
		"queryTime":"2026-06-01","fu_sang":"早","mu_sang":"晚","brothers_n":2,"wife_alive":"在",
		"sons_n":1,"daughters_n":1,"child_count":2,"videoBasis":1000}`},
	{"最小输入(女)", `{"year":1985,"month":11,"day":3,"hour":23,"minute":10,"gender":"女","age":0}`},
	{"男无事实", `{"year":1984,"month":3,"day":27,"hour":8,"minute":0,"gender":"男","age":40}`},
}

func jsonShapes(prefix string, v any, out map[string]map[string]bool) {
	add := func(typ string) {
		if out[prefix] == nil {
			out[prefix] = map[string]bool{}
		}
		out[prefix][typ] = true
	}
	switch x := v.(type) {
	case map[string]any:
		add("object")
		for k, e := range x {
			jsonShapes(prefix+"."+k, e, out)
		}
	case []any:
		add("array")
		for _, e := range x {
			jsonShapes(prefix+"[]", e, out)
		}
	case string:
		add("string")
	case float64:
		add("number")
	case bool:
		add("bool")
	case nil:
		add("null")
	default:
		add(fmt.Sprintf("%T", v))
	}
}

func shapeLines(t *testing.T, body []byte) []string {
	t.Helper()
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatal(err)
	}
	shapes := map[string]map[string]bool{}
	jsonShapes("$", v, shapes)
	var lines []string
	for p, ts := range shapes {
		var tl []string
		for ty := range ts {
			tl = append(tl, ty)
		}
		sort.Strings(tl)
		lines = append(lines, p+" : "+strings.Join(tl, "|"))
	}
	sort.Strings(lines)
	return lines
}

func TestCalculateResponseShape(t *testing.T) {
	f := newFullFixture(t)
	var all []string
	for _, in := range calcShapeInputs {
		body := strings.Join(strings.Fields(in.body), "")
		code, raw := f.callRaw("POST", "/api/calculate", "", body)
		if code != 200 {
			t.Fatalf("%s: %d %.200s", in.name, code, raw)
		}
		all = append(all, "## "+in.name)
		all = append(all, shapeLines(t, raw)...)
	}
	got := strings.Join(all, "\n") + "\n"

	const golden = "testdata/calc_response.golden"
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("缺少快照 %s（先 UPDATE_GOLDEN=1 生成）: %v", golden, err)
	}
	if string(want) != got {
		wl, gl := strings.Split(string(want), "\n"), strings.Split(got, "\n")
		set := func(a []string) map[string]bool {
			m := map[string]bool{}
			for _, s := range a {
				m[s] = true
			}
			return m
		}
		ws, gs := set(wl), set(gl)
		var diff []string
		for _, l := range wl {
			if !gs[l] {
				diff = append(diff, "- "+l)
			}
		}
		for _, l := range gl {
			if !ws[l] {
				diff = append(diff, "+ "+l)
			}
		}
		if len(diff) > 40 {
			diff = append(diff[:40], "...")
		}
		t.Errorf("排盘响应的键/类型与快照不一致：\n%s", strings.Join(diff, "\n"))
	}
}
