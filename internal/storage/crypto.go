package storage

import (
	"crypto/aes"
	"crypto/cipher"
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
	jwt.RegisteredClaims
}

// GenerateToken 生成签名 Token
func GenerateToken(userId int64, username, userType, role, permissions string) (string, error) {
	if len(jwtSecretKey) < 32 {
		return "", errors.New("JWT secret is not configured")
	}
	claims := CustomClaims{
		UserId:      userId,
		Username:    username,
		Type:        userType,
		Role:        role,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecretKey)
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
