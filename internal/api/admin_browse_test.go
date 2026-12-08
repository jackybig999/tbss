package api

import (
	"fmt"
	"net/url"
	"testing"

	"tbgo/internal/storage"
)

// 规则库浏览与考刻列表特征测试：键集合、分页、category 过滤、条文 content 回退、
// 以及各接口各自不同的失败响应。迁入 storage 前后这些断言必须一致。
func TestAdminBrowseCharacterization(t *testing.T) {
	f := newFullFixture(t)
	code, out := f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	if code != 200 {
		t.Fatalf("管理员登录: %d", code)
	}
	at := dataOf(out)["token"].(string)
	count := func(db string, q string, args ...any) int {
		var n int
		d := storage.TbDB
		if db == "user" {
			d = storage.UserDB
		}
		if err := d.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	list := func(out map[string]any) []map[string]any {
		var r []map[string]any
		for _, it := range out["data"].([]any) {
			r = append(r, it.(map[string]any))
		}
		return r
	}

	// ---- 规则：tb-rules / zw-rules / ml-rules（全量、不分页、count=len）
	for _, c := range []struct{ path, table, keys string }{
		{"/api/admin/tb-rules", "tb_rule", "category,created_at,description,id,priority,rule_key,subcategory"},
		{"/api/admin/zw-rules", "zw_rule", "category,created_at,description,id,priority,rule_key,subcategory"},
		{"/api/admin/ml-rules", "ly_rule", "category,created_at,description,id,priority,rule_key"},
	} {
		code, out := f.call("GET", c.path, at, "")
		want := count("tb", "SELECT COUNT(*) FROM "+c.table)
		if code != 200 || out["success"] != true || out["count"] != float64(want) {
			t.Errorf("%s: %d count=%v 期望 %d", c.path, code, out["count"], want)
			continue
		}
		if l := list(out); len(l) > 0 && keysOf(l[0]) != c.keys {
			t.Errorf("%s 键集合: %s", c.path, keysOf(l[0]))
		}
	}
	// tb-rules 排序：priority ASC, id ASC
	_, out = f.call("GET", "/api/admin/tb-rules", at, "")
	prev := -1e9
	for _, it := range list(out) {
		if p := it["priority"].(float64); p < prev {
			t.Fatalf("tb-rules 未按 priority 升序")
		} else {
			prev = p
		}
	}

	// ---- 条文：tb-articles（分页、category 过滤、total、content 回退）
	totalTb := count("tb", "SELECT COUNT(*) FROM tb_data")
	code, out = f.call("GET", "/api/admin/tb-articles?limit=3&offset=2", at, "")
	al := list(out)
	if code != 200 || len(al) != 3 || out["count"] != float64(3) || out["total"] != float64(totalTb) {
		t.Fatalf("tb-articles 分页: %d count=%v total=%v len=%d", code, out["count"], out["total"], len(al))
	}
	if keysOf(al[0]) != "age_info,aspects,baihua,category,content,created_at,explanation,fortune_desc,fortune_level,id,is_active,original_text,tiaowen_no" {
		t.Errorf("tb-articles 键集合: %s", keysOf(al[0]))
	}
	if al[0]["tiaowen_no"].(float64) >= al[1]["tiaowen_no"].(float64) {
		t.Errorf("tb-articles 应按 tiaowen_no 升序")
	}
	// content = content_plain，空则回退 original_text
	var wantContent string
	no := int(al[0]["tiaowen_no"].(float64))
	if err := storage.TbDB.QueryRow(`SELECT CASE WHEN COALESCE(content_plain,'') <> '' THEN content_plain ELSE COALESCE(original_text,'') END FROM tb_data WHERE tiaowen_no = ? ORDER BY id LIMIT 1`, no).Scan(&wantContent); err != nil {
		t.Fatal(err)
	}
	if al[0]["content"] != wantContent {
		t.Errorf("content 取值: %q 期望 %q", al[0]["content"], wantContent)
	}
	var cat string
	if err := storage.TbDB.QueryRow(`SELECT category FROM tb_data LIMIT 1`).Scan(&cat); err != nil {
		t.Fatal(err)
	}
	wantCat := count("tb", "SELECT COUNT(*) FROM tb_data WHERE category = ?", cat)
	code, out = f.call("GET", "/api/admin/tb-articles?limit=5&category="+url.QueryEscape(cat), at, "")
	if code != 200 || out["total"] != float64(wantCat) {
		t.Errorf("tb-articles 过滤 total: %d %v 期望 %d", code, out["total"], wantCat)
	}
	for _, it := range list(out) {
		if it["category"] != cat {
			t.Errorf("过滤结果混入其他 category: %v", it["category"])
		}
	}
	if _, out := f.call("GET", "/api/admin/tb-articles?category=不存在的类别", at, ""); out["total"] != float64(0) || out["count"] != float64(0) {
		t.Errorf("不存在的类别应为空: %v", out)
	}
	if _, out := f.call("GET", "/api/admin/tb-articles?limit=999999", at, ""); out["count"].(float64) > float64(adminSQLMaxRows) {
		t.Errorf("limit 应封顶 %d", adminSQLMaxRows)
	}

	// ---- zw-articles
	totalZw := count("tb", "SELECT COUNT(*) FROM zw_data")
	code, out = f.call("GET", "/api/admin/zw-articles?limit=2", at, "")
	if code != 200 || out["total"] != float64(totalZw) || out["success"] != true {
		t.Fatalf("zw-articles: %d %v", code, out["total"])
	}
	if l := list(out); len(l) > 0 && keysOf(l[0]) != "category,content,created_at,data_no,id,is_active" {
		t.Errorf("zw-articles 键集合: %s", keysOf(l[0]))
	}

	// ---- 考刻列表：先写 3 条，再看分页信息
	for i := 0; i < 3; i++ {
		if err := storage.CreateCalibrationRecord(t.Context(), storage.NewCalibrationRecord{
			UserID: fmt.Sprintf("u%d", i), PreciseTime: `{"year":1990}`, AdjustValue: 1.5, Confidence: 0.8,
			CreatedAt: fmt.Sprintf("2026-01-0%dT00:00:00.000Z", i+1),
		}); err != nil {
			t.Fatal(err)
		}
	}
	code, out = f.call("GET", "/api/admin/calibrations?limit=2&page=2", at, "")
	pg, _ := out["pagination"].(map[string]any)
	cl := list(out)
	if code != 200 || len(cl) != 1 || pg["page"] != float64(2) || pg["limit"] != float64(2) || pg["total"] != float64(3) || pg["totalPages"] != float64(2) {
		t.Fatalf("calibrations 分页: %d len=%d pagination=%v", code, len(cl), pg)
	}
	if keysOf(cl[0]) != "adjust_value,confidence,created_at,id,precise_time,user_id" || cl[0]["user_id"] != "u0" {
		t.Errorf("calibrations 项: %v（最旧的一条应排在第 2 页）", cl[0])
	}
	if pt, _ := cl[0]["precise_time"].(map[string]any); pt["year"] != float64(1990) {
		t.Errorf("precise_time 应解析成对象: %v", cl[0]["precise_time"])
	}
	if _, out := f.call("GET", "/api/admin/calibrations", at, ""); out["pagination"].(map[string]any)["limit"] != float64(20) {
		t.Errorf("默认每页应为 20")
	}
}
