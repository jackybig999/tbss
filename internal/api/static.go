package api

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// mountStatic 静态文件与 SPA 路由挂载（双模支持：本地磁盘热重载优先，嵌入式 FS 单二进制兜底）。
func mountStatic(r *gin.Engine, publicDir string, embedded ...fs.FS) {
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

}
