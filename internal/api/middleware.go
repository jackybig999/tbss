package api

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"tbgo/internal/storage"
	"time"

	"github.com/gin-gonic/gin"
)

func respondRequestBodyTooLarge(c *gin.Context, err error) bool {
	var maxBytesErr *http.MaxBytesError
	if !errors.As(err, &maxBytesErr) {
		return false
	}
	c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
		"success": false,
		"code":    "REQUEST_TOO_LARGE",
		"error":   "请求体超过允许大小",
	})
	return true
}

const maxRateLimitClients = 4096

type rateLimitEntry struct {
	windowStart time.Time
	lastSeen    time.Time
	count       int
}

type ipRateLimiter struct {
	mu      sync.Mutex
	entries map[string]rateLimitEntry
	limit   int
	window  time.Duration
	message string
}

func newIPRateLimiter(limit int, window time.Duration) *ipRateLimiter {
	return &ipRateLimiter{
		entries: make(map[string]rateLimitEntry),
		limit:   limit,
		window:  window,
		message: "测算请求过于频繁，请稍后重试",
	}
}

// newLookupRateLimiter 历法辅助查询（出生地表、农历提示）专用，与测算额度分开计数。
func newLookupRateLimiter(limit int, window time.Duration) *ipRateLimiter {
	l := newIPRateLimiter(limit, window)
	l.message = "查询过于频繁，请稍后重试"
	return l
}

// newAuthRateLimiter 登录、注册、改密共用的按 IP 限流（防暴力猜密码），提示文案与测算限流区分。
func newAuthRateLimiter(limit int, window time.Duration) *ipRateLimiter {
	l := newIPRateLimiter(limit, window)
	l.message = "登录、注册或改密尝试过于频繁，请稍后重试"
	return l
}

func remoteIP(remoteAddr string) string {
	if ip, _, err := net.SplitHostPort(remoteAddr); err == nil {
		return ip
	}
	return remoteAddr
}

func (l *ipRateLimiter) Allow(ip string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.entries[ip]
	if !ok {
		if len(l.entries) >= maxRateLimitClients {
			var oldestIP string
			var oldest time.Time
			for candidate, candidateEntry := range l.entries {
				if oldestIP == "" || candidateEntry.lastSeen.Before(oldest) {
					oldestIP, oldest = candidate, candidateEntry.lastSeen
				}
			}
			delete(l.entries, oldestIP)
		}
		entry = rateLimitEntry{windowStart: now}
	} else if now.Sub(entry.windowStart) >= l.window || now.Before(entry.windowStart) {
		entry = rateLimitEntry{windowStart: now}
	}
	entry.lastSeen = now
	if entry.count >= l.limit {
		l.entries[ip] = entry
		return false, l.window - now.Sub(entry.windowStart)
	}
	entry.count++
	l.entries[ip] = entry
	return true, 0
}

func (l *ipRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := remoteIP(c.Request.RemoteAddr)
		allowed, retryAfter := l.Allow(ip, time.Now())
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", fmt.Sprintf("%d", seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"code":    "RATE_LIMITED",
				"error":   l.message,
			})
			return
		}
		c.Next()
	}
}

func RequestBodyLimitMiddleware(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limit <= 0 {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"success": false, "error": "请求体限制配置无效"})
			return
		}
		if c.Request.ContentLength > limit {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"success": false,
				"code":    "REQUEST_TOO_LARGE",
				"error":   "请求体超过允许大小",
			})
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

// CORSMiddleware 跨域中间件
func CORSMiddleware(allowedOrigins ...string) gin.HandlerFunc {
	allow := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		origin = strings.TrimSpace(origin)
		if origin != "" && origin != "*" {
			allow[origin] = struct{}{}
		}
	}
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Writer.Header().Add("Vary", "Origin")
		}
		if _, ok := allow[origin]; ok {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, x-session-id")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// gzipWriter 包装 gin.ResponseWriter 支持透明压缩
type gzipWriter struct {
	gin.ResponseWriter
	writer *gzip.Writer
}

func (g *gzipWriter) Write(data []byte) (int, error) {
	return g.writer.Write(data)
}

func (g *gzipWriter) WriteString(s string) (int, error) {
	return g.writer.Write([]byte(s))
}

var gzipPool = sync.Pool{
	New: func() interface{} {
		gz, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
		return gz
	},
}

// GzipMiddleware 极致带宽优化中间件，透明压缩大于 256 字节的响应
func GzipMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.Contains(c.Request.Header.Get("Accept-Encoding"), "gzip") ||
			strings.Contains(c.Request.Header.Get("Connection"), "Upgrade") ||
			strings.Contains(c.Request.Header.Get("Accept"), "text/event-stream") {
			c.Next()
			return
		}

		gz := gzipPool.Get().(*gzip.Writer)
		defer gzipPool.Put(gz)
		gz.Reset(c.Writer)

		c.Header("Content-Encoding", "gzip")
		c.Writer.Header().Add("Vary", "Accept-Encoding")

		gw := &gzipWriter{ResponseWriter: c.Writer, writer: gz}
		c.Writer = gw
		defer func() {
			gz.Close()
			c.Header("Content-Length", "")
		}()
		c.Next()
	}
}

// AuthMiddleware 严格隔离的权限校验中间件
// requiredType: "admin" 或 "user"
func AuthMiddleware(requiredType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "未授权：缺少 Authorization 头",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "未授权：Token 格式必须为 Bearer <token>",
			})
			return
		}

		claims, err := storage.VerifyToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "登录凭证已失效或过期，请重新登录",
			})
			return
		}

		// 严格区分端类型
		if requiredType == "admin" {
			if claims.Type != "admin" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"success": false,
					"error":   "权限不足：该端仅限管理人员访问",
				})
				return
			}
		} else if requiredType == "user" {
			// 用户端只认用户令牌。管理员令牌来自另一张表，id 与用户名各自编号，
			// 放行会让管理员令牌冒充同名或同 id 的用户读写记录、读取资料。
			if claims.Type != "user" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"success": false,
					"error":   "权限不足：非有效用户身份",
				})
				return
			}
		}

		// 每次请求都回库比对密码指纹：改过密码后，旧令牌（含被盗的）立即失效，不必等它过期；
		// 缺指纹的令牌一律 401。代价是每个受保护请求多一次主键查询（用户库连接池 1 个连接，查询很轻）。
		if err := checkTokenPasswordFingerprint(c.Request.Context(), claims); err != nil {
			respondTokenFingerprintError(c, err, "鉴权失败")
			return
		}

		c.Set("claims", claims)
		c.Next()
	}
}
