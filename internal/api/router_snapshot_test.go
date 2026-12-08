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
)

// 路由快照：每条路由的 方法 + 路径 + 处理函数，以及“不带令牌访问”的状态码。
// 状态码把中间件挂载（登录/管理员/超管分组）固化下来：拆分、搬动路由文件时，任何一条路由换了分组，
// 未登录响应就会从 401 变成别的数字，测试立即失败。
// 有意修改路由时：UPDATE_GOLDEN=1 go test ./internal/api -run TestRouteSnapshot ，并在提交里说明原因。
func TestRouteSnapshot(t *testing.T) {
	opts := DefaultRouterOptions()
	opts.CalculationRateLimit = 1000000 // 避免限流影响状态码
	opts.CalculationRateWindow = time.Hour
	r := SetupRouterWithOptions("", opts)

	var lines []string
	for _, rt := range r.Routes() {
		if !strings.HasPrefix(rt.Path, "/api/") && rt.Path != "/health" {
			continue
		}
		path := rt.Path
		for _, p := range []string{":id", ":no", ":key", ":name", ":db", ":table"} {
			path = strings.ReplaceAll(path, p, "1")
		}
		req := httptest.NewRequest(rt.Method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		func() {
			defer func() { recover() }()
			r.ServeHTTP(w, req)
		}()
		handler := rt.Handler[strings.LastIndex(rt.Handler, ".")+1:]
		lines = append(lines, fmt.Sprintf("%-6s %-42s %-28s 未登录=%d", rt.Method, rt.Path, handler, w.Code))
	}
	sort.Strings(lines)
	got := strings.Join(lines, "\n") + "\n"

	const golden = "testdata/routes.golden"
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
		t.Errorf("路由快照不一致。\n--- 期望\n%s\n--- 实际\n%s", want, got)
	}
	_ = http.StatusOK
}
