package api

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type RouterOptions struct {
	RequestBodyLimitBytes int64
	CalculationRateLimit  int
	CalculationRateWindow time.Duration
	CORSAllowedOrigins    []string
}

func DefaultRouterOptions() RouterOptions {
	return RouterOptions{
		RequestBodyLimitBytes: 64 * 1024,
		CalculationRateLimit:  15,
		CalculationRateWindow: time.Minute,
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
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(RequestBodyLimitMiddleware(options.RequestBodyLimitBytes))
	r.Use(CORSMiddleware(options.CORSAllowedOrigins...))
	r.Use(GzipMiddleware())
	calculationLimiter := newIPRateLimiter(options.CalculationRateLimit, options.CalculationRateWindow)

	api := r.Group("/api")
	{
		api.GET("/health", HandleHealth)
		api.GET("/config", HandleConfig)

		// 测算核心接口
		calc := api.Group("/calculation")
		calc.Use(calculationLimiter.Middleware())
		{
			calc.POST("/result", HandleCalculationResult)
			calc.POST("/full", HandleCalculationFull)
			calc.GET("/huangji", HandleHuangJi)
			calc.POST("/calibrate", HandleCalibrate)
		}
		api.POST("/calculate", calculationLimiter.Middleware(), HandleCalculationResult)

		// 历法辅助：出生地表（真太阳时用）与输入日期时的闰月/农历提示
		cal := api.Group("/calendar")
		cal.Use(calculationLimiter.Middleware())
		{
			cal.GET("/places", HandleCalendarPlaces)
			cal.GET("/info", HandleCalendarInfo)
		}

		// 坤集表数据与匹配
		kj := api.Group("/kunji")
		{
			kj.GET("/tables", HandleKunjiTables)
			kj.GET("/table/:name", HandleKunjiTableByName)
			kj.GET("/lookup", HandleKunjiLookup)
		}

		// 事件×岁考证（库内已验证的事件块）
		ev := api.Group("/event-age")
		{
			ev.GET("/blocks", HandleEventBlocks)
			ev.GET("/lookup", HandleEventAgeLookup)
		}

		// 十九法第十八法：加减秘数考刻（基数推导 + 倍数候选枚举）
		s18 := api.Group("/secret18")
		{
			s18.GET("/base", HandleSecret18Base)
			s18.GET("/candidates", HandleSecret18Candidates)
		}

		// 条文与规则查询
		api.GET("/tiaowen/:no", HandleGetTiaowen)
		api.GET("/tiarticles/:no", HandleGetTiaowen)
		api.GET("/tiarticles", HandleGetTiaowenList)
		api.GET("/rules/:key", HandleGetRuleByKey)

		// 兼容测算记录
		cs := api.Group("/cs")
		{
			cs.GET("/guest-records", AuthMiddleware("admin"), HandleAdminGuestRecords)
		}

		// 认证服务
		auth := api.Group("/auth")
		{
			auth.POST("/user/register", HandleUserRegister)
			auth.POST("/user/login", HandleUserLogin)
			auth.POST("/admin/login", HandleAdminLogin)
			auth.POST("/refresh", HandleRefreshToken)
			auth.GET("/user/profile", AuthMiddleware("user"), HandleUserProfile)
			auth.GET("/me", HandleAuthMe)
			auth.POST("/change-password", HandleChangePassword)
		}

		// 注册用户个人档案与测算记录 (必须用户登录)
		user := api.Group("/user")
		{
			user.Use(AuthMiddleware("user"))
			user.POST("/record", HandleUserRecordPost)
			user.GET("/records", HandleUserRecordsGet)
			user.GET("/records/:id", HandleUserRecordById)
		}

		// 中台管理中心 (严格隔离：必须管理员权限登录！)
		admin := api.Group("/admin")
		{
			admin.Use(AuthMiddleware("admin"))
			admin.GET("/stats", HandleAdminStats)
			admin.GET("/system-arch", HandleAdminSystemArch)
			admin.GET("/users", HandleAdminUsers)
			admin.DELETE("/user/:id", HandleAdminDeleteUser)

			// 注册用户测算记录：查询、单条删除、批量删除
			admin.GET("/records/user", HandleAdminUserRecords)
			admin.DELETE("/record/user/:id", HandleAdminDeleteUserRecord)
			admin.POST("/records/user/batch-delete", HandleAdminBatchDeleteUserRecords)

			// 游客测算记录：查询、单条删除、批量删除
			admin.GET("/records/guest", HandleAdminGuestRecords)
			admin.DELETE("/record/guest/:id", HandleAdminDeleteGuestRecord)
			admin.POST("/records/guest/batch-delete", HandleAdminBatchDeleteGuestRecords)

			// 规则与条文浏览
			admin.GET("/tb-rules", HandleAdminTbRules)
			admin.GET("/tb-articles", HandleAdminTbArticles)
			admin.GET("/zw-rules", HandleAdminZwRules)
			admin.GET("/zw-articles", HandleAdminZwArticles)
			admin.GET("/ml-rules", HandleAdminMlRules)
			admin.GET("/calibrations", HandleAdminCalibrations)

			// 仅限超级管理员：管理员账号管理、数据库可视化浏览器（含 SQL 与改删）。
			// 普通管理员（manager / level1-3）访问这些路由一律 403。
			super := admin.Group("", RequireSuperAdmin())
			{
				super.GET("/admins", HandleAdminAdminsList)
				super.POST("/admins", HandleAdminCreateAdmin)
				super.PATCH("/admins/:id/role", HandleAdminUpdateRole)
				super.DELETE("/admins/:id", HandleAdminDeleteAdmin)

				super.GET("/db/databases", HandleAdminDbList)
				super.GET("/db/tables/:db", HandleAdminDbTables)
				super.GET("/db/schema/:db/:table", HandleAdminDbSchema)
				super.GET("/db/data/:db/:table", HandleAdminDbData)
				super.POST("/db/sql/:db", HandleAdminDbSql)
				super.PATCH("/db/update/:db/:table/:id", HandleAdminDbUpdate)
				super.DELETE("/db/delete/:db/:table/:id", HandleAdminDbDelete)
			}
		}
	}

	// 根路径健康检查
	r.GET("/health", HandleHealth)

	// 静态文件与 SPA 路由挂载（双模支持：本地磁盘热重载优先，嵌入式 FS 单二进制兜底）
	var embedFS fs.FS
	if len(embedded) > 0 && embedded[0] != nil {
		embedFS = embedded[0]
	}

	hasDisk := false
	if info, err := os.Stat(publicDir); err == nil && info.IsDir() {
		hasDisk = true
	}

	if hasDisk || embedFS != nil {
		serveFile := func(c *gin.Context, filename string, isHTML bool) {
			// HTML 与脚本都不能被浏览器长期缓存：脚本是前端逻辑本身，缓存一天会让升级后新旧页面混用。
			if isHTML || strings.HasSuffix(strings.ToLower(filename), ".js") {
				c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			} else {
				c.Header("Cache-Control", "public, max-age=86400")
			}
			if hasDisk {
				diskPath := filepath.Join(publicDir, filepath.Clean(filename))
				if info, err := os.Stat(diskPath); err == nil && !info.IsDir() {
					c.File(diskPath)
					return
				}
			}
			if embedFS != nil {
				cleanName := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(filename)), "/")
				if f, err := embedFS.Open(cleanName); err == nil {
					_ = f.Close()
					embedPath := "/" + cleanName
					if cleanName == "index.html" {
						embedPath = "/"
					}
					c.FileFromFS(embedPath, http.FS(embedFS))
					return
				}
			}
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "文件不存在"})
		}

		if hasDisk {
			r.Static("/static", publicDir)
		} else if embedFS != nil {
			r.StaticFS("/static", http.FS(embedFS))
		}

		r.GET("/admin", func(c *gin.Context) {
			serveFile(c, "admin.html", true)
		})
		r.GET("/calibrate", func(c *gin.Context) {
			serveFile(c, "calibrate.html", true)
		})
		r.GET("/calibrate.html", func(c *gin.Context) {
			serveFile(c, "calibrate.html", true)
		})

		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "接口不存在"})
				return
			}
			if path == "/admin" || path == "/admin/" {
				serveFile(c, "admin.html", true)
				return
			}
			if path == "/calibrate" || path == "/calibrate.html" {
				serveFile(c, "calibrate.html", true)
				return
			}
			reqPath := strings.TrimPrefix(filepath.Clean(path), "/")
			if reqPath != "" && reqPath != "." {
				if hasDisk {
					fPath := filepath.Join(publicDir, reqPath)
					if info, err := os.Stat(fPath); err == nil && !info.IsDir() {
						isHTML := strings.HasSuffix(strings.ToLower(reqPath), ".html")
						serveFile(c, reqPath, isHTML)
						return
					}
				}
				if embedFS != nil {
					cleanName := strings.TrimPrefix(filepath.ToSlash(reqPath), "/")
					if f, err := embedFS.Open(cleanName); err == nil {
						_ = f.Close()
						isHTML := strings.HasSuffix(strings.ToLower(cleanName), ".html")
						serveFile(c, cleanName, isHTML)
						return
					}
				}
			}
			serveFile(c, "index.html", true)
		})
	}

	return r
}
