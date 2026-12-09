package storage

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func jwtTime(t time.Time) *jwt.NumericDate { return jwt.NewNumericDate(t) }

func withClock(t *testing.T, now time.Time) {
	t.Helper()
	old := nowFunc
	nowFunc = func() time.Time { return now }
	t.Cleanup(func() { nowFunc = old })
}

func setSecret(t *testing.T) {
	t.Helper()
	if err := SetJWTSecret(strings.Repeat("s", 32)); err != nil {
		t.Fatal(err)
	}
}

// 新令牌的有效期就是空闲时限：后台 5 分钟、用户 15 分钟。
func TestTokenTTLIsIdleLimit(t *testing.T) {
	setSecret(t)
	for _, c := range []struct {
		typ string
		ttl time.Duration
	}{{"admin", 5*time.Minute + RefreshGrace}, {"user", 15*time.Minute + RefreshGrace}} {
		tok, err := GenerateToken(1, "u", c.typ, "x", "", "")
		if err != nil {
			t.Fatal(err)
		}
		claims, err := VerifyToken(tok)
		if err != nil {
			t.Fatal(err)
		}
		got := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
		if got < c.ttl-2*time.Second || got > c.ttl+2*time.Second {
			t.Errorf("%s 令牌有效期 %v，期望约 %v", c.typ, got, c.ttl)
		}
		if claims.AuthTime == 0 {
			t.Errorf("%s 令牌缺少 AuthTime", c.typ)
		}
	}
}

// 续期顺延一个空闲时限，但不超过登录起 24 小时；到点后必须重新登录。
func TestRefreshExtendsButCapsAtMaxLifetime(t *testing.T) {
	setSecret(t)
	login := time.Now().Add(-23*time.Hour - 58*time.Minute)
	withClock(t, login)
	tok, err := GenerateToken(1, "u", "admin", "super", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// 这个令牌按“过去的时间”签发，真实时钟下已过期，所以直接构造 claims 来续期。
	claims := &CustomClaims{UserId: 1, Username: "u", Type: "admin", AuthTime: login.Unix()}
	_ = tok

	withClock(t, login.Add(23*time.Hour+58*time.Minute)) // 现在：距登录 23h58m
	fresh, err := RefreshToken(claims, "super", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyToken(fresh)
	if err != nil {
		t.Fatalf("续期令牌应当有效: %v", err)
	}
	limit := login.Add(MaxSessionLifetime)
	if got.ExpiresAt.Time.After(limit.Add(time.Second)) {
		t.Errorf("续期令牌过期时间 %v 超过总寿命上限 %v", got.ExpiresAt.Time, limit)
	}
	if got.AuthTime != login.Unix() {
		t.Errorf("续期不应改 AuthTime: %d != %d", got.AuthTime, login.Unix())
	}

	withClock(t, login.Add(MaxSessionLifetime)) // 刚好满 24 小时
	if _, err := RefreshToken(claims, "super", ""); !errors.Is(err, ErrSessionTooOld) {
		t.Errorf("满 24 小时后应拒绝续期，实际 %v", err)
	}
}

// 没有 AuthTime 的旧令牌按 IssuedAt 计总寿命。
func TestRefreshLegacyTokenUsesIssuedAt(t *testing.T) {
	setSecret(t)
	old := time.Now().Add(-25 * time.Hour)
	claims := &CustomClaims{UserId: 1, Username: "u", Type: "user"}
	claims.IssuedAt = jwtTime(old)
	if _, err := RefreshToken(claims, "user", ""); !errors.Is(err, ErrSessionTooOld) {
		t.Errorf("旧令牌签发已超 24 小时应拒绝，实际 %v", err)
	}
	claims.IssuedAt = jwtTime(time.Now().Add(-time.Hour))
	if _, err := RefreshToken(claims, "user", ""); err != nil {
		t.Errorf("1 小时前签发的旧令牌应可续期: %v", err)
	}
}

// 过期令牌（超过空闲时限没续期）服务端必须拒绝。
func TestIdleExpiredTokenRejected(t *testing.T) {
	setSecret(t)
	withClock(t, time.Now().Add(-7*time.Minute)) // 7 分钟前签发的后台令牌，有效期 5 分钟 + 1 分钟余量
	tok, err := GenerateToken(1, "u", "admin", "super", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyToken(tok); err == nil {
		t.Error("空闲超过 6 分钟的后台令牌应已失效")
	}
	withClock(t, time.Now().Add(-4*time.Minute))
	tok, _ = GenerateToken(1, "u", "admin", "super", "", "")
	if _, err := VerifyToken(tok); err != nil {
		t.Errorf("4 分钟前签发的后台令牌应仍有效: %v", err)
	}
}

func TestPasswordFingerprintBindsTokenToPassword(t *testing.T) {
	if err := SetJWTSecret(strings.Repeat("s", 32)); err != nil {
		t.Fatal(err)
	}
	h1, h2 := "$2a$10$aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "$2a$10$bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	fp1, fp2 := PasswordFingerprint(h1), PasswordFingerprint(h2)
	if fp1 == "" || fp1 == fp2 || len(fp1) != 16 {
		t.Fatalf("指纹应非空、随哈希变化、16 位十六进制: %q %q", fp1, fp2)
	}
	if strings.Contains(h1, fp1) || PasswordFingerprint("") != "" {
		t.Errorf("指纹不得包含哈希片段；空哈希应得空指纹")
	}
	tok, err := GenerateToken(1, "u", "user", "user", "", h1)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := VerifyToken(tok)
	if err != nil || claims.PwFp != fp1 {
		t.Fatalf("令牌应带密码指纹: %+v %v", claims, err)
	}
	// 续期把指纹原样带到新令牌（调用方负责先与库里比对）
	renewed, err := RefreshToken(claims, "user", "")
	if err != nil {
		t.Fatal(err)
	}
	if c2, _ := VerifyToken(renewed); c2 == nil || c2.PwFp != fp1 {
		t.Errorf("续期后的令牌应保留密码指纹: %+v", c2)
	}
	// 不给哈希签出的令牌没有指纹
	bare, _ := GenerateToken(1, "u", "user", "user", "", "")
	if c3, _ := VerifyToken(bare); c3 == nil || c3.PwFp != "" {
		t.Errorf("未提供密码哈希的令牌不应带指纹: %+v", c3)
	}
}
