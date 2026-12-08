package api

import (
	"github.com/gin-gonic/gin"
)

// registerAdminRoutes 中台管理接口：整组必须管理员登录；其中账号管理与数据库浏览器再限超级管理员。
func registerAdminRoutes(api *gin.RouterGroup) {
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
