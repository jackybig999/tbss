package api

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"tbgo/internal/storage"
)

func TestRefreshToken(t *testing.T) {
	f := newSuperFixture(t)
	f.tokens["garbage"] = "not-a-token"

	// 正常续期：拿到新令牌，且新令牌可用
	code, out := f.do("POST", "/api/auth/refresh", "super", "")
	if code != 200 {
		t.Fatalf("有效超管续期: %d %v", code, out)
	}
	newTok, _ := out["data"].(map[string]any)["token"].(string)
	if newTok == "" {
		t.Fatalf("没有返回新令牌: %v", out)
	}
	claims, err := storage.VerifyToken(newTok)
	if err != nil || claims.Role != "super" || claims.Type != "admin" || claims.AuthTime == 0 {
		t.Fatalf("新令牌不对: %+v err=%v", claims, err)
	}
	f.tokens["renewed"] = newTok
	if code, _ := f.do("GET", "/api/admin/admins", "renewed", ""); code != 200 {
		t.Errorf("续期后的令牌访问超管接口: %d", code)
	}

	// 库里已被降级：令牌说 super、库里是 manager——新令牌必须按库里的角色签发，因而进不了超管接口
	code, out = f.do("POST", "/api/auth/refresh", "stale-super", "")
	if code != 200 {
		t.Fatalf("降级账号续期: %d %v", code, out)
	}
	f.tokens["downgraded"], _ = out["data"].(map[string]any)["token"].(string)
	if c, _ := storage.VerifyToken(f.tokens["downgraded"]); c == nil || c.Role != "manager" {
		t.Errorf("新令牌应按库里角色 manager 签发: %+v", c)
	}
	if code, _ := f.do("GET", "/api/admin/admins", "downgraded", ""); code != 403 {
		t.Errorf("降级后续期的令牌访问超管接口: %d，期望 403", code)
	}

	// 被停用的账号、没有令牌、乱写的令牌：都拿不到新令牌
	for _, who := range []string{"inactive", "", "garbage"} {
		code, out := f.do("POST", "/api/auth/refresh", who, "")
		if code != 401 {
			t.Errorf("%q 续期应 401，实际 %d", who, code)
		}
		if _, has := out["data"]; has {
			t.Errorf("%q 失败响应不应带 data", who)
		}
	}

	// 令牌里的用户名与库里不符（id 被复用等）：拒绝
	other, err := storage.GenerateToken(2, "someone-else", "admin", "manager", "", f.hash)
	if err != nil {
		t.Fatal(err)
	}
	f.tokens["mismatch"] = other
	if code, _ := f.do("POST", "/api/auth/refresh", "mismatch", ""); code != 401 {
		t.Errorf("用户名不符应 401，实际 %d", code)
	}

	// 非法类型
	bad, _ := storage.GenerateToken(1, "superadmin", "weird", "super", "", f.hash)
	f.tokens["weird"] = bad
	if code, _ := f.do("POST", "/api/auth/refresh", "weird", ""); code != 401 {
		t.Errorf("未知令牌类型应 401，实际 %d", code)
	}

	// 用户令牌：库里有该用户则续期成功；用户名不符（同 id 另一人）则拒绝
	code, out = f.do("POST", "/api/auth/refresh", "user", "")
	if code != 200 {
		t.Fatalf("有效用户续期: %d %v", code, out)
	}
	if c, err := storage.VerifyToken(out["data"].(map[string]any)["token"].(string)); err != nil || c.Type != "user" || c.Role != "user" {
		t.Errorf("用户新令牌不对: %+v %v", c, err)
	}
	impostor, _ := storage.GenerateToken(9, "not-someuser", "user", "user", "", f.hash)
	f.tokens["impostor"] = impostor
	if code, _ := f.do("POST", "/api/auth/refresh", "impostor", ""); code != 401 {
		t.Errorf("用户名不符的用户令牌应 401，实际 %d", code)
	}
	gone, _ := storage.GenerateToken(77, "ghost", "user", "user", "", f.hash)
	f.tokens["ghost"] = gone
	if code, _ := f.do("POST", "/api/auth/refresh", "ghost", ""); code != 401 {
		t.Errorf("库里不存在的用户应 401，实际 %d", code)
	}

	// 篡改 payload（把 AuthTime 改到更晚以延寿）：签名失效，必须 401
	parts := strings.Split(f.tokens["super"], ".")
	raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	m["authTime"] = float64(time.Now().Add(48 * time.Hour).Unix())
	forged, _ := json.Marshal(m)
	f.tokens["forged"] = parts[0] + "." + base64.RawURLEncoding.EncodeToString(forged) + "." + parts[2]
	if code, _ := f.do("POST", "/api/auth/refresh", "forged", ""); code != 401 {
		t.Errorf("篡改 AuthTime 的令牌应 401，实际 %d", code)
	}
}
