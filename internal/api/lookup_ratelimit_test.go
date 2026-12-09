package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 出生地表、农历/闰月提示每次改日期都会请求，必须与测算额度分开计数：
// 查询再多也不能让随后的测算被 429；测算自己超额仍会 429。
func TestCalendarLookupsDoNotConsumeCalculationBudget(t *testing.T) {
	opts := DefaultRouterOptions()
	opts.CalculationRateLimit = 2
	opts.LookupRateLimit = 50
	opts.CalculationRateWindow = time.Hour
	r := SetupRouterWithOptions("", opts)

	do := func(method, path string) int {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "198.51.100.20:4000"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	for i := 0; i < 20; i++ {
		if c := do(http.MethodGet, "/api/calendar/info?year=1990&month=5&day=15"); c != http.StatusOK {
			t.Fatalf("第 %d 次日历查询应 200，实际 %d", i+1, c)
		}
	}
	for i := 0; i < 2; i++ {
		if c := do(http.MethodPost, "/api/calculation/result"); c == http.StatusTooManyRequests {
			t.Fatalf("测算第 %d 次不应被限流（日历查询不占测算额度）", i+1)
		}
	}
	if c := do(http.MethodPost, "/api/calculation/result"); c != http.StatusTooManyRequests {
		t.Fatalf("测算第 3 次应 429，实际 %d", c)
	}
}
