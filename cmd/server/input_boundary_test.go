package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"tbgo/internal/api"

	"github.com/gin-gonic/gin"
)

func routerOptionsForBoundaryTest() api.RouterOptions {
	o := api.DefaultRouterOptions()
	o.CalculationRateLimit = 1000 // 本测试连续发多次请求，避开默认 15 次/窗口 的限流
	return o
}

// 入参校验的正向边界：通过校验的输入必须真能跑完整条引擎链（不能 panic，也不能返回 500）。
// 反向（非法输入 → 400）见 internal/api/calc_validate_test.go。
func TestCalculateAcceptedBoundariesRunEngine(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouterWithOptions(filepath.Join("public"), routerOptionsForBoundaryTest())

	post := func(body string) (int, string) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/calculate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	ok := []struct{ name, body string }{
		{"年份上限+最大岁数", `{"year":3000,"month":12,"day":31,"hour":23,"minute":59,"gender":"女","age":150}`},
		{"年份下限", `{"year":1000,"month":1,"day":1,"hour":0,"minute":0,"gender":"男"}`},
		{"儒略历闰日", `{"year":1500,"month":2,"day":29,"hour":12,"minute":0,"gender":"男"}`},
		{"改历前一天", `{"year":1582,"month":10,"day":4,"hour":12,"minute":0,"gender":"男"}`},
		{"改历后首日", `{"year":1582,"month":10,"day":15,"hour":12,"minute":0,"gender":"女"}`},
		{"闰日", `{"year":2000,"month":2,"day":29,"hour":12,"minute":0,"gender":"男","age":150}`},
	}
	for _, c := range ok {
		if code, body := post(c.body); code != 200 {
			t.Errorf("%s: 期望 200，实际 %d：%.200s", c.name, code, body)
		}
	}
	if code, _ := post(`{"year":1582,"month":10,"day":10,"hour":12,"minute":0,"gender":"男"}`); code != 400 {
		t.Errorf("1582-10-10 不存在，期望 400，实际 %d", code)
	}
	// 在极端输入之后引擎仍可用（不被 lunar-go 的全局锁卡死）。
	if code, body := post(`{"year":1990,"month":5,"day":15,"hour":12,"minute":30,"gender":"男","age":35}`); code != 200 {
		t.Errorf("极端输入之后正常排盘失败: %d %.200s", code, body)
	}

	// /calculation/huangji（GET）同样走统一校验。
	get := func(url string) int {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", url, nil)
		r.ServeHTTP(w, req)
		return w.Code
	}
	if code := get("/api/calculation/huangji?year=3000&month=12&day=31&hour=23&minute=59&age=150"); code != 200 {
		t.Errorf("huangji 上限输入: 期望 200，实际 %d", code)
	}
	if code := get("/api/calculation/huangji?year=1582&month=10&day=10"); code != 400 {
		t.Errorf("huangji 改历缺失日: 期望 400，实际 %d", code)
	}
}
