package api

import (
	"github.com/gin-gonic/gin"
)

// registerAuthRoutes 登录注册、改密（按 IP 限流防暴力猜密码）、令牌续期，以及注册用户自己的档案与测算记录。
func registerAuthRoutes(api *gin.RouterGroup, authLimiter *ipRateLimiter) {
	// 兼容测算记录
	cs := api.Group("/cs")
	{
		cs.GET("/guest-records", AuthMiddleware("admin"), HandleAdminGuestRecords)
	}

	// 认证服务
	auth := api.Group("/auth")
	{
		auth.POST("/user/register", authLimiter.Middleware(), HandleUserRegister)
		auth.POST("/user/login", authLimiter.Middleware(), HandleUserLogin)
		auth.POST("/admin/login", authLimiter.Middleware(), HandleAdminLogin)
		auth.POST("/refresh", HandleRefreshToken)
		auth.GET("/user/profile", AuthMiddleware("user"), HandleUserProfile)
		auth.GET("/me", HandleAuthMe)
		auth.POST("/change-password", authLimiter.Middleware(), HandleChangePassword)
	}

	// 注册用户个人档案与测算记录 (必须用户登录)
	user := api.Group("/user")
	{
		user.Use(AuthMiddleware("user"))
		user.POST("/record", HandleUserRecordPost)
		user.GET("/records", HandleUserRecordsGet)
		user.GET("/records/:id", HandleUserRecordById)
	}

}
