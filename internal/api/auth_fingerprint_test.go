package api

import (
	"net/http/httptest"

	"context"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"testing"

	"tbgo/internal/storage"
)

// 鉴权中间件每次请求都回库比对密码指纹：改密后旧令牌立即失效（不再等空闲时限），缺指纹的令牌一律 401，
// 账号被删同样 401；令牌有效时放行。
func TestAuthMiddlewareChecksPasswordFingerprintEveryRequest(t *testing.T) {
	f := newSuperFixture(t)
	const path = "/api/admin/stats"
	if code, _ := f.do("GET", path, "manager", ""); code != http.StatusOK {
		t.Fatalf("有效令牌应放行: %d", code)
	}

	// 缺指纹的令牌（旧版本签发、或手工构造）
	bare, err := storage.GenerateToken(2, "manager01", "admin", "manager", "", "")
	if err != nil {
		t.Fatal(err)
	}
	f.tokens["bare"] = bare
	if code, out := f.do("GET", path, "bare", ""); code != http.StatusUnauthorized || !strings.Contains(out["error"].(string), "密码已变更") {
		t.Errorf("缺指纹的令牌应 401: %d %v", code, out)
	}

	// 改密码后，同一枚令牌立即 401
	newHash, err := storage.HashPassword("another-pw-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.SetPasswordHash(context.Background(), storage.KindAdmin, 2, newHash); err != nil {
		t.Fatal(err)
	}
	if code, out := f.do("GET", path, "manager", ""); code != http.StatusUnauthorized || !strings.Contains(out["error"].(string), "密码已变更") {
		t.Errorf("改密后旧令牌应立即 401: %d %v", code, out)
	}
	// 用新哈希重新签发的令牌可用
	fresh, _ := storage.GenerateToken(2, "manager01", "admin", "manager", "", newHash)
	f.tokens["fresh"] = fresh
	if code, _ := f.do("GET", path, "fresh", ""); code != http.StatusOK {
		t.Errorf("新令牌应放行: %d", code)
	}

	// 账号被删：令牌 401
	if _, err := storage.UserDB.Exec(`DELETE FROM admin WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	if code, out := f.do("GET", path, "fresh", ""); code != http.StatusUnauthorized || !strings.Contains(out["error"].(string), "账号不可用") {
		t.Errorf("账号被删后令牌应 401: %d %v", code, out)
	}

	// 用户端同理（/api/user/records 走 AuthMiddleware("user")）
	if code, _ := f.do("GET", "/api/user/records", "user", ""); code == http.StatusUnauthorized {
		t.Errorf("有效用户令牌不应 401: %d", code)
	}
	ub, _ := storage.GenerateToken(9, "someuser", "user", "user", "", "")
	f.tokens["ubare"] = ub
	if code, _ := f.do("GET", "/api/user/records", "ubare", ""); code != http.StatusUnauthorized {
		t.Errorf("缺指纹的用户令牌应 401: %d", code)
	}
}

// /api/auth/me 不经鉴权中间件，自己也要比对密码指纹：改密后旧令牌不能再读资料；
// 排盘记录的归属（optionalClaims）同理，旧令牌按游客处理。
func TestAuthMeAndOptionalClaimsCheckFingerprint(t *testing.T) {
	f := newSuperFixture(t)
	if code, _ := f.do("GET", "/api/auth/me", "manager", ""); code != http.StatusOK {
		t.Fatalf("有效令牌读资料应 200: %d", code)
	}
	newHash, _ := storage.HashPassword("another-pw-2")
	if err := storage.SetPasswordHash(context.Background(), storage.KindAdmin, 2, newHash); err != nil {
		t.Fatal(err)
	}
	if code, out := f.do("GET", "/api/auth/me", "manager", ""); code != http.StatusUnauthorized || !strings.Contains(out["error"].(string), "密码已变更") {
		t.Errorf("改密后旧令牌读资料应 401: %d %v", code, out)
	}
	// optionalClaims：有效令牌返回 claims，改密后的旧令牌返回 nil
	mk := func(tok string) *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/", nil)
		c.Request.Header.Set("Authorization", "Bearer "+tok)
		return c
	}
	if optionalClaims(mk(f.tokens["manager"])) != nil {
		t.Error("改密后的旧令牌不应再被当作登录用户")
	}
	fresh, _ := storage.GenerateToken(2, "manager01", "admin", "manager", "", newHash)
	if optionalClaims(mk(fresh)) == nil {
		t.Error("有效令牌应被识别")
	}
}
