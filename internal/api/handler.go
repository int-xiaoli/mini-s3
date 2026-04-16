package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"mini-s3/internal/model"
	"mini-s3/internal/storage"

	"github.com/gin-gonic/gin"
)

// Handler HTTP 处理器
type Handler struct {
	manager *storage.Manager
}

// NewHandler 创建处理器
func NewHandler(manager *storage.Manager) *Handler {
	return &Handler{
		manager: manager,
	}
}

// ========== 健康检查 ==========

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":  "ok",
		"service": "mini-s3",
	})
}

// ========== Bucket 操作 ==========

// CreateBucket 创建 Bucket
// POST /buckets/:bucket
func (h *Handler) CreateBucket(c *gin.Context) {
	bucket := c.Param("bucket")

	// 验证 bucket 名称
	if !isValidBucketName(bucket) {
		Error(c, 400, fmt.Errorf("invalid bucket name: %s", bucket))
		return
	}

	// 创建 bucket (owner 和 acl 后续从认证中获取)
	err := h.manager.CreateBucket(bucket, "admin", "private")
	if err != nil {
		if err == model.ErrBucketAlreadyExists {
			Error(c, 409, err)
			return
		}
		Error(c, 500, err)
		return
	}

	Success(c, 201, "bucket created successfully", nil)
}

// GetBucket 获取 Bucket 信息
// GET /buckets/:bucket
func (h *Handler) GetBucket(c *gin.Context) {
	bucket := c.Param("bucket")

	meta, err := h.manager.GetBucket(bucket)
	if err != nil {
		if err == model.ErrBucketNotFound {
			Error(c, 404, err)
			return
		}
		Error(c, 500, err)
		return
	}

	Success(c, 200, "", meta)
}

// DeleteBucket 删除 Bucket
// DELETE /buckets/:bucket
func (h *Handler) DeleteBucket(c *gin.Context) {
	bucket := c.Param("bucket")

	err := h.manager.DeleteBucket(bucket)
	if err != nil {
		if err == model.ErrBucketNotFound {
			Error(c, 404, err)
			return
		}
		Error(c, 500, err)
		return
	}

	Success(c, 204, "", nil)
}

// ========== Object 操作 ==========

// PutObject 上传对象（简单实现）
// PUT /buckets/:bucket/objects/*key
// PutObject 上传对象
func (h *Handler) PutObject(c *gin.Context) {
	bucket := c.Param("bucket")
	key := c.Param("key")[1:] // 去掉开头的 /

	// 检查是否是复制请求
	copySource := c.GetHeader("X-Amz-Copy-Source")
	if copySource != "" {
		// 复制逻辑...
		return
	}

	// 获取 Content-Type
	contentType := c.GetHeader("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// ⭐ 提取自定义元数据
	customMeta := extractCustomMetadata(c)

	// 上传对象（带元数据）
	meta, err := h.manager.PutObjectWithMetadata(bucket, key, contentType, c.Request.Body, customMeta)
	if err != nil {
		if err == model.ErrBucketNotFound {
			Error(c, http.StatusNotFound, fmt.Errorf("NoSuchBucket: %s", err.Error()))
			return
		}
		Error(c, http.StatusInternalServerError, fmt.Errorf("InternalError: %s", err.Error()))
		return
	}
	// 返回响应
	c.Header("ETag", meta.ETag)
	c.Status(http.StatusOK)
}

// GetObject 下载对象
// GET /buckets/:bucket/objects/*key
// GetObject 下载对象（完整版）
func (h *Handler) GetObject(c *gin.Context) {
	bucket := c.Param("bucket")
	key := c.Param("key")

	// ===== 步骤 1: 获取对象元数据 =====
	// 先获取元数据，不打开文件
	// 这样可以：
	//   1. 检查对象是否存在
	//   2. 获取文件大小（解析 Range 需要）
	//   3. 获取 ETag（处理条件请求需要）
	meta, err := h.manager.GetObjectMeta(bucket, key)
	if err != nil {
		if err == model.ErrBucketNotFound || err == model.ErrObjectNotFound {
			Error(c, 404, err)
			return
		}
		Error(c, 500, err)
		return
	}

	// ===== 步骤 2: 处理条件请求（后面讲）=====
	// 检查 If-None-Match, If-Match 等
	// 如果条件不满足，直接返回 304 或 412
	// if h.checkPreconditions(c, meta) {
	//     return
	// }

	// ===== 步骤 3: 打开文件 =====
	// 通过前面的检查后，才打开文件
	reader, err := h.manager.GetObjectReader(meta.StoragePath)
	if err != nil {
		Error(c, 500, fmt.Errorf("failed to open file: %w", err))
		return
	}
	defer reader.Close()

	// ===== 步骤 4: 检查是否是 Range 请求 =====
	rangeHeader := c.GetHeader("Range")
	if rangeHeader != "" {
		// 处理 Range 请求
		h.handleRangeRequest(c, reader, meta, rangeHeader)
		return
	}

	// ===== 步骤 5: 普通下载 =====
	h.handleNormalDownload(c, reader, meta)
}

// handleNormalDownload 处理普通下载（无 Range）
func (h *Handler) handleNormalDownload(c *gin.Context, reader io.ReadCloser, meta *model.ObjectMeta) {
	// 1. 设置响应头
	c.Header("Content-Type", meta.ContentType)
	c.Header("Content-Length", fmt.Sprintf("%d", meta.Size))
	c.Header("ETag", meta.ETag)
	c.Header("Last-Modified", meta.ModifyTime.UTC().Format(http.TimeFormat))
	c.Header("Accept-Ranges", "bytes") // ⭐ 告诉客户端我们支持 Range

	// 2. 返回自定义元数据（如果有）
	for key, value := range meta.Metadata {
		c.Header("X-Meta-"+key, value)
	}

	// 3. 流式返回全部内容
	// Gin 的 DataFromReader 会自动调用 io.Copy
	c.DataFromReader(200, meta.Size, meta.ContentType, reader, nil)
}

// handleRangeRequest 处理 Range 请求
func (h *Handler) handleRangeRequest(c *gin.Context, reader io.ReadCloser, meta *model.ObjectMeta, rangeHeader string) {
	// ===== 步骤 1: 解析 Range 头 =====
	ranges, err := parseRangeHeader(rangeHeader, meta.Size)
	if err != nil {
		// Range 格式错误，返回 416
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", meta.Size))
		Error(c, 416, fmt.Errorf("invalid range: %w", err))
		return
	}

	// ===== 步骤 2: 检查范围数量 =====
	// 我们只支持单个范围
	// 多范围需要 multipart/byteranges 格式，太复杂
	if len(ranges) != 1 {
		Error(c, 416, fmt.Errorf("multiple ranges not supported"))
		return
	}

	start := ranges[0].Start
	end := ranges[0].End

	// ===== 步骤 3: 跳过前面的字节 =====
	// 关键理解：
	//   io.Reader 是流式的，只能从头到尾读
	//   不能像文件那样直接 Seek 到某个位置
	//   所以要"读取并丢弃"前面的字节
	if start > 0 {
		// io.CopyN(dst, src, n) 从 src 读取 n 字节写入 dst
		// io.Discard 是一个特殊的 Writer，写入的数据直接丢弃
		discarded, err := io.CopyN(io.Discard, reader, start)
		if err != nil {
			Error(c, 500, fmt.Errorf("failed to skip bytes: %w", err))
			return
		}

		// 验证是否成功跳过
		if discarded != start {
			Error(c, 500, fmt.Errorf("failed to skip %d bytes, only skipped %d", start, discarded))
			return
		}
	}

	// ===== 步骤 4: 计算要返回的字节数 =====
	// 注意：Range 是闭区间 [start, end]
	// 例如：bytes=0-9 表示第 0-9 字节，共 10 个字节
	contentLength := end - start + 1

	// ===== 步骤 5: 设置响应头 =====
	c.Header("Content-Type", meta.ContentType)
	c.Header("Content-Length", fmt.Sprintf("%d", contentLength))

	// ⭐ Content-Range 头格式: bytes <start>-<end>/<total>
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, meta.Size))

	c.Header("ETag", meta.ETag)
	c.Header("Last-Modified", meta.ModifyTime.UTC().Format(http.TimeFormat))

	// 返回自定义元数据
	for key, value := range meta.Metadata {
		c.Header("X-Meta-"+key, value)
	}

	// ===== 步骤 6: 返回部分内容 =====
	c.Status(206) // ⭐ 206 Partial Content

	// 只复制指定长度的数据
	written, err := io.CopyN(c.Writer, reader, contentLength)
	if err != nil && err != io.EOF {
		// 注意：这里错误已经无法返回给客户端了（HTTP 头已发送）
		// 只能记录日志
		log.Printf("Error writing range response: %v", err)
		return
	}

	// 验证是否写入了正确的字节数
	if written != contentLength {
		log.Printf("Warning: expected to write %d bytes, but wrote %d", contentLength, written)
	}
}

