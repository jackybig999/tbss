package api

import (
	"net/http"
	"tbgo/internal/storage"

	"github.com/gin-gonic/gin"
)

// adminRoles 是 admin 表 role 列允许的取值（与 storage/schema.go 的 CHECK 约束一致）。
var adminRoles = map[string]bool{"super": true, "manager": true, "level1": true, "level2": true, "level3": true}

// RequireSuperAdmin 只放行超级管理员，须挂在 AuthMiddleware("admin") 之后。
//
// 令牌里的 role 在登录时写入，之后管理员可能被降级或停用，所以除了看令牌，
// 还要回库核对当前 role 与 is_active（L0 §11.6：以服务端状态为准）。
func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		deny := func() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "权限不足：该功能仅限超级管理员",
			})
		}
		v, ok := c.Get("claims")
		claims, _ := v.(*storage.CustomClaims)
		if !ok || claims == nil || claims.Type != "admin" || claims.Role != "super" {
			deny()
			return
		}
		var role string
		var active int
		if err := storage.UserDB.QueryRowContext(c.Request.Context(), `SELECT role, is_active FROM admin WHERE id = ?`, claims.UserId).Scan(&role, &active); err != nil || role != "super" || active != 1 {
			deny()
			return
		}
		c.Next()
	}
}

// currentAdminID 返回当前登录管理员的 id（取自已验证的令牌）。
func currentAdminID(c *gin.Context) int64 {
	if v, ok := c.Get("claims"); ok {
		if claims, ok := v.(*storage.CustomClaims); ok && claims != nil {
			return claims.UserId
		}
	}
	return 0
}
