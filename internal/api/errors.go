package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// respondInternalError 把完整错误原因写进日志，对外只回固定文案：
// 数据库错误文本含表名、列名、文件路径，不应原样发给调用者（L0 §10）。
// 数据库浏览器与 SQL 控制台是例外：它们的用途就是给超管看数据库报错。
func respondInternalError(c *gin.Context, tag string, err error, publicMsg string) {
	log.Printf("[%s] %s: %v", tag, publicMsg, err)
	c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": publicMsg})
}
