package api

import (
	"mini-s3/internal/config"

	"github.com/gin-gonic/gin"
)

// SetupRouter 创建路由
func SetupRouter(cfg *config.Config, handler *Handler) *gin.Engine {
	// 设置模式
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// 全局中间件
	router.Use(Logger())
	router.Use(Recovery())
	router.Use(CORS())
	router.Use(RequestSizeLimit(cfg.Storage.MaxObjectSize))

	// 健康检查
	router.GET("/health", handler.Health)

	// Bucket 操作
	router.POST("/buckets/:bucket", handler.CreateBucket)
	router.GET("/buckets/:bucket", handler.GetBucket)
	router.DELETE("/buckets/:bucket", handler.DeleteBucket)

	// Object 操作
	router.PUT("/buckets/:bucket/objects/*key", handler.PutObject)
	router.GET("/buckets/:bucket/objects/*key", handler.GetObject)
	router.DELETE("/buckets/:bucket/objects/*key", handler.DeleteObject)
	router.HEAD("/buckets/:bucket/objects/*key", handler.HeadObject)

	// 列举对象（特殊处理，避免和上面的路由冲突）
	router.GET("/buckets/:bucket/objects", handler.ListObjects)

	return router
}
