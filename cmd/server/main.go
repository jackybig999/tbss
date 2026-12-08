package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"tbgo/internal/api"
	"tbgo/internal/engine"
	"tbgo/internal/storage"
)

//go:embed all:public
var embeddedPublicFS embed.FS

func main() {
	cfg := LoadConfig()
	if err := storage.SetJWTSecret(cfg.JWTSecret); err != nil {
		log.Fatalf("[FATAL] JWT 配置错误: %v", err)
	}
	log.Printf("==================================================")
	log.Printf("  铁板神数系统 (Go 纯血高性能架构版) v2.0.0")
	log.Printf("==================================================")

	// 1. 初始化双数据库与内存紧凑定长只读数组
	if err := storage.InitDatabases(cfg.MldataPath, cfg.UserdataPath); err != nil {
		log.Fatalf("[FATAL] 数据库初始化失败: %v", err)
	}
	defer storage.CloseDatabases()

	log.Printf("[DB] 双库就绪 | 规则: %d 条 | 条文: %d 条 (O(1)数组高速寻址)",
		storage.GetRuleCount(), storage.GetArticleCount())

	// 3. 预加载十四表 CSV 引擎 (纯Go零Python)
	engine.SetTables14Dir(filepath.Join(cfg.DBDir, "liunian_14biao"))
	if _, err := engine.GetTables14(filepath.Join(cfg.DBDir, "liunian_14biao")); err != nil {
		log.Fatalf("[FATAL] 十四表流年 CSV 引擎初始化失败: %v", err)
	}
	log.Printf("[14BIAO] 十四表流年 CSV 引擎预加载就绪")

	// 4. 附录P八卦加则核心门禁自检 (5838)
	if storage.SelfCheckP4() {
		log.Printf("[SELFCHECK] 附录P八卦加则断言 5838 PASS")
	} else {
		log.Fatalf("[FATAL] 附录P 5838 自检未通过！")
	}

	// 5. 组装路由引擎（含 Gzip 极致带宽优化、双端隔离、嵌入式 FS 单二进制双模分发）
	var router http.Handler
	routerOptions := api.RouterOptions{
		RequestBodyLimitBytes: cfg.RequestBodyLimitBytes,
		CalculationRateLimit:  cfg.CalculationRateLimit,
		CalculationRateWindow: cfg.CalculationRateWindow,
		CORSAllowedOrigins:    cfg.CORSAllowedOrigins,
	}
	if subFS, err := fs.Sub(embeddedPublicFS, "public"); err == nil {
		router = api.SetupRouterWithOptions(filepath.Join(".", "cmd", "server", "public"), routerOptions, subFS)
		log.Printf("[EMBED] 前端静态资源已嵌入单二进制 (embed.FS 双模就绪)")
	} else {
		router = api.SetupRouterWithOptions(filepath.Join(".", "cmd", "server", "public"), routerOptions)
	}

	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("[SERVER] HTTP 服务已在端口 %d 启动", cfg.Port)
		log.Printf("[SERVER] 用户端访问: http://localhost:%d", cfg.Port)
		log.Printf("[SERVER] 管理端访问: http://localhost:%d/admin", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[SERVER] 服务启动失败: %v", err)
		}
	}()

	// 6. 优雅关机
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[SERVER] 正在优雅关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[SERVER] 强制关闭服务: %v", err)
	}
	taskCtx, taskCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer taskCancel()
	if err := api.ShutdownBackgroundTasks(taskCtx); err != nil {
		log.Printf("[SERVER] 等待后台任务结束失败: %v", err)
	}
	log.Println("[SERVER] 服务已安全退出")
}
