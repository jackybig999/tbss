package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// 路由门禁快照（补 TestRouteSnapshot 看不到的两件事）：
//  1. 普通管理员（manager）访问每条 /api/admin/ 路由是被拦成 403（超管专属）还是放行——超管分组里误挪进/挪出一条路由都会翻转；
//  2. 每条路由是否挂了限流（测算限流或登录类限流）：用限额 1 的新路由器连发两次，第二次 429 即挂了限流。
//
// 有意修改时：UPDATE_GOLDEN=1 go test ./internal/api -run TestRouteGateSnapshot ，并在提交里说明原因。
func TestRouteGateSnapshot(t *testing.T) {
	f := newSuperFixture(t)
	limited := func(method, path string) bool {
		opts := DefaultRouterOptions()
		opts.CalculationRateLimit = 1
		opts.CalculationRateWindow = time.Hour
		opts.LookupRateLimit = 1
		opts.AuthRateLimit = 1
		opts.AuthRateWindow = time.Hour
		r := SetupRouterWithOptions("", opts)
		var last int
		for i := 0; i < 2; i++ {
			req := httptest.NewRequest(method, path, strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			func() {
				defer func() {
					if e := recover(); e != nil {
						t.Errorf("%s %s 处理函数 panic: %v", method, path, e)
					}
				}()
				r.ServeHTTP(w, req)
			}()
			last = w.Code
		}
		return last == http.StatusTooManyRequests
	}

	var lines []string
	for _, rt := range f.router.(*gin.Engine).Routes() {
		if !strings.HasPrefix(rt.Path, "/api/") {
			continue
		}
		path := rt.Path
		for _, p := range []string{":id", ":no", ":key", ":name", ":db", ":table"} {
			path = strings.ReplaceAll(path, p, "1")
		}
		mgr := "-"
		if strings.HasPrefix(rt.Path, "/api/admin/") {
			code, _ := f.do(rt.Method, path, "manager", "{}")
			mgr = "放行"
			if code == http.StatusForbidden {
				mgr = "403"
			}
		}
		lim := "否"
		if limited(rt.Method, path) {
			lim = "是"
		}
		lines = append(lines, fmt.Sprintf("%-6s %-42s 普通管理员=%-4s 限流=%s", rt.Method, rt.Path, mgr, lim))
	}
	sort.Strings(lines)
	got := strings.Join(lines, "\n") + "\n"

	const golden = "testdata/route_gates.golden"
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Skip("已更新快照")
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("缺少快照 %s：%v", golden, err)
	}
	if string(want) != got {
		t.Errorf("路由门禁快照不一致。\n--- 期望\n%s\n--- 实际\n%s", want, got)
	}
}
