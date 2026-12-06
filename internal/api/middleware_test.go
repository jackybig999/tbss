package api

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestRequestBodyLimitMiddlewareRejectsOversizedBody(t *testing.T) {
	options := DefaultRouterOptions()
	options.RequestBodyLimitBytes = 8
	router := SetupRouterWithOptions("", options)
	request := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(strings.Repeat("x", 9)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("超限请求状态码 = %d，期望 %d", response.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestRequestBodyLimitReturns413ForChunkedBody(t *testing.T) {
	options := DefaultRouterOptions()
	options.RequestBodyLimitBytes = 8
	router := SetupRouterWithOptions("", options)
	request := httptest.NewRequest(http.MethodPost, "/api/calculate", nil)
	request.Body = io.NopCloser(strings.NewReader(`{"year":1988}`))
	request.ContentLength = -1
	request.Header.Set("Transfer-Encoding", "chunked")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("分块超限请求状态码 = %d，期望 %d；响应=%s", response.Code, http.StatusRequestEntityTooLarge, response.Body.String())
	}
}

func TestCalculationRateLimitReturnsRetryAfter(t *testing.T) {
	options := DefaultRouterOptions()
	options.CalculationRateLimit = 1
	options.CalculationRateWindow = time.Minute
	router := SetupRouterWithOptions("", options)
	call := func() *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(`{}`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	if response := call(); response.Code != http.StatusBadRequest {
		t.Fatalf("首个测算请求状态码 = %d，期望 %d", response.Code, http.StatusBadRequest)
	}
	response := call()
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("超限测算请求状态码 = %d，期望 %d", response.Code, http.StatusTooManyRequests)
	}
	if response.Header().Get("Retry-After") == "" {
		t.Fatal("超限响应缺少 Retry-After")
	}
}

func TestCORSAllowsOnlyConfiguredOrigins(t *testing.T) {
	options := DefaultRouterOptions()
	options.CORSAllowedOrigins = []string{"https://app.example"}
	router := SetupRouterWithOptions("", options)
	request := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Header.Set("Origin", origin)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	allowed := request("https://app.example")
	if got := allowed.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example" {
		t.Fatalf("允许来源响应头 = %q", got)
	}
	if got := allowed.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("Bearer JWT API 不应允许跨域凭据，响应头为 %q", got)
	}
	if got := request("https://untrusted.example").Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("未配置来源不应获得跨域许可，响应头为 %q", got)
	}
}

func TestEmbeddedIndexRootDoesNotRedirect(t *testing.T) {
	embedded := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("home")},
	}
	router := SetupRouterWithOptions("", DefaultRouterOptions(), fs.FS(embedded))
	for _, path := range []string{"/", "/unknown-route"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Errorf("嵌入式首页 %s 状态码 = %d，期望 %d", path, response.Code, http.StatusOK)
		}
		if strings.TrimSpace(response.Body.String()) != "home" {
			t.Errorf("嵌入式首页 %s 内容 = %q", path, response.Body.String())
		}
	}
}