// ListObjects 列举对象
// GET /buckets/:bucket/objects?prefix=xxx&max-keys=100
func (h *Handler) ListObjects(c *gin.Context) {
	bucket := c.Param("bucket")
	prefix := c.DefaultQuery("prefix", "")
	maxKeys, _ := strconv.Atoi(c.DefaultQuery("max-keys", "100"))

	if maxKeys > 1000 {
		maxKeys = 1000
	}

	result, err := h.manager.ListObjects(bucket, prefix, maxKeys)
	if err != nil {
		if err == model.ErrBucketNotFound {
			Error(c, 404, err)
			return
		}
		Error(c, 500, err)
		return
	}

	Success(c, 200, "", result)
}

// DeleteObject 删除对象
// DELETE /buckets/:bucket/objects/*key
func (h *Handler) DeleteObject(c *gin.Context) {
	bucket := c.Param("bucket")
	key := c.Param("key")

	err := h.manager.DeleteObject(bucket, key)
	if err != nil {
		if err == model.ErrBucketNotFound || err == model.ErrObjectNotFound {
			Error(c, 404, err)
			return
		}
		Error(c, 500, err)
		return
	}

	Success(c, 204, "", nil)
}

// HeadObject 获取对象元数据（不返回内容）
// HEAD /buckets/:bucket/objects/*key
func (h *Handler) HeadObject(c *gin.Context) {
	bucket := c.Param("bucket")
	key := c.Param("key")

	_, meta, err := h.manager.GetObject(bucket, key)
	if err != nil {
		if err == model.ErrBucketNotFound || err == model.ErrObjectNotFound {
			c.Status(404)
			return
		}
		c.Status(500)
		return
	}

	// 只返回头，不返回内容
	c.Header("Content-Type", meta.ContentType)
	c.Header("Content-Length", fmt.Sprintf("%d", meta.Size))
	c.Header("ETag", meta.ETag)
	c.Header("Last-Modified", meta.ModifyTime.UTC().Format(http.TimeFormat))
	c.Status(200)
}

// ========== 辅助函数 ==========

// isValidBucketName 验证 bucket 名称
func isValidBucketName(name string) bool {
	if len(name) < 3 || len(name) > 63 {
		return false
	}

	// 简单验证：只允许小写字母、数字、连字符
	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
			return false
		}
	}

	return true
}
