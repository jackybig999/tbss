package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecretKey []byte

// SetJWTSecret 设置 JWT 秘钥
func SetJWTSecret(secret string) error {
	if len(secret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}
	jwtSecretKey = []byte(secret)
	return nil
}

// CustomClaims JWT 声明体
type CustomClaims struct {
	UserId      int64  `json:"userId"`
	Username    string `json:"username"`
	Type        string `json:"type"` // "user" 或 "admin"
	Role        string `json:"role"` // "super", "admin", "user"
	Permissions string `json:"permissions,omitempty"`
	// AuthTime 是本次会话最初登录的 Unix 秒；续期不改它，用来封顶总寿命。旧令牌没有该字段时按 IssuedAt 算。
	AuthTime int64 `json:"authTime,omitempty"`
	// PwFp 是签发时账号密码哈希的指纹（见 PasswordFingerprint）。续期时回库比对：改过密码后指纹变化，
	// 旧令牌不能再续期，最多再撑一个空闲时限就失效。没有该字段的令牌不能续期。
	PwFp string `json:"pwfp,omitempty"`
	jwt.RegisteredClaims
}

// 滑动会话：令牌有效期就是“空闲时限”，前端有操作时调用 /auth/refresh 续期；
// 超过空闲时限没有续期，令牌在服务端就失效（不依赖前端定时器）。总寿命另设上限。
const (
	AdminIdleTTL       = 5 * time.Minute
	UserIdleTTL        = 15 * time.Minute
	MaxSessionLifetime = 24 * time.Hour
	// RefreshGrace 是令牌在空闲时限之外多留的余量：前端有操作时每分钟才续期一次，
	// 令牌从“最后一次续期”起算，不留余量的话服务端会比前端早最多一分钟判定空闲。
	RefreshGrace = time.Minute
)

// ErrSessionTooOld 会话从登录起已超过 MaxSessionLifetime，必须重新登录。
var ErrSessionTooOld = errors.New("session exceeded maximum lifetime")

var nowFunc = time.Now // 测试可替换

func idleTTL(userType string) time.Duration {
	if userType == "admin" {
		return AdminIdleTTL
	}
	return UserIdleTTL
}

// PasswordFingerprint 密码哈希的短指纹（SHA-256 前 8 字节的十六进制）。只用来判断“密码是否变过”，
// 不能还原出哈希。空哈希返回空串。
func PasswordFingerprint(passwordHash string) string {
	if passwordHash == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(passwordHash))
	return hex.EncodeToString(sum[:8])
}

func signClaims(userId int64, username, userType, role, permissions, pwFp string, authTime, now time.Time) (string, error) {
	if len(jwtSecretKey) < 32 {
		return "", errors.New("JWT secret is not configured")
	}
	exp := now.Add(idleTTL(userType) + RefreshGrace)
	if limit := authTime.Add(MaxSessionLifetime); exp.After(limit) {
		exp = limit
	}
	claims := CustomClaims{
		UserId:      userId,
		Username:    username,
		Type:        userType,
		Role:        role,
		Permissions: permissions,
		AuthTime:    authTime.Unix(),
		PwFp:        pwFp,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecretKey)
}

// RefreshToken 为仍有效的会话签发新令牌：有效期顺延一个空闲时限，但不超过登录起 24 小时。
// role / permissions 由调用方从数据库重新读取（账号被停用或改权限后立即生效）；
// 调用方还必须先确认 old.PwFp 与库里当前密码哈希的指纹一致，本函数把它原样带到新令牌上。
func RefreshToken(old *CustomClaims, role, permissions string) (string, error) {
	now := nowFunc()
	authTime := time.Unix(old.AuthTime, 0)
	if old.AuthTime == 0 && old.IssuedAt != nil {
		authTime = old.IssuedAt.Time
	}
	if !now.Before(authTime.Add(MaxSessionLifetime)) {
		return "", ErrSessionTooOld
	}
	return signClaims(old.UserId, old.Username, old.Type, role, permissions, old.PwFp, authTime, now)
}

// GenerateToken 生成签名 Token（新会话：空闲时限后台 5 分钟、用户 15 分钟，外加 1 分钟续期余量；需 /auth/refresh 续期）。
// passwordHash 是该账号当前的密码哈希，只取其指纹写进令牌；传空串得到的令牌不能续期。
func GenerateToken(userId int64, username, userType, role, permissions, passwordHash string) (string, error) {
	now := nowFunc()
	return signClaims(userId, username, userType, role, permissions, PasswordFingerprint(passwordHash), now, now)
}

// VerifyToken 验证 Token 并提取声明体
func VerifyToken(tokenString string) (*CustomClaims, error) {
	if len(jwtSecretKey) < 32 {
		return nil, errors.New("JWT secret is not configured")
	}
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecretKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

// HashPassword 生成 bcrypt 密码哈希
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	return string(bytes), err
}

// CheckPasswordHash 比对密码与哈希
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// DecryptAES AES 密文解密（支持 GCM 与 CBC 模式，保留解密能力）
func DecryptAES(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < aes.BlockSize {
		return nil, errors.New("ciphertext too short")
	}
	// GCM 模式解密
	aesGCM, err := cipher.NewGCM(block)
	if err == nil {
		nonceSize := aesGCM.NonceSize()
		if len(ciphertext) > nonceSize {
			nonce, cipherContent := ciphertext[:nonceSize], ciphertext[nonceSize:]
			plaintext, err := aesGCM.Open(nil, nonce, cipherContent, nil)
			if err == nil {
				return plaintext, nil
			}
		}
	}
	// CBC 模式备选解密
	iv := ciphertext[:aes.BlockSize]
	cipherData := ciphertext[aes.BlockSize:]
	if len(cipherData)%aes.BlockSize != 0 {
		return nil, errors.New("ciphertext is not a multiple of the block size")
	}
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(cipherData))
	mode.CryptBlocks(plaintext, cipherData)
	// 去除 PKCS7 padding
	if len(plaintext) > 0 {
		padding := int(plaintext[len(plaintext)-1])
		if padding > 0 && padding <= aes.BlockSize && padding <= len(plaintext) {
			return plaintext[:len(plaintext)-padding], nil
		}
	}
	return plaintext, nil
}
