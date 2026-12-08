package api

import (
	"github.com/gin-gonic/gin"
)

// registerAuthRoutes 登录注册、令牌续期、改密，以及注册用户自己的档案与测算记录。
func registerAuthRoutes(api *gin.RouterGroup) {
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

}
