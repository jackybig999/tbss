package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 登录、注册、改密按 IP 限流：超过限额回 429，换一个 IP 不受影响；限流不波及测算接口。
func TestAuthEndpointsRateLimitedPerIP(t *testing.T) {
	opts := DefaultRouterOptions()
	opts.AuthRateLimit = 3
	opts.AuthRateWindow = time.Hour
	r := SetupRouterWithOptions("", opts)

	post := func(path, ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"username":"nobody","password":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":5555"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	for i := 0; i < 3; i++ {
		if w := post("/api/auth/admin/login", "198.51.100.7"); w.Code == http.StatusTooManyRequests {
			t.Fatalf("第 %d 次不应被限流", i+1)
		}
	}
	// 管理员登录与用户登录共用同一个额度
	w := post("/api/auth/user/login", "198.51.100.7")
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Fatalf("超额应 429 并带 Retry-After，实际 %d %v", w.Code, w.Header())
	}
	if !strings.Contains(w.Body.String(), "RATE_LIMITED") {
		t.Fatalf("响应应含 RATE_LIMITED：%s", w.Body.String())
	}
	if w := post("/api/auth/admin/login", "198.51.100.8"); w.Code == http.StatusTooManyRequests {
		t.Fatal("其他 IP 不应受影响")
	}
}
