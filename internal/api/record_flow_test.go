package api

import (
	"fmt"
	"testing"

	"tbgo/internal/storage"
)

// 测算记录特征测试：保存→分页列表→按 id 取→越权/不存在→管理端列表（用户/游客）。
// 把记录读写迁入 storage 前后，这组断言（键集合、取值形态、分页、归属隔离）必须一致。
func TestRecordFlowCharacterization(t *testing.T) {
	f := newFullFixture(t)

	login := func(name string) string {
		reg := fmt.Sprintf(`{"username":%q,"password":"pw-%s-123","email":"%s@x.co","birth_date":"1990-05-15","gender":"男"}`, name, name, name)
		code, out := f.call("POST", "/api/auth/user/register", "", reg)
		if code != 200 {
			t.Fatalf("注册 %s: %d %v", name, code, out)
		}
		return dataOf(out)["token"].(string)
	}
	alice, bob := login("alice"), login("bob")

	// ---- 保存：未登录 401；校验失败 400；成功返回 record_id
	if code, _ := f.call("POST", "/api/user/record", "", `{}`); code != 401 {
		t.Errorf("无令牌保存应 401，实际 %d", code)
	}
	if code, _ := f.call("POST", "/api/user/record", alice, `{"birth_date":"1990-02-31","gender":"男","sizhu":{}}`); code != 400 {
		t.Errorf("日期不存在应 400，实际 %d", code)
	}
	body := `{"birth_date":"1990-05-15","birth_time":"12:30","gender":"男","sizhu":{"nian":"庚午"},` +
		`"gua_name":"水地比","yuan_tang":3,"huang_ji":10812,"result_json":{"k":"v"},"tiaowen_refs":[1711,2002]}`
	var ids []float64
	for i := 0; i < 3; i++ {
		code, out := f.call("POST", "/api/user/record", alice, body)
		if code != 200 || out["success"] != true || keysOf(dataOf(out)) != "record_id" {
			t.Fatalf("保存: %d %v", code, out)
		}
		ids = append(ids, dataOf(out)["record_id"].(float64))
	}
	// 缺 yuan_tang/huang_ji 存空串，不写成 "<nil>"
	nilBody := `{"birth_date":"1991-01-02","gender":"女","sizhu":{"nian":"辛未"}}`
	if code, out := f.call("POST", "/api/user/record", bob, nilBody); code != 200 {
		t.Fatalf("bob 保存: %d %v", code, out)
	}

	// ---- 本人列表：键集合、计数、分页、归属隔离
	code, out := f.call("GET", "/api/user/records", alice, "")
	list, _ := out["data"].([]any)
	if code != 200 || out["count"] != float64(3) || len(list) != 3 {
		t.Fatalf("alice 列表: %d count=%v len=%d", code, out["count"], len(list))
	}
	first := list[0].(map[string]any)
	if keysOf(first) != "birth_date,birth_time,created_at,gender,gua_name,huang_ji,id,sizhu,tiaowen_nos,yuan_tang" {
		t.Errorf("列表键集合: %s", keysOf(first))
	}
	if first["birth_date"] != "1990-05-15" || first["gua_name"] != "水地比" || first["sizhu"] != `{"nian":"庚午"}` || first["tiaowen_nos"] != "[1711,2002]" {
		t.Errorf("列表取值: %v", first)
	}
	_, out = f.call("GET", "/api/user/records?limit=2&offset=1", alice, "")
	if l, _ := out["data"].([]any); len(l) != 2 || out["count"] != float64(3) {
		t.Errorf("分页: len=%d count=%v", len(l), out["count"])
	}
	_, out = f.call("GET", "/api/user/records", bob, "")
	if out["count"] != float64(1) {
		t.Errorf("bob 只应看到自己的 1 条，count=%v", out["count"])
	}

	// ---- 按 id 取：本人成功；他人 404；不存在 404；非数字 id 404
	path := fmt.Sprintf("/api/user/records/%d", int64(ids[0]))
	code, out = f.call("GET", path, alice, "")
	d := dataOf(out)
	if code != 200 || keysOf(d) != "birth_date,birth_time,created_at,gender,gua_name,huang_ji,id,result_json,sizhu,tiaowen_nos,username,yuan_tang" {
		t.Fatalf("按 id 取: %d %v", code, out)
	}
	if d["username"] != "alice" || d["id"] != ids[0] {
		t.Errorf("按 id 取值: %v", d)
	}
	if nos, _ := d["tiaowen_nos"].([]any); len(nos) != 2 {
		t.Errorf("tiaowen_nos 应解析成数组: %v", d["tiaowen_nos"])
	}
	if rj, _ := d["result_json"].(map[string]any); rj["k"] != "v" {
		t.Errorf("result_json 应解析成对象: %v", d["result_json"])
	}
	if code, _ := f.call("GET", path, bob, ""); code != 404 {
		t.Errorf("他人记录应 404，实际 %d", code)
	}
	for _, p := range []string{"/api/user/records/999999", "/api/user/records/abc"} {
		if code, _ := f.call("GET", p, alice, ""); code != 404 {
			t.Errorf("%s 应 404，实际 %d", p, code)
		}
	}
	// 缺省字段：空串而非 "<nil>"
	_, out = f.call("GET", "/api/user/records", bob, "")
	bobRec := out["data"].([]any)[0].(map[string]any)
	if bobRec["yuan_tang"] != "" || bobRec["huang_ji"] != "" {
		t.Errorf("缺省 yuan_tang/huang_ji 应为空串: %v %v", bobRec["yuan_tang"], bobRec["huang_ji"])
	}

	// ---- 游客记录：直接写一条，再由管理端读取
	if _, err := storage.UserDB.Exec(`INSERT INTO othercs (session_id, birth_date, birth_time, gender, sizhu, gua_name, yuan_tang, huang_ji, tiaowen_nos, result_json, ip_hash)
		VALUES ('sess-1','2000-01-01','08:00','男','{"nian":"己卯"}','乾为天','1','9615','[1]','{"g":1}','h')`); err != nil {
		t.Fatal(err)
	}

	// ---- 管理端
	code, out = f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	if code != 200 {
		t.Fatalf("管理员登录: %d", code)
	}
	atok := dataOf(out)["token"].(string)

	code, out = f.call("GET", "/api/admin/records/user?limit=2", atok, "")
	ul, _ := out["data"].([]any)
	if code != 200 || out["count"] != float64(4) || len(ul) != 2 {
		t.Fatalf("管理端用户记录: %d count=%v len=%d", code, out["count"], len(ul))
	}
	u0 := ul[0].(map[string]any)
	if keysOf(u0) != "birth_date,birth_time,created_at,gender,gua_name,huang_ji,id,result_json,sizhu,tiaowen_nos,username,yuan_tang" {
		t.Errorf("管理端用户记录键集合: %s", keysOf(u0))
	}
	var sawNos bool
	for _, it := range ul {
		if nos, ok := it.(map[string]any)["tiaowen_nos"].([]any); ok && len(nos) == 2 {
			sawNos = true
		}
	}
	if !sawNos {
		t.Errorf("管理端 tiaowen_nos 应为 int 数组")
	}

	code, out = f.call("GET", "/api/admin/records/guest", atok, "")
	gl, _ := out["data"].([]any)
	if code != 200 || out["count"] != float64(1) || len(gl) != 1 {
		t.Fatalf("管理端游客记录: %d %v", code, out)
	}
	g0 := gl[0].(map[string]any)
	if keysOf(g0) != "birth_date,birth_time,created_at,gender,gua_name,huang_ji,id,result_json,session_id,sizhu,yuan_tang" {
		t.Errorf("游客记录键集合: %s", keysOf(g0))
	}
	if g0["session_id"] != "sess-1" || g0["gua_name"] != "乾为天" {
		t.Errorf("游客记录取值: %v", g0)
	}
	if rj, _ := g0["result_json"].(map[string]any); rj["g"] != float64(1) {
		t.Errorf("游客 result_json: %v", g0["result_json"])
	}

	// 普通用户不得访问管理端
	if code, _ := f.call("GET", "/api/admin/records/user", alice, ""); code != 403 {
		t.Errorf("用户访问管理端应 403，实际 %d", code)
	}
}
