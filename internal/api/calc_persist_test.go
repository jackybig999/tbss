package api

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tbgo/internal/storage"
)

// callWithHeaders 与 call 相同，另可附加请求头。
func (f *fullFixture) callWithHeaders(method, path, token, body string, headers map[string]string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	b, _ := io.ReadAll(w.Body)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return w.Code, out
}

// waitCount 轮询（异步落库）直到 SQL 的计数结果为 want 或超时。
func waitCount(t *testing.T, want int, query string, args ...any) {
	t.Helper()
	var n int
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if err := storage.UserDB.QueryRow(query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == want {
			return
		}
	}
	t.Fatalf("%s：期望 %d 行，实际 %d", query, want, n)
}

// 排盘/考刻的异步落库特征测试：登录用户→usercs，游客→othercs（带会话 id 与 IP 哈希），
// 考刻→calibration_records。把这三处写入迁入 storage 前后，落库的列值必须一致。
func TestCalcAsyncPersistenceCharacterization(t *testing.T) {
	f := newFullFixture(t)
	code, out := f.call("POST", "/api/auth/user/register", "",
		`{"username":"carol","password":"pw-carol-123","email":"carol@x.co","birth_date":"1990-05-15","gender":"女"}`)
	if code != 200 {
		t.Fatalf("注册: %d %v", code, out)
	}
	tok := dataOf(out)["token"].(string)
	calc := `{"year":1990,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","age":30}`

	// ---- 登录用户 → usercs
	if code, out := f.call("POST", "/api/calculate", tok, calc); code != 200 {
		t.Fatalf("登录用户排盘: %d %v", code, out)
	}
	waitCount(t, 1, `SELECT COUNT(*) FROM usercs WHERE username = 'carol'`)
	var date, tm, gender, sizhu, gua, nos, res string
	var yt, hj int64
	if err := storage.UserDB.QueryRow(`SELECT birth_date, birth_time, gender, sizhu, gua_name, yuan_tang, huang_ji, tiaowen_nos, result_json
		FROM usercs WHERE username = 'carol'`).Scan(&date, &tm, &gender, &sizhu, &gua, &yt, &hj, &nos, &res); err != nil {
		t.Fatal(err)
	}
	if date != "1990-05-15" || tm != "12:30" || gender != "男" || gua == "" || sizhu == "" || yt < 1 || hj < 1 {
		t.Errorf("usercs 列值: %s %s %s %q %q %d %d", date, tm, gender, sizhu, gua, yt, hj)
	}
	for name, v := range map[string]string{"tiaowen_nos": nos, "result_json": res} {
		if len(v) < 2 || v[0] != '{' {
			t.Errorf("%s 应为 JSON 对象: %q", name, v)
		}
	}
	waitCount(t, 0, `SELECT COUNT(*) FROM othercs`)

	// ---- 游客 → othercs（会话 id 取自请求头；ip_hash 为 16 位十六进制）
	if code, out := f.callWithHeaders("POST", "/api/calculate", "", calc, map[string]string{"x-session-id": "sess-xyz"}); code != 200 {
		t.Fatalf("游客排盘: %d %v", code, out)
	}
	waitCount(t, 1, `SELECT COUNT(*) FROM othercs WHERE session_id = 'sess-xyz'`)
	var ipHash string
	if err := storage.UserDB.QueryRow(`SELECT birth_date, birth_time, gender, gua_name, yuan_tang, huang_ji, ip_hash FROM othercs WHERE session_id = 'sess-xyz'`).
		Scan(&date, &tm, &gender, &gua, &yt, &hj, &ipHash); err != nil {
		t.Fatal(err)
	}
	if date != "1990-05-15" || tm != "12:30" || gua == "" || len(ipHash) != 16 {
		t.Errorf("othercs 列值: %s %s %q ip_hash=%q", date, tm, gua, ipHash)
	}
	waitCount(t, 1, `SELECT COUNT(*) FROM usercs`)

	// ---- 考刻 → calibration_records：带有效令牌记用户名，否则记 guest（路由保持公开）。
	cal := `{"year":1988,"month":6,"day":15,"hour":14,"minute":0,"gender":"男","fatherZodiac":"龙","motherZodiac":"鸡"}`
	if code, out := f.call("POST", "/api/calculation/calibrate", tok, cal); code != 200 {
		t.Fatalf("考刻应返回 200（database/mldata.db 已随仓库提交，不是夹具不可用）: %d %v", code, out)
	}
	if code, _ := f.call("POST", "/api/calculation/calibrate", "", cal); code != 200 {
		t.Fatalf("游客考刻: %d", code)
	}
	if code, _ := f.call("POST", "/api/calculation/calibrate", "garbage", cal); code != 200 {
		t.Fatalf("坏令牌按游客处理应 200，实际 %d", code)
	}
	waitCount(t, 2, `SELECT COUNT(*) FROM calibration_records WHERE user_id = 'guest'`)
	waitCount(t, 1, `SELECT COUNT(*) FROM calibration_records WHERE user_id = 'carol'`)

	// 管理员令牌不是用户：与排盘记录口径一致，只认 type=user，其余按 guest 记。
	code, out = f.call("POST", "/api/auth/admin/login", "", `{"username":"superadmin","password":"Admin-Init-1"}`)
	if code != 200 {
		t.Fatalf("管理员登录: %d", code)
	}
	if code, _ := f.call("POST", "/api/calculation/calibrate", dataOf(out)["token"].(string), cal); code != 200 {
		t.Fatalf("管理员考刻: %d", code)
	}
	waitCount(t, 3, `SELECT COUNT(*) FROM calibration_records WHERE user_id = 'guest'`)
	waitCount(t, 0, `SELECT COUNT(*) FROM calibration_records WHERE user_id = 'superadmin'`)
	var pt, created string
	var adj, conf float64
	if err := storage.UserDB.QueryRow(`SELECT precise_time, adjust_value, confidence, created_at FROM calibration_records LIMIT 1`).
		Scan(&pt, &adj, &conf, &created); err != nil {
		t.Fatal(err)
	}
	if _, err := time.Parse("2006-01-02T15:04:05.000Z", created); err != nil {
		t.Errorf("created_at 格式: %q", created)
	}
	if len(pt) < 2 || pt[0] != '{' {
		t.Errorf("precise_time 应为 JSON 对象: %q", pt)
	}
}

// callRaw 与 call 相同，但返回原始响应体（快照与逐字节对比用）。
func (f *fullFixture) callRaw(method, path, token, body string) (int, []byte) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	b, _ := io.ReadAll(w.Body)
	return w.Code, b
}
