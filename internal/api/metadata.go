package api

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// extractCustomMetadata 提取自定义元数据
// 从 HTTP 请求头中提取所有 X-Amz-Meta- 开头的头
func extractCustomMetadata(c *gin.Context) map[string]string {
	customMeta := make(map[string]string)

	// 遍历所有请求头
	for headerKey, headerValues := range c.Request.Header {
		// 检查是否是自定义元数据头
		// AWS S3 标准: X-Amz-Meta-
		// 也支持简化版: X-Meta-
		var metaKey string

		if strings.HasPrefix(headerKey, "X-Amz-Meta-") {
			metaKey = strings.TrimPrefix(headerKey, "X-Amz-Meta-")
		} else if strings.HasPrefix(headerKey, "X-Meta-") {
			metaKey = strings.TrimPrefix(headerKey, "X-Meta-")
		} else {
			continue
		}

		// HTTP 头可能有多个值，我们只取第一个
		if len(headerValues) > 0 {
			customMeta[metaKey] = headerValues[0]
		}
	}

	return customMeta
}
