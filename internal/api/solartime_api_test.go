package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newTestContext(w *httptest.ResponseRecorder, body string) (*gin.Context, *gin.Engine) {
	gin.SetMode(gin.TestMode)
	c, e := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, e
}

// 不连库的轻量夹具：只验证真太阳时换算与响应字段，所以直接调用解析函数。
func solarReq(t *testing.T, body string) (*CalcRequest, error) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := newTestContext(w, body)
	return parseCalcRequest(c)
}

func TestResolveBirthTimeWithPlace(t *testing.T) {
	// 北京 2026-05-15 12:30：真太阳时比钟表早约 10.7 分钟，仍是午时，日期不变
	req, err := solarReq(t, `{"year":2026,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","placeId":"beijing"}`)
	if err != nil {
		t.Fatal(err)
	}
	s := req.Solar
	if s == nil || !s.Applied || s.PlaceName != "北京" || s.Clock != "2026-05-15 12:30" {
		t.Fatalf("换算结果不对: %+v", s)
	}
	if s.TotalSec > -9*60 || s.TotalSec < -13*60 {
		t.Errorf("北京 5 月中旬真太阳时差 %.1f 分，期望约 -10.7", s.TotalSec/60)
	}
	if req.Hour != 12 || req.Minute != 19 || req.Day != 15 {
		t.Errorf("排盘用时间应是真太阳时 12:19，实际 %d:%02d 日%d", req.Hour, req.Minute, req.Day)
	}
}

func TestResolveBirthTimeRollsToNextDayZi(t *testing.T) {
	// 11 月初均时差 +16 分：钟表 22:50（东经 120）→ 真太阳时 23:06 → 第二天子时
	req, err := solarReq(t, `{"year":2023,"month":11,"day":3,"hour":22,"minute":50,"gender":"男","longitude":120,"timezone":"Asia/Shanghai"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !req.Solar.RolledToNextDay || req.Day != 4 || req.Hour != 0 {
		t.Errorf("应进位到 11-04 0 时: %+v day=%d hour=%d", req.Solar, req.Day, req.Hour)
	}
	// 不给出生地：按钟表时间，23 时同样起算第二天子时（口径一致）
	req, err = solarReq(t, `{"year":2023,"month":6,"day":3,"hour":23,"minute":10,"gender":"男"}`)
	if err != nil {
		t.Fatal(err)
	}
	if req.Solar.Applied || !req.Solar.RolledToNextDay || req.Day != 4 || req.Hour != 0 {
		t.Errorf("无出生地时 23 点应进位且 applied=false: %+v", req.Solar)
	}
}

func TestResolveBirthTimeRejects(t *testing.T) {
	for name, body := range map[string]string{
		"未知出生地": `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","placeId":"atlantis"}`,
		"经度越界":  `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","longitude":181}`,
		"非法时区":  `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","longitude":120,"timezone":"../../etc/passwd"}`,
		"白名单外":  `{"year":2023,"month":6,"day":3,"hour":10,"minute":0,"gender":"男","longitude":120,"timezone":"UTC"}`,
	} {
		if _, err := solarReq(t, body); err == nil {
			t.Errorf("%s 应被拒绝", name)
		}
	}
	// placeId=none 等同不修正
	req, err := solarReq(t, `{"year":2023,"month":6,"day":3,"hour":10,"minute":5,"gender":"男","placeId":"none"}`)
	if err != nil || req.Solar.Applied || req.Hour != 10 || req.Minute != 5 {
		t.Errorf("placeId=none 应原样排盘: %+v %v", req.Solar, err)
	}
}

func TestCalendarEndpoints(t *testing.T) {
	r := SetupRouterWithOptions("", DefaultRouterOptions())
	get := func(path string) (int, map[string]any) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	code, out := get("/api/calendar/places")
	places, _ := out["data"].(map[string]any)["places"].([]any)
	if code != 200 || len(places) < 50 {
		t.Fatalf("places: %d, %d 条", code, len(places))
	}
	code, out = get("/api/calendar/info?year=2023&month=4&day=1")
	text, _ := out["data"].(map[string]any)["text"].(string)
	if code != 200 || !strings.Contains(text, "闰2月") || !strings.Contains(text, "正是闰月") {
		t.Errorf("2023-04-01 应提示闰2月且正在闰月内: %d %s", code, text)
	}
	for _, bad := range []string{"/api/calendar/info?year=abc&month=1&day=1", "/api/calendar/info?year=5000&month=1&day=1", "/api/calendar/info?year=2023&month=2&day=30", "/api/calendar/info"} {
		if code, _ := get(bad); code != http.StatusBadRequest {
			t.Errorf("%s 应 400，实际 %d", bad, code)
		}
	}
}
