package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mini-s3/internal/api"
	"mini-s3/internal/config"
	"mini-s3/internal/storage"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "config/config.yaml", "config file path")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Starting Mini S3 server...")
	log.Printf("Config loaded from: %s", *configPath)

	// 创建存储管理器
	// dataStore, _ := storage.NewLocalDataStore(cfg.Storage.DataPath)//接口启动方式
	manager, err := storage.NewManagerWithLocal(cfg.Storage.MetadataPath, cfg.Storage.DataPath)
	if err != nil {
		log.Fatalf("Failed to create storage manager: %v", err)
	}
	defer manager.Close()

	log.Printf("Storage initialized:")
	log.Printf("  - Metadata: %s", cfg.Storage.MetadataPath)
	log.Printf("  - Data:     %s", cfg.Storage.DataPath)

	// 创建 HTTP 处理器
	handler := api.NewHandler(manager)

	// 创建路由
	router := api.SetupRouter(cfg, handler)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server listening on %s", addr)
	log.Printf("Health check: http://localhost%s/health", addr)

	// 优雅关闭
	go func() {
		if err := router.Run(addr); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	log.Println("Server stopped")
}
