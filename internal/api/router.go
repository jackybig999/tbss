package api

import (
	"io/fs"
	"time"

	"github.com/gin-gonic/gin"
)

type RouterOptions struct {
	RequestBodyLimitBytes int64
	CalculationRateLimit  int
	CalculationRateWindow time.Duration
	LookupRateLimit       int // 出生地表、农历/闰月提示这类每次改日期都会触发的轻量查询，单独计数，不占测算额度
	AuthRateLimit         int // 登录、注册、改密：每 IP 每窗口的最大尝试次数
	AuthRateWindow        time.Duration
	CORSAllowedOrigins    []string
}

func DefaultRouterOptions() RouterOptions {
	return RouterOptions{
		RequestBodyLimitBytes: 64 * 1024,
		CalculationRateLimit:  30,
		LookupRateLimit:       120,
		CalculationRateWindow: time.Minute,
		AuthRateLimit:         10,
		AuthRateWindow:        time.Minute,
	}
}

// SetupRouter 路由装配与中间件挂载总入口（支持本地磁盘与嵌入式 FS 单二进制双模）
func SetupRouter(publicDir string, embedded ...fs.FS) *gin.Engine {
	return SetupRouterWithOptions(publicDir, DefaultRouterOptions(), embedded...)
}

func SetupRouterWithOptions(publicDir string, options RouterOptions, embedded ...fs.FS) *gin.Engine {
	defaults := DefaultRouterOptions()
	if options.RequestBodyLimitBytes <= 0 {
		options.RequestBodyLimitBytes = defaults.RequestBodyLimitBytes
	}
	if options.CalculationRateLimit <= 0 {
		options.CalculationRateLimit = defaults.CalculationRateLimit
	}
	if options.CalculationRateWindow <= 0 {
		options.CalculationRateWindow = defaults.CalculationRateWindow
	}
	if options.LookupRateLimit <= 0 {
		options.LookupRateLimit = defaults.LookupRateLimit
	}
	if options.AuthRateLimit <= 0 {
		options.AuthRateLimit = defaults.AuthRateLimit
	}
	if options.AuthRateWindow <= 0 {
		options.AuthRateWindow = defaults.AuthRateWindow
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(RequestBodyLimitMiddleware(options.RequestBodyLimitBytes))
	r.Use(CORSMiddleware(options.CORSAllowedOrigins...))
	r.Use(GzipMiddleware())
	calculationLimiter := newIPRateLimiter(options.CalculationRateLimit, options.CalculationRateWindow)

	lookupLimiter := newLookupRateLimiter(options.LookupRateLimit, options.CalculationRateWindow)
	authLimiter := newAuthRateLimiter(options.AuthRateLimit, options.AuthRateWindow)

	api := r.Group("/api")
	{
		api.GET("/health", HandleHealth)
		api.GET("/config", HandleConfig)
		registerCalcRoutes(api, calculationLimiter, lookupLimiter)
		registerReferenceRoutes(api)
		registerAuthRoutes(api, authLimiter)
		registerAdminRoutes(api)
	}

	// 根路径健康检查
	r.GET("/health", HandleHealth)

	mountStatic(r, publicDir, embedded...)
	return r
}
